// Package routing ranks normalized quotes according to a user-selected
// routing strategy. The default strategy preserves the original behaviour:
// executable quotes sorted by normalized output amount.
package routing

import (
	"sort"
	"strings"

	"github.com/lfaoro/swap/internal/models"
	"github.com/lfaoro/swap/internal/pricing"
)

// Strategy selects how quotes are ranked.
type Strategy string

const (
	// BestOutput ranks executable quotes by output amount, then ETA.
	BestOutput Strategy = "best_output"
	// Fastest ranks executable quotes by estimated arrival time, then output.
	Fastest Strategy = "fastest"
	// LowestRisk ranks quotes by risk level and flags, then provider score,
	// then output.
	LowestRisk Strategy = "lowest_risk"
	// FewestSteps ranks by route step count, then output.
	FewestSteps Strategy = "fewest_steps"
	// FixedRate prefers fixed-rate quotes, then output.
	FixedRate Strategy = "fixed_rate"
)

// All lists every supported strategy in display order.
var All = []Strategy{BestOutput, Fastest, LowestRisk, FewestSteps, FixedRate}

// Parse normalizes a strategy string. An empty string selects BestOutput.
func Parse(raw string) (Strategy, bool) {
	value := strings.ToLower(strings.TrimSpace(raw))
	switch value {
	case "", "best_output", "best", "best-output", "output", "cheapest":
		return BestOutput, true
	case "fastest", "fast", "speed", "fastest_arrival":
		return Fastest, true
	case "lowest_risk", "lowest-risk", "risk", "safest", "safe":
		return LowestRisk, true
	case "fewest_steps", "fewest-steps", "steps", "fewest":
		return FewestSteps, true
	case "fixed_rate", "fixed-rate", "fixed":
		return FixedRate, true
	default:
		return "", false
	}
}

// String returns the canonical strategy identifier.
func (s Strategy) String() string {
	if s == "" {
		return string(BestOutput)
	}
	return string(s)
}

// Label returns a short human-readable strategy name.
func (s Strategy) Label() string {
	switch s {
	case Fastest:
		return "Fastest arrival"
	case LowestRisk:
		return "Lowest risk"
	case FewestSteps:
		return "Fewest steps"
	case FixedRate:
		return "Fixed rate"
	default:
		return "Best output"
	}
}

// Description explains how a strategy ranks quotes.
func (s Strategy) Description() string {
	switch s {
	case Fastest:
		return "Prioritizes the shortest estimated arrival time."
	case LowestRisk:
		return "Prioritizes low-risk routes and providers with better reliability scores."
	case FewestSteps:
		return "Prioritizes routes with fewer intermediate assets, bridges and steps."
	case FixedRate:
		return "Prioritizes fixed-rate quotes; falls back to highest output when none are available."
	default:
		return "Prioritizes the highest executable output amount after fees."
	}
}

// Sort ranks quotes in place for the given strategy and returns a short reason
// describing the recommendation. When scores is provided (provider name to
// 0-100 rating) it is used as a tie-breaker for LowestRisk.
func Sort(quotes []models.Quote, strategy Strategy, scores map[string]float64) string {
	reason := strategy.Description()
	fixedAvailable := strategy == FixedRate && len(quotes) > 0
	if fixedAvailable {
		fixedAvailable = false
		for _, q := range quotes {
			if q.Executable && q.Fixed {
				fixedAvailable = true
				break
			}
		}
	}
	if strategy == FixedRate && !fixedAvailable {
		reason = "No executable fixed-rate quote available; ranked by highest output instead."
	}

	sort.SliceStable(quotes, func(i, j int) bool {
		return lessQuote(quotes[i], quotes[j], strategy, scores, fixedAvailable)
	})
	return reason
}

func lessQuote(a, b models.Quote, strategy Strategy, scores map[string]float64, fixedAvailable bool) bool {
	if a.Executable != b.Executable {
		return a.Executable
	}
	if !a.Executable {
		return false
	}

	switch strategy {
	case Fastest:
		if cmp := compareETA(a, b); cmp != 0 {
			return cmp < 0
		}
		return compareOutput(a, b) > 0
	case LowestRisk:
		if cmp := compareRisk(a, b); cmp != 0 {
			return cmp < 0
		}
		if cmp := compareProviderScore(a, b, scores); cmp != 0 {
			return cmp > 0
		}
		if cmp := compareOutput(a, b); cmp != 0 {
			return cmp > 0
		}
		return a.ETA < b.ETA
	case FewestSteps:
		if cmp := compareSteps(a, b); cmp != 0 {
			return cmp < 0
		}
		if cmp := compareOutput(a, b); cmp != 0 {
			return cmp > 0
		}
		return a.ETA < b.ETA
	case FixedRate:
		if fixedAvailable && a.Fixed != b.Fixed {
			return a.Fixed
		}
		if cmp := compareOutput(a, b); cmp != 0 {
			return cmp > 0
		}
		return a.ETA < b.ETA
	default:
		if cmp := compareOutput(a, b); cmp != 0 {
			return cmp > 0
		}
		return a.ETA < b.ETA
	}
}

func compareOutput(a, b models.Quote) int {
	cmp, err := pricing.Compare(a.AmountOut, b.AmountOut)
	if err != nil {
		return 0
	}
	return cmp
}

// compareETA compares estimated arrival time; unknown/zero ETA sorts last.
func compareETA(a, b models.Quote) int {
	etaA, etaB := a.ETA, b.ETA
	if etaA <= 0 {
		etaA = int(^uint(0) >> 1)
	}
	if etaB <= 0 {
		etaB = int(^uint(0) >> 1)
	}
	switch {
	case etaA < etaB:
		return -1
	case etaA > etaB:
		return 1
	default:
		return 0
	}
}

func riskRank(level string) int {
	switch strings.ToLower(strings.TrimSpace(level)) {
	case "low":
		return 1
	case "medium":
		return 2
	case "high":
		return 3
	default:
		return 4
	}
}

func compareRisk(a, b models.Quote) int {
	rankA, rankB := riskRank(a.Risk.Level), riskRank(b.Risk.Level)
	if rankA != rankB {
		if rankA < rankB {
			return -1
		}
		return 1
	}
	flagsA, flagsB := len(a.Risk.Flags), len(b.Risk.Flags)
	switch {
	case flagsA < flagsB:
		return -1
	case flagsA > flagsB:
		return 1
	default:
		return 0
	}
}

func compareProviderScore(a, b models.Quote, scores map[string]float64) int {
	if len(scores) == 0 {
		return 0
	}
	scoreA, okA := scores[strings.ToLower(strings.TrimSpace(a.Provider))]
	scoreB, okB := scores[strings.ToLower(strings.TrimSpace(b.Provider))]
	if !okA && !okB {
		return 0
	}
	if okA && !okB {
		return 1
	}
	if !okA && okB {
		return -1
	}
	switch {
	case scoreA > scoreB:
		return 1
	case scoreA < scoreB:
		return -1
	default:
		return 0
	}
}

func compareSteps(a, b models.Quote) int {
	stepsA, stepsB := stepCount(a), stepCount(b)
	switch {
	case stepsA < stepsB:
		return -1
	case stepsA > stepsB:
		return 1
	default:
		return 0
	}
}

func stepCount(quote models.Quote) int {
	if len(quote.Route) == 0 {
		return 1 << 20
	}
	return len(quote.Route)
}
