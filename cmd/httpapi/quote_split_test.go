package main

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/lfaoro/swap/internal/models"
	"github.com/lfaoro/swap/internal/tokens"
)

type funcQuoteProvider struct {
	fn func(req SwapRateRequest) ([]Quote, []string, error)
}

func (f *funcQuoteProvider) GetQuotes(_ context.Context, req SwapRateRequest) ([]Quote, []string, error) {
	return f.fn(req)
}

func TestQuotesSplitHandlerValidation(t *testing.T) {
	withStubProvider(t, &apiStubProvider{})
	resetQuoteCache(t)

	cases := []struct {
		name   string
		method string
		body   string
		want   int
	}{
		{name: "method", method: http.MethodGet, body: "", want: http.StatusMethodNotAllowed},
		{name: "invalid json", method: http.MethodPost, body: "{", want: http.StatusBadRequest},
		{name: "missing chain", method: http.MethodPost, body: `{"from_token":"ETH","to_token":"USDC","amount":"1"}`, want: http.StatusBadRequest},
		{name: "unknown chain", method: http.MethodPost, body: `{"from_chain_id":"unknown","from_token":"ETH","to_token":"USDC","amount":"1"}`, want: http.StatusBadRequest},
		{name: "unknown token", method: http.MethodPost, body: `{"from_chain_id":"eip155:1","from_token":"NOPE","to_token":"USDC","amount":"1"}`, want: http.StatusBadRequest},
		{name: "same token", method: http.MethodPost, body: `{"from_chain_id":"eip155:1","from_token":"ETH","to_token":"ETH","amount":"1"}`, want: http.StatusBadRequest},
		{name: "bad side", method: http.MethodPost, body: `{"from_chain_id":"eip155:1","from_token":"ETH","to_token":"USDC","amount":"1","side":"exact_out"}`, want: http.StatusBadRequest},
		{name: "bad slippage", method: http.MethodPost, body: `{"from_chain_id":"eip155:1","from_token":"ETH","to_token":"USDC","amount":"1","slippage":99}`, want: http.StatusBadRequest},
		{name: "bad strategy", method: http.MethodPost, body: `{"from_chain_id":"eip155:1","from_token":"ETH","to_token":"USDC","amount":"1","strategy":"warp"}`, want: http.StatusBadRequest},
		{name: "legs too low", method: http.MethodPost, body: `{"from_chain_id":"eip155:1","from_token":"ETH","to_token":"USDC","amount":"1","legs":1}`, want: http.StatusBadRequest},
		{name: "legs too high", method: http.MethodPost, body: `{"from_chain_id":"eip155:1","from_token":"ETH","to_token":"USDC","amount":"1","legs":5}`, want: http.StatusBadRequest},
		{name: "bad amount", method: http.MethodPost, body: `{"from_chain_id":"eip155:1","from_token":"ETH","to_token":"USDC","amount":"abc"}`, want: http.StatusBadRequest},
		{name: "tiny amount", method: http.MethodPost, body: `{"from_chain_id":"eip155:1","from_token":"ETH","to_token":"USDC","amount":"0.000000000000000001"}`, want: http.StatusBadRequest},
		{name: "invalid sender", method: http.MethodPost, body: `{"from_chain_id":"eip155:1","from_token":"ETH","to_token":"USDC","amount":"1","sender":"nope"}`, want: http.StatusBadRequest},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			req := httptest.NewRequest(tc.method, "/v1/quotes/split", strings.NewReader(tc.body))
			req.Header.Set("Content-Type", "application/json")
			w := httptest.NewRecorder()
			quotesSplitHandler(w, req)
			if w.Code != tc.want {
				t.Fatalf("status=%d want %d body=%s", w.Code, tc.want, w.Body.String())
			}
		})
	}
}

func TestQuotesSplitHandlerPlansAndCachesLegs(t *testing.T) {
	resetQuoteCache(t)
	withStubProvider(t, &apiStubProvider{})
	withSameChainLifiStub(t, func(req models.QuoteRequest, _ tokens.Token, _ tokens.Token) ([]models.Quote, []string, error) {
		out := "600"
		if req.Amount == "1" {
			out = "1000"
		}
		return []models.Quote{{
			ID:         "q-lifi-" + req.Amount,
			Provider:   "lifi",
			Executable: true,
			AmountIn:   req.Amount,
			AmountOut:  out,
			ETA:        60,
			Risk:       models.RiskAssessment{Level: "low"},
		}}, nil, nil
	})

	body := `{"from_chain_id":"eip155:1","from_token":"ETH","to_token":"USDC","amount":"1","legs":2}`
	req := httptest.NewRequest(http.MethodPost, "/v1/quotes/split", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	quotesSplitHandler(w, req)
	if w.Code != http.StatusOK {
		t.Fatalf("status=%d body=%s", w.Code, w.Body.String())
	}
	if id := w.Header().Get("X-Request-Id"); !strings.HasPrefix(id, "RQ-") {
		t.Fatalf("X-Request-Id = %q", id)
	}
	var resp splitQuoteResponse
	if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if resp.FromChainID != "eip155:1" || resp.ToChainID != "eip155:1" || resp.Side != "exact_in" {
		t.Fatalf("response context = %+v", resp)
	}
	plan := resp.Plan
	if !plan.Feasible || plan.LegsRequested != 2 || plan.LegsFeasible != 2 || plan.Atomic {
		t.Fatalf("plan = %+v", plan)
	}
	if plan.Recommended != "split" {
		t.Fatalf("recommended = %q want split", plan.Recommended)
	}
	if plan.Direct == nil || plan.Direct.AmountOut != "1000" || plan.Direct.Provider != "lifi" {
		t.Fatalf("direct = %+v", plan.Direct)
	}
	if plan.SplitAmountOut != "1200" {
		t.Fatalf("split amount = %q want 1200", plan.SplitAmountOut)
	}
	if plan.ImprovementAmountOut != "200" || plan.ImprovementPercent != "20" {
		t.Fatalf("improvement = %q / %q", plan.ImprovementAmountOut, plan.ImprovementPercent)
	}
	if len(plan.Legs) != 2 || plan.Legs[0].AmountIn != "0.5" || plan.Legs[1].AmountIn != "0.5" {
		t.Fatalf("legs = %+v", plan.Legs)
	}
	if plan.Legs[0].AmountOut != "600" || plan.Legs[1].AmountOut != "600" {
		t.Fatalf("leg amounts = %+v", plan.Legs)
	}
	if plan.Legs[0].QuoteID == "" || plan.Legs[0].QuoteID == plan.Legs[1].QuoteID {
		t.Fatalf("leg quote ids should be unique: %q / %q", plan.Legs[0].QuoteID, plan.Legs[1].QuoteID)
	}
	// Leg and direct quotes are cached so each can be bound with /v1/swap/build.
	for _, id := range []string{plan.Direct.QuoteID, plan.Legs[0].QuoteID, plan.Legs[1].QuoteID} {
		if id == "" {
			t.Fatalf("missing quote id")
		}
		if _, ok := quoteCacheStore.Get(id); !ok {
			t.Errorf("quote %q should be cached for build binding", id)
		}
	}
}

func TestQuotesSplitHandlerFallsBackToDirect(t *testing.T) {
	resetQuoteCache(t)
	withStubProvider(t, &apiStubProvider{})
	withSameChainLifiStub(t, func(req models.QuoteRequest, _ tokens.Token, _ tokens.Token) ([]models.Quote, []string, error) {
		out := "300"
		if req.Amount == "1" {
			out = "1000"
		}
		return []models.Quote{{
			ID:         "q-lifi-" + req.Amount,
			Provider:   "lifi",
			Executable: true,
			AmountIn:   req.Amount,
			AmountOut:  out,
			ETA:        60,
			Risk:       models.RiskAssessment{Level: "low"},
		}}, nil, nil
	})

	body := `{"from_chain_id":"eip155:1","from_token":"ETH","to_token":"USDC","amount":"1"}`
	req := httptest.NewRequest(http.MethodPost, "/v1/quotes/split", strings.NewReader(body))
	w := httptest.NewRecorder()
	quotesSplitHandler(w, req)
	if w.Code != http.StatusOK {
		t.Fatalf("status=%d body=%s", w.Code, w.Body.String())
	}
	var resp splitQuoteResponse
	if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if resp.Plan.Recommended != "direct" || resp.Plan.LegsRequested != 2 {
		t.Fatalf("plan = %+v", resp.Plan)
	}
	if resp.Plan.SplitAmountOut != "600" {
		t.Fatalf("split amount = %q want 600", resp.Plan.SplitAmountOut)
	}
	if resp.Plan.ImprovementAmountOut != "" {
		t.Fatalf("direct fallback should not report improvement: %q", resp.Plan.ImprovementAmountOut)
	}
}
