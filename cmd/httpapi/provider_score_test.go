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
	"github.com/lfaoro/swap/internal/directswap"
	"github.com/lfaoro/swap/internal/metrics"
	"github.com/lfaoro/swap/internal/models"
	"github.com/lfaoro/swap/internal/providers/dex/jupiter"
	"github.com/lfaoro/swap/internal/providerscore"
	"github.com/lfaoro/swap/internal/quotehistory"
	"github.com/lfaoro/swap/internal/tracking"
)

func withProviderBlocklist(t *testing.T, names ...string) {
	t.Helper()
	previous := providerBlocklist
	next := map[string]struct{}{}
	for _, name := range names {
		if key := strings.ToLower(strings.TrimSpace(name)); key != "" {
			next[key] = struct{}{}
		}
	}
	providerBlocklist = next
	t.Cleanup(func() { providerBlocklist = previous })
}

func withTrackingRecords(t *testing.T, records ...models.SwapRecord) {
	t.Helper()
	store, err := tracking.NewStore("")
	if err != nil {
		t.Fatalf("new tracking store: %v", err)
	}
	for _, rec := range records {
		if err := store.Upsert(rec); err != nil {
			t.Fatalf("upsert tracking record %s: %v", rec.ID, err)
		}
	}
	previous := trackingService
	trackingService = tracking.NewService(nil, store)
	t.Cleanup(func() { trackingService = previous })
}

func seedQuoteHistory(t *testing.T, store *quotehistory.Store, provider string, count int, risky bool) {
	t.Helper()
	base := time.Now().UTC()
	for i := 0; i < count; i++ {
		riskLevel := "low"
		if risky {
			riskLevel = "high"
		}
		snapshot := quotehistory.Snapshot{
			RecordedAt:  base.Add(time.Duration(i) * time.Second),
			FromChainID: "eip155:1",
			ToChainID:   "eip155:1",
			FromToken:   models.TokenRef{Symbol: "ETH", Decimals: 18},
			ToToken:     models.TokenRef{Symbol: "USDC", Decimals: 6},
			AmountIn:    "1",
			Quotes: []quotehistory.Observation{{
				Provider:   provider,
				Executable: true,
				AmountOut:  "100",
				ETA:        60,
				RiskLevel:  riskLevel,
			}},
		}
		if err := store.Record(snapshot); err != nil {
			t.Fatalf("record snapshot: %v", err)
		}
	}
}

func TestProviderScoreIncludesDirectProviders(t *testing.T) {
	store := withQuoteHistoryStore(t)
	oldMetrics := appMetrics
	appMetrics = metrics.New()
	t.Cleanup(func() { appMetrics = oldMetrics })
	orderStore := withDirectRegistry(t,
		newDirectQuoteProvider("sideshift", "9840", 600),
		newDirectQuoteProvider("changenow", "9842", 600),
	)

	base := time.Now().UTC().Add(-10 * time.Minute)
	for i := 0; i < 5; i++ {
		if err := store.Record(quotehistory.NewSnapshot(quotehistory.Snapshot{
			RecordedAt:  base.Add(time.Duration(i) * time.Second),
			Source:      quotehistory.SourceDirect,
			FromChainID: "bip122:000000000019d6689c085ae165831e93",
			ToChainID:   "tron:728126428",
			FromToken:   models.TokenRef{Symbol: "BTC", Decimals: 8},
			ToToken:     models.TokenRef{Symbol: "USDT", Decimals: 6},
			Quotes: []quotehistory.Observation{{
				Provider:   "changenow",
				Executable: true,
				AmountOut:  "9842",
				ETA:        600,
				RiskLevel:  "low",
			}},
		})); err != nil {
			t.Fatalf("record direct snapshot: %v", err)
		}
	}
	for i := 0; i < 3; i++ {
		if _, err := orderStore.Create(directswap.Order{
			Provider:        "changenow",
			Status:          directswap.StatusCompleted,
			FromChainID:     "bip122:000000000019d6689c085ae165831e93",
			ToChainID:       "tron:728126428",
			QuotedAmountOut: "9842",
			AmountOut:       "9835",
			CreatedAt:       base,
		}); err != nil {
			t.Fatalf("create completed order: %v", err)
		}
	}
	if _, err := orderStore.Create(directswap.Order{
		Provider:    "changenow",
		Status:      directswap.StatusRefunded,
		FromChainID: "bip122:000000000019d6689c085ae165831e93",
		ToChainID:   "tron:728126428",
		CreatedAt:   base,
	}); err != nil {
		t.Fatalf("create refunded order: %v", err)
	}
	for i := 0; i < 10; i++ {
		appMetrics.ObserveProvider("changenow", "quote", time.Millisecond, nil)
	}

	w := httptest.NewRecorder()
	providerScoreHandler(w, httptest.NewRequest(http.MethodGet, "/v1/providers/score", nil))
	if w.Code != http.StatusOK {
		t.Fatalf("status=%d body=%s", w.Code, w.Body.String())
	}
	var resp providerScoreResponse
	if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
		t.Fatalf("decode: %v", err)
	}
	byName := map[string]providerscore.ProviderScore{}
	for _, item := range resp.Providers {
		byName[item.Provider] = item
	}
	changenow, ok := byName["changenow"]
	if !ok {
		t.Fatalf("missing changenow score: %+v", resp.Providers)
	}
	if changenow.Kind != "direct" || changenow.QuoteSamples != 5 || changenow.TrackedSwaps != 4 || changenow.CompletedSwaps != 3 || changenow.FailedSwaps != 1 {
		t.Fatalf("changenow score = %+v", changenow)
	}
	if !changenow.Rated || changenow.Score <= 80 {
		t.Fatalf("expected rated direct provider score, got %+v", changenow)
	}
	sideshift, ok := byName["sideshift"]
	if !ok || sideshift.Kind != "direct" || sideshift.Rated {
		t.Fatalf("sideshift score = %+v (ok=%v)", sideshift, ok)
	}
}

func TestProviderScoreHandler(t *testing.T) {
	store := withQuoteHistoryStore(t)
	oldMetrics := appMetrics
	appMetrics = metrics.New()
	t.Cleanup(func() { appMetrics = oldMetrics })
	withCrossChainAggregator(t,
		aggregator.NamedProvider{Name: "lifi", Provider: &stubSwapProvider{name: "lifi"}},
	)
	withJupiterProvider(t, jupiter.New(jupiter.Config{BaseURL: "http://127.0.0.1:1"}))
	withProviderBlocklist(t, "bungee")

	seedQuoteHistory(t, store, "lifi", 5, false)

	created := time.Now().UTC().Add(-10 * time.Minute)
	records := make([]models.SwapRecord, 0, 5)
	for i := 0; i < 4; i++ {
		records = append(records, models.SwapRecord{
			SwapStatusResponse: models.SwapStatusResponse{
				ID:       "done-" + strconv.Itoa(i),
				Provider: "lifi",
				Status:   models.SwapStatusDone,
				Sending:  &models.TransactionStatus{Timestamp: 1000},
				Receiving: &models.TransactionStatus{
					Timestamp: 1300,
					Amount:    "99.9",
				},
				Output:    &models.OutputStatus{Amount: "99.9"},
				UpdatedAt: created.Add(5 * time.Minute),
			},
			AmountOut: "100",
			CreatedAt: created,
		})
	}
	records = append(records, models.SwapRecord{
		SwapStatusResponse: models.SwapStatusResponse{
			ID:        "failed-1",
			Provider:  "lifi",
			Status:    models.SwapStatusFailed,
			Substatus: "refunded",
		},
		CreatedAt: created,
	})
	withTrackingRecords(t, records...)

	for i := 0; i < 10; i++ {
		appMetrics.ObserveProvider("lifi", "quote", time.Millisecond, nil)
	}

	w := httptest.NewRecorder()
	providerScoreHandler(w, httptest.NewRequest(http.MethodGet, "/v1/providers/score", nil))
	if w.Code != http.StatusOK {
		t.Fatalf("status=%d body=%s", w.Code, w.Body.String())
	}
	var resp providerScoreResponse
	if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if len(resp.Providers) < 3 {
		t.Fatalf("providers = %+v", resp.Providers)
	}
	byName := map[string]providerscore.ProviderScore{}
	for _, item := range resp.Providers {
		byName[item.Provider] = item
	}
	lifi, ok := byName["lifi"]
	if !ok {
		t.Fatalf("missing lifi score: %+v", resp.Providers)
	}
	if !lifi.Rated || lifi.Rating != "A" || lifi.Kind != "crosschain" || lifi.Status != providerscore.StatusActive {
		t.Fatalf("lifi score = %+v", lifi)
	}
	if lifi.QuoteSamples != 5 || lifi.TrackedSwaps != 5 || lifi.CompletedSwaps != 4 || lifi.FailedSwaps != 1 {
		t.Fatalf("lifi samples = %+v", lifi)
	}
	if lifi.Score <= 90 {
		t.Fatalf("lifi score %.2f should be A grade", lifi.Score)
	}

	bungee, ok := byName["bungee"]
	if !ok {
		t.Fatalf("missing blocklisted bungee score: %+v", resp.Providers)
	}
	if bungee.Status != providerscore.StatusDisabled || bungee.Rating != providerscore.RatingDisabled || bungee.Rated {
		t.Fatalf("bungee score = %+v", bungee)
	}

	jup, ok := byName["jupiter"]
	if !ok {
		t.Fatalf("missing jupiter score: %+v", resp.Providers)
	}
	if jup.Kind != "same_chain" || jup.Rated {
		t.Fatalf("jupiter score = %+v", jup)
	}
	// Disabled providers sort after active ones.
	if resp.Providers[len(resp.Providers)-1].Provider != "bungee" {
		t.Fatalf("disabled provider should sort last: %+v", resp.Providers)
	}
	if resp.Weights.TransactionSuccess != 0.25 || resp.MinimumSamples.RatedCoveragePct != 60 {
		t.Fatalf("weights/minimums = %+v / %+v", resp.Weights, resp.MinimumSamples)
	}
	if resp.GeneratedAt.IsZero() {
		t.Fatal("GeneratedAt should be set")
	}

	w = httptest.NewRecorder()
	providerScoreHandler(w, httptest.NewRequest(http.MethodPost, "/v1/providers/score", nil))
	if w.Code != http.StatusMethodNotAllowed {
		t.Fatalf("POST status=%d want 405", w.Code)
	}
}

func TestProviderBlocklistSkipsProvidersAndFiltersQuotes(t *testing.T) {
	withProviderBlocklist(t, "lifi", "jupiter")
	t.Setenv("SWAP_CROSSCHAIN_PROVIDERS", "lifi,rango")
	t.Setenv("SWAP_DEX_PROVIDERS", "")
	t.Setenv("SWAP_JUPITER_BASE_URL", "")

	agg := newCrossChainAggregatorFromEnv()
	names := agg.Providers()
	if len(names) != 1 || names[0] != "rango" {
		t.Fatalf("blocklisted lifi should be skipped; providers = %v", names)
	}
	if provider := newJupiterProviderFromEnv(); provider != nil {
		t.Fatalf("blocklisted jupiter should be skipped, got %T", provider)
	}

	quotes := []models.Quote{
		{ID: "q1", Provider: "lifi", Executable: true, AmountOut: "100"},
		{ID: "q2", Provider: "rango", Executable: true, AmountOut: "90"},
	}
	filtered, warnings := filterBlockedQuotes(quotes)
	if len(filtered) != 1 || filtered[0].Provider != "rango" {
		t.Fatalf("filtered = %+v", filtered)
	}
	if len(warnings) != 1 || !strings.Contains(warnings[0], "lifi is disabled") {
		t.Fatalf("warnings = %v", warnings)
	}
	if names := blockedProviderNames(); len(names) != 2 || names[0] != "jupiter" || names[1] != "lifi" {
		t.Fatalf("blocked names = %v", names)
	}
}

func TestParseProviderBlocklist(t *testing.T) {
	got := parseProviderBlocklist(" LIFI, bungee;;rango\n")
	if len(got) != 3 {
		t.Fatalf("parsed = %v", got)
	}
	for _, want := range []string{"lifi", "bungee", "rango"} {
		if _, ok := got[want]; !ok {
			t.Errorf("missing %q in %v", want, got)
		}
	}
	if len(parseProviderBlocklist("  ")) != 0 {
		t.Fatal("blank blocklist should be empty")
	}
}
