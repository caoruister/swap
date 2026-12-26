package main

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/lfaoro/swap/internal/aggregator"
	"github.com/lfaoro/swap/internal/chains"
	"github.com/lfaoro/swap/internal/models"
	"github.com/lfaoro/swap/internal/tokens"
)

type sameChainStubProvider struct {
	name string
	fn   func(req models.QuoteRequest, fromToken, toToken tokens.Token) ([]models.Quote, []string, error)
}

func (s sameChainStubProvider) Name() string          { return s.name }
func (s sameChainStubProvider) QuotesSameChain() bool { return true }

func (s sameChainStubProvider) GetQuotes(_ context.Context, req models.QuoteRequest, _, _ chains.Chain, fromToken, toToken tokens.Token) ([]models.Quote, []string, error) {
	return s.fn(req, fromToken, toToken)
}

// withSameChainLifiStub registers a same-chain-capable aggregator provider
// (LI.FI) that serves executable same-chain EVM quotes in tests.
func withSameChainLifiStub(t *testing.T, fn func(req models.QuoteRequest, fromToken, toToken tokens.Token) ([]models.Quote, []string, error)) {
	t.Helper()
	withCrossChainAggregator(t, aggregator.NamedProvider{
		Name:     "lifi",
		Provider: sameChainStubProvider{name: "lifi", fn: fn},
	})
}

func staticSameChainLifiQuote(amountOut, feeUSD string, eta int) func(models.QuoteRequest, tokens.Token, tokens.Token) ([]models.Quote, []string, error) {
	return func(req models.QuoteRequest, _ tokens.Token, _ tokens.Token) ([]models.Quote, []string, error) {
		return []models.Quote{{
			ID:           "q-lifi",
			Provider:     "lifi",
			ProviderType: "crosschain",
			Executable:   true,
			AmountIn:     req.Amount,
			AmountOut:    amountOut,
			Fees:         models.FeeBreakdown{TotalUSD: feeUSD},
			ETA:          eta,
			Risk:         models.RiskAssessment{Level: "low"},
		}}, nil, nil
	}
}

func TestClassifyQuoteExecution(t *testing.T) {
	ethereum, _ := chains.Resolve("ethereum")
	arbitrum, _ := chains.Resolve("arbitrum")
	bitcoin, _ := chains.Resolve("bitcoin")
	tron, _ := chains.Resolve("tron")
	solana, _ := chains.Resolve("solana")

	cases := []struct {
		name        string
		provider    string
		from, to    chains.Chain
		executable  bool
		wantExec    bool
		wantMode    string
		wantWarning bool
		walletChain []string
	}{
		{name: "evm cross-chain lifi", provider: "lifi", from: ethereum, to: arbitrum, executable: true, wantExec: true, wantMode: models.ExecutionModeWallet},
		{name: "evm cross-chain relay", provider: "relay", from: ethereum, to: arbitrum, executable: true, wantExec: true, wantMode: models.ExecutionModeWallet},
		{name: "evm same-chain legacy dex aggregator is indicative", provider: "paraswap", from: ethereum, to: ethereum, executable: true, wantExec: false, wantMode: models.ExecutionModeIndicative, wantWarning: true},
		{name: "evm same-chain paraswap with wallet provider", provider: "paraswap", from: ethereum, to: ethereum, executable: true, wantExec: true, wantMode: models.ExecutionModeWallet, walletChain: []string{"paraswap"}},
		{name: "evm cross-chain paraswap is indicative", provider: "paraswap", from: ethereum, to: arbitrum, executable: true, wantExec: false, wantMode: models.ExecutionModeIndicative, wantWarning: true, walletChain: []string{"paraswap"}},
		{name: "bitcoin source is indicative", provider: "lifi", from: bitcoin, to: tron, executable: true, wantExec: false, wantMode: models.ExecutionModeIndicative, wantWarning: true},
		{name: "tron source is indicative", provider: "rango", from: tron, to: bitcoin, executable: true, wantExec: false, wantMode: models.ExecutionModeIndicative, wantWarning: true},
		{name: "solana cross-chain lifi", provider: "lifi", from: solana, to: arbitrum, executable: true, wantExec: true, wantMode: models.ExecutionModeWallet},
		{name: "solana cross-chain bungee", provider: "bungee", from: solana, to: arbitrum, executable: true, wantExec: true, wantMode: models.ExecutionModeWallet},
		{name: "solana cross-chain rango is indicative", provider: "rango", from: solana, to: arbitrum, executable: true, wantExec: false, wantMode: models.ExecutionModeIndicative, wantWarning: true},
		{name: "solana same-chain jupiter", provider: "jupiter", from: solana, to: solana, executable: true, wantExec: true, wantMode: models.ExecutionModeWallet},
		{name: "solana same-chain lifi is indicative", provider: "lifi", from: solana, to: solana, executable: true, wantExec: false, wantMode: models.ExecutionModeIndicative, wantWarning: true},
		{name: "evm same-chain okx", provider: "okx", from: ethereum, to: ethereum, executable: true, wantExec: true, wantMode: models.ExecutionModeWallet, walletChain: []string{"okx"}},
		{name: "evm same-chain okx without wallet provider is indicative", provider: "okx", from: ethereum, to: ethereum, executable: true, wantExec: false, wantMode: models.ExecutionModeIndicative, wantWarning: true},
		{name: "evm cross-chain okx is indicative", provider: "okx", from: ethereum, to: arbitrum, executable: true, wantExec: false, wantMode: models.ExecutionModeIndicative, wantWarning: true, walletChain: []string{"okx"}},
		{name: "solana same-chain okx is indicative", provider: "okx", from: solana, to: solana, executable: true, wantExec: false, wantMode: models.ExecutionModeIndicative, wantWarning: true, walletChain: []string{"okx"}},
		{name: "quote-only provider stays indicative without warning", provider: "thorchain", from: bitcoin, to: ethereum, executable: false, wantExec: false, wantMode: models.ExecutionModeIndicative},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			providers := make([]aggregator.NamedProvider, 0, len(tc.walletChain))
			for _, name := range tc.walletChain {
				providers = append(providers, aggregator.NamedProvider{
					Name:     name,
					Provider: stubCrossChainProvider{name: name, fn: func() ([]models.Quote, []string, error) { return nil, nil, nil }},
				})
			}
			withCrossChainAggregator(t, providers...)
			quotes := []models.Quote{{
				ID:         "q1",
				Provider:   tc.provider,
				Executable: tc.executable,
				AmountOut:  "100",
			}}
			warnings := classifyQuoteExecution(quotes, tc.from, tc.to)
			if quotes[0].Executable != tc.wantExec {
				t.Fatalf("executable=%v want %v", quotes[0].Executable, tc.wantExec)
			}
			if quotes[0].ExecutionMode != tc.wantMode {
				t.Fatalf("execution_mode=%q want %q", quotes[0].ExecutionMode, tc.wantMode)
			}
			if tc.wantWarning {
				if len(warnings) != 1 || !strings.Contains(warnings[0], "indicative quote only") {
					t.Fatalf("warnings=%v want indicative warning", warnings)
				}
				if len(quotes[0].Warnings) != 1 || quotes[0].Warnings[0] != warnings[0] {
					t.Fatalf("quote warnings=%v want %v", quotes[0].Warnings, warnings)
				}
			} else if len(warnings) != 0 {
				t.Fatalf("warnings=%v want none", warnings)
			}
		})
	}
}

func TestQuotesV2HandlerMarksUnexecutableRouteIndicative(t *testing.T) {
	withCrossChainAggregator(t,
		aggregator.NamedProvider{Name: "lifi", Provider: stubCrossChainProvider{name: "lifi", fn: func() ([]models.Quote, []string, error) {
			return []models.Quote{{
				ID: "q-lifi", Provider: "lifi", ProviderType: "crosschain", Executable: true,
				AmountIn: "0.1", AmountOut: "4957.239452", AmountOutMin: "4932.45",
				ETA: 2213, Risk: models.RiskAssessment{Level: "low"},
			}}, nil, nil
		}}},
		aggregator.NamedProvider{Name: "thorchain", Provider: stubCrossChainProvider{name: "thorchain", fn: func() ([]models.Quote, []string, error) {
			return []models.Quote{{
				ID: "q-thor", Provider: "thorchain", ProviderType: "crosschain", Executable: false,
				AmountIn: "0.1", AmountOut: "4999", ETA: 900, Risk: models.RiskAssessment{Level: "low"},
			}}, nil, nil
		}}},
	)

	body := `{"from_chain_id":"bip122:000000000019d6689c085ae165831e93","to_chain_id":"tron:728126428","from_token":"BTC","to_token":"USDT","amount":"0.1"}`
	req := httptest.NewRequest(http.MethodPost, "/v1/quotes", strings.NewReader(body))
	w := httptest.NewRecorder()
	quotesV2Handler(w, req)
	if w.Code != http.StatusOK {
		t.Fatalf("status=%d body=%s", w.Code, w.Body.String())
	}
	var resp models.QuoteResponse
	if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if len(resp.Quotes) != 2 {
		t.Fatalf("quotes len=%d want 2", len(resp.Quotes))
	}
	if resp.BestQuoteID != "" {
		t.Fatalf("BestQuoteID=%q want empty for indicative-only routes", resp.BestQuoteID)
	}
	for _, q := range resp.Quotes {
		if q.Executable {
			t.Fatalf("quote %s executable=true want false", q.ID)
		}
		if q.ExecutionMode != models.ExecutionModeIndicative {
			t.Fatalf("quote %s execution_mode=%q want %q", q.ID, q.ExecutionMode, models.ExecutionModeIndicative)
		}
		if !containsString(q.Risk.Flags, "not_executable") {
			t.Fatalf("quote %s risk flags=%v want not_executable", q.ID, q.Risk.Flags)
		}
	}
	if joined := strings.Join(resp.Warnings, " "); !strings.Contains(joined, "lifi: indicative quote only") {
		t.Fatalf("warnings=%v want lifi indicative notice", resp.Warnings)
	}
	if joined := strings.Join(resp.Warnings, " "); strings.Contains(joined, "thorchain: indicative quote only") {
		t.Fatalf("warnings=%v should not warn for already non-executable provider", resp.Warnings)
	}
}

func TestQuotesV2HandlerPrefersExecutableOverHigherIndicative(t *testing.T) {
	withCrossChainAggregator(t,
		aggregator.NamedProvider{Name: "lifi", Provider: stubCrossChainProvider{name: "lifi", fn: func() ([]models.Quote, []string, error) {
			return []models.Quote{{
				ID: "q-lifi", Provider: "lifi", ProviderType: "crosschain", Executable: true,
				AmountIn: "1", AmountOut: "2000", AmountOutMin: "1990",
				ETA: 120, Risk: models.RiskAssessment{Level: "low"},
			}}, nil, nil
		}}},
		aggregator.NamedProvider{Name: "paraswap", Provider: stubCrossChainProvider{name: "paraswap", fn: func() ([]models.Quote, []string, error) {
			return []models.Quote{{
				ID: "q-para", Provider: "paraswap", ProviderType: "dex", Executable: true,
				AmountIn: "1", AmountOut: "2100", AmountOutMin: "2090",
				ETA: 30, Risk: models.RiskAssessment{Level: "low"},
			}}, nil, nil
		}}},
	)

	body := `{"from_chain_id":"eip155:1","to_chain_id":"eip155:42161","from_token":"ETH","to_token":"USDC","amount":"1"}`
	req := httptest.NewRequest(http.MethodPost, "/v1/quotes", strings.NewReader(body))
	w := httptest.NewRecorder()
	quotesV2Handler(w, req)
	if w.Code != http.StatusOK {
		t.Fatalf("status=%d body=%s", w.Code, w.Body.String())
	}
	var resp models.QuoteResponse
	if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if len(resp.Quotes) != 2 {
		t.Fatalf("quotes len=%d want 2", len(resp.Quotes))
	}
	if resp.Quotes[0].Provider != "lifi" || resp.Quotes[0].ExecutionMode != models.ExecutionModeWallet {
		t.Fatalf("first quote=%+v want executable lifi", resp.Quotes[0])
	}
	if resp.Quotes[1].Provider != "paraswap" || resp.Quotes[1].Executable || resp.Quotes[1].ExecutionMode != models.ExecutionModeIndicative {
		t.Fatalf("second quote=%+v want indicative paraswap", resp.Quotes[1])
	}
	if resp.BestQuoteID != "q-lifi" {
		t.Fatalf("BestQuoteID=%q want q-lifi", resp.BestQuoteID)
	}
}

func TestSameChainQuotesDropLegacyDuplicateOfWalletProvider(t *testing.T) {
	withStubProvider(t, &apiStubProvider{quotes: []Quote{{
		Provider:   "paraswap",
		AmountFrom: "100000000000000000",
		AmountTo:   "200000000",
		Fixed:      "False",
		Kycrating:  "A",
		Eta:        1,
		Waste:      "0.1",
	}}})
	withCrossChainAggregator(t,
		aggregator.NamedProvider{Name: "lifi", Provider: sameChainStubProvider{name: "lifi", fn: staticSameChainLifiQuote("195", "", 45)}},
		aggregator.NamedProvider{Name: "paraswap", Provider: sameChainStubProvider{name: "paraswap", fn: func(req models.QuoteRequest, _, _ tokens.Token) ([]models.Quote, []string, error) {
			return []models.Quote{{
				ID:           "paraswap-abc",
				Provider:     "paraswap",
				ProviderType: "dex",
				Executable:   true,
				AmountIn:     req.Amount,
				AmountOut:    "196",
				AmountOutMin: "195.02",
				Risk:         models.RiskAssessment{Level: "low"},
			}}, nil, nil
		}}},
	)

	body := `{"from_chain_id":"eip155:1","to_chain_id":"eip155:1","from_token":"ETH","to_token":"USDC","amount":"0.1","slippage":0.5}`
	req := httptest.NewRequest(http.MethodPost, "/v1/quotes", strings.NewReader(body))
	w := httptest.NewRecorder()
	quotesV2Handler(w, req)
	if w.Code != http.StatusOK {
		t.Fatalf("status=%d body=%s", w.Code, w.Body.String())
	}
	var resp models.QuoteResponse
	if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if len(resp.Quotes) != 2 {
		t.Fatalf("quotes = %+v, want lifi and wallet paraswap only", resp.Quotes)
	}
	var paraswapQuotes []models.Quote
	for _, q := range resp.Quotes {
		if q.Provider == "paraswap" {
			paraswapQuotes = append(paraswapQuotes, q)
		}
	}
	if len(paraswapQuotes) != 1 || paraswapQuotes[0].ID != "paraswap-abc" || !paraswapQuotes[0].Executable || paraswapQuotes[0].ExecutionMode != models.ExecutionModeWallet {
		t.Fatalf("paraswap quotes = %+v, want the wallet-executable quote only", paraswapQuotes)
	}
	if joined := strings.Join(resp.Warnings, " "); strings.Contains(joined, "paraswap: indicative quote only") {
		t.Fatalf("warnings = %v, want no indicative paraswap notice", resp.Warnings)
	}
}

func TestLegacyProvidersCoveredByWallet(t *testing.T) {
	covered := map[string]struct{}{"paraswap": {}}
	if !legacyProvidersCoveredByWallet(&ParaSwapQuoteProvider{}, covered) {
		t.Fatal("single paraswap legacy provider should be covered")
	}
	if legacyProvidersCoveredByWallet(&ParaSwapQuoteProvider{}, nil) {
		t.Fatal("legacy provider should not be covered without wallet providers")
	}
	multiOnly := &MultiQuoteProvider{providers: []namedQuoteProvider{{name: "ps", provider: &ParaSwapQuoteProvider{}}}}
	if !legacyProvidersCoveredByWallet(multiOnly, covered) {
		t.Fatal("multi provider with paraswap alias should be covered")
	}
	multiMixed := &MultiQuoteProvider{providers: []namedQuoteProvider{
		{name: "ps", provider: &ParaSwapQuoteProvider{}},
		{name: "0x", provider: &ZeroXQuoteProvider{}},
	}}
	if legacyProvidersCoveredByWallet(multiMixed, covered) {
		t.Fatal("multi provider with an uncovered provider should not be covered")
	}
}
