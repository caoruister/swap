// Package aggregator combines quotes from multiple providers.
package aggregator

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"sync"
	"time"

	"github.com/lfaoro/swap/internal/chains"
	"github.com/lfaoro/swap/internal/models"
	"github.com/lfaoro/swap/internal/tokens"
)

// ProviderObserver records provider call outcomes and latency.
type ProviderObserver func(provider, operation string, duration time.Duration, err error)

// CrossChainProvider quotes transfers between different chains.
type CrossChainProvider interface {
	Name() string
	GetQuotes(ctx context.Context, req models.QuoteRequest, fromChain chains.Chain, toChain chains.Chain, fromToken tokens.Token, toToken tokens.Token) ([]models.Quote, []string, error)
}

// SwapBuilder is implemented by providers that can build unsigned wallet
// transactions for a quote.
type SwapBuilder interface {
	BuildSwap(ctx context.Context, req models.SwapBuildRequest, fromChain chains.Chain, toChain chains.Chain, fromToken tokens.Token, toToken tokens.Token) (models.SwapBuildResponse, []string, error)
}

// StatusProvider is implemented by providers that can report cross-chain
// transfer status.
type StatusProvider interface {
	GetStatus(ctx context.Context, req models.SwapStatusRequest) (models.SwapStatusResponse, error)
}

// SameChainQuoter is implemented by providers that also aggregate same-chain
// swaps (for example LI.FI's DEX routes).
type SameChainQuoter interface {
	QuotesSameChain() bool
}

// SameChainOnlyQuoter is implemented by providers that only serve same-chain
// swaps (for example OKX's DEX aggregator). Cross-chain fan-out skips them.
type SameChainOnlyQuoter interface {
	SameChainOnly() bool
}

func providerQuotesSameChain(np NamedProvider) bool {
	if np.Provider == nil {
		return false
	}
	q, ok := np.Provider.(SameChainQuoter)
	return ok && q.QuotesSameChain()
}

func providerSameChainOnly(np NamedProvider) bool {
	if np.Provider == nil {
		return false
	}
	q, ok := np.Provider.(SameChainOnlyQuoter)
	return ok && q.SameChainOnly()
}

// NamedProvider binds a provider to a stable name used in warnings and logs.
type NamedProvider struct {
	Name     string
	Provider CrossChainProvider
}

// CrossChainAggregator fans out a request to all configured cross-chain
// providers concurrently and tolerates partial failures.
type CrossChainAggregator struct {
	providers []NamedProvider
	observer  ProviderObserver
	cache     *quoteCache
	backoff   *providerBackoff
}

// SetObserver configures the callback used to record provider calls.
func (a *CrossChainAggregator) SetObserver(observer ProviderObserver) {
	if a != nil {
		a.observer = observer
	}
}

// SetQuoteCacheTTL enables a short-lived per-provider quote cache. A ttl of
// zero or less disables caching.
func (a *CrossChainAggregator) SetQuoteCacheTTL(ttl time.Duration) {
	if a == nil {
		return
	}
	if ttl <= 0 {
		a.cache = nil
		return
	}
	a.cache = newQuoteCache(ttl, defaultQuoteCacheEntries)
}

// SetProviderRateLimitCooldown pauses a provider for the given duration after
// it answers with an upstream rate limit (HTTP 429). Zero or less disables the
// pause.
func (a *CrossChainAggregator) SetProviderRateLimitCooldown(cooldown time.Duration) {
	if a == nil {
		return
	}
	if cooldown <= 0 {
		a.backoff = nil
		return
	}
	a.backoff = newProviderBackoff(cooldown)
}

// NewCrossChainAggregator returns an aggregator for the given providers.
func NewCrossChainAggregator(providers ...NamedProvider) *CrossChainAggregator {
	out := make([]NamedProvider, len(providers))
	copy(out, providers)
	return &CrossChainAggregator{providers: out}
}

// Providers returns the configured provider names.
func (a *CrossChainAggregator) Providers() []string {
	if a == nil {
		return nil
	}
	out := make([]string, 0, len(a.providers))
	for _, p := range a.providers {
		name := p.Name
		if name == "" && p.Provider != nil {
			name = p.Provider.Name()
		}
		out = append(out, name)
	}
	return out
}

func (a *CrossChainAggregator) providerByName(name string) (NamedProvider, error) {
	if a == nil || len(a.providers) == 0 {
		return NamedProvider{}, fmt.Errorf("no cross-chain providers configured")
	}
	name = strings.TrimSpace(name)
	if name == "" {
		return NamedProvider{}, fmt.Errorf("provider is required")
	}
	for _, np := range a.providers {
		providerKey := np.Name
		if providerKey == "" && np.Provider != nil {
			providerKey = np.Provider.Name()
		}
		if strings.EqualFold(providerKey, name) {
			return np, nil
		}
	}
	return NamedProvider{}, fmt.Errorf("unknown cross-chain provider %q", name)
}

// BuildSwap asks the named provider to build unsigned approval/swap
// transactions with real wallet addresses.
func (a *CrossChainAggregator) BuildSwap(ctx context.Context, providerName string, req models.SwapBuildRequest, fromChain, toChain chains.Chain, fromToken, toToken tokens.Token) (models.SwapBuildResponse, []string, error) {
	np, err := a.providerByName(providerName)
	if err != nil {
		return models.SwapBuildResponse{}, nil, err
	}
	name := strings.TrimSpace(providerName)
	if np.Provider == nil {
		return models.SwapBuildResponse{}, nil, fmt.Errorf("provider %s is not configured", name)
	}
	builder, ok := np.Provider.(SwapBuilder)
	if !ok {
		return models.SwapBuildResponse{}, nil, fmt.Errorf("provider %s does not support swap building", name)
	}
	start := time.Now()
	resp, warnings, err := builder.BuildSwap(ctx, req, fromChain, toChain, fromToken, toToken)
	if a.observer != nil {
		a.observer(strings.ToLower(strings.TrimSpace(providerName)), "build", time.Since(start), err)
	}
	return resp, warnings, err
}

// GetStatus asks the named provider for the latest transfer status.
func (a *CrossChainAggregator) GetStatus(ctx context.Context, providerName string, req models.SwapStatusRequest) (models.SwapStatusResponse, error) {
	np, err := a.providerByName(providerName)
	if err != nil {
		return models.SwapStatusResponse{}, err
	}
	name := strings.TrimSpace(providerName)
	if np.Provider == nil {
		return models.SwapStatusResponse{}, fmt.Errorf("provider %s is not configured", name)
	}
	tracker, ok := np.Provider.(StatusProvider)
	if !ok {
		return models.SwapStatusResponse{}, fmt.Errorf("provider %s does not support status tracking", name)
	}
	start := time.Now()
	resp, err := tracker.GetStatus(ctx, req)
	if a.observer != nil {
		a.observer(strings.ToLower(strings.TrimSpace(providerName)), "status", time.Since(start), err)
	}
	return resp, err
}

// HasProviders reports whether any cross-chain provider is configured.
func (a *CrossChainAggregator) HasProviders() bool {
	return a != nil && len(a.providers) > 0
}

// SameChainProviders returns the configured providers that can also quote
// same-chain swaps.
func (a *CrossChainAggregator) SameChainProviders() []string {
	if a == nil {
		return nil
	}
	var out []string
	for _, np := range a.providers {
		if !providerQuotesSameChain(np) {
			continue
		}
		name := np.Name
		if name == "" {
			name = np.Provider.Name()
		}
		out = append(out, name)
	}
	return out
}

// HasSameChainProviders reports whether any configured provider can quote
// same-chain swaps.
func (a *CrossChainAggregator) HasSameChainProviders() bool {
	return len(a.SameChainProviders()) > 0
}

// CrossChainProviders returns the configured providers that can quote
// cross-chain routes (same-chain-only providers are excluded).
func (a *CrossChainAggregator) CrossChainProviders() []string {
	if a == nil {
		return nil
	}
	var out []string
	for _, np := range a.providers {
		if providerSameChainOnly(np) {
			continue
		}
		name := np.Name
		if name == "" && np.Provider != nil {
			name = np.Provider.Name()
		}
		if name != "" {
			out = append(out, name)
		}
	}
	return out
}

// SameChainOnlyProviders returns the configured providers that only serve
// same-chain swaps.
func (a *CrossChainAggregator) SameChainOnlyProviders() []string {
	if a == nil {
		return nil
	}
	var out []string
	for _, np := range a.providers {
		if !providerSameChainOnly(np) {
			continue
		}
		name := np.Name
		if name == "" && np.Provider != nil {
			name = np.Provider.Name()
		}
		if name != "" {
			out = append(out, name)
		}
	}
	return out
}

// HasProvider reports whether a provider with the given name is configured.
func (a *CrossChainAggregator) HasProvider(name string) bool {
	_, err := a.providerByName(name)
	return err == nil
}

// GetQuotes queries every provider concurrently.
func (a *CrossChainAggregator) GetQuotes(ctx context.Context, req models.QuoteRequest, fromChain chains.Chain, toChain chains.Chain, fromToken tokens.Token, toToken tokens.Token) ([]models.Quote, []string, error) {
	return a.getQuotes(ctx, req, fromChain, toChain, fromToken, toToken, nil)
}

// GetSameChainQuotes queries only the providers that support same-chain swaps.
func (a *CrossChainAggregator) GetSameChainQuotes(ctx context.Context, req models.QuoteRequest, chain chains.Chain, fromToken tokens.Token, toToken tokens.Token) ([]models.Quote, []string, error) {
	return a.getQuotes(ctx, req, chain, chain, fromToken, toToken, providerQuotesSameChain)
}

func (a *CrossChainAggregator) getQuotes(ctx context.Context, req models.QuoteRequest, fromChain chains.Chain, toChain chains.Chain, fromToken tokens.Token, toToken tokens.Token, include func(NamedProvider) bool) ([]models.Quote, []string, error) {
	if a == nil {
		return nil, nil, nil
	}
	providers := make([]NamedProvider, 0, len(a.providers))
	for _, np := range a.providers {
		if np.Provider == nil {
			continue
		}
		if include == nil && providerSameChainOnly(np) {
			continue
		}
		if include != nil && !include(np) {
			continue
		}
		providers = append(providers, np)
	}
	if len(providers) == 0 {
		return nil, nil, nil
	}

	type result struct {
		name     string
		quotes   []models.Quote
		warnings []string
		err      error
	}

	results := make(chan result, len(providers))
	var wg sync.WaitGroup
	for _, np := range providers {
		np := np
		name := np.Name
		if name == "" {
			name = np.Provider.Name()
		}
		wg.Add(1)
		go func() {
			defer wg.Done()
			providerKey := strings.ToLower(strings.TrimSpace(name))
			load := func() ([]models.Quote, []string, error) {
				if remaining := a.backoff.remaining(name); remaining > 0 {
					return nil, nil, models.RateLimited(fmt.Errorf("%s: paused after upstream rate limit (%s cooldown left)", name, remaining.Round(time.Second)))
				}
				start := time.Now()
				quotes, warnings, err := np.Provider.GetQuotes(ctx, req, fromChain, toChain, fromToken, toToken)
				if a.observer != nil {
					// Routing gaps are answered by the provider API itself, so they
					// count as successful calls when tracking API stability.
					observedErr := err
					if errors.Is(err, models.ErrNoRoute) {
						observedErr = nil
					}
					a.observer(providerKey, "quote", time.Since(start), observedErr)
				}
				if errors.Is(err, models.ErrRateLimited) {
					a.backoff.trip(name)
				}
				return quotes, warnings, err
			}
			var quotes []models.Quote
			var warnings []string
			var err error
			if a.cache != nil {
				key := quoteCacheKey(name, req, fromChain, toChain, fromToken, toToken)
				quotes, warnings, err = a.cache.getOrLoad(ctx, key, load)
			} else {
				quotes, warnings, err = load()
			}
			results <- result{name: name, quotes: quotes, warnings: warnings, err: err}
		}()
	}
	go func() {
		wg.Wait()
		close(results)
	}()

	var quotes []models.Quote
	var warnings []string
	var errMsgs []string
	for r := range results {
		warnings = append(warnings, r.warnings...)
		if r.err != nil {
			if errors.Is(r.err, context.Canceled) || errors.Is(r.err, context.DeadlineExceeded) {
				continue
			}
			warnings = append(warnings, fmt.Sprintf("%s unavailable: %v", r.name, r.err))
			if errors.Is(r.err, models.ErrNoRoute) {
				continue
			}
			errMsgs = append(errMsgs, fmt.Sprintf("%s: %v", r.name, r.err))
			continue
		}
		quotes = append(quotes, r.quotes...)
	}

	warnings = uniqueStrings(warnings)
	if len(quotes) == 0 {
		if ctxErr := ctx.Err(); ctxErr != nil {
			return nil, warnings, ctxErr
		}
		scope := "cross-chain"
		if include != nil {
			scope = "same-chain"
		}
		if len(errMsgs) == 0 {
			return nil, warnings, models.NoRoute(fmt.Errorf("no %s route available: no provider returned a quote", scope))
		}
		return nil, warnings, fmt.Errorf("all %s providers failed: %s", scope, strings.Join(errMsgs, " | "))
	}
	return quotes, warnings, nil
}

func uniqueStrings(values []string) []string {
	if len(values) == 0 {
		return values
	}
	out := make([]string, 0, len(values))
	seen := make(map[string]struct{}, len(values))
	for _, v := range values {
		v = strings.TrimSpace(v)
		if v == "" {
			continue
		}
		if _, ok := seen[v]; ok {
			continue
		}
		seen[v] = struct{}{}
		out = append(out, v)
	}
	return out
}
