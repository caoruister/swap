// Package routeplan builds split-route plans: it divides an input amount into
// multiple legs, fetches quotes for each leg, selects the best executable quote
// per leg and compares the combined output against the best direct quote.
//
// Split plans are intentionally non-atomic: each leg is a separate transaction
// that the user signs individually. The plan therefore never claims an atomic
// or single-signature execution.
package routeplan

import (
	"context"
	"errors"
	"fmt"
	"math/big"
	"strconv"
	"strings"
	"sync"

	"github.com/lfaoro/swap/internal/models"
	"github.com/lfaoro/swap/internal/pricing"
	"github.com/lfaoro/swap/internal/routing"
)

const (
	// MinLegs is the minimum number of legs for a split plan.
	MinLegs = 2
	// MaxLegs is the maximum number of legs for a split plan.
	MaxLegs = 4
	// DefaultLegs is used when a caller does not specify a leg count.
	DefaultLegs = 2

	// RecommendSplit recommends executing the split legs.
	RecommendSplit = "split"
	// RecommendDirect recommends executing the single best direct quote.
	RecommendDirect = "direct"
	// RecommendNone means neither plan has an executable route.
	RecommendNone = "none"
)

// ErrAmountTooSmall is returned when the amount cannot be split into at least
// two positive legs at the source token's precision.
var ErrAmountTooSmall = errors.New("amount too small to split into requested legs")

// FetchFunc returns normalized quotes for a request.
type FetchFunc func(ctx context.Context, req models.QuoteRequest) ([]models.Quote, []string, error)

// Options configures split planning.
type Options struct {
	Legs     int
	Strategy routing.Strategy
	Scores   map[string]float64
	// IDPrefix, when set, rewrites quote ids of the direct and leg quotes so
	// cached legs remain uniquely addressable for build binding.
	IDPrefix string
}

// QuoteSummary is a compact serializable summary of a selected quote.
type QuoteSummary struct {
	QuoteID      string                `json:"quote_id,omitempty"`
	Provider     string                `json:"provider"`
	AmountIn     string                `json:"amount_in,omitempty"`
	AmountOut    string                `json:"amount_out"`
	AmountOutUSD string                `json:"amount_out_usd,omitempty"`
	AmountOutMin string                `json:"amount_out_min,omitempty"`
	FeeTotalUSD  string                `json:"fee_total_usd,omitempty"`
	ETASeconds   int                   `json:"eta_seconds,omitempty"`
	Risk         models.RiskAssessment `json:"risk"`
	// Quote holds the full normalized quote for server-side caching/execution.
	Quote *models.Quote `json:"-"`
}

// Leg is one split leg of a plan.
type Leg struct {
	Index int `json:"index"`
	QuoteSummary
	Error string `json:"error,omitempty"`
}

// SplitPlan is the result of planning a split route.
type SplitPlan struct {
	AmountIn             string        `json:"amount_in"`
	Strategy             string        `json:"strategy"`
	LegsRequested        int           `json:"legs_requested"`
	LegsFeasible         int           `json:"legs_feasible"`
	Feasible             bool          `json:"feasible"`
	Atomic               bool          `json:"atomic"`
	Recommended          string        `json:"recommended"`
	Direct               *QuoteSummary `json:"direct,omitempty"`
	Legs                 []Leg         `json:"legs"`
	SplitAmountOut       string        `json:"split_amount_out,omitempty"`
	SplitAmountOutUSD    string        `json:"split_amount_out_usd,omitempty"`
	TotalETASeconds      int           `json:"total_eta_seconds,omitempty"`
	ImprovementAmountOut string        `json:"improvement_amount_out,omitempty"`
	ImprovementPercent   string        `json:"improvement_percent,omitempty"`
	Warnings             []string      `json:"warnings,omitempty"`
}

// SplitBaseUnits divides an integer base-unit amount into at most legs positive
// chunks, distributing the remainder to the first chunks.
func SplitBaseUnits(total string, legs int) ([]string, error) {
	if legs < 1 {
		return nil, fmt.Errorf("legs must be positive")
	}
	total = strings.TrimSpace(total)
	if !pricing.IsBaseUnits(total) {
		return nil, fmt.Errorf("amount must be integer base units")
	}
	value, ok := new(big.Int).SetString(total, 10)
	if !ok || value.Sign() <= 0 {
		return nil, fmt.Errorf("amount must be positive")
	}
	divisor := big.NewInt(int64(legs))
	per := new(big.Int)
	remainder := new(big.Int)
	per.QuoRem(value, divisor, remainder)
	// remainder < legs, so it safely fits in an int.
	extra := int(remainder.Int64())

	chunks := make([]string, 0, legs)
	for i := 0; i < legs; i++ {
		chunk := new(big.Int).Set(per)
		if i < extra {
			chunk.Add(chunk, big.NewInt(1))
		}
		if chunk.Sign() > 0 {
			chunks = append(chunks, chunk.String())
		}
	}
	if len(chunks) == 0 {
		return nil, ErrAmountTooSmall
	}
	return chunks, nil
}

// SumAmounts adds decimal amounts exactly using the given token decimals.
func SumAmounts(values []string, decimals int) (string, error) {
	total := new(big.Int)
	count := 0
	for _, value := range values {
		value = strings.TrimSpace(value)
		if value == "" {
			continue
		}
		base, err := pricing.DecimalToBaseUnits(value, decimals)
		if err != nil {
			return "", fmt.Errorf("invalid amount %q: %w", value, err)
		}
		part, ok := new(big.Int).SetString(base, 10)
		if !ok {
			return "", fmt.Errorf("invalid amount %q", value)
		}
		total.Add(total, part)
		count++
	}
	if count == 0 {
		return "", fmt.Errorf("no amounts to sum")
	}
	return pricing.BaseUnitsToDecimal(total.String(), decimals)
}

// AddUSD sums USD decimal strings, returning an empty string when no values are
// available.
func AddUSD(values []string) (string, error) {
	sum := new(big.Rat)
	count := 0
	for _, value := range values {
		value = strings.TrimSpace(value)
		if value == "" {
			continue
		}
		part, ok := new(big.Rat).SetString(value)
		if !ok {
			return "", fmt.Errorf("invalid USD amount %q", value)
		}
		sum.Add(sum, part)
		count++
	}
	if count == 0 {
		return "", nil
	}
	formatted := sum.FloatString(8)
	normalized, err := pricing.NormalizeDecimalString(formatted)
	if err != nil {
		return formatted, nil
	}
	return normalized, nil
}

// Plan fetches quotes for the full amount and for each split leg, selects the
// best executable quote per leg, and compares the combined result with the
// best direct quote for the requested routing strategy.
func Plan(ctx context.Context, req models.QuoteRequest, fromDecimals, toDecimals int, opts Options, fetch FetchFunc) (SplitPlan, error) {
	legs := opts.Legs
	if legs == 0 {
		legs = DefaultLegs
	}
	if legs < MinLegs || legs > MaxLegs {
		return SplitPlan{}, fmt.Errorf("legs must be between %d and %d", MinLegs, MaxLegs)
	}
	if fetch == nil {
		return SplitPlan{}, fmt.Errorf("quote fetcher is required")
	}

	amount, err := pricing.ValidatePositive(req.Amount)
	if err != nil {
		return SplitPlan{}, fmt.Errorf("amount must be a positive decimal number")
	}
	amountBase, err := pricing.DecimalToBaseUnits(amount, fromDecimals)
	if err != nil {
		return SplitPlan{}, fmt.Errorf("invalid amount: %w", err)
	}
	chunksBase, err := SplitBaseUnits(amountBase, legs)
	if err != nil {
		return SplitPlan{}, err
	}
	if len(chunksBase) < MinLegs {
		return SplitPlan{}, ErrAmountTooSmall
	}

	chunks := make([]string, 0, len(chunksBase))
	for _, chunk := range chunksBase {
		decimal, err := pricing.BaseUnitsToDecimal(chunk, fromDecimals)
		if err != nil {
			return SplitPlan{}, fmt.Errorf("invalid chunk amount: %w", err)
		}
		chunks = append(chunks, decimal)
	}

	strategy := opts.Strategy
	if strategy == "" {
		strategy = routing.BestOutput
	}

	type fetchResult struct {
		quotes   []models.Quote
		warnings []string
		err      error
	}
	results := make([]fetchResult, len(chunks)+1)
	var wg sync.WaitGroup
	for i := 0; i <= len(chunks); i++ {
		legReq := req
		legReq.Amount = amount
		if i > 0 {
			legReq.Amount = chunks[i-1]
		}
		wg.Add(1)
		go func(index int, request models.QuoteRequest) {
			defer wg.Done()
			quotes, warnings, fetchErr := fetch(ctx, request)
			results[index] = fetchResult{quotes: quotes, warnings: warnings, err: fetchErr}
		}(i, legReq)
	}
	wg.Wait()

	var warnings []string
	appendWarnings := func(values ...string) {
		for _, value := range values {
			value = strings.TrimSpace(value)
			if value == "" {
				continue
			}
			dup := false
			for _, existing := range warnings {
				if existing == value {
					dup = true
					break
				}
			}
			if !dup {
				warnings = append(warnings, value)
			}
		}
	}

	plan := SplitPlan{
		AmountIn:      amount,
		Strategy:      strategy.String(),
		LegsRequested: len(chunks),
		Atomic:        false,
		Recommended:   RecommendNone,
		Legs:          make([]Leg, 0, len(chunks)),
	}

	// Direct quote.
	directResult := results[0]
	appendWarnings(directResult.warnings...)
	if directResult.err != nil {
		appendWarnings(fmt.Sprintf("direct quote unavailable: %v", directResult.err))
	} else if best := bestExecutable(directResult.quotes, strategy, opts.Scores); best != nil {
		quote := *best
		if opts.IDPrefix != "" {
			quote.ID = opts.IDPrefix + "-direct"
		}
		summary := summarize(quote)
		plan.Direct = &summary
	} else {
		appendWarnings("direct quote unavailable: no executable quote")
	}

	// Split legs.
	for i, chunk := range chunks {
		leg := Leg{Index: i, QuoteSummary: QuoteSummary{AmountIn: chunk}}
		result := results[i+1]
		appendWarnings(result.warnings...)
		if result.err != nil {
			leg.Error = result.err.Error()
			plan.Legs = append(plan.Legs, leg)
			continue
		}
		best := bestExecutable(result.quotes, strategy, opts.Scores)
		if best == nil {
			leg.Error = "no executable quote available"
			plan.Legs = append(plan.Legs, leg)
			continue
		}
		quote := *best
		if opts.IDPrefix != "" {
			quote.ID = opts.IDPrefix + "-leg" + strconv.Itoa(i+1)
		}
		leg.QuoteSummary = summarize(quote)
		if strings.TrimSpace(leg.AmountIn) == "" {
			leg.AmountIn = chunk
		}
		plan.Legs = append(plan.Legs, leg)
	}

	plan.LegsFeasible = 0
	legAmounts := make([]string, 0, len(plan.Legs))
	legUSD := make([]string, 0, len(plan.Legs))
	failedLegs := 0
	for _, leg := range plan.Legs {
		if leg.Quote == nil {
			failedLegs++
			continue
		}
		plan.LegsFeasible++
		legAmounts = append(legAmounts, leg.AmountOut)
		legUSD = append(legUSD, leg.AmountOutUSD)
		plan.TotalETASeconds += leg.ETASeconds
	}
	plan.Feasible = failedLegs == 0 && plan.LegsFeasible == len(chunks)
	if failedLegs > 0 {
		appendWarnings(fmt.Sprintf("%d of %d split legs had no executable quote", failedLegs, len(chunks)))
	}

	if plan.Feasible {
		splitOut, err := SumAmounts(legAmounts, toDecimals)
		if err != nil {
			appendWarnings(fmt.Sprintf("unable to sum split output: %v", err))
			plan.Feasible = false
		} else {
			plan.SplitAmountOut = splitOut
			if usd, err := AddUSD(legUSD); err == nil {
				plan.SplitAmountOutUSD = usd
			}
		}
	}

	switch {
	case !plan.Feasible && plan.Direct == nil:
		plan.Recommended = RecommendNone
	case !plan.Feasible:
		plan.Recommended = RecommendDirect
	case plan.Direct == nil:
		plan.Recommended = RecommendSplit
	default:
		cmp, err := pricing.Compare(plan.SplitAmountOut, plan.Direct.AmountOut)
		if err != nil {
			plan.Recommended = RecommendDirect
			break
		}
		if cmp > 0 {
			plan.Recommended = RecommendSplit
			plan.ImprovementAmountOut, plan.ImprovementPercent = improvement(plan.Direct.AmountOut, plan.SplitAmountOut)
		} else {
			plan.Recommended = RecommendDirect
		}
	}

	if len(warnings) > 0 {
		plan.Warnings = warnings
	}
	return plan, nil
}

// bestExecutable sorts a copy of quotes for the strategy and returns the first
// executable quote.
func bestExecutable(quotes []models.Quote, strategy routing.Strategy, scores map[string]float64) *models.Quote {
	if len(quotes) == 0 {
		return nil
	}
	sorted := append([]models.Quote(nil), quotes...)
	routing.Sort(sorted, strategy, scores)
	for i := range sorted {
		if sorted[i].Executable {
			return &sorted[i]
		}
	}
	return nil
}

func summarize(quote models.Quote) QuoteSummary {
	return QuoteSummary{
		QuoteID:      strings.TrimSpace(quote.ID),
		Provider:     strings.TrimSpace(quote.Provider),
		AmountIn:     strings.TrimSpace(quote.AmountIn),
		AmountOut:    strings.TrimSpace(quote.AmountOut),
		AmountOutUSD: strings.TrimSpace(quote.AmountOutUSD),
		AmountOutMin: strings.TrimSpace(quote.AmountOutMin),
		FeeTotalUSD:  strings.TrimSpace(quote.Fees.TotalUSD),
		ETASeconds:   quote.ETA,
		Risk:         quote.Risk,
		Quote:        &quote,
	}
}

// improvement returns the absolute and percentage gain of split over direct.
func improvement(direct, split string) (string, string) {
	directRat, ok := new(big.Rat).SetString(strings.TrimSpace(direct))
	if !ok || directRat.Sign() <= 0 {
		return "", ""
	}
	splitRat, ok := new(big.Rat).SetString(strings.TrimSpace(split))
	if !ok {
		return "", ""
	}
	diff := new(big.Rat).Sub(splitRat, directRat)
	if diff.Sign() <= 0 {
		return "", ""
	}
	percent := new(big.Rat).Quo(diff, directRat)
	percent.Mul(percent, big.NewRat(100, 1))
	return trimRat(diff, 18), trimRat(percent, 4)
}

func trimRat(value *big.Rat, decimals int) string {
	formatted := value.FloatString(decimals)
	normalized, err := pricing.NormalizeDecimalString(formatted)
	if err != nil {
		return formatted
	}
	return normalized
}
