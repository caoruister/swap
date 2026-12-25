package aggregator

import (
	"context"
	"errors"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/lfaoro/swap/internal/chains"
	"github.com/lfaoro/swap/internal/models"
	"github.com/lfaoro/swap/internal/tokens"
)

func TestCrossChainAggregatorPausesProviderAfterRateLimit(t *testing.T) {
	start := time.Now()
	now := start
	var bungeeCalls int32
	var limited atomic.Bool
	limited.Store(true)
	bungee := fakeCrossChainProvider{
		name: "bungee",
		fn: func(context.Context, models.QuoteRequest, chains.Chain, chains.Chain, tokens.Token, tokens.Token) ([]models.Quote, []string, error) {
			atomic.AddInt32(&bungeeCalls, 1)
			if limited.Load() {
				return nil, nil, models.RateLimited(errors.New("bungee: rate limited (status 429): Error 1015: You are being rate limited"))
			}
			return []models.Quote{{Provider: "bungee", AmountOut: "2"}}, nil, nil
		},
	}
	lifi := fakeCrossChainProvider{
		name: "lifi",
		fn: func(context.Context, models.QuoteRequest, chains.Chain, chains.Chain, tokens.Token, tokens.Token) ([]models.Quote, []string, error) {
			return []models.Quote{{Provider: "lifi", AmountOut: "1"}}, nil, nil
		},
	}
	a := NewCrossChainAggregator(
		NamedProvider{Name: "bungee", Provider: bungee},
		NamedProvider{Name: "lifi", Provider: lifi},
	)
	a.SetProviderRateLimitCooldown(30 * time.Second)
	a.backoff.now = func() time.Time { return now }

	call := func() ([]models.Quote, []string) {
		t.Helper()
		quotes, warnings, err := a.GetQuotes(context.Background(), cacheTestRequest(), cacheTestFromChain, cacheTestToChain, cacheTestFromToken, cacheTestToToken)
		if err != nil {
			t.Fatalf("GetQuotes: %v", err)
		}
		return quotes, warnings
	}

	quotes, warnings := call()
	if len(quotes) != 1 || quotes[0].Provider != "lifi" {
		t.Fatalf("quotes = %+v, want only lifi", quotes)
	}
	if got := atomic.LoadInt32(&bungeeCalls); got != 1 {
		t.Fatalf("bungee calls = %d, want 1", got)
	}
	if !containsWarning(warnings, "rate limited") {
		t.Fatalf("warnings = %v, want rate limit notice", warnings)
	}

	now = start.Add(10 * time.Second)
	quotes, warnings = call()
	if len(quotes) != 1 || quotes[0].Provider != "lifi" {
		t.Fatalf("quotes = %+v, want only lifi during cooldown", quotes)
	}
	if got := atomic.LoadInt32(&bungeeCalls); got != 1 {
		t.Fatalf("bungee calls = %d, want 1 while paused", got)
	}
	if !containsWarning(warnings, "paused after upstream rate limit") {
		t.Fatalf("warnings = %v, want cooldown notice", warnings)
	}

	now = start.Add(31 * time.Second)
	limited.Store(false)
	quotes, warnings = call()
	if got := atomic.LoadInt32(&bungeeCalls); got != 2 {
		t.Fatalf("bungee calls = %d, want 2 after cooldown", got)
	}
	if len(quotes) != 2 {
		t.Fatalf("quotes = %+v, want bungee and lifi after cooldown", quotes)
	}
	if containsWarning(warnings, "paused after upstream rate limit") {
		t.Fatalf("warnings = %v, want no cooldown notice after cooldown", warnings)
	}
}

func TestCrossChainAggregatorRateLimitCooldownDisabledByDefault(t *testing.T) {
	var calls int32
	limited := fakeCrossChainProvider{
		name: "bungee",
		fn: func(context.Context, models.QuoteRequest, chains.Chain, chains.Chain, tokens.Token, tokens.Token) ([]models.Quote, []string, error) {
			atomic.AddInt32(&calls, 1)
			return nil, nil, models.RateLimited(errors.New("bungee: rate limited (status 429)"))
		},
	}
	ok := fakeCrossChainProvider{
		name: "lifi",
		fn: func(context.Context, models.QuoteRequest, chains.Chain, chains.Chain, tokens.Token, tokens.Token) ([]models.Quote, []string, error) {
			return []models.Quote{{Provider: "lifi", AmountOut: "1"}}, nil, nil
		},
	}
	a := NewCrossChainAggregator(
		NamedProvider{Name: "bungee", Provider: limited},
		NamedProvider{Name: "lifi", Provider: ok},
	)
	for i := 0; i < 2; i++ {
		if _, _, err := a.GetQuotes(context.Background(), cacheTestRequest(), cacheTestFromChain, cacheTestToChain, cacheTestFromToken, cacheTestToToken); err != nil {
			t.Fatalf("GetQuotes: %v", err)
		}
	}
	if got := atomic.LoadInt32(&calls); got != 2 {
		t.Fatalf("bungee calls = %d, want 2 without a cooldown", got)
	}
}

func containsWarning(warnings []string, substring string) bool {
	for _, warning := range warnings {
		if strings.Contains(warning, substring) {
			return true
		}
	}
	return false
}
