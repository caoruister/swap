// Package aggregator combines quotes from multiple providers.
package aggregator

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"sync"

	"github.com/lfaoro/swap/internal/chains"
	"github.com/lfaoro/swap/internal/models"
	"github.com/lfaoro/swap/internal/tokens"
)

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

// NamedProvider binds a provider to a stable name used in warnings and logs.
type NamedProvider struct {
	Name     string
	Provider CrossChainProvider
}

// CrossChainAggregator fans out a request to all configured cross-chain
// providers concurrently and tolerates partial failures.
type CrossChainAggregator struct {
	providers []NamedProvider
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

// BuildSwap asks the named provider to build unsigned approval/swap
// transactions with real wallet addresses.
func (a *CrossChainAggregator) BuildSwap(ctx context.Context, providerName string, req models.SwapBuildRequest, fromChain chains.Chain, toChain chains.Chain, fromToken tokens.Token, toToken tokens.Token) (models.SwapBuildResponse, []string, error) {
	if a == nil || len(a.providers) == 0 {
		return models.SwapBuildResponse{}, nil, fmt.Errorf("no cross-chain providers configured")
	}
	name := strings.TrimSpace(providerName)
	if name == "" {
		return models.SwapBuildResponse{}, nil, fmt.Errorf("provider is required")
	}
	for _, np := range a.providers {
		providerKey := np.Name
		if providerKey == "" && np.Provider != nil {
			providerKey = np.Provider.Name()
		}
		if !strings.EqualFold(providerKey, name) {
			continue
		}
		if np.Provider == nil {
			return models.SwapBuildResponse{}, nil, fmt.Errorf("provider %s is not configured", name)
		}
		builder, ok := np.Provider.(SwapBuilder)
		if !ok {
			return models.SwapBuildResponse{}, nil, fmt.Errorf("provider %s does not support swap building", name)
		}
		return builder.BuildSwap(ctx, req, fromChain, toChain, fromToken, toToken)
	}
	return models.SwapBuildResponse{}, nil, fmt.Errorf("unknown cross-chain provider %q", name)
}

// HasProviders reports whether any cross-chain provider is configured.
func (a *CrossChainAggregator) HasProviders() bool {
	return a != nil && len(a.providers) > 0
}

// GetQuotes queries every provider concurrently.
func (a *CrossChainAggregator) GetQuotes(ctx context.Context, req models.QuoteRequest, fromChain chains.Chain, toChain chains.Chain, fromToken tokens.Token, toToken tokens.Token) ([]models.Quote, []string, error) {
	if a == nil || len(a.providers) == 0 {
		return nil, nil, nil
	}

	type result struct {
		name     string
		quotes   []models.Quote
		warnings []string
		err      error
	}

	results := make(chan result, len(a.providers))
	var wg sync.WaitGroup
	for _, np := range a.providers {
		np := np
		if np.Provider == nil {
			continue
		}
		name := np.Name
		if name == "" {
			name = np.Provider.Name()
		}
		wg.Add(1)
		go func() {
			defer wg.Done()
			quotes, warnings, err := np.Provider.GetQuotes(ctx, req, fromChain, toChain, fromToken, toToken)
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
			errMsgs = append(errMsgs, fmt.Sprintf("%s: %v", r.name, r.err))
			warnings = append(warnings, fmt.Sprintf("%s unavailable: %v", r.name, r.err))
			continue
		}
		quotes = append(quotes, r.quotes...)
	}

	warnings = uniqueStrings(warnings)
	if len(quotes) == 0 {
		if ctxErr := ctx.Err(); ctxErr != nil {
			return nil, warnings, ctxErr
		}
		if len(errMsgs) == 0 {
			return nil, warnings, fmt.Errorf("all cross-chain providers returned no quotes")
		}
		return nil, warnings, fmt.Errorf("all cross-chain providers failed: %s", strings.Join(errMsgs, " | "))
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
