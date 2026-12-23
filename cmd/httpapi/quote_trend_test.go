package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/lfaoro/swap/internal/models"
	"github.com/lfaoro/swap/internal/quotehistory"
)

func TestQuoteTrendHandler(t *testing.T) {
	store := withQuoteHistoryStore(t)
	now := time.Now().UTC().Truncate(time.Hour)
	token := models.TokenRef{ChainID: "eip155:1", Address: "native", Symbol: "ETH", Decimals: 18}
	usdc := models.TokenRef{ChainID: "solana:5eykt4UsFv8P8NJdTREpY1vzqKqZKvdp", Address: "EPjFWdd5AufqSSqeM2qN1xzybapC8G4wEGGkZwyTDt1v", Symbol: "USDC", Decimals: 6}
	record := func(at time.Time, lifi, bungee string) {
		t.Helper()
		if err := store.Record(quotehistory.Snapshot{
			RecordedAt:  at,
			FromChainID: "eip155:1",
			ToChainID:   "solana:5eykt4UsFv8P8NJdTREpY1vzqKqZKvdp",
			FromToken:   token,
			ToToken:     usdc,
			Quotes: []quotehistory.Observation{
				{Provider: "lifi", Executable: true, AmountOut: lifi},
				{Provider: "bungee", Executable: true, AmountOut: bungee},
			},
		}); err != nil {
			t.Fatalf("record: %v", err)
		}
	}
	record(now.Add(-90*time.Minute), "100", "99")
	record(now.Add(-30*time.Minute), "102", "101")

	req := httptest.NewRequest(http.MethodGet, "/v1/quotes/trend?from_chain_id=eip155:1&to_chain_id=solana&from_token=ETH&to_token=USDC&bucket=1h", nil)
	w := httptest.NewRecorder()
	quoteTrendHandler(w, req)
	if w.Code != http.StatusOK {
		t.Fatalf("status=%d body=%s", w.Code, w.Body.String())
	}
	var resp quoteTrendResponse
	if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if resp.FromChainID != "eip155:1" || resp.ToChainID != "solana:5eykt4UsFv8P8NJdTREpY1vzqKqZKvdp" || resp.FromToken != "ETH" || resp.ToToken != "USDC" {
		t.Fatalf("response context = %+v", resp)
	}
	if resp.BucketSeconds != 3600 || resp.Samples != 2 || len(resp.Points) != 2 {
		t.Fatalf("trend = %+v", resp.Trend)
	}
	first := resp.Points[0]
	if first.HighestAmountOut != "100" || first.LowestAmountOut != "99" || first.AverageAmountOut != "99.5" {
		t.Fatalf("first point = %+v", first)
	}
	second := resp.Points[1]
	if second.HighestAmountOut != "102" || second.BestProvider == "" {
		t.Fatalf("second point = %+v", second)
	}

	// Auto bucket and filtered queries.
	req = httptest.NewRequest(http.MethodGet, "/v1/quotes/trend?from_chain_id=ethereum&to_chain_id=solana&from_token=ETH&to_token=USDC", nil)
	w = httptest.NewRecorder()
	quoteTrendHandler(w, req)
	if w.Code != http.StatusOK {
		t.Fatalf("auto status=%d body=%s", w.Code, w.Body.String())
	}
	var auto quoteTrendResponse
	if err := json.Unmarshal(w.Body.Bytes(), &auto); err != nil {
		t.Fatalf("decode auto: %v", err)
	}
	if auto.BucketSeconds != 60 || auto.Samples != 2 {
		t.Fatalf("auto trend = %+v", auto.Trend)
	}

	empty := httptest.NewRecorder()
	quoteTrendHandler(empty, httptest.NewRequest(http.MethodGet, "/v1/quotes/trend?from_chain_id=eip155:42161", nil))
	if empty.Code != http.StatusOK {
		t.Fatalf("empty status=%d", empty.Code)
	}
	var emptyResp quoteTrendResponse
	if err := json.Unmarshal(empty.Body.Bytes(), &emptyResp); err != nil {
		t.Fatalf("decode empty: %v", err)
	}
	if emptyResp.Samples != 0 || emptyResp.Points == nil {
		t.Fatalf("empty trend = %+v", emptyResp.Trend)
	}

	for _, path := range []string{
		"/v1/quotes/trend?bucket=2w",
		"/v1/quotes/trend?from_chain_id=unknown",
		"/v1/quotes/trend?since=yesterday",
	} {
		w := httptest.NewRecorder()
		quoteTrendHandler(w, httptest.NewRequest(http.MethodGet, path, nil))
		if w.Code != http.StatusBadRequest {
			t.Fatalf("%s status=%d want 400", path, w.Code)
		}
	}
	w = httptest.NewRecorder()
	quoteTrendHandler(w, httptest.NewRequest(http.MethodPost, "/v1/quotes/trend", nil))
	if w.Code != http.StatusMethodNotAllowed {
		t.Fatalf("POST status=%d want 405", w.Code)
	}
}
