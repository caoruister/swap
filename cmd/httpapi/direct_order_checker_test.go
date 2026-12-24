package main

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/lfaoro/swap/internal/directswap"
	"github.com/lfaoro/swap/internal/metrics"
)

func TestDirectOrderCheckIntervalFromEnv(t *testing.T) {
	t.Setenv("SWAP_DIRECT_ORDER_CHECK_INTERVAL_SECONDS", "")
	if got := directOrderCheckIntervalFromEnv(); got != defaultDirectOrderCheckIntervalSeconds*time.Second {
		t.Fatalf("default interval = %s", got)
	}
	t.Setenv("SWAP_DIRECT_ORDER_CHECK_INTERVAL_SECONDS", "45")
	if got := directOrderCheckIntervalFromEnv(); got != 45*time.Second {
		t.Fatalf("configured interval = %s", got)
	}
	t.Setenv("SWAP_DIRECT_ORDER_CHECK_INTERVAL_SECONDS", "0")
	if got := directOrderCheckIntervalFromEnv(); got != 0 {
		t.Fatalf("disabled interval = %s", got)
	}
	t.Setenv("SWAP_DIRECT_ORDER_CHECK_INTERVAL_SECONDS", "nope")
	if got := directOrderCheckIntervalFromEnv(); got != defaultDirectOrderCheckIntervalSeconds*time.Second {
		t.Fatalf("invalid interval fallback = %s", got)
	}
}

func TestReconcileDirectOrdersRefreshesOpenAndExpiresLocalOrders(t *testing.T) {
	oldMetrics := appMetrics
	appMetrics = metrics.New()
	t.Cleanup(func() { appMetrics = oldMetrics })

	provider := newDirectQuoteProvider("acme", "9842.16", 720)
	provider.status = directswap.ProviderOrder{
		ProviderOrderID: "po-open",
		Status:          "completed",
		PayoutTXHash:    "0xpayout",
		AmountOut:       "9845",
		AmountOutUSD:    "9845",
	}
	store := withDirectRegistry(t, provider)
	now := time.Now().UTC()
	past := now.Add(-time.Minute)

	openOrder, err := store.Create(directswap.Order{
		Provider:        "acme",
		ProviderOrderID: "po-open",
		Status:          directswap.StatusAwaitingDeposit,
		AmountIn:        "0.1",
		AmountOut:       "9842.16",
		QuotedAmountOut: "9842.16",
		CreatedAt:       now.Add(-5 * time.Minute),
	})
	if err != nil {
		t.Fatalf("create open order: %v", err)
	}
	terminalOrder, err := store.Create(directswap.Order{
		Provider:        "acme",
		ProviderOrderID: "po-terminal",
		Status:          directswap.StatusCompleted,
		CreatedAt:       now.Add(-5 * time.Minute),
	})
	if err != nil {
		t.Fatalf("create terminal order: %v", err)
	}
	expiredOrder, err := store.Create(directswap.Order{
		Provider:        "acme",
		ProviderOrderID: "po-expired",
		Status:          directswap.StatusAwaitingDeposit,
		CreatedAt:       now.Add(-5 * time.Minute),
		ExpiresAt:       &past,
	})
	if err != nil {
		t.Fatalf("create expiring order: %v", err)
	}

	if checked := reconcileDirectOrders(context.Background(), time.Minute); checked != 1 {
		t.Fatalf("checked = %d want 1", checked)
	}

	updatedOpen, _ := store.Get(openOrder.ID)
	if updatedOpen.Status != directswap.StatusCompleted || updatedOpen.PayoutTXHash != "0xpayout" || updatedOpen.AmountOut != "9845" {
		t.Fatalf("updated open order = %+v", updatedOpen)
	}
	if updatedOpen.LastCheckedAt == nil || updatedOpen.LastError != "" {
		t.Fatalf("open order check metadata = %+v", updatedOpen)
	}
	updatedExpired, _ := store.Get(expiredOrder.ID)
	if updatedExpired.Status != directswap.StatusExpired || updatedExpired.LastCheckedAt == nil {
		t.Fatalf("locally expired order = %+v", updatedExpired)
	}
	updatedTerminal, _ := store.Get(terminalOrder.ID)
	if updatedTerminal.Status != directswap.StatusCompleted {
		t.Fatalf("terminal order = %+v", updatedTerminal)
	}

	provider.mu.Lock()
	statusIDs := append([]string(nil), provider.statusIDs...)
	provider.mu.Unlock()
	if len(statusIDs) != 1 || statusIDs[0] != "po-open" {
		t.Fatalf("provider status calls = %v want [po-open] only", statusIDs)
	}
	statusStats := appMetrics.ProviderStats()["acme"]["status"]
	if statusStats.Requests != 1 || statusStats.Errors != 0 {
		t.Fatalf("status metrics = %+v", statusStats)
	}
}

func TestReconcileDirectOrdersBacksOffAfterFailure(t *testing.T) {
	oldMetrics := appMetrics
	appMetrics = metrics.New()
	t.Cleanup(func() { appMetrics = oldMetrics })

	provider := newDirectQuoteProvider("acme", "9842.16", 720)
	provider.statusErr = errors.New("status timeout")
	store := withDirectRegistry(t, provider)
	now := time.Now().UTC()
	order, err := store.Create(directswap.Order{
		Provider:        "acme",
		ProviderOrderID: "po-retry",
		Status:          directswap.StatusAwaitingDeposit,
		CreatedAt:       now.Add(-5 * time.Minute),
	})
	if err != nil {
		t.Fatalf("create order: %v", err)
	}

	if checked := reconcileDirectOrders(context.Background(), 5*time.Minute); checked != 1 {
		t.Fatalf("first checked = %d want 1", checked)
	}
	failed, _ := store.Get(order.ID)
	if failed.Status != directswap.StatusAwaitingDeposit || !strings.Contains(failed.LastError, "status timeout") || failed.LastCheckedAt == nil {
		t.Fatalf("failed refresh order = %+v", failed)
	}
	if stats := appMetrics.ProviderStats()["acme"]["status"]; stats.Requests != 1 || stats.Errors != 1 {
		t.Fatalf("status metrics after failure = %+v", stats)
	}

	// Within the retry window the failed order is skipped.
	if checked := reconcileDirectOrders(context.Background(), 5*time.Minute); checked != 0 {
		t.Fatalf("backoff checked = %d want 0", checked)
	}
	provider.mu.Lock()
	if len(provider.statusIDs) != 1 {
		provider.mu.Unlock()
		t.Fatalf("backoff should not call provider; status ids = %v", provider.statusIDs)
	}
	provider.statusErr = nil
	provider.status = directswap.ProviderOrder{ProviderOrderID: "po-retry", Status: "completed", AmountOut: "9845"}
	provider.mu.Unlock()

	if checked := reconcileDirectOrders(context.Background(), 0); checked != 1 {
		t.Fatalf("retry checked = %d want 1", checked)
	}
	completed, _ := store.Get(order.ID)
	if completed.Status != directswap.StatusCompleted || completed.LastError != "" || completed.AmountOut != "9845" {
		t.Fatalf("recovered order = %+v", completed)
	}
	provider.mu.Lock()
	if len(provider.statusIDs) != 2 {
		t.Fatalf("retry status calls = %v", provider.statusIDs)
	}
	provider.mu.Unlock()
}
