package main

import (
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/lfaoro/swap/internal/aggregator"
	"github.com/lfaoro/swap/internal/metrics"
	"github.com/lfaoro/swap/internal/providers/dex/jupiter"
)

func TestProviderHealthV2Handler(t *testing.T) {
	oldMetrics := appMetrics
	appMetrics = metrics.New()
	t.Cleanup(func() { appMetrics = oldMetrics })

	withCrossChainAggregator(t,
		aggregator.NamedProvider{Name: "lifi", Provider: &stubSwapProvider{name: "lifi"}},
		aggregator.NamedProvider{Name: "bungee", Provider: &stubSwapProvider{name: "bungee"}},
	)
	withJupiterProvider(t, jupiter.New(jupiter.Config{BaseURL: "http://127.0.0.1:1"}))

	appMetrics.ObserveProvider("lifi", "quote", 100*time.Millisecond, nil)
	appMetrics.ObserveProvider("lifi", "quote", 300*time.Millisecond, errors.New("boom"))
	appMetrics.ObserveProvider("jupiter", "quote", 50*time.Millisecond, nil)

	w := httptest.NewRecorder()
	providerHealthV2Handler(w, httptest.NewRequest(http.MethodGet, "/v1/providers/health", nil))
	if w.Code != http.StatusOK {
		t.Fatalf("status=%d body=%s", w.Code, w.Body.String())
	}
	var resp providerHealthResponse
	if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if len(resp.CrossChainProviders) != 2 || len(resp.SameChainProviders) != 1 {
		t.Fatalf("resp = %+v", resp)
	}
	byName := map[string]providerHealthItem{}
	for _, item := range resp.Providers {
		byName[item.Name] = item
	}
	lifi, ok := byName["lifi"]
	if !ok || lifi.Kind != "crosschain" || !lifi.Configured {
		t.Fatalf("lifi item = %+v", lifi)
	}
	lifiQuote := lifi.Operations["quote"]
	if lifiQuote.Requests != 2 || lifiQuote.Errors != 1 {
		t.Fatalf("lifi stats = %+v", lifiQuote)
	}
	jup, ok := byName["jupiter"]
	if !ok || jup.Kind != "same_chain" || jup.Operations["quote"].Requests != 1 {
		t.Fatalf("jupiter item = %+v", jup)
	}
	w = httptest.NewRecorder()
	providerHealthV2Handler(w, httptest.NewRequest(http.MethodPost, "/v1/providers/health", nil))
	if w.Code != http.StatusMethodNotAllowed {
		t.Fatalf("POST status=%d want 405", w.Code)
	}
}
