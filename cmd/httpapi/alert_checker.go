package main

import (
	"context"
	"log"
	"os"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/lfaoro/swap/internal/alerts"
	"github.com/lfaoro/swap/internal/models"
)

const (
	defaultAlertCheckIntervalSeconds = 300
	alertCheckTimeout                = 2 * time.Minute
)

func alertCheckIntervalFromEnv() time.Duration {
	raw := strings.TrimSpace(os.Getenv("SWAP_ALERT_CHECK_INTERVAL_SECONDS"))
	if raw == "" {
		return defaultAlertCheckIntervalSeconds * time.Second
	}
	seconds, err := strconv.Atoi(raw)
	if err != nil || seconds < 0 {
		return defaultAlertCheckIntervalSeconds * time.Second
	}
	return time.Duration(seconds) * time.Second
}

// startAlertCheckerFromEnv starts a background evaluator for active alerts.
// Setting SWAP_ALERT_CHECK_INTERVAL_SECONDS=0 disables background checks.
func startAlertCheckerFromEnv() {
	if alertStore == nil {
		return
	}
	interval := alertCheckIntervalFromEnv()
	if interval <= 0 {
		log.Printf("alert background checker disabled")
		return
	}
	log.Printf("alert background checker interval: %s", interval)
	go func() {
		ticker := time.NewTicker(interval)
		defer ticker.Stop()
		for range ticker.C {
			active := alertStore.ListActive()
			if len(active) == 0 {
				continue
			}
			ctx, cancel := context.WithTimeout(context.Background(), alertCheckTimeout)
			checkAlerts(ctx, active)
			cancel()
		}
	}()
}

// checkAlertsByIDs evaluates the active alerts with the given ids and returns
// the updated alerts in the requested order.
func checkAlertsByIDs(ctx context.Context, ids []string) ([]alerts.Alert, int) {
	if alertStore == nil {
		return []alerts.Alert{}, 0
	}
	found := alertStore.List(ids)
	activeIDs := make(map[string]struct{}, len(found))
	for _, alert := range found {
		if alert.Status == alerts.StatusActive {
			activeIDs[alert.ID] = struct{}{}
		}
	}
	updated := checkAlerts(ctx, found)
	out := make([]alerts.Alert, 0, len(ids))
	checked := 0
	for _, id := range ids {
		alert, ok := updated[id]
		if !ok {
			continue
		}
		out = append(out, alert)
		if _, wasActive := activeIDs[alert.ID]; wasActive {
			checked++
		}
	}
	return out, checked
}

func checkAlerts(ctx context.Context, list []alerts.Alert) map[string]alerts.Alert {
	result := make(map[string]alerts.Alert, len(list))
	if alertStore == nil {
		return result
	}
	type group struct {
		sample alerts.Alert
		alerts []alerts.Alert
	}
	groups := map[string]*group{}
	order := make([]string, 0, len(list))
	for _, alert := range list {
		if alert.Status != alerts.StatusActive {
			result[alert.ID] = alert
			continue
		}
		key := alertQuoteKey(alert)
		existing, ok := groups[key]
		if !ok {
			existing = &group{sample: alert}
			groups[key] = existing
			order = append(order, key)
		}
		existing.alerts = append(existing.alerts, alert)
	}

	if len(order) == 0 {
		return result
	}

	type groupOutcome struct {
		group    *group
		quote    models.Quote
		fetchErr error
	}
	outcomes := make(chan groupOutcome, len(order))
	sem := make(chan struct{}, 5)
	var wg sync.WaitGroup
	for _, key := range order {
		g := groups[key]
		wg.Add(1)
		go func() {
			defer wg.Done()
			sem <- struct{}{}
			quote, _, fetchErr := fetchBestQuoteForAlert(ctx, g.sample)
			<-sem
			outcomes <- groupOutcome{group: g, quote: quote, fetchErr: fetchErr}
		}()
	}
	wg.Wait()
	close(outcomes)

	for outcome := range outcomes {
		now := time.Now().UTC()
		for _, member := range outcome.group.alerts {
			updated, err := alertStore.Update(member.ID, func(alert *alerts.Alert) error {
				if alert.Status != alerts.StatusActive {
					return nil
				}
				if outcome.fetchErr != nil {
					checkedAt := now
					alert.LastCheckedAt = &checkedAt
					alert.LastError = outcome.fetchErr.Error()
					return nil
				}
				evaluation := alerts.Evaluate(*alert, outcome.quote, now)
				alerts.Apply(alert, evaluation, now)
				return nil
			})
			if err != nil {
				log.Printf("alert %s check failed: %v", member.ID, err)
				result[member.ID] = member
				continue
			}
			result[member.ID] = updated
		}
	}
	return result
}

func alertQuoteKey(alert alerts.Alert) string {
	strategy := strings.ToLower(strings.TrimSpace(alert.Strategy))
	if strategy == "" {
		strategy = "best_output"
	}
	return strings.Join([]string{
		alerts.EffectiveSource(alert.Source),
		alert.FromChainID,
		alert.ToChainID,
		strings.ToLower(strings.TrimSpace(alert.FromToken.Address)),
		strings.ToLower(strings.TrimSpace(alert.ToToken.Address)),
		alert.Amount,
		strategy,
	}, "|")
}
