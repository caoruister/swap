package aggregator

import (
	"context"
	"errors"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/lfaoro/swap/internal/chains"
	"github.com/lfaoro/swap/internal/models"
	"github.com/lfaoro/swap/internal/tokens"
)

var (
	cacheTestFromChain = chains.Chain{ID: "eip155:1", Name: "Ethereum"}
	cacheTestToChain   = chains.Chain{ID: "eip155:8453", Name: "Base"}
	cacheTestFromToken = tokens.Token{ChainID: "eip155:1", Symbol: "ETH", Address: tokens.NativeAddress, Decimals: 18}
	cacheTestToToken   = tokens.Token{ChainID: "eip155:8453", Symbol: "USDC", Address: "0x833589fCD6eDb6E08f4c7C32D4f71b54bdA02913", Decimals: 6}
)

func cacheTestRequest() models.QuoteRequest {
	return models.QuoteRequest{
		FromChainID: "eip155:1",
		ToChainID:   "eip155:8453",
		FromToken:   "ETH",
		ToToken:     "USDC",
		Amount:      "1",
		Slippage:    0.5,
	}
}

func TestCrossChainAggregatorQuoteCacheReusesFreshQuotes(t *testing.T) {
	var calls int32
	provider := fakeCrossChainProvider{
		name: "relay",
		fn: func(context.Context, models.QuoteRequest, chains.Chain, chains.Chain, tokens.Token, tokens.Token) ([]models.Quote, []string, error) {
			atomic.AddInt32(&calls, 1)
			return []models.Quote{{
				Provider:  "relay",
				AmountOut: "1.5",
				Route:     []models.RouteStep{{Type: "bridge", Provider: "Relay"}},
				Risk:      models.RiskAssessment{Level: "low", Flags: []string{"flag"}},
				TX:        []byte(`{"to":"0x1"}`),
				Warnings:  []string{"provider warning"},
			}}, []string{"aggregator warning"}, nil
		},
	}
	a := NewCrossChainAggregator(NamedProvider{Name: "relay", Provider: provider})
	a.SetQuoteCacheTTL(time.Minute)

	req := cacheTestRequest()
	first, warnings, err := a.GetQuotes(context.Background(), req, cacheTestFromChain, cacheTestToChain, cacheTestFromToken, cacheTestToToken)
	if err != nil {
		t.Fatalf("GetQuotes: %v", err)
	}
	first[0].AmountOut = "mutated"
	first[0].Route[0].Provider = "mutated"
	first[0].Risk.Flags[0] = "mutated"
	first[0].Warnings[0] = "mutated"
	first[0].TX[0] = '"'
	warnings[0] = "mutated"

	second, secondWarnings, err := a.GetQuotes(context.Background(), req, cacheTestFromChain, cacheTestToChain, cacheTestFromToken, cacheTestToToken)
	if err != nil {
		t.Fatalf("GetQuotes (cached): %v", err)
	}
	if got := atomic.LoadInt32(&calls); got != 1 {
		t.Fatalf("provider calls = %d, want 1", got)
	}
	if second[0].AmountOut != "1.5" || second[0].Route[0].Provider != "Relay" ||
		second[0].Risk.Flags[0] != "flag" || second[0].Warnings[0] != "provider warning" ||
		string(second[0].TX) != `{"to":"0x1"}` {
		t.Fatalf("cached quote was mutated through previous result: %+v", second[0])
	}
	if len(secondWarnings) != 1 || secondWarnings[0] != "aggregator warning" {
		t.Fatalf("warnings = %v, want original warning", secondWarnings)
	}

	req.Amount = "2"
	if _, _, err := a.GetQuotes(context.Background(), req, cacheTestFromChain, cacheTestToChain, cacheTestFromToken, cacheTestToToken); err != nil {
		t.Fatalf("GetQuotes (different amount): %v", err)
	}
	if got := atomic.LoadInt32(&calls); got != 2 {
		t.Fatalf("provider calls = %d, want 2 for a different amount", got)
	}

	req.Amount = "1"
	req.Sender = "0xabc"
	if _, _, err := a.GetQuotes(context.Background(), req, cacheTestFromChain, cacheTestToChain, cacheTestFromToken, cacheTestToToken); err != nil {
		t.Fatalf("GetQuotes (different sender): %v", err)
	}
	if got := atomic.LoadInt32(&calls); got != 3 {
		t.Fatalf("provider calls = %d, want 3 for a different sender", got)
	}
}

func TestCrossChainAggregatorQuoteCacheExpires(t *testing.T) {
	start := time.Now()
	now := start
	var calls int32
	provider := fakeCrossChainProvider{
		name: "relay",
		fn: func(context.Context, models.QuoteRequest, chains.Chain, chains.Chain, tokens.Token, tokens.Token) ([]models.Quote, []string, error) {
			atomic.AddInt32(&calls, 1)
			return []models.Quote{{Provider: "relay", AmountOut: "1.5"}}, nil, nil
		},
	}
	a := NewCrossChainAggregator(NamedProvider{Name: "relay", Provider: provider})
	a.SetQuoteCacheTTL(10 * time.Second)
	a.cache.now = func() time.Time { return now }

	req := cacheTestRequest()
	call := func() {
		if _, _, err := a.GetQuotes(context.Background(), req, cacheTestFromChain, cacheTestToChain, cacheTestFromToken, cacheTestToToken); err != nil {
			t.Fatalf("GetQuotes: %v", err)
		}
	}
	call()
	now = start.Add(9 * time.Second)
	call()
	if got := atomic.LoadInt32(&calls); got != 1 {
		t.Fatalf("provider calls = %d, want 1 inside TTL", got)
	}
	now = start.Add(11 * time.Second)
	call()
	if got := atomic.LoadInt32(&calls); got != 2 {
		t.Fatalf("provider calls = %d, want 2 after TTL", got)
	}
}

func TestCrossChainAggregatorQuoteCacheRespectsQuoteExpiry(t *testing.T) {
	start := time.Now()
	now := start
	var calls int32
	expires := start.Add(8 * time.Second)
	provider := fakeCrossChainProvider{
		name: "relay",
		fn: func(context.Context, models.QuoteRequest, chains.Chain, chains.Chain, tokens.Token, tokens.Token) ([]models.Quote, []string, error) {
			atomic.AddInt32(&calls, 1)
			quoteExpires := expires
			return []models.Quote{{Provider: "relay", AmountOut: "1.5", ExpiresAt: &quoteExpires}}, nil, nil
		},
	}
	a := NewCrossChainAggregator(NamedProvider{Name: "relay", Provider: provider})
	a.SetQuoteCacheTTL(time.Minute)
	a.cache.now = func() time.Time { return now }

	req := cacheTestRequest()
	call := func() {
		if _, _, err := a.GetQuotes(context.Background(), req, cacheTestFromChain, cacheTestToChain, cacheTestFromToken, cacheTestToToken); err != nil {
			t.Fatalf("GetQuotes: %v", err)
		}
	}
	call()
	now = start.Add(2 * time.Second)
	call()
	if got := atomic.LoadInt32(&calls); got != 1 {
		t.Fatalf("provider calls = %d, want 1 before quote expiry margin", got)
	}
	now = start.Add(4 * time.Second)
	call()
	if got := atomic.LoadInt32(&calls); got != 2 {
		t.Fatalf("provider calls = %d, want 2 after quote expiry margin", got)
	}
}

func TestCrossChainAggregatorQuoteCacheDoesNotCacheErrors(t *testing.T) {
	var calls int32
	provider := fakeCrossChainProvider{
		name: "relay",
		fn: func(context.Context, models.QuoteRequest, chains.Chain, chains.Chain, tokens.Token, tokens.Token) ([]models.Quote, []string, error) {
			if atomic.AddInt32(&calls, 1) == 1 {
				return nil, []string{"relay: rate limited (status 429)"}, errors.New("relay: rate limited (status 429)")
			}
			return []models.Quote{{Provider: "relay", AmountOut: "1.5"}}, nil, nil
		},
	}
	a := NewCrossChainAggregator(NamedProvider{Name: "relay", Provider: provider})
	a.SetQuoteCacheTTL(time.Minute)

	req := cacheTestRequest()
	if _, _, err := a.GetQuotes(context.Background(), req, cacheTestFromChain, cacheTestToChain, cacheTestFromToken, cacheTestToToken); err == nil {
		t.Fatal("expected failure from first provider call")
	}
	quotes, _, err := a.GetQuotes(context.Background(), req, cacheTestFromChain, cacheTestToChain, cacheTestFromToken, cacheTestToToken)
	if err != nil {
		t.Fatalf("GetQuotes after failure: %v", err)
	}
	if len(quotes) != 1 || quotes[0].AmountOut != "1.5" {
		t.Fatalf("quotes = %+v, want recovered quote", quotes)
	}
	if got := atomic.LoadInt32(&calls); got != 2 {
		t.Fatalf("provider calls = %d, want 2", got)
	}
}

func TestCrossChainAggregatorQuoteCacheCoalescesConcurrentCalls(t *testing.T) {
	var calls int32
	started := make(chan struct{})
	release := make(chan struct{})
	provider := fakeCrossChainProvider{
		name: "relay",
		fn: func(context.Context, models.QuoteRequest, chains.Chain, chains.Chain, tokens.Token, tokens.Token) ([]models.Quote, []string, error) {
			atomic.AddInt32(&calls, 1)
			close(started)
			<-release
			return []models.Quote{{Provider: "relay", AmountOut: "1.5"}}, nil, nil
		},
	}
	a := NewCrossChainAggregator(NamedProvider{Name: "relay", Provider: provider})
	a.SetQuoteCacheTTL(time.Minute)

	const callers = 5
	var wg sync.WaitGroup
	results := make([][]models.Quote, callers)
	errs := make([]error, callers)
	for i := 0; i < callers; i++ {
		wg.Add(1)
		go func(idx int) {
			defer wg.Done()
			results[idx], _, errs[idx] = a.GetQuotes(context.Background(), cacheTestRequest(), cacheTestFromChain, cacheTestToChain, cacheTestFromToken, cacheTestToToken)
		}(i)
	}
	<-started
	time.Sleep(50 * time.Millisecond)
	close(release)
	wg.Wait()

	for i := 0; i < callers; i++ {
		if errs[i] != nil {
			t.Fatalf("caller %d error: %v", i, errs[i])
		}
		if len(results[i]) != 1 || results[i][0].AmountOut != "1.5" {
			t.Fatalf("caller %d quotes = %+v", i, results[i])
		}
	}
	if got := atomic.LoadInt32(&calls); got != 1 {
		t.Fatalf("provider calls = %d, want 1 coalesced call", got)
	}
}

func TestCrossChainAggregatorQuoteCacheDisabledByDefault(t *testing.T) {
	var calls int32
	provider := fakeCrossChainProvider{
		name: "relay",
		fn: func(context.Context, models.QuoteRequest, chains.Chain, chains.Chain, tokens.Token, tokens.Token) ([]models.Quote, []string, error) {
			atomic.AddInt32(&calls, 1)
			return []models.Quote{{Provider: "relay", AmountOut: "1.5"}}, nil, nil
		},
	}
	a := NewCrossChainAggregator(NamedProvider{Name: "relay", Provider: provider})
	for i := 0; i < 2; i++ {
		if _, _, err := a.GetQuotes(context.Background(), cacheTestRequest(), cacheTestFromChain, cacheTestToChain, cacheTestFromToken, cacheTestToToken); err != nil {
			t.Fatalf("GetQuotes: %v", err)
		}
	}
	if got := atomic.LoadInt32(&calls); got != 2 {
		t.Fatalf("provider calls = %d, want 2 without cache", got)
	}
}
