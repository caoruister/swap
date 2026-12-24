// Package providerscore computes evidence-based provider credit ratings from
// observed quote risk signals, tracked swap outcomes and provider API
// stability. Providers without enough real observations are intentionally
// reported as unrated instead of being assigned a high default score.
package providerscore

import (
	"math"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/lfaoro/swap/internal/models"
	"github.com/lfaoro/swap/internal/quotehistory"
)

const (
	// StatusActive marks a provider that participates in quoting and scoring.
	StatusActive = "active"
	// StatusDisabled marks a blocklisted provider excluded from quoting/scoring.
	StatusDisabled = "disabled"
	// RatingUnrated marks a provider without enough real data for a rating.
	RatingUnrated = "unrated"
	// RatingDisabled marks a blocklisted provider.
	RatingDisabled = "disabled"
)

// Weights are the rating dimension weights.
type Weights struct {
	TransactionSuccess float64 `json:"transaction_success"`
	Safety             float64 `json:"safety"`
	OutputAccuracy     float64 `json:"output_accuracy"`
	ExceptionHandling  float64 `json:"exception_handling"`
	ArrivalSpeed       float64 `json:"arrival_speed"`
	APIStability       float64 `json:"api_stability"`
}

// DefaultWeights matches the provider credit rating weights (sum = 1).
var DefaultWeights = Weights{
	TransactionSuccess: 0.25,
	Safety:             0.25,
	OutputAccuracy:     0.20,
	ExceptionHandling:  0.15,
	ArrivalSpeed:       0.10,
	APIStability:       0.05,
}

// MinimumSamples documents how much observed data a dimension needs before it
// is rated.
type MinimumSamples struct {
	TransactionSuccess int     `json:"transaction_success"`
	Safety             int     `json:"safety"`
	OutputAccuracy     int     `json:"output_accuracy"`
	ExceptionHandling  int     `json:"exception_handling"`
	ArrivalSpeed       int     `json:"arrival_speed"`
	APIStability       int     `json:"api_stability"`
	RatedCoveragePct   float64 `json:"rated_coverage_percent"`
}

// DefaultMinimumSamples is the minimum evidence required for rating.
var DefaultMinimumSamples = MinimumSamples{
	TransactionSuccess: 3,
	Safety:             5,
	OutputAccuracy:     3,
	ExceptionHandling:  1,
	ArrivalSpeed:       2,
	APIStability:       5,
	RatedCoveragePct:   60,
}

// Dimension is one scored rating dimension.
type Dimension struct {
	Key     string  `json:"key"`
	Label   string  `json:"label"`
	Weight  float64 `json:"weight"`
	Score   float64 `json:"score,omitempty"`
	Rated   bool    `json:"rated"`
	Samples int     `json:"samples"`
	Detail  string  `json:"detail,omitempty"`
}

// OpsStats summarizes provider API calls.
type OpsStats struct {
	Requests uint64 `json:"requests"`
	Errors   uint64 `json:"errors"`
}

// TrackingSummary aggregates tracked swap outcomes for one provider.
type TrackingSummary struct {
	Total             int     `json:"total"`
	Pending           int     `json:"pending"`
	Completed         int     `json:"completed"`
	Failed            int     `json:"failed"`
	Expired           int     `json:"expired,omitempty"`
	RefundRecovered   int     `json:"refund_recovered"`
	DriftSamples      int     `json:"drift_samples"`
	AverageDriftPct   float64 `json:"average_drift_percent,omitempty"`
	SpeedSamples      int     `json:"speed_samples"`
	AverageArrivalSec float64 `json:"average_arrival_seconds,omitempty"`
}

// Input holds the observed evidence for one provider.
type Input struct {
	Provider string
	Kind     string
	Blocked  bool
	Quotes   quotehistory.ProviderStats
	Tracking TrackingSummary
	Ops      OpsStats
}

// ProviderScore is the computed credit rating for one provider.
type ProviderScore struct {
	Provider              string      `json:"provider"`
	Kind                  string      `json:"kind,omitempty"`
	Status                string      `json:"status"`
	Rating                string      `json:"rating"`
	Rated                 bool        `json:"rated"`
	Score                 float64     `json:"score,omitempty"`
	CoveragePct           float64     `json:"coverage_percent"`
	QuoteSamples          int         `json:"quote_samples"`
	TrackedSwaps          int         `json:"tracked_swaps"`
	CompletedSwaps        int         `json:"completed_swaps"`
	FailedSwaps           int         `json:"failed_swaps"`
	PendingSwaps          int         `json:"pending_swaps,omitempty"`
	ExpiredSwaps          int         `json:"expired_swaps,omitempty"`
	RefundedSwaps         int         `json:"refunded_swaps,omitempty"`
	AverageDriftPct       float64     `json:"average_drift_percent,omitempty"`
	AverageArrivalSeconds float64     `json:"average_arrival_seconds,omitempty"`
	Dimensions            []Dimension `json:"dimensions"`
	Reason                string      `json:"reason,omitempty"`
	EvaluatedAt           time.Time   `json:"evaluated_at"`
}

// SummarizeTracking groups all tracked swap records by provider and computes
// outcome, output-drift and arrival-speed statistics.
func SummarizeTracking(records []models.SwapRecord) map[string]TrackingSummary {
	out := make(map[string]TrackingSummary)
	driftSum := make(map[string]float64)
	speedSum := make(map[string]float64)
	for _, rec := range records {
		provider := strings.ToLower(strings.TrimSpace(rec.Provider))
		if provider == "" {
			continue
		}
		summary := out[provider]
		summary.Total++
		switch rec.Status {
		case models.SwapStatusDone:
			summary.Completed++
			if drift, ok := quoteDriftPct(rec); ok {
				summary.DriftSamples++
				driftSum[provider] += drift
			}
			if seconds, ok := arrivalSeconds(rec); ok {
				summary.SpeedSamples++
				speedSum[provider] += seconds
			}
		case models.SwapStatusFailed:
			summary.Failed++
			if refundRecovered(rec) {
				summary.RefundRecovered++
			}
		case models.SwapStatusPending:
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

func quoteDriftPct(rec models.SwapRecord) (float64, bool) {
	quoted, err := strconv.ParseFloat(strings.TrimSpace(rec.AmountOut), 64)
	if err != nil || quoted <= 0 {
		return 0, false
	}
	receivedRaw := ""
	if rec.Output != nil {
		receivedRaw = strings.TrimSpace(rec.Output.Amount)
	}
	if receivedRaw == "" && rec.Receiving != nil {
		receivedRaw = strings.TrimSpace(rec.Receiving.Amount)
	}
	received, err := strconv.ParseFloat(receivedRaw, 64)
	if err != nil || received <= 0 {
		return 0, false
	}
	return math.Abs(quoted-received) / quoted * 100, true
}

func arrivalSeconds(rec models.SwapRecord) (float64, bool) {
	if rec.Receiving != nil && rec.Receiving.Timestamp > 0 {
		if rec.Sending != nil && rec.Sending.Timestamp > 0 && rec.Receiving.Timestamp > rec.Sending.Timestamp {
			return float64(rec.Receiving.Timestamp - rec.Sending.Timestamp), true
		}
		if !rec.CreatedAt.IsZero() && rec.Receiving.Timestamp > rec.CreatedAt.Unix() {
			return float64(rec.Receiving.Timestamp - rec.CreatedAt.Unix()), true
		}
	}
	if !rec.CreatedAt.IsZero() && !rec.UpdatedAt.IsZero() {
		if d := rec.UpdatedAt.Sub(rec.CreatedAt).Seconds(); d > 0 {
			return d, true
		}
	}
	return 0, false
}

func refundRecovered(rec models.SwapRecord) bool {
	sub := strings.ToLower(strings.TrimSpace(rec.Substatus))
	if !strings.Contains(sub, "refund") {
		return false
	}
	if strings.Contains(sub, "refund_failed") || strings.Contains(sub, "refundfail") {
		return false
	}
	return true
}

// Evaluate scores one provider using the default weights and minimum samples.
func Evaluate(input Input) ProviderScore {
	return evaluate(input, DefaultWeights, DefaultMinimumSamples)
}

func evaluate(input Input, weights Weights, minimums MinimumSamples) ProviderScore {
	provider := strings.ToLower(strings.TrimSpace(input.Provider))
	tracking := input.Tracking
	quotes := input.Quotes

	dimensions := []Dimension{
		transactionSuccessDimension(tracking, weights.TransactionSuccess, minimums.TransactionSuccess),
		safetyDimension(quotes, input.Kind, weights.Safety, minimums.Safety),
		outputAccuracyDimension(tracking, weights.OutputAccuracy, minimums.OutputAccuracy),
		exceptionHandlingDimension(tracking, weights.ExceptionHandling, minimums.ExceptionHandling),
		arrivalSpeedDimension(tracking, weights.ArrivalSpeed, minimums.ArrivalSpeed),
		apiStabilityDimension(input.Ops, weights.APIStability, minimums.APIStability),
	}

	var totalWeight, ratedWeight, weightedScore float64
	ratedCount := 0
	for _, dim := range dimensions {
		totalWeight += dim.Weight
		if !dim.Rated {
			continue
		}
		ratedCount++
		ratedWeight += dim.Weight
		weightedScore += dim.Weight * dim.Score
	}
	coveragePct := 0.0
	if totalWeight > 0 {
		coveragePct = round2(ratedWeight / totalWeight * 100)
	}

	score := ProviderScore{
		Provider:              provider,
		Kind:                  strings.TrimSpace(input.Kind),
		Status:                StatusActive,
		Rating:                RatingUnrated,
		CoveragePct:           coveragePct,
		QuoteSamples:          quotes.Quotes,
		TrackedSwaps:          tracking.Total,
		CompletedSwaps:        tracking.Completed,
		FailedSwaps:           tracking.Failed,
		PendingSwaps:          tracking.Pending,
		ExpiredSwaps:          tracking.Expired,
		RefundedSwaps:         tracking.RefundRecovered,
		AverageDriftPct:       tracking.AverageDriftPct,
		AverageArrivalSeconds: tracking.AverageArrivalSec,
		Dimensions:            dimensions,
		EvaluatedAt:           time.Now().UTC(),
	}

	if input.Blocked {
		score.Status = StatusDisabled
		score.Rating = RatingDisabled
		score.Reason = "provider is blocklisted due to a security risk and is excluded from quoting and scoring"
		return score
	}

	if ratedWeight > 0 && coveragePct >= minimums.RatedCoveragePct && ratedCount >= 2 {
		score.Rated = true
		score.Score = round2(weightedScore / ratedWeight)
		score.Rating = grade(score.Score)
		return score
	}
	score.Reason = "insufficient observed data for a rating yet"
	return score
}

func transactionSuccessDimension(tracking TrackingSummary, weight float64, minimum int) Dimension {
	dim := Dimension{
		Key:    "transaction_success",
		Label:  "Historical transaction success",
		Weight: weight,
	}
	samples := tracking.Completed + tracking.Failed
	dim.Samples = samples
	if samples < minimum || samples == 0 {
		dim.Detail = "insufficient tracked swap outcomes yet"
		return dim
	}
	dim.Score = round2(float64(tracking.Completed) / float64(samples) * 100)
	dim.Rated = true
	dim.Detail = strconv.Itoa(tracking.Completed) + "/" + strconv.Itoa(samples) + " tracked swaps completed"
	return dim
}

const directSafetyCeiling = 75.0

func safetyDimension(quotes quotehistory.ProviderStats, kind string, weight float64, minimum int) Dimension {
	dim := Dimension{
		Key:    "safety",
		Label:  "Safety record (quote risk signals)",
		Weight: weight,
	}
	dim.Samples = quotes.Quotes
	if quotes.Quotes < minimum {
		dim.Detail = "insufficient executable quote risk samples yet"
		return dim
	}
	if strings.EqualFold(strings.TrimSpace(kind), "direct") {
		dim.Label = "Safety record (custodial disclosures + provider risk signals)"
		providerRisky := quotes.ProviderRiskQuotes
		if providerRisky < 0 {
			providerRisky = 0
		}
		if providerRisky > quotes.Quotes {
			providerRisky = quotes.Quotes
		}
		inherent := quotes.RiskyQuotes - providerRisky
		if inherent < 0 {
			inherent = 0
		}
		if inherent > quotes.Quotes {
			inherent = quotes.Quotes
		}
		score := (1 - float64(providerRisky)/float64(quotes.Quotes)) * 100
		if inherent > 0 && score > directSafetyCeiling {
			score = directSafetyCeiling
		}
		dim.Score = round2(score)
		dim.Rated = true
		if inherent > 0 {
			dim.Detail = strconv.Itoa(providerRisky) + "/" + strconv.Itoa(quotes.Quotes) + " executable direct quotes had provider-specific risk signals; custody/non-atomic disclosures cover " + strconv.Itoa(inherent) + "/" + strconv.Itoa(quotes.Quotes) + " quotes (safety capped at " + formatFloat(directSafetyCeiling, 0) + ")"
		} else {
			dim.Detail = strconv.Itoa(providerRisky) + "/" + strconv.Itoa(quotes.Quotes) + " executable direct quotes had provider-specific risk signals"
		}
		return dim
	}
	risky := quotes.RiskyQuotes
	if risky < 0 {
		risky = 0
	}
	if risky > quotes.Quotes {
		risky = quotes.Quotes
	}
	dim.Score = round2((1 - float64(risky)/float64(quotes.Quotes)) * 100)
	dim.Rated = true
	dim.Detail = strconv.Itoa(risky) + "/" + strconv.Itoa(quotes.Quotes) + " executable quotes carried medium/high risk flags"
	return dim
}

func outputAccuracyDimension(tracking TrackingSummary, weight float64, minimum int) Dimension {
	dim := Dimension{
		Key:    "output_accuracy",
		Label:  "Quoted vs received accuracy",
		Weight: weight,
	}
	dim.Samples = tracking.DriftSamples
	if tracking.DriftSamples < minimum {
		dim.Detail = "insufficient completed swaps with received amounts yet"
		return dim
	}
	dim.Score = round2(clamp(100-tracking.AverageDriftPct*10, 0, 100))
	dim.Rated = true
	dim.Detail = "average quoted-vs-received deviation " + formatFloat(tracking.AverageDriftPct, 2) + "%"
	return dim
}

func exceptionHandlingDimension(tracking TrackingSummary, weight float64, minimum int) Dimension {
	dim := Dimension{
		Key:    "exception_handling",
		Label:  "Refund and exception handling",
		Weight: weight,
	}
	dim.Samples = tracking.Failed
	if tracking.Failed == 0 {
		dim.Detail = "no failed swaps observed"
		return dim
	}
	if tracking.Failed < minimum {
		dim.Detail = "insufficient failed swap samples yet"
		return dim
	}
	recovered := tracking.RefundRecovered
	if recovered < 0 {
		recovered = 0
	}
	if recovered > tracking.Failed {
		recovered = tracking.Failed
	}
	dim.Score = round2(float64(recovered) / float64(tracking.Failed) * 100)
	dim.Rated = true
	dim.Detail = strconv.Itoa(recovered) + "/" + strconv.Itoa(tracking.Failed) + " failed swaps recovered via refund"
	return dim
}

func arrivalSpeedDimension(tracking TrackingSummary, weight float64, minimum int) Dimension {
	dim := Dimension{
		Key:    "arrival_speed",
		Label:  "Actual arrival speed",
		Weight: weight,
	}
	dim.Samples = tracking.SpeedSamples
	if tracking.SpeedSamples < minimum {
		dim.Detail = "insufficient completed swap timing samples yet"
		return dim
	}
	dim.Score = speedScore(tracking.AverageArrivalSec)
	dim.Rated = true
	dim.Detail = "average actual arrival " + formatFloat(tracking.AverageArrivalSec/60, 1) + " min"
	return dim
}

func apiStabilityDimension(ops OpsStats, weight float64, minimum int) Dimension {
	dim := Dimension{
		Key:    "api_stability",
		Label:  "API stability",
		Weight: weight,
	}
	dim.Samples = int(ops.Requests)
	if int(ops.Requests) < minimum {
		dim.Detail = "insufficient provider API call samples yet"
		return dim
	}
	errRate := float64(ops.Errors) / float64(ops.Requests)
	dim.Score = round2((1 - errRate) * 100)
	dim.Rated = true
	dim.Detail = strconv.FormatUint(ops.Errors, 10) + "/" + strconv.FormatUint(ops.Requests, 10) + " provider API calls failed"
	return dim
}

func speedScore(seconds float64) float64 {
	switch {
	case seconds <= 120:
		return 100
	case seconds <= 600:
		return 80
	case seconds <= 1800:
		return 60
	case seconds <= 7200:
		return 40
	default:
		return 20
	}
}

func grade(score float64) string {
	switch {
	case score >= 90:
		return "A"
	case score >= 80:
		return "B"
	case score >= 70:
		return "C"
	case score >= 60:
		return "D"
	default:
		return "E"
	}
}

func clamp(value, min, max float64) float64 {
	if value < min {
		return min
	}
	if value > max {
		return max
	}
	return value
}

func round2(value float64) float64 {
	return math.Round(value*100) / 100
}

func formatFloat(value float64, decimals int) string {
	return strconv.FormatFloat(value, 'f', decimals, 64)
}

// Sort orders scores by active status, rated status, score descending and name.
func Sort(scores []ProviderScore) {
	sort.SliceStable(scores, func(i, j int) bool {
		si, sj := scores[i], scores[j]
		if (si.Status == StatusDisabled) != (sj.Status == StatusDisabled) {
			return sj.Status == StatusDisabled
		}
		if si.Rated != sj.Rated {
			return si.Rated
		}
		if si.Rated && si.Score != sj.Score {
			return si.Score > sj.Score
		}
		return si.Provider < sj.Provider
	})
}
