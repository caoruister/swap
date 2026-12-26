package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/lfaoro/swap/internal/aggregator"
	"github.com/lfaoro/swap/internal/metrics"
	"github.com/lfaoro/swap/internal/models"
	"github.com/lfaoro/swap/internal/routing"
)

func TestQuotesV2HandlerStrategyValidation(t *testing.T) {
	withStubProvider(t, &apiStubProvider{})
	body := `{"from_chain_id":"eip155:1","to_chain_id":"eip155:1","from_token":"ETH","to_token":"USDC","amount":"1","strategy":"teleport"}`
	req := httptest.NewRequest(http.MethodPost, "/v1/quotes", strings.NewReader(body))
	w := httptest.NewRecorder()
	quotesV2Handler(w, req)
	if w.Code != http.StatusBadRequest {
		t.Fatalf("status=%d want 400 body=%s", w.Code, w.Body.String())
	}
	if !strings.Contains(w.Body.String(), "unsupported strategy") {
		t.Fatalf("body = %s", w.Body.String())
	}
}

func TestQuotesV2HandlerStrategySortsQuotes(t *testing.T) {
	withCrossChainAggregator(t,
		aggregator.NamedProvider{Name: "lifi", Provider: stubCrossChainProvider{name: "lifi", fn: func() ([]models.Quote, []string, error) {
			return []models.Quote{{
				ID: "q-lifi", Provider: "lifi", ProviderType: "crosschain", Executable: true,
				AmountIn: "0.1", AmountOut: "146.5", ETA: 600, Risk: models.RiskAssessment{Level: "low"},
			}}, nil, nil
		}}},
		aggregator.NamedProvider{Name: "bungee", Provider: stubCrossChainProvider{name: "bungee", fn: func() ([]models.Quote, []string, error) {
			return []models.Quote{{
				ID: "q-bungee", Provider: "bungee", ProviderType: "crosschain", Executable: true, Fixed: true,
				AmountIn: "0.1", AmountOut: "146", ETA: 60, Risk: models.RiskAssessment{Level: "low"},
			}}, nil, nil
		}}},
	)

	cases := []struct {
		name      string
		strategy  string
		wantFirst string
	}{
		{name: "default best output", strategy: "", wantFirst: "lifi"},
		{name: "best output explicit", strategy: "best_output", wantFirst: "lifi"},
		{name: "fastest", strategy: "fastest", wantFirst: "bungee"},
		{name: "fixed rate", strategy: "fixed_rate", wantFirst: "bungee"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			body := `{"from_chain_id":"eip155:1","to_chain_id":"eip155:42161","from_token":"ETH","to_token":"USDC","amount":"0.1"`
			if tc.strategy != "" {
				body += `,"strategy":"` + tc.strategy + `"`
			}
			body += `}`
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
			if resp.Quotes[0].Provider != tc.wantFirst {
				t.Fatalf("first provider=%q want %q", resp.Quotes[0].Provider, tc.wantFirst)
			}
			if resp.BestQuoteID != resp.Quotes[0].ID {
				t.Fatalf("BestQuoteID=%q want %q", resp.BestQuoteID, resp.Quotes[0].ID)
			}
			wantStrategy := tc.strategy
			if wantStrategy == "" {
				wantStrategy = "best_output"
			}
			if resp.Strategy != wantStrategy {
				t.Fatalf("strategy=%q want %q", resp.Strategy, wantStrategy)
			}
			if resp.StrategyReason == "" {
				t.Fatal("expected strategy reason")
			}
		})
	}
}

func TestApplyRoutingStrategyLowestRiskUsesRatedProviderScores(t *testing.T) {
	store := withQuoteHistoryStore(t)
	oldMetrics := appMetrics
	appMetrics = metrics.New()
	t.Cleanup(func() { appMetrics = oldMetrics })

	seedQuoteHistory(t, store, "lifi", 5, false)
	created := time.Now().UTC().Add(-10 * time.Minute)
	records := make([]models.SwapRecord, 0, 4)
	for i := 0; i < 3; i++ {
		records = append(records, models.SwapRecord{
			SwapStatusResponse: models.SwapStatusResponse{
				ID:       "done-" + strconv.Itoa(i),
				Provider: "lifi",
				Status:   models.SwapStatusDone,
				Sending:  &models.TransactionStatus{Timestamp: 1000},
				Receiving: &models.TransactionStatus{
					Timestamp: 1200,
					Amount:    "100",
				},
				Output:    &models.OutputStatus{Amount: "100"},
				UpdatedAt: created.Add(3 * time.Minute),
			},
			AmountOut: "100",
			CreatedAt: created,
		})
	}
	withTrackingRecords(t, records...)
	for i := 0; i < 5; i++ {
		appMetrics.ObserveProvider("lifi", "quote", time.Millisecond, nil)
	}

	quotes := []models.Quote{
		{
			ID: "rango", Provider: "rango", Executable: true, AmountOut: "200",
			ETA: 60, Risk: models.RiskAssessment{Level: "low"}, Route: []models.RouteStep{{Type: "swap"}},
		},
		{
			ID: "lifi", Provider: "lifi", Executable: true, AmountOut: "150",
			ETA: 300, Risk: models.RiskAssessment{Level: "low"}, Route: []models.RouteStep{{Type: "swap"}},
		},
	}
	resp := models.QuoteResponse{}
	quotes = applyRoutingStrategy(quotes, models.QuoteRequest{Strategy: string(routing.LowestRisk)}, &resp)
	if len(quotes) != 2 || quotes[0].ID != "lifi" || quotes[1].ID != "rango" {
		t.Fatalf("order = %+v", quotes)
	}
	if resp.Strategy != "lowest_risk" || resp.StrategyReason == "" {
		t.Fatalf("resp strategy = %q reason = %q", resp.Strategy, resp.StrategyReason)
	}
}
