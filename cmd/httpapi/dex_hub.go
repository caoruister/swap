package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"strings"
	"time"

	"github.com/lfaoro/swap/internal/aggregator"
	"github.com/lfaoro/swap/internal/models"
	"github.com/lfaoro/swap/internal/providers/dex/jupiter"
)

var jupiterProvider *jupiter.Provider

// newJupiterProviderFromEnv enables Jupiter by default. Set
// SWAP_DEX_PROVIDERS=none to disable it, or provide a comma-separated list
// (currently only "jupiter" is supported).
func newJupiterProviderFromEnv() *jupiter.Provider {
	raw := strings.ToLower(strings.TrimSpace(os.Getenv("SWAP_DEX_PROVIDERS")))
	switch raw {
	case "none", "off", "false", "0":
		log.Printf("same-chain DEX providers disabled")
		return nil
	}
	if raw != "" {
		enabled := false
		for _, name := range parseProviderList(raw) {
			switch name {
			case "jupiter":
				enabled = true
			default:
				log.Printf("unknown same-chain DEX provider %q; skipping", name)
			}
		}
		if !enabled {
			log.Printf("no same-chain DEX providers enabled; skipping Jupiter")
			return nil
		}
	}
	if isProviderBlocked("jupiter") {
		log.Printf("same-chain DEX provider jupiter is blocklisted; skipping")
		return nil
	}
	log.Printf("using same-chain DEX provider: jupiter")
	return jupiter.New(jupiter.ConfigFromEnv())
}

func sameChainProviders() []string {
	names := []string{}
	if jupiterProvider != nil {
		names = append(names, jupiterProvider.Name())
	}
	if crossChainAggregator != nil {
		names = append(names, crossChainAggregator.SameChainOnlyProviders()...)
	}
	return names
}

type combinedStatusFetcher struct {
	crossChain *aggregator.CrossChainAggregator
	jupiter    *jupiter.Provider
}

func newCombinedStatusFetcher() combinedStatusFetcher {
	return combinedStatusFetcher{
		crossChain: crossChainAggregator,
		jupiter:    jupiterProvider,
	}
}

func (f combinedStatusFetcher) GetStatus(ctx context.Context, providerName string, req models.SwapStatusRequest) (models.SwapStatusResponse, error) {
	name := strings.ToLower(strings.TrimSpace(providerName))
	if name == "jupiter" {
		if f.jupiter == nil {
			return models.SwapStatusResponse{}, fmt.Errorf("provider %q is not configured", name)
		}
		start := time.Now()
		resp, err := f.jupiter.GetStatus(ctx, req)
		appMetrics.ObserveProvider("jupiter", "status", time.Since(start), err)
		return resp, err
	}
	if f.crossChain == nil {
		return models.SwapStatusResponse{}, fmt.Errorf("no cross-chain providers configured")
	}
	return f.crossChain.GetStatus(ctx, name, req)
}
