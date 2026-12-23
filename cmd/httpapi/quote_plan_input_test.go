package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/lfaoro/swap/internal/models"
)

func TestResolvePlanQuoteRequestAppliesIntegratorFeePolicy(t *testing.T) {
	base := models.QuoteRequest{
		FromChainID:   "eip155:1",
		ToChainID:     "eip155:1",
		FromToken:     "ETH",
		ToToken:       "USDC",
		Amount:        "1",
		IntegratorFee: 5,
	}

	t.Setenv("SWAP_ALLOW_INTEGRATOR_FEE_OVERRIDE", "")
	resolved, ok := resolvePlanQuoteRequest(httptest.NewRecorder(), base)
	if !ok {
		t.Fatal("resolvePlanQuoteRequest failed")
	}
	if resolved.req.IntegratorFee != 0 || !resolved.feeOverrideIgnored {
		t.Fatalf("fee override should be ignored: fee=%v ignored=%v", resolved.req.IntegratorFee, resolved.feeOverrideIgnored)
	}

	t.Setenv("SWAP_ALLOW_INTEGRATOR_FEE_OVERRIDE", "1")
	resolved, ok = resolvePlanQuoteRequest(httptest.NewRecorder(), base)
	if !ok {
		t.Fatal("resolvePlanQuoteRequest failed with override enabled")
	}
	if resolved.req.IntegratorFee != 5 || resolved.feeOverrideIgnored {
		t.Fatalf("fee override should be kept: fee=%v ignored=%v", resolved.req.IntegratorFee, resolved.feeOverrideIgnored)
	}
}

func TestPlanHandlersWarnWhenIntegratorFeeIgnored(t *testing.T) {
	t.Setenv("SWAP_ALLOW_INTEGRATOR_FEE_OVERRIDE", "")
	resetQuoteCache(t)
	withStubProvider(t, &funcQuoteProvider{fn: func(req SwapRateRequest) ([]Quote, []string, error) {
		return []Quote{{Provider: "paraswap", AmountFrom: req.AmountFrom, AmountTo: "1000000000", Fixed: "False", Eta: 1}}, nil, nil
	}})

	t.Run("split", func(t *testing.T) {
		body := `{"from_chain_id":"eip155:1","from_token":"ETH","to_token":"USDC","amount":"1","legs":2,"integrator_fee":5}`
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
		if !containsString(resp.Plan.Warnings, integratorFeeOverrideWarning) {
			t.Fatalf("warnings = %v", resp.Plan.Warnings)
		}
	})

	t.Run("multihop", func(t *testing.T) {
		body := `{"from_chain_id":"eip155:1","from_token":"ETH","to_token":"USDC","amount":"1","max_candidates":1,"integrator_fee":5}`
		req := httptest.NewRequest(http.MethodPost, "/v1/quotes/multihop", strings.NewReader(body))
		w := httptest.NewRecorder()
		quotesMultiHopHandler(w, req)
		if w.Code != http.StatusOK {
			t.Fatalf("status=%d body=%s", w.Code, w.Body.String())
		}
		var resp multiHopQuoteResponse
		if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
			t.Fatalf("decode: %v", err)
		}
		if !containsString(resp.Plan.Warnings, integratorFeeOverrideWarning) {
			t.Fatalf("warnings = %v", resp.Plan.Warnings)
		}
	})
}

func containsString(values []string, want string) bool {
	for _, value := range values {
		if value == want {
			return true
		}
	}
	return false
}
