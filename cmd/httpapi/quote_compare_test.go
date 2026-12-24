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

func TestQuoteCompareHandler(t *testing.T) {
	store := withQuoteHistoryStore(t)
	base := time.Date(2026, 12, 23, 12, 0, 0, 0, time.UTC)
	eth := models.TokenRef{ChainID: "eip155:1", Address: "native", Symbol: "ETH", Decimals: 18}
	usdc := models.TokenRef{ChainID: "eip155:1", Address: "0xA0b8", Symbol: "USDC", Decimals: 6}
	btc := models.TokenRef{ChainID: "bip122:000000000019d6689c085ae165831e93", Address: "native", Symbol: "BTC", Decimals: 8}
	usdt := models.TokenRef{ChainID: "tron:728126428", Address: "TR7N", Symbol: "USDT", Decimals: 6}
	record := func(at time.Time, fromChain, toChain string, from, to models.TokenRef, quotes ...quotehistory.Observation) {
		t.Helper()
		if err := store.Record(quotehistory.Snapshot{
			RecordedAt:  at,
			FromChainID: fromChain,
			ToChainID:   toChain,
			FromToken:   from,
			ToToken:     to,
			Quotes:      quotes,
		}); err != nil {
			t.Fatalf("record: %v", err)
		}
	}
	record(base, "eip155:1", "eip155:1", eth, usdc,
		quotehistory.Observation{Provider: "0x", Executable: true, AmountOut: "100", ETA: 30},
		quotehistory.Observation{Provider: "paraswap", Executable: true, AmountOut: "99", ETA: 60},
	)
	record(base.Add(time.Minute), "eip155:1", "eip155:1", eth, usdc,
		quotehistory.Observation{Provider: "0x", Executable: true, AmountOut: "102", ETA: 30},
		quotehistory.Observation{Provider: "paraswap", Executable: true, AmountOut: "100", ETA: 60},
	)
	record(base.Add(2*time.Minute), "bip122:000000000019d6689c085ae165831e93", "tron:728126428", btc, usdt,
		quotehistory.Observation{Provider: "lifi", Executable: true, AmountOut: "9800", ETA: 600},
	)

	req := httptest.NewRequest(http.MethodGet, "/v1/quotes/compare", nil)
	w := httptest.NewRecorder()
	quoteCompareHandler(w, req)
	if w.Code != http.StatusOK {
		t.Fatalf("status=%d body=%s", w.Code, w.Body.String())
	}
	var resp quoteCompareResponse
	if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if resp.Since != "" || len(resp.Pairs) != 2 {
		t.Fatalf("response = %+v", resp)
	}
	first := resp.Pairs[0]
	if first.FromToken != "ETH" || first.ToToken != "USDC" || first.Summary.Samples != 2 {
		t.Fatalf("first pair = %+v", first)
	}
	if first.FromChainName != "Ethereum" || first.ToChainName != "Ethereum" {
		t.Fatalf("first chain names = %+v", first)
	}
	if first.Summary.BestProvider != "0x" || len(first.Providers) != 2 || first.Providers[0].Wins != 2 {
		t.Fatalf("first stats = %+v", first)
	}
	second := resp.Pairs[1]
	if second.FromToken != "BTC" || second.ToToken != "USDT" || second.FromChainName != "Bitcoin" || second.ToChainName != "Tron" {
		t.Fatalf("second pair = %+v", second)
	}

	recent := httptest.NewRecorder()
	quoteCompareHandler(recent, httptest.NewRequest(http.MethodGet, "/v1/quotes/compare?since=2026-12-23T12:01:30Z", nil))
	if recent.Code != http.StatusOK {
		t.Fatalf("recent status=%d body=%s", recent.Code, recent.Body.String())
	}
	var recentResp quoteCompareResponse
	if err := json.Unmarshal(recent.Body.Bytes(), &recentResp); err != nil {
		t.Fatalf("decode recent: %v", err)
	}
	if recentResp.Since != "2026-12-23T12:01:30Z" || len(recentResp.Pairs) != 1 || recentResp.Pairs[0].FromToken != "BTC" {
		t.Fatalf("recent response = %+v", recentResp)
	}

	empty := httptest.NewRecorder()
	quoteCompareHandler(empty, httptest.NewRequest(http.MethodGet, "/v1/quotes/compare?from_chain_id=eip155:56", nil))
	if empty.Code != http.StatusOK {
		t.Fatalf("empty status=%d", empty.Code)
	}
	var emptyResp quoteCompareResponse
	if err := json.Unmarshal(empty.Body.Bytes(), &emptyResp); err != nil {
		t.Fatalf("decode empty: %v", err)
	}
	if emptyResp.Pairs == nil || len(emptyResp.Pairs) != 0 {
		t.Fatalf("empty pairs = %+v", emptyResp.Pairs)
	}

	for _, path := range []string{
		"/v1/quotes/compare?from_chain_id=unknown",
		"/v1/quotes/compare?since=yesterday",
		"/v1/quotes/compare?source=unknown",
	} {
		w := httptest.NewRecorder()
		quoteCompareHandler(w, httptest.NewRequest(http.MethodGet, path, nil))
		if w.Code != http.StatusBadRequest {
			t.Fatalf("%s status=%d want 400", path, w.Code)
		}
	}
	w = httptest.NewRecorder()
	quoteCompareHandler(w, httptest.NewRequest(http.MethodPost, "/v1/quotes/compare", nil))
	if w.Code != http.StatusMethodNotAllowed {
		t.Fatalf("POST status=%d want 405", w.Code)
	}
}
