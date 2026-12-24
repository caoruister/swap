package main

import (
	"context"
	"log"
	"os"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/lfaoro/swap/internal/directswap"
)

const (
	defaultDirectOrderCheckIntervalSeconds = 300
	directOrderCheckTimeout                = 2 * time.Minute
	directOrderCheckConcurrency            = 5
)

func directOrderCheckIntervalFromEnv() time.Duration {
	raw := strings.TrimSpace(os.Getenv("SWAP_DIRECT_ORDER_CHECK_INTERVAL_SECONDS"))
	if raw == "" {
		return defaultDirectOrderCheckIntervalSeconds * time.Second
	}
	seconds, err := strconv.Atoi(raw)
	if err != nil || seconds < 0 {
		return defaultDirectOrderCheckIntervalSeconds * time.Second
	}
	return time.Duration(seconds) * time.Second
}

// startDirectOrderCheckerFromEnv starts a background reconciliator for
// non-terminal direct-transfer orders. Setting
// SWAP_DIRECT_ORDER_CHECK_INTERVAL_SECONDS=0 disables background checks.
func startDirectOrderCheckerFromEnv() {
	if directOrderStore == nil {
		return
	}
	interval := directOrderCheckIntervalFromEnv()
	if interval <= 0 {
		log.Printf("direct order background checker disabled")
		return
	}
	log.Printf("direct order background checker interval: %s", interval)
	go func() {
		ticker := time.NewTicker(interval)
		defer ticker.Stop()
		for range ticker.C {
			ctx, cancel := context.WithTimeout(context.Background(), directOrderCheckTimeout)
			reconcileDirectOrders(ctx, interval)
			cancel()
		}
	}()
}

// reconcileDirectOrders expires locally elapsed orders and refreshes remaining
// open orders from their providers. Orders that failed on a previous refresh
// are skipped for retryAfter to avoid hammering unhealthy providers.
func reconcileDirectOrders(ctx context.Context, retryAfter time.Duration) int {
	if directOrderStore == nil || directSwapRegistry == nil {
		return 0
	}
	now := time.Now().UTC()
	type pendingOrder struct {
		provider directswap.Provider
		order    directswap.Order
	}
	pending := make([]pendingOrder, 0)
	for _, order := range directOrderStore.All() {
		previousStatus := order.Status
		directswap.ApplyExpiry(&order, now)
		if order.Status != previousStatus {
			checked := now
			order.LastCheckedAt = &checked
			if err := directOrderStore.Update(order); err != nil {
				log.Printf("direct order expiry update failed for %s: %v", order.ID, err)
				continue
			}
		}
		if directswap.IsTerminal(order.Status) || strings.TrimSpace(order.ProviderOrderID) == "" {
			continue
		}
		if retryAfter > 0 && order.LastError != "" && order.LastCheckedAt != nil && now.Sub(*order.LastCheckedAt) < retryAfter {
			continue
		}
		provider, found := directSwapRegistry.Get(order.Provider)
		if !found || isProviderBlocked(order.Provider) {
			continue
		}
		pending = append(pending, pendingOrder{provider: provider, order: order})
	}
	if len(pending) == 0 {
		return 0
	}

	sem := make(chan struct{}, directOrderCheckConcurrency)
	var wg sync.WaitGroup
	var checked atomic.Int64
	for _, item := range pending {
		wg.Add(1)
		go func(item pendingOrder) {
			defer wg.Done()
			select {
			case sem <- struct{}{}:
			case <-ctx.Done():
				return
			}
			defer func() { <-sem }()
			if ctx.Err() != nil {
				return
			}
			if err := refreshDirectOrderFromProvider(ctx, item.order, item.provider); err != nil {
				log.Printf("direct order background refresh failed for %s: %v", item.order.ID, err)
				return
			}
			checked.Add(1)
		}(item)
	}
	wg.Wait()
	return int(checked.Load())
}

func refreshDirectOrderFromProvider(ctx context.Context, order directswap.Order, provider directswap.Provider) error {
	now := time.Now().UTC()
	statusStart := time.Now()
	status, err := provider.OrderStatus(ctx, order.ProviderOrderID)
	observeDirectProviderCall(order.Provider, "status", statusStart, err)
	checked := now
	order.LastCheckedAt = &checked
	if err != nil {
		order.LastError = err.Error()
	} else {
		order.LastError = ""
		directswap.ApplyProviderStatus(&order, status, now)
	}
	directswap.ApplyExpiry(&order, now)
	if updateErr := directOrderStore.Update(order); updateErr != nil {
		return updateErr
	}
	return nil
}
