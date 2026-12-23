package risk

import (
	"testing"

	"github.com/lfaoro/swap/internal/models"
)

func containsFlag(flags []string, want string) bool {
	for _, flag := range flags {
		if flag == want {
			return true
		}
	}
	return false
}

func TestEvaluateQuoteSignals(t *testing.T) {
	quote := models.Quote{
		Provider:     "lifi",
		ProviderType: "crosschain",
		Executable:   true,
		AmountOutMin: "1",
		PriceImpact:  "-1.5%",
		ETA:          60,
		Risk:         models.RiskAssessment{Level: "low", Flags: []string{"provider_flag"}},
	}
	req := models.QuoteRequest{Slippage: 0.5}
	got := EvaluateQuote(quote, req)
	if got.Level != "medium" || !containsFlag(got.Flags, "elevated_price_impact") || !containsFlag(got.Flags, "provider_flag") {
		t.Fatalf("risk = %+v", got)
	}

	quote.PriceImpact = "8%"
	req.Slippage = 6
	quote.ETA = 3600
	quote.AmountOutMin = ""
	quote.Warnings = []string{"lifi: sender not provided; using a placeholder source address for quoting"}
	got = EvaluateQuote(quote, req)
	for _, flag := range []string{"high_price_impact", "high_slippage", "long_eta", "missing_min_output", "placeholder_address"} {
		if !containsFlag(got.Flags, flag) {
			t.Errorf("missing flag %s in %+v", flag, got)
		}
	}
	if got.Level != "high" {
		t.Fatalf("level = %q want high", got.Level)
	}

	mock := EvaluateQuote(models.Quote{Provider: "mock", ProviderType: "mock", Executable: false, AmountOutMin: "1"}, models.QuoteRequest{})
	if mock.Level != "high" || !containsFlag(mock.Flags, "mock_provider") || !containsFlag(mock.Flags, "not_executable") {
		t.Fatalf("mock risk = %+v", mock)
	}
}

func TestEvaluateQuotePlaceholderOnlyStaysLow(t *testing.T) {
	quote := models.Quote{
		Provider:     "lifi",
		ProviderType: "crosschain",
		Executable:   true,
		AmountOutMin: "1",
		Warnings:     []string{"lifi: sender not provided; using a placeholder source address for quoting"},
	}
	got := EvaluateQuote(quote, models.QuoteRequest{Slippage: 0.5})
	if got.Level != "low" {
		t.Fatalf("level = %q want low (%+v)", got.Level, got)
	}
	if !containsFlag(got.Flags, "placeholder_address") {
		t.Fatalf("missing placeholder_address in %+v", got)
	}
}

func TestEvaluateQuoteDoesNotMutateInputFlags(t *testing.T) {
	original := []string{"a"}
	quote := models.Quote{Executable: true, AmountOutMin: "1", Risk: models.RiskAssessment{Level: "low", Flags: original}}
	got := EvaluateQuote(quote, models.QuoteRequest{Slippage: 5})
	if len(original) != 1 || original[0] != "a" {
		t.Fatalf("input flags mutated: %v", original)
	}
	if !containsFlag(got.Flags, "a") || !containsFlag(got.Flags, "elevated_slippage") {
		t.Fatalf("flags = %v", got.Flags)
	}
}

func TestEvaluateBuild(t *testing.T) {
	resp := models.SwapBuildResponse{
		Provider:     "lifi",
		ProviderType: "crosschain",
		FromToken:    models.TokenRef{Address: "native", Symbol: "ETH"},
		AmountOut:    "1",
		AmountOutMin: "0.99",
		Transaction:  models.TransactionPayload{Type: "evm"},
	}
	got := EvaluateBuild(resp, models.SwapBuildRequest{QuoteRequest: models.QuoteRequest{Slippage: 0.5}})
	if got.Level != "low" || len(got.Flags) != 0 {
		t.Fatalf("risk = %+v", got)
	}

	resp.Approval = &models.ApprovalPayload{}
	resp.AmountOutMin = ""
	resp.ProviderType = "mock"
	got = EvaluateBuild(resp, models.SwapBuildRequest{QuoteRequest: models.QuoteRequest{Slippage: 3}})
	for _, flag := range []string{"unexpected_native_approval", "missing_min_output", "mock_provider", "elevated_slippage"} {
		if !containsFlag(got.Flags, flag) {
			t.Errorf("missing flag %s in %+v", flag, got)
		}
	}
	if got.Level != "high" {
		t.Fatalf("level = %q want high", got.Level)
	}
}
