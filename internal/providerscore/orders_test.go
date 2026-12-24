package providerscore

import (
	"testing"
	"time"
)

func TestSummarizeOrderOutcomes(t *testing.T) {
	base := time.Date(2026, 12, 24, 10, 0, 0, 0, time.UTC)
	orders := []OrderOutcome{
		{
			Provider:        "changenow",
			Status:          "completed",
			CreatedAt:       base,
			UpdatedAt:       base.Add(10 * time.Minute),
			QuotedAmountOut: "100",
			AmountOut:       "99.5",
		},
		{Provider: "changenow", Status: "failed", CreatedAt: base},
		{Provider: "changenow", Status: "refunded", CreatedAt: base, RefundTXHash: "refund-tx"},
		{Provider: "changenow", Status: "expired", CreatedAt: base},
		{Provider: "changenow", Status: "awaiting_deposit", CreatedAt: base},
		{Provider: "  ", Status: "completed"},
	}
	summaries := SummarizeOrderOutcomes(orders)
	summary, ok := summaries["changenow"]
	if !ok {
		t.Fatalf("missing changenow summary: %+v", summaries)
	}
	if summary.Total != 5 || summary.Completed != 1 || summary.Failed != 2 || summary.RefundRecovered != 1 || summary.Expired != 1 || summary.Pending != 1 {
		t.Fatalf("summary counts = %+v", summary)
	}
	if summary.DriftSamples != 1 || summary.AverageDriftPct != 0.5 {
		t.Fatalf("drift = %+v", summary)
	}
	if summary.SpeedSamples != 1 || summary.AverageArrivalSec != 600 {
		t.Fatalf("speed = %+v", summary)
	}
}

func TestSummarizeOrderOutcomesIgnoresMissingAmountsAndTimestamps(t *testing.T) {
	base := time.Date(2026, 12, 24, 10, 0, 0, 0, time.UTC)
	summaries := SummarizeOrderOutcomes([]OrderOutcome{
		{Provider: "sideshift", Status: "completed", CreatedAt: base, UpdatedAt: base, QuotedAmountOut: "100", AmountOut: "98"},
		{Provider: "sideshift", Status: "completed", CreatedAt: base, UpdatedAt: base.Add(5 * time.Minute), AmountOut: "98"},
	})
	summary := summaries["sideshift"]
	if summary.Completed != 2 || summary.DriftSamples != 1 || summary.AverageDriftPct != 2 || summary.SpeedSamples != 1 || summary.AverageArrivalSec != 300 {
		t.Fatalf("summary = %+v", summary)
	}
}
