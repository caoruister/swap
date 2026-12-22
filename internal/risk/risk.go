// Package risk evaluates quote and transaction risk signals before signing.
package risk

import (
	"math"
	"strconv"
	"strings"

	"github.com/lfaoro/swap/internal/models"
)

const (
	levelLow    = "low"
	levelMedium = "medium"
	levelHigh   = "high"
)

func rank(level string) int {
	switch strings.ToLower(strings.TrimSpace(level)) {
	case levelHigh:
		return 3
	case levelMedium:
		return 2
	case levelLow:
		return 1
	default:
		return 0
	}
}

func normalizeLevel(level string) string {
	switch rank(level) {
	case 3:
		return levelHigh
	case 2:
		return levelMedium
	case 1:
		return levelLow
	default:
		return levelLow
	}
}

func appendFlag(flags []string, flag string) []string {
	for _, existing := range flags {
		if existing == flag {
			return flags
		}
	}
	return append(flags, flag)
}

func addSignal(r *models.RiskAssessment, level, flag string) {
	if rank(level) > rank(r.Level) {
		r.Level = normalizeLevel(level)
	}
	r.Flags = appendFlag(r.Flags, flag)
}

func absPercent(raw string) (float64, bool) {
	s := strings.TrimSpace(raw)
	if s == "" {
		return 0, false
	}
	s = strings.TrimSpace(strings.TrimSuffix(s, "%"))
	v, err := strconv.ParseFloat(s, 64)
	if err != nil || math.IsNaN(v) || math.IsInf(v, 0) {
		return 0, false
	}
	return math.Abs(v), true
}

func slippageSignal(r *models.RiskAssessment, slippage float64) {
	switch {
	case slippage > 5:
		addSignal(r, levelHigh, "high_slippage")
	case slippage > 2:
		addSignal(r, levelMedium, "elevated_slippage")
	}
}

// EvaluateQuote merges provider risk flags with platform-wide quote checks.
func EvaluateQuote(quote models.Quote, req models.QuoteRequest) models.RiskAssessment {
	flags := append([]string(nil), quote.Risk.Flags...)
	result := models.RiskAssessment{
		Level: normalizeLevel(quote.Risk.Level),
		Flags: flags,
	}
	if !quote.Executable {
		addSignal(&result, levelHigh, "not_executable")
	}
	if strings.EqualFold(quote.ProviderType, "mock") || strings.EqualFold(quote.Provider, "mock") {
		addSignal(&result, levelHigh, "mock_provider")
	}
	slippageSignal(&result, req.Slippage)
	if impact, ok := absPercent(quote.PriceImpact); ok {
		switch {
		case impact > 5:
			addSignal(&result, levelHigh, "high_price_impact")
		case impact > 1:
			addSignal(&result, levelMedium, "elevated_price_impact")
		}
	}
	if strings.EqualFold(quote.ProviderType, "crosschain") && strings.TrimSpace(quote.AmountOutMin) == "" {
		addSignal(&result, levelMedium, "missing_min_output")
	}
	if quote.ETA > 1800 {
		addSignal(&result, levelMedium, "long_eta")
	}
	for _, warning := range quote.Warnings {
		if strings.Contains(strings.ToLower(warning), "placeholder") {
			addSignal(&result, levelMedium, "placeholder_address")
		}
	}
	return result
}

// EvaluateBuild evaluates risk signals for a built executable swap.
func EvaluateBuild(resp models.SwapBuildResponse, req models.SwapBuildRequest) models.RiskAssessment {
	result := models.RiskAssessment{Level: levelLow}
	if strings.EqualFold(resp.ProviderType, "mock") || strings.EqualFold(resp.Provider, "mock") {
		addSignal(&result, levelHigh, "mock_provider")
	}
	slippageSignal(&result, req.Slippage)
	if strings.TrimSpace(resp.AmountOutMin) == "" {
		addSignal(&result, levelMedium, "missing_min_output")
	}
	if strings.TrimSpace(resp.AmountOut) == "" {
		addSignal(&result, levelMedium, "missing_amount_out")
	}
	if txType := strings.TrimSpace(resp.Transaction.Type); txType != "" &&
		!strings.EqualFold(txType, "evm") && !strings.EqualFold(txType, "solana") {
		addSignal(&result, levelHigh, "unsupported_transaction_type")
	}
	if resp.Approval != nil && strings.EqualFold(strings.TrimSpace(resp.FromToken.Address), "native") {
		addSignal(&result, levelHigh, "unexpected_native_approval")
	}
	return result
}
