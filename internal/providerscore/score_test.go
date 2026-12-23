package providerscore

import (
	"math"
	"testing"
	"time"

	"github.com/lfaoro/swap/internal/models"
	"github.com/lfaoro/swap/internal/quotehistory"
)

func approx(got, want float64) bool {
	return math.Abs(got-want) < 0.01
}

func TestEvaluateRatedProvider(t *testing.T) {
	score := Evaluate(Input{
		Provider: "LIFI",
		Kind:     "crosschain",
		Quotes: quotehistory.ProviderStats{
			Provider:    "lifi",
			Quotes:      10,
			RiskyQuotes: 1,
		},
		Tracking: TrackingSummary{
			Total:             5,
			Completed:         4,
			Failed:            1,
			RefundRecovered:   1,
			DriftSamples:      4,
			AverageDriftPct:   0.5,
			SpeedSamples:      4,
			AverageArrivalSec: 300,
		},
		Ops: OpsStats{Requests: 20, Errors: 2},
	})
	if !score.Rated || score.Rating != "B" {
		t.Fatalf("rated=%v rating=%q want rated B; score=%+v", score.Rated, score.Rating, score)
	}
	if score.Status != StatusActive || score.Provider != "lifi" || score.Kind != "crosschain" {
		t.Fatalf("identity = %+v", score)
	}
	if !approx(score.Score, 89) {
		t.Fatalf("score=%.2f want 89", score.Score)
	}
	if !approx(score.CoveragePct, 100) {
		t.Fatalf("coverage=%.2f want 100", score.CoveragePct)
	}
	if score.QuoteSamples != 10 || score.TrackedSwaps != 5 || score.CompletedSwaps != 4 || score.FailedSwaps != 1 {
		t.Fatalf("sample counts = %+v", score)
	}
	dims := map[string]Dimension{}
	for _, dim := range score.Dimensions {
		dims[dim.Key] = dim
		if !dim.Rated {
			t.Fatalf("dimension %s should be rated: %+v", dim.Key, dim)
		}
	}
	if len(dims) != 6 {
		t.Fatalf("dimensions len=%d want 6", len(dims))
	}
	if !approx(dims["transaction_success"].Score, 80) || !approx(dims["safety"].Score, 90) ||
		!approx(dims["output_accuracy"].Score, 95) || !approx(dims["exception_handling"].Score, 100) ||
		!approx(dims["arrival_speed"].Score, 80) || !approx(dims["api_stability"].Score, 90) {
		t.Fatalf("dimension scores = %+v", dims)
	}
	if score.EvaluatedAt.IsZero() {
		t.Fatal("EvaluatedAt should be set")
	}
}

func TestEvaluateInsufficientDataIsUnrated(t *testing.T) {
	score := Evaluate(Input{Provider: "rango"})
	if score.Rated || score.Rating != RatingUnrated {
		t.Fatalf("rated=%v rating=%q want unrated", score.Rated, score.Rating)
	}
	if score.Score != 0 || score.CoveragePct != 0 {
		t.Fatalf("unrated score=%.2f coverage=%.2f", score.Score, score.CoveragePct)
	}
	if score.Reason == "" {
		t.Fatal("unrated provider should explain missing data")
	}
	for _, dim := range score.Dimensions {
		if dim.Rated || dim.Detail == "" {
			t.Fatalf("dimension %s should be unrated with detail: %+v", dim.Key, dim)
		}
	}
}

func TestEvaluatePartialCoverageIsUnrated(t *testing.T) {
	score := Evaluate(Input{
		Provider: "bungee",
		Quotes:   quotehistory.ProviderStats{Quotes: 10, RiskyQuotes: 0},
		Tracking: TrackingSummary{Completed: 2, Failed: 0},
		Ops:      OpsStats{Requests: 5, Errors: 0},
	})
	if score.Rated || score.Rating != RatingUnrated {
		t.Fatalf("rated=%v rating=%q want unrated", score.Rated, score.Rating)
	}
	if !approx(score.CoveragePct, 30) {
		t.Fatalf("coverage=%.2f want 30 (safety 25 + api stability 5)", score.CoveragePct)
	}
	// 2 completed swaps are below the minimum sample size for transaction success.
	for _, dim := range score.Dimensions {
		if dim.Key == "transaction_success" && dim.Rated {
			t.Fatalf("transaction_success should need at least %d samples", DefaultMinimumSamples.TransactionSuccess)
		}
	}
}

func TestEvaluateRatesWithSufficientCoverage(t *testing.T) {
	score := Evaluate(Input{
		Provider: "lifi",
		Quotes:   quotehistory.ProviderStats{Quotes: 5, RiskyQuotes: 0},
		Tracking: TrackingSummary{
			Completed:         4,
			DriftSamples:      3,
			AverageDriftPct:   0,
			SpeedSamples:      3,
			AverageArrivalSec: 60,
		},
	})
	if !score.Rated || score.Rating != "A" {
		t.Fatalf("rated=%v rating=%q score=%+v", score.Rated, score.Rating, score)
	}
	if !approx(score.Score, 100) || !approx(score.CoveragePct, 80) {
		t.Fatalf("score=%.2f coverage=%.2f want 100 / 80", score.Score, score.CoveragePct)
	}
}

func TestEvaluateBlockedProviderIsDisabled(t *testing.T) {
	score := Evaluate(Input{
		Provider: "lifi",
		Blocked:  true,
		Quotes:   quotehistory.ProviderStats{Quotes: 10, RiskyQuotes: 0},
		Tracking: TrackingSummary{Completed: 4, DriftSamples: 3, SpeedSamples: 3},
		Ops:      OpsStats{Requests: 10, Errors: 0},
	})
	if score.Status != StatusDisabled || score.Rating != RatingDisabled || score.Rated {
		t.Fatalf("blocked score = %+v", score)
	}
	if score.Score != 0 {
		t.Fatalf("blocked provider should not receive a numeric score: %.2f", score.Score)
	}
	if score.Reason == "" {
		t.Fatal("blocked provider should explain the exclusion")
	}
}

func TestSummarizeTracking(t *testing.T) {
	created := time.Unix(1700, 0).UTC()
	records := []models.SwapRecord{
		{
			SwapStatusResponse: models.SwapStatusResponse{
				Provider: "lifi",
				Status:   models.SwapStatusDone,
				Sending:  &models.TransactionStatus{Timestamp: 1000},
				Receiving: &models.TransactionStatus{
					Timestamp: 1600,
					Amount:    "99.5",
				},
				Output: &models.OutputStatus{Amount: "99.5"},
			},
			AmountOut: "100",
			CreatedAt: created,
		},
		{
			SwapStatusResponse: models.SwapStatusResponse{
				Provider: "lifi",
				Status:   models.SwapStatusDone,
				Receiving: &models.TransactionStatus{
					Timestamp: 2000,
					Amount:    "99",
				},
			},
			AmountOut: "100",
			CreatedAt: created,
		},
		{
			SwapStatusResponse: models.SwapStatusResponse{
				Provider:  "lifi",
				Status:    models.SwapStatusDone,
				UpdatedAt: created.Add(60 * time.Second),
			},
			CreatedAt: created,
		},
		{
			SwapStatusResponse: models.SwapStatusResponse{
				Provider:  "lifi",
				Status:    models.SwapStatusFailed,
				Substatus: "refunded",
			},
			CreatedAt: created,
		},
		{
			SwapStatusResponse: models.SwapStatusResponse{
				Provider:  "lifi",
				Status:    models.SwapStatusFailed,
				Substatus: "refund_failed",
			},
			CreatedAt: created,
		},
		{
			SwapStatusResponse: models.SwapStatusResponse{
				Provider:  "lifi",
				Status:    models.SwapStatusFailed,
				Substatus: "failure",
			},
			CreatedAt: created,
		},
		{
			SwapStatusResponse: models.SwapStatusResponse{
				Provider: "lifi",
				Status:   models.SwapStatusPending,
			},
			CreatedAt: created,
		},
		{
			SwapStatusResponse: models.SwapStatusResponse{
				Provider: "RANGO",
				Status:   models.SwapStatusDone,
				Output:   &models.OutputStatus{Amount: "50"},
			},
			AmountOut: "50",
			CreatedAt: created,
		},
		{
			SwapStatusResponse: models.SwapStatusResponse{
				Provider: "",
				Status:   models.SwapStatusDone,
			},
		},
	}

	summaries := SummarizeTracking(records)
	lifi, ok := summaries["lifi"]
	if !ok {
		t.Fatal("missing lifi summary")
	}
	if lifi.Total != 7 || lifi.Completed != 3 || lifi.Failed != 3 || lifi.Pending != 1 {
		t.Fatalf("lifi counts = %+v", lifi)
	}
	if lifi.RefundRecovered != 1 {
		t.Fatalf("refund recovered = %d want 1", lifi.RefundRecovered)
	}
	if lifi.DriftSamples != 2 || !approx(lifi.AverageDriftPct, 0.75) {
		t.Fatalf("drift = %d %.2f want 2 / 0.75", lifi.DriftSamples, lifi.AverageDriftPct)
	}
	if lifi.SpeedSamples != 3 || !approx(lifi.AverageArrivalSec, 320) {
		t.Fatalf("speed = %d %.2f want 3 / 320", lifi.SpeedSamples, lifi.AverageArrivalSec)
	}
	rango := summaries["rango"]
	if rango.Total != 1 || rango.Completed != 1 || rango.DriftSamples != 1 || !approx(rango.AverageDriftPct, 0) {
		t.Fatalf("rango summary = %+v", rango)
	}
	if _, ok := summaries[""]; ok {
		t.Fatal("records without provider should be skipped")
	}
}

func TestSortOrdersRatedThenUnratedThenDisabled(t *testing.T) {
	scores := []ProviderScore{
		{Provider: "zeta", Status: StatusActive, Rating: RatingUnrated},
		{Provider: "disabled-one", Status: StatusDisabled, Rating: RatingDisabled},
		{Provider: "alpha", Status: StatusActive, Rated: true, Score: 75, Rating: "C"},
		{Provider: "beta", Status: StatusActive, Rated: true, Score: 92, Rating: "A"},
		{Provider: "aardvark", Status: StatusActive, Rating: RatingUnrated},
		{Provider: "equal", Status: StatusActive, Rated: true, Score: 75, Rating: "C"},
	}
	Sort(scores)
	got := []string{scores[0].Provider, scores[1].Provider, scores[2].Provider, scores[3].Provider, scores[4].Provider, scores[5].Provider}
	want := []string{"beta", "alpha", "equal", "aardvark", "zeta", "disabled-one"}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("order = %v want %v", got, want)
		}
	}
}
