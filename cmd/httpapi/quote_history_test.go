package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/lfaoro/swap/internal/aggregator"
	"github.com/lfaoro/swap/internal/models"
	"github.com/lfaoro/swap/internal/quotehistory"
)

func withQuoteHistoryStore(t *testing.T) *quotehistory.Store {
	t.Helper()
	store, err := quotehistory.NewStore(quotehistory.Options{})
	if err != nil {
		t.Fatalf("new quote history store: %v", err)
	}
	previous := quoteHistoryStore
	quoteHistoryStore = store
	t.Cleanup(func() { quoteHistoryStore = previous })
	return store
}

func TestQuoteHistoryHandlersValidateQuery(t *testing.T) {
	withQuoteHistoryStore(t)

	badRequests := []string{
		"/v1/quotes/history?from_chain_id=unknown",
		"/v1/quotes/history?to_chain_id=unknown",
		"/v1/quotes/history?limit=abc",
		"/v1/quotes/history?limit=0",
		"/v1/quotes/history?since=yesterday",
		"/v1/quotes/stats?from_chain_id=unknown",
		"/v1/quotes/history?source=unknown",
	}
	for _, path := range badRequests {
		req := httptest.NewRequest(http.MethodGet, path, nil)
		w := httptest.NewRecorder()
		if strings.Contains(path, "/stats") {
			quoteStatsHandler(w, req)
		} else {
			quoteHistoryHandler(w, req)
		}
		if w.Code != http.StatusBadRequest {
			t.Fatalf("%s status=%d want 400 body=%s", path, w.Code, w.Body.String())
		}
	}

	w := httptest.NewRecorder()
	quoteHistoryHandler(w, httptest.NewRequest(http.MethodPost, "/v1/quotes/history", nil))
	if w.Code != http.StatusMethodNotAllowed {
		t.Fatalf("POST history status=%d want 405", w.Code)
	}
	w = httptest.NewRecorder()
	quoteStatsHandler(w, httptest.NewRequest(http.MethodPost, "/v1/quotes/stats", nil))
	if w.Code != http.StatusMethodNotAllowed {
		t.Fatalf("POST stats status=%d want 405", w.Code)
	}

	w = httptest.NewRecorder()
	quoteHistoryHandler(w, httptest.NewRequest(http.MethodGet, "/v1/quotes/history", nil))
	if w.Code != http.StatusOK {
		t.Fatalf("empty history status=%d want 200", w.Code)
	}
	var empty struct {
		Count     int                     `json:"count"`
		Snapshots []quotehistory.Snapshot `json:"snapshots"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &empty); err != nil {
		t.Fatalf("decode empty history: %v", err)
	}
	if empty.Count != 0 || empty.Snapshots == nil {
		t.Fatalf("empty history = %+v", empty)
	}
}

func TestQuotesV2HandlerRecordsQuoteSnapshot(t *testing.T) {
	store := withQuoteHistoryStore(t)
	withCrossChainAggregator(t,
		aggregator.NamedProvider{Name: "lifi", Provider: stubCrossChainProvider{name: "lifi", fn: func() ([]models.Quote, []string, error) {
			return []models.Quote{{
				ID: "q-lifi", Provider: "lifi", ProviderType: "crosschain", Executable: true,
				AmountIn: "0.1", AmountOut: "200", AmountOutMin: "198", ETA: 60, Risk: models.RiskAssessment{Level: "low"},
			}}, nil, nil
		}}},
		aggregator.NamedProvider{Name: "rango", Provider: stubCrossChainProvider{name: "rango", fn: func() ([]models.Quote, []string, error) {
			return []models.Quote{{
				ID: "q-rango", Provider: "rango", ProviderType: "crosschain", Executable: true,
				AmountIn: "0.1", AmountOut: "190", AmountOutMin: "188", ETA: 90, Risk: models.RiskAssessment{Level: "low"},
			}}, nil, nil
		}}},
	)

	sender := "0x552008c0f6870c2f77e5cC1d2eb9bdff03e30Ea0"
	body := `{"from_chain_id":"eip155:1","to_chain_id":"eip155:42161","from_token":"ETH","to_token":"USDC","amount":"0.1","sender":"` + sender + `"}`
	req := httptest.NewRequest(http.MethodPost, "/v1/quotes", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	quotesV2Handler(w, req)
	if w.Code != http.StatusOK {
		t.Fatalf("quotes status=%d want 200 body=%s", w.Code, w.Body.String())
	}

	snapshots := store.List(quotehistory.Filter{
		FromChainID: "eip155:1",
		ToChainID:   "eip155:42161",
		FromToken:   "ETH",
		ToToken:     "USDC",
	}, 10)
	if len(snapshots) != 1 {
		t.Fatalf("recorded snapshots=%d want 1", len(snapshots))
	}
	snapshot := snapshots[0]
	if snapshot.BestProvider != "lifi" || snapshot.BestAmountOut != "200" || snapshot.Spread != "10" {
		t.Fatalf("snapshot = %+v", snapshot)
	}
	if snapshot.AmountIn != "0.1" || snapshot.ToToken.Decimals != 6 {
		t.Fatalf("snapshot pair = %+v / %+v", snapshot.AmountIn, snapshot.ToToken)
	}
	encoded, err := json.Marshal(snapshot)
	if err != nil {
		t.Fatalf("marshal snapshot: %v", err)
	}
	if strings.Contains(string(encoded), sender) {
		t.Fatalf("snapshot leaked sender address: %s", encoded)
	}

	historyReq := httptest.NewRequest(http.MethodGet, "/v1/quotes/history?from_chain_id=ethereum&from_token=eth&to_token=usdc&limit=5", nil)
	historyW := httptest.NewRecorder()
	quoteHistoryHandler(historyW, historyReq)
	if historyW.Code != http.StatusOK {
		t.Fatalf("history status=%d want 200 body=%s", historyW.Code, historyW.Body.String())
	}
	var history struct {
		Count     int                     `json:"count"`
		Snapshots []quotehistory.Snapshot `json:"snapshots"`
	}
	if err := json.Unmarshal(historyW.Body.Bytes(), &history); err != nil {
		t.Fatalf("decode history: %v", err)
	}
	if history.Count != 1 || len(history.Snapshots) != 1 || history.Snapshots[0].BestProvider != "lifi" {
		t.Fatalf("history = %+v", history)
	}

	statsReq := httptest.NewRequest(http.MethodGet, "/v1/quotes/stats?from_chain_id=eip155:1&from_token=ETH&to_token=USDC", nil)
	statsW := httptest.NewRecorder()
	quoteStatsHandler(statsW, statsReq)
	if statsW.Code != http.StatusOK {
		t.Fatalf("stats status=%d want 200 body=%s", statsW.Code, statsW.Body.String())
	}
	var stats quotehistory.Stats
	if err := json.Unmarshal(statsW.Body.Bytes(), &stats); err != nil {
		t.Fatalf("decode stats: %v", err)
	}
	if stats.Summary.Samples != 1 || stats.Summary.BestProvider != "lifi" || stats.Summary.BestAmountOut != "200" {
		t.Fatalf("stats summary = %+v", stats.Summary)
	}
	if len(stats.Providers) != 2 || stats.Providers[0].Provider != "lifi" || stats.Providers[0].Wins != 1 {
		t.Fatalf("stats providers = %+v", stats.Providers)
	}
}

func TestNewQuoteHistoryStoreFromEnv(t *testing.T) {
	t.Setenv("SWAP_QUOTE_HISTORY_FILE", filepath.Join(t.TempDir(), "quote-history.jsonl"))
	t.Setenv("SWAP_QUOTE_HISTORY_MAX", "2")
	t.Setenv("SWAP_QUOTE_HISTORY_TTL_HOURS", "0")

	store := newQuoteHistoryStoreFromEnv()
	if store.Path() == "" {
		t.Fatal("expected file-backed quote history store")
	}
	base := time.Date(2026, 12, 1, 12, 0, 0, 0, time.UTC)
	for i, id := range []string{"a", "b", "c"} {
		err := store.Record(quotehistory.Snapshot{
			ID:          id,
			RecordedAt:  base.Add(time.Duration(i) * time.Minute),
			FromChainID: "eip155:1",
			ToChainID:   "eip155:1",
			FromToken:   models.TokenRef{Symbol: "ETH", Decimals: 18},
			ToToken:     models.TokenRef{Symbol: "USDC", Decimals: 6},
			AmountIn:    "1",
			Quotes:      []quotehistory.Observation{{Provider: "0x", Executable: true, AmountOut: "100"}},
		})
		if err != nil {
			t.Fatalf("record %s: %v", id, err)
		}
	}
	list := store.List(quotehistory.Filter{}, 0)
	if len(list) != 2 || list[0].ID != "c" || list[1].ID != "b" {
		t.Fatalf("env-configured store list = %+v", list)
	}
}
