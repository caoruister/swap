package providerscore

import (
	"math"
	"strconv"
	"strings"
	"time"
)

// OrderOutcome is a sanitized direct-transfer order outcome used for provider
// scoring. It intentionally carries no recipient or refund addresses.
type OrderOutcome struct {
	Provider        string
	Status          string
	CreatedAt       time.Time
	UpdatedAt       time.Time
	QuotedAmountOut string
	AmountOut       string
	RefundTXHash    string
}

// SummarizeOrderOutcomes groups direct-transfer order outcomes by provider and
// computes completion, exception and arrival metrics using the same
// TrackingSummary shape as wallet-signed swaps.
func SummarizeOrderOutcomes(orders []OrderOutcome) map[string]TrackingSummary {
	out := make(map[string]TrackingSummary)
	driftSum := make(map[string]float64)
	speedSum := make(map[string]float64)
	for _, order := range orders {
		provider := strings.ToLower(strings.TrimSpace(order.Provider))
		if provider == "" {
			continue
		}
		summary := out[provider]
		summary.Total++
		switch strings.ToLower(strings.TrimSpace(order.Status)) {
		case "completed":
			summary.Completed++
			if drift, ok := directOrderDriftPct(order.QuotedAmountOut, order.AmountOut); ok {
				summary.DriftSamples++
				driftSum[provider] += drift
			}
			if seconds, ok := directOrderArrivalSeconds(order.CreatedAt, order.UpdatedAt); ok {
				summary.SpeedSamples++
				speedSum[provider] += seconds
			}
		case "failed":
			summary.Failed++
		case "refunded":
			summary.Failed++
			summary.RefundRecovered++
		case "expired":
			summary.Expired++
		default:
			summary.Pending++
		}
		out[provider] = summary
	}
	for provider, summary := range out {
		if summary.DriftSamples > 0 {
			summary.AverageDriftPct = driftSum[provider] / float64(summary.DriftSamples)
		}
		if summary.SpeedSamples > 0 {
			summary.AverageArrivalSec = speedSum[provider] / float64(summary.SpeedSamples)
		}
		out[provider] = summary
	}
	return out
}

func directOrderDriftPct(quotedRaw, receivedRaw string) (float64, bool) {
	quoted, err := strconv.ParseFloat(strings.TrimSpace(quotedRaw), 64)
	if err != nil || quoted <= 0 {
		return 0, false
	}
	received, err := strconv.ParseFloat(strings.TrimSpace(receivedRaw), 64)
	if err != nil || received <= 0 {
		return 0, false
	}
	return math.Abs(quoted-received) / quoted * 100, true
}

func directOrderArrivalSeconds(createdAt, updatedAt time.Time) (float64, bool) {
	if createdAt.IsZero() || updatedAt.IsZero() {
		return 0, false
	}
	seconds := updatedAt.Sub(createdAt).Seconds()
	if seconds <= 0 {
		return 0, false
	}
	return seconds, true
}
