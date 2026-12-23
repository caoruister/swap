package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/lfaoro/swap/internal/aggregator"
	"github.com/lfaoro/swap/internal/models"
	"github.com/lfaoro/swap/internal/providers/crosschain/lifi"
)

const lifiFeeLockResponse = `{
  "id":"lifi-fee-lock",
  "tool":"mayan",
  "toolDetails":{"key":"mayan","name":"Mayan (Swift)"},
  "action":{
    "fromChainId":42161,
    "toChainId":1151111081099710,
    "fromToken":{"address":"0x0000000000000000000000000000000000000000","symbol":"ETH","decimals":18,"chainId":42161},
    "toToken":{"address":"EPjFWdd5AufqSSqeM2qN1xzybapC8G4wEGGkZwyTDt1v","symbol":"USDC","decimals":6,"chainId":1151111081099710},
    "fromAmount":"100000000000000000"
  },
  "estimate":{
    "fromAmount":"100000000000000000",
    "toAmount":"146000000",
    "toAmountMin":"145000000",
    "toAmountUSD":"146.00",
    "executionDuration":6
  },
  "includedSteps":[],
  "transactionRequest":{"to":"0x1231DEB6f5749EF6cE6943a275A1D3E7486F4EaE","data":"0xdeadbeef","chainId":42161}
}`

func TestQuotesV2HandlerLocksIntegratorFeeByDefault(t *testing.T) {
	var gotFee string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotFee = r.URL.Query().Get("fee")
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(lifiFeeLockResponse))
	}))
	defer srv.Close()

	withCrossChainAggregator(t, aggregator.NamedProvider{
		Name: "lifi",
		Provider: lifi.New(lifi.Config{
			BaseURL:    srv.URL,
			Integrator: "swapmesh",
			FeePercent: 0.2,
		}),
	})

	body := `{"from_chain_id":"eip155:42161","to_chain_id":"solana","from_token":"ETH","to_token":"USDC","amount":"0.1","integrator_fee":0.01}`

	t.Setenv("SWAP_ALLOW_INTEGRATOR_FEE_OVERRIDE", "")
	w := httptest.NewRecorder()
	quotesV2Handler(w, httptest.NewRequest(http.MethodPost, "/v1/quotes", strings.NewReader(body)))
	if w.Code != http.StatusOK {
		t.Fatalf("locked status=%d body=%s", w.Code, w.Body.String())
	}
	if gotFee != "0.002" {
		t.Fatalf("locked provider fee=%q want server fee 0.002", gotFee)
	}
	var lockedResp models.QuoteResponse
	if err := json.Unmarshal(w.Body.Bytes(), &lockedResp); err != nil {
		t.Fatalf("decode locked response: %v", err)
	}
	found := false
	for _, warning := range lockedResp.Warnings {
		if warning == integratorFeeOverrideWarning {
			found = true
			break
		}
	}
	if !found {
		t.Fatalf("expected override warning, got %v", lockedResp.Warnings)
	}

	t.Setenv("SWAP_ALLOW_INTEGRATOR_FEE_OVERRIDE", "1")
	gotFee = ""
	w = httptest.NewRecorder()
	quotesV2Handler(w, httptest.NewRequest(http.MethodPost, "/v1/quotes", strings.NewReader(body)))
	if w.Code != http.StatusOK {
		t.Fatalf("override status=%d body=%s", w.Code, w.Body.String())
	}
	if gotFee != "0.0001" {
		t.Fatalf("override provider fee=%q want 0.0001", gotFee)
	}
	var overrideResp models.QuoteResponse
	if err := json.Unmarshal(w.Body.Bytes(), &overrideResp); err != nil {
		t.Fatalf("decode override response: %v", err)
	}
	for _, warning := range overrideResp.Warnings {
		if warning == integratorFeeOverrideWarning {
			t.Fatalf("unexpected override warning when enabled: %v", overrideResp.Warnings)
		}
	}
}

func TestSwapBuildHandlerLocksIntegratorFeeByDefault(t *testing.T) {
	var captured models.SwapBuildRequest
	withCrossChainAggregator(t, aggregator.NamedProvider{
		Name: "lifi",
		Provider: &stubSwapProvider{
			name:   "lifi",
			gotReq: &captured,
			response: models.SwapBuildResponse{
				AmountIn:     "0.1",
				AmountOut:    "146.397573",
				AmountOutMin: "145.665585",
			},
		},
	})

	body := `{
	  "from_chain_id":"eip155:1",
	  "to_chain_id":"solana",
	  "from_token":"ETH",
	  "to_token":"USDC",
	  "amount":"0.1",
	  "provider":"lifi",
	  "sender":"` + validEvmSender + `",
	  "recipient":"` + validSolanaRecipient + `",
	  "integrator_fee":0.01
	}`

	t.Setenv("SWAP_ALLOW_INTEGRATOR_FEE_OVERRIDE", "")
	w := httptest.NewRecorder()
	swapBuildHandler(w, httptest.NewRequest(http.MethodPost, "/v1/swap/build", strings.NewReader(body)))
	if w.Code != http.StatusOK {
		t.Fatalf("locked status=%d body=%s", w.Code, w.Body.String())
	}
	if captured.IntegratorFee != 0 {
		t.Fatalf("locked build integrator_fee=%v want 0", captured.IntegratorFee)
	}
	var lockedResp models.SwapBuildResponse
	if err := json.Unmarshal(w.Body.Bytes(), &lockedResp); err != nil {
		t.Fatalf("decode locked build response: %v", err)
	}
	found := false
	for _, warning := range lockedResp.Warnings {
		if warning == integratorFeeOverrideWarning {
			found = true
			break
		}
	}
	if !found {
		t.Fatalf("expected override warning, got %v", lockedResp.Warnings)
	}

	t.Setenv("SWAP_ALLOW_INTEGRATOR_FEE_OVERRIDE", "1")
	captured = models.SwapBuildRequest{}
	w = httptest.NewRecorder()
	swapBuildHandler(w, httptest.NewRequest(http.MethodPost, "/v1/swap/build", strings.NewReader(body)))
	if w.Code != http.StatusOK {
		t.Fatalf("override status=%d body=%s", w.Code, w.Body.String())
	}
	if captured.IntegratorFee != 0.01 {
		t.Fatalf("override build integrator_fee=%v want 0.01", captured.IntegratorFee)
	}
}
