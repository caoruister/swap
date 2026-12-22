package main

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/lfaoro/swap/internal/aggregator"
	"github.com/lfaoro/swap/internal/chains"
	"github.com/lfaoro/swap/internal/models"
	"github.com/lfaoro/swap/internal/tokens"
	"github.com/lfaoro/swap/internal/tracking"
)

type stubStatusProvider struct {
	name      string
	status    models.SwapStatusResponse
	err       error
	gotStatus *models.SwapStatusRequest
}

func (s *stubStatusProvider) Name() string { return s.name }

func (s *stubStatusProvider) GetQuotes(context.Context, models.QuoteRequest, chains.Chain, chains.Chain, tokens.Token, tokens.Token) ([]models.Quote, []string, error) {
	return nil, nil, nil
}

func (s *stubStatusProvider) GetStatus(_ context.Context, req models.SwapStatusRequest) (models.SwapStatusResponse, error) {
	if s.gotStatus != nil {
		*s.gotStatus = req
	}
	if s.err != nil {
		return models.SwapStatusResponse{}, s.err
	}
	resp := s.status
	if resp.Provider == "" {
		resp.Provider = s.name
	}
	if resp.TxHash == "" {
		resp.TxHash = req.TxHash
	}
	return resp, nil
}

func withTrackingService(t *testing.T, providers ...aggregator.NamedProvider) {
	t.Helper()
	withCrossChainAggregator(t, providers...)
	old := trackingService
	store, err := tracking.NewStore("")
	if err != nil {
		t.Fatalf("NewStore: %v", err)
	}
	trackingService = tracking.NewService(crossChainAggregator, store)
	t.Cleanup(func() { trackingService = old })
}

func TestSwapTrackStatusAndHistory(t *testing.T) {
	var gotStatus models.SwapStatusRequest
	provider := &stubStatusProvider{
		name:      "lifi",
		gotStatus: &gotStatus,
		status: models.SwapStatusResponse{
			Status:           models.SwapStatusDone,
			Substatus:        "COMPLETED",
			SubstatusMessage: "The transfer is complete.",
			Tool:             "mayan",
			Sending:          &models.TransactionStatus{TxHash: "0xswap", ChainID: "eip155:42161", Amount: "2", TokenSymbol: "USDC"},
			Receiving:        &models.TransactionStatus{TxHash: "0xdst", ChainID: "eip155:8453", Amount: "0.0013", TokenSymbol: "ETH"},
		},
	}
	withTrackingService(t, aggregator.NamedProvider{Name: "lifi", Provider: provider})

	body := `{
	  "provider":"lifi",
	  "tx_hash":"0xswap",
	  "approval_tx_hash":"0xapprove",
	  "bridge":"mayan",
	  "sender":"` + validEvmSender + `",
	  "recipient":"` + validEvmSender + `",
	  "from_chain_id":"eip155:42161",
	  "to_chain_id":"eip155:8453",
	  "from_token":{"chain_id":"eip155:42161","address":"0xusdc","symbol":"USDC","decimals":6},
	  "to_token":{"chain_id":"eip155:8453","address":"native","symbol":"ETH","decimals":18},
	  "amount_in":"2",
	  "amount_out":"0.0013",
	  "amount_out_min":"0.00129"
	}`
	req := httptest.NewRequest(http.MethodPost, "/v1/swap/track", strings.NewReader(body))
	w := httptest.NewRecorder()
	swapTrackHandler(w, req)
	if w.Code != http.StatusCreated {
		t.Fatalf("track status=%d body=%s", w.Code, w.Body.String())
	}
	var rec models.SwapRecord
	if err := json.Unmarshal(w.Body.Bytes(), &rec); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if rec.ID == "" || rec.Status != models.SwapStatusPending || rec.Provider != "lifi" || rec.Bridge != "mayan" {
		t.Fatalf("tracked record = %+v", rec)
	}
	if rec.FromToken == nil || rec.FromToken.Symbol != "USDC" || rec.ApprovalTxHash != "0xapprove" || rec.Sender != validEvmSender {
		t.Fatalf("tracked metadata = %+v", rec)
	}

	req = httptest.NewRequest(http.MethodGet, "/v1/swap/status?id="+rec.ID, nil)
	w = httptest.NewRecorder()
	swapStatusHandler(w, req)
	if w.Code != http.StatusOK {
		t.Fatalf("status=%d body=%s", w.Code, w.Body.String())
	}
	if gotStatus.Provider != "lifi" || gotStatus.TxHash != "0xswap" || gotStatus.Bridge != "mayan" || gotStatus.FromChainID != "eip155:42161" || gotStatus.ToChainID != "eip155:8453" {
		t.Fatalf("provider status request = %+v", gotStatus)
	}
	var updated models.SwapRecord
	if err := json.Unmarshal(w.Body.Bytes(), &updated); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if updated.Status != models.SwapStatusDone || updated.Tool != "mayan" || updated.Sending == nil || updated.Receiving == nil {
		t.Fatalf("updated record = %+v", updated)
	}
	if updated.Sender != validEvmSender || updated.AmountIn != "2" || updated.FromToken == nil || updated.FromToken.Symbol != "USDC" {
		t.Fatalf("metadata lost after status refresh: %+v", updated)
	}

	req = httptest.NewRequest(http.MethodGet, "/v1/swap/history?address="+validEvmSender+"&limit=5", nil)
	w = httptest.NewRecorder()
	swapHistoryHandler(w, req)
	if w.Code != http.StatusOK {
		t.Fatalf("history status=%d body=%s", w.Code, w.Body.String())
	}
	var hist struct {
		Swaps []models.SwapRecord `json:"swaps"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &hist); err != nil {
		t.Fatalf("decode history: %v", err)
	}
	if len(hist.Swaps) != 1 || hist.Swaps[0].ID != rec.ID || hist.Swaps[0].Status != models.SwapStatusDone {
		t.Fatalf("history = %+v", hist.Swaps)
	}
}

func TestSwapStatusStatelessAndErrors(t *testing.T) {
	provider := &stubStatusProvider{
		name:   "lifi",
		status: models.SwapStatusResponse{Status: models.SwapStatusPending, Substatus: "WAIT_DESTINATION_TRANSACTION"},
	}
	withTrackingService(t, aggregator.NamedProvider{Name: "lifi", Provider: provider})

	req := httptest.NewRequest(http.MethodGet, "/v1/swap/status?provider=lifi&tx_hash=0xabc&from_chain_id=42161", nil)
	w := httptest.NewRecorder()
	swapStatusHandler(w, req)
	if w.Code != http.StatusOK {
		t.Fatalf("stateless status=%d body=%s", w.Code, w.Body.String())
	}
	var rec models.SwapRecord
	if err := json.Unmarshal(w.Body.Bytes(), &rec); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if rec.Status != models.SwapStatusPending || rec.TxHash != "0xabc" || rec.FromChainID != "eip155:42161" || rec.ID != "" {
		t.Fatalf("stateless record = %+v", rec)
	}

	req = httptest.NewRequest(http.MethodGet, "/v1/swap/status?id=swp-missing", nil)
	w = httptest.NewRecorder()
	swapStatusHandler(w, req)
	if w.Code != http.StatusNotFound {
		t.Fatalf("missing record status=%d want 404", w.Code)
	}

	provider.err = errors.New("upstream down")
	req = httptest.NewRequest(http.MethodGet, "/v1/swap/status?provider=lifi&tx_hash=0xabc", nil)
	w = httptest.NewRecorder()
	swapStatusHandler(w, req)
	if w.Code != http.StatusBadGateway || !strings.Contains(w.Body.String(), "upstream down") {
		t.Fatalf("provider error status=%d body=%s", w.Code, w.Body.String())
	}
}

func TestSwapTrackingValidation(t *testing.T) {
	provider := &stubStatusProvider{name: "rango", status: models.SwapStatusResponse{Status: models.SwapStatusDone}}
	withTrackingService(t, aggregator.NamedProvider{Name: "rango", Provider: provider})

	t.Run("track validation", func(t *testing.T) {
		valid := `{
		  "provider":"rango",
		  "tx_hash":"0xswap",
		  "provider_request_id":"req-1",
		  "sender":"` + validEvmSender + `",
		  "recipient":"` + validEvmSender + `",
		  "from_chain_id":"eip155:42161",
		  "to_chain_id":"eip155:8453"
		}`
		cases := []struct {
			name string
			body string
		}{
			{"invalid json", `{`},
			{"missing provider", `{"tx_hash":"0x1"}`},
			{"unsupported provider", strings.Replace(valid, `"provider":"rango"`, `"provider":"lifi"`, 1)},
			{"missing tx hash", strings.Replace(valid, `"tx_hash":"0xswap"`, `"tx_hash":""`, 1)},
			{"invalid from chain", strings.Replace(valid, `"from_chain_id":"eip155:42161"`, `"from_chain_id":"unknown"`, 1)},
			{"invalid sender", strings.Replace(valid, validEvmSender, "not-an-address", 1)},
			{"invalid recipient", strings.Replace(valid, validEvmSender, "0x123", 2)},
			{"rango missing request id", strings.Replace(valid, `"provider_request_id":"req-1",`, ``, 1)},
		}
		for _, tc := range cases {
			t.Run(tc.name, func(t *testing.T) {
				req := httptest.NewRequest(http.MethodPost, "/v1/swap/track", strings.NewReader(tc.body))
				w := httptest.NewRecorder()
				swapTrackHandler(w, req)
				if w.Code != http.StatusBadRequest {
					t.Fatalf("status=%d want 400 body=%s", w.Code, w.Body.String())
				}
			})
		}
		req := httptest.NewRequest(http.MethodGet, "/v1/swap/track", nil)
		w := httptest.NewRecorder()
		swapTrackHandler(w, req)
		if w.Code != http.StatusMethodNotAllowed {
			t.Fatalf("GET track status=%d want 405", w.Code)
		}
	})

	t.Run("status validation", func(t *testing.T) {
		cases := []string{
			"/v1/swap/status",
			"/v1/swap/status?provider=lifi",
			"/v1/swap/status?provider=lifi&tx_hash=0x1",
			"/v1/swap/status?provider=rango&tx_hash=0x1",
			"/v1/swap/status?provider=lifi&tx_hash=0x1&id=x",
		}
		for _, path := range cases {
			req := httptest.NewRequest(http.MethodGet, path, nil)
			w := httptest.NewRecorder()
			swapStatusHandler(w, req)
			if w.Code != http.StatusBadRequest {
				t.Errorf("GET %s status=%d want 400 body=%s", path, w.Code, w.Body.String())
			}
		}
		req := httptest.NewRequest(http.MethodPost, "/v1/swap/status", nil)
		w := httptest.NewRecorder()
		swapStatusHandler(w, req)
		if w.Code != http.StatusMethodNotAllowed {
			t.Fatalf("POST status status=%d want 405", w.Code)
		}
	})

	t.Run("history validation", func(t *testing.T) {
		for _, path := range []string{
			"/v1/swap/history",
			"/v1/swap/history?address=" + validEvmSender + "&limit=0",
			"/v1/swap/history?address=" + validEvmSender + "&limit=abc",
			"/v1/swap/history?address=" + validEvmSender + "&limit=101",
		} {
			req := httptest.NewRequest(http.MethodGet, path, nil)
			w := httptest.NewRecorder()
			swapHistoryHandler(w, req)
			if w.Code != http.StatusBadRequest {
				t.Errorf("GET %s status=%d want 400", path, w.Code)
			}
		}
		req := httptest.NewRequest(http.MethodGet, "/v1/swap/history?address=0xno-records", nil)
		w := httptest.NewRecorder()
		swapHistoryHandler(w, req)
		if w.Code != http.StatusOK || !strings.Contains(w.Body.String(), `"swaps":[]`) {
			t.Fatalf("empty history status=%d body=%s", w.Code, w.Body.String())
		}
		req = httptest.NewRequest(http.MethodPost, "/v1/swap/history", nil)
		w = httptest.NewRecorder()
		swapHistoryHandler(w, req)
		if w.Code != http.StatusMethodNotAllowed {
			t.Fatalf("POST history status=%d want 405", w.Code)
		}
	})
}
