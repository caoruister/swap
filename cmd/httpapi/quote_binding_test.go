package main

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/lfaoro/swap/internal/aggregator"
	"github.com/lfaoro/swap/internal/chains"
	"github.com/lfaoro/swap/internal/models"
	"github.com/lfaoro/swap/internal/tokens"
)

func resetQuoteCache(t *testing.T) {
	t.Helper()
	old := quoteCacheStore
	quoteCacheStore = newQuoteCache()
	t.Cleanup(func() { quoteCacheStore = old })
}

func bindTestQuote(t *testing.T, id, provider, minOut string) (chains.Chain, chains.Chain) {
	t.Helper()
	fromChain, ok := chains.Resolve("ethereum")
	if !ok {
		t.Fatal("resolve ethereum")
	}
	toChain, ok := chains.Resolve("arbitrum")
	if !ok {
		t.Fatal("resolve arbitrum")
	}
	fromToken, ok := tokens.Find(fromChain.ID, "ETH")
	if !ok {
		t.Fatal("find ETH")
	}
	toToken, ok := tokens.Find(toChain.ID, "USDC")
	if !ok {
		t.Fatal("find USDC on arbitrum")
	}
	quoteCacheStore.Store([]models.Quote{{
		ID:           id,
		Provider:     provider,
		ProviderType: "crosschain",
		Executable:   true,
		FromChainID:  fromChain.ID,
		ToChainID:    toChain.ID,
		FromToken:    tokenRef(fromToken),
		ToToken:      tokenRef(toToken),
		AmountIn:     "0.1",
		AmountOut:    "146",
		AmountOutMin: minOut,
	}})
	return fromChain, toChain
}

func TestSwapBuildQuoteBindingSuccessAndDrift(t *testing.T) {
	const bodyTemplate = `{
		"from_chain_id":"eip155:1",
		"to_chain_id":"eip155:42161",
		"from_token":"ETH",
		"to_token":"USDC",
		"amount":"0.1",
		"provider":"lifi",
		"quote_id":"Q-BIND",
		"sender":"` + validEvmSender + `",
		"recipient":"` + validEvmSender + `"
	}`

	t.Run("matching or better minimum passes", func(t *testing.T) {
		resetQuoteCache(t)
		bindTestQuote(t, "Q-BIND", "lifi", "145")
		withCrossChainAggregator(t, aggregator.NamedProvider{
			Name: "lifi",
			Provider: &stubSwapProvider{
				name: "lifi",
				response: models.SwapBuildResponse{
					AmountIn:     "0.1",
					AmountOut:    "146.5",
					AmountOutMin: "145.5",
				},
			},
		})
		w := httptest.NewRecorder()
		swapBuildHandler(w, httptest.NewRequest(http.MethodPost, "/v1/swap/build", strings.NewReader(bodyTemplate)))
		if w.Code != http.StatusOK {
			t.Fatalf("status=%d body=%s", w.Code, w.Body.String())
		}
	})

	t.Run("worse minimum is rejected", func(t *testing.T) {
		resetQuoteCache(t)
		bindTestQuote(t, "Q-BIND", "lifi", "150")
		withCrossChainAggregator(t, aggregator.NamedProvider{
			Name: "lifi",
			Provider: &stubSwapProvider{
				name: "lifi",
				response: models.SwapBuildResponse{
					AmountIn:     "0.1",
					AmountOut:    "146",
					AmountOutMin: "145",
				},
			},
		})
		w := httptest.NewRecorder()
		swapBuildHandler(w, httptest.NewRequest(http.MethodPost, "/v1/swap/build", strings.NewReader(bodyTemplate)))
		if w.Code != http.StatusConflict || !strings.Contains(w.Body.String(), "worse than the selected quote") {
			t.Fatalf("status=%d body=%s", w.Code, w.Body.String())
		}
	})

	t.Run("expected output meeting displayed minimum tolerates tiny min drift", func(t *testing.T) {
		resetQuoteCache(t)
		bindTestQuote(t, "Q-BIND", "lifi", "145")
		withCrossChainAggregator(t, aggregator.NamedProvider{
			Name: "lifi",
			Provider: &stubSwapProvider{
				name: "lifi",
				response: models.SwapBuildResponse{
					AmountIn:     "0.1",
					AmountOut:    "145.2",
					AmountOutMin: "144.9",
				},
			},
		})
		w := httptest.NewRecorder()
		swapBuildHandler(w, httptest.NewRequest(http.MethodPost, "/v1/swap/build", strings.NewReader(bodyTemplate)))
		if w.Code != http.StatusOK {
			t.Fatalf("status=%d body=%s", w.Code, w.Body.String())
		}
		var resp models.SwapBuildResponse
		if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
			t.Fatalf("decode: %v", err)
		}
		if resp.AmountOutMin != "144.9" {
			t.Fatalf("amount_out_min = %q, want re-quoted minimum", resp.AmountOutMin)
		}
		if joined := strings.Join(resp.Warnings, " "); !strings.Contains(joined, "quote drifted during build") {
			t.Fatalf("warnings = %v, want drift warning", resp.Warnings)
		}
	})

	t.Run("missing minimum on re-quote is rejected", func(t *testing.T) {
		resetQuoteCache(t)
		bindTestQuote(t, "Q-BIND", "lifi", "145")
		withCrossChainAggregator(t, aggregator.NamedProvider{
			Name: "lifi",
			Provider: &stubSwapProvider{
				name: "lifi",
				response: models.SwapBuildResponse{
					AmountIn:  "0.1",
					AmountOut: "146",
				},
			},
		})
		w := httptest.NewRecorder()
		swapBuildHandler(w, httptest.NewRequest(http.MethodPost, "/v1/swap/build", strings.NewReader(bodyTemplate)))
		if w.Code != http.StatusConflict || !strings.Contains(w.Body.String(), "minimum output") {
			t.Fatalf("status=%d body=%s", w.Code, w.Body.String())
		}
	})
}

func TestSwapBuildQuoteBindingValidation(t *testing.T) {
	baseBody := func(provider, quoteID string) string {
		return `{
			"from_chain_id":"eip155:1",
			"to_chain_id":"eip155:42161",
			"from_token":"ETH",
			"to_token":"USDC",
			"amount":"0.1",
			"provider":"` + provider + `",
			"quote_id":"` + quoteID + `",
			"sender":"` + validEvmSender + `",
			"recipient":"` + validEvmSender + `"
		}`
	}
	withCrossChainAggregator(t,
		aggregator.NamedProvider{Name: "lifi", Provider: &stubSwapProvider{name: "lifi"}},
		aggregator.NamedProvider{Name: "rango", Provider: &stubSwapProvider{name: "rango"}},
	)

	t.Run("unknown or expired quote", func(t *testing.T) {
		resetQuoteCache(t)
		w := httptest.NewRecorder()
		swapBuildHandler(w, httptest.NewRequest(http.MethodPost, "/v1/swap/build", strings.NewReader(baseBody("lifi", "Q-MISSING"))))
		if w.Code != http.StatusBadRequest || !strings.Contains(w.Body.String(), "quote_id") {
			t.Fatalf("status=%d body=%s", w.Code, w.Body.String())
		}
	})

	t.Run("expired quote is pruned", func(t *testing.T) {
		resetQuoteCache(t)
		expired := time.Now().Add(-time.Second)
		quoteCacheStore.Store([]models.Quote{{
			ID: "Q-EXPIRED", Provider: "lifi", ExpiresAt: &expired,
			FromChainID: "eip155:1", ToChainID: "eip155:42161",
		}})
		if _, ok := quoteCacheStore.Get("Q-EXPIRED"); ok {
			t.Fatal("expired quote should not be cached")
		}
	})

	t.Run("provider mismatch", func(t *testing.T) {
		resetQuoteCache(t)
		bindTestQuote(t, "Q-BIND", "lifi", "145")
		w := httptest.NewRecorder()
		swapBuildHandler(w, httptest.NewRequest(http.MethodPost, "/v1/swap/build", strings.NewReader(baseBody("rango", "Q-BIND"))))
		if w.Code != http.StatusBadRequest || !strings.Contains(w.Body.String(), "does not match") {
			t.Fatalf("status=%d body=%s", w.Code, w.Body.String())
		}
	})
}

type quoteOnlyProvider struct {
	name   string
	quotes []models.Quote
}

func (p quoteOnlyProvider) Name() string { return p.name }

func (p quoteOnlyProvider) GetQuotes(context.Context, models.QuoteRequest, chains.Chain, chains.Chain, tokens.Token, tokens.Token) ([]models.Quote, []string, error) {
	return p.quotes, nil, nil
}

func TestQuotesHandlerStoresQuotesForBuildBinding(t *testing.T) {
	resetQuoteCache(t)
	fromChain, _ := chains.Resolve("ethereum")
	toChain, _ := chains.Resolve("arbitrum")
	fromToken, _ := tokens.Find(fromChain.ID, "ETH")
	toToken, _ := tokens.Find(toChain.ID, "USDC")
	withCrossChainAggregator(t, aggregator.NamedProvider{
		Name: "lifi",
		Provider: quoteOnlyProvider{
			name: "lifi",
			quotes: []models.Quote{{
				ID:           "Q-STORED",
				Provider:     "lifi",
				ProviderType: "crosschain",
				Executable:   true,
				FromChainID:  fromChain.ID,
				ToChainID:    toChain.ID,
				FromToken:    tokenRef(fromToken),
				ToToken:      tokenRef(toToken),
				AmountIn:     "0.1",
				AmountOut:    "146",
				AmountOutMin: "145",
			}},
		},
	})
	body := `{
		"from_chain_id":"eip155:1",
		"to_chain_id":"eip155:42161",
		"from_token":"ETH",
		"to_token":"USDC",
		"amount":"0.1",
		"sender":"` + validEvmSender + `",
		"recipient":"` + validEvmSender + `"
	}`
	w := httptest.NewRecorder()
	quotesV2Handler(w, httptest.NewRequest(http.MethodPost, "/v1/quotes", strings.NewReader(body)))
	if w.Code != http.StatusOK {
		t.Fatalf("status=%d body=%s", w.Code, w.Body.String())
	}
	if _, ok := quoteCacheStore.Get("Q-STORED"); !ok {
		t.Fatal("expected quote handler to cache returned quotes")
	}
}

func TestQuoteCacheExpiry(t *testing.T) {
	now := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	cache := newQuoteCache()
	cache.now = func() time.Time { return now }
	cache.Store([]models.Quote{{ID: "Q1", Provider: "lifi"}})
	if _, ok := cache.Get("Q1"); !ok {
		t.Fatal("expected fresh quote")
	}
	now = now.Add(defaultQuoteCacheTTL + time.Second)
	if _, ok := cache.Get("Q1"); ok {
		t.Fatal("expected expired quote to be pruned")
	}
}
