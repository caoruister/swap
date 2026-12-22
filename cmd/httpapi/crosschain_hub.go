package main

import (
	"log"
	"os"
	"strings"

	"github.com/lfaoro/swap/internal/aggregator"
	"github.com/lfaoro/swap/internal/providers/crosschain/lifi"
	"github.com/lfaoro/swap/internal/providers/crosschain/rango"
)

// newCrossChainAggregatorFromEnv builds the configured cross-chain provider set.
// LI.FI is enabled by default; Rango is added automatically when
// SWAP_RANGO_API_KEY is set. Set SWAP_CROSSCHAIN_PROVIDERS=none to disable all
// providers or provide a comma-separated list (supported: lifi, rango).
func newCrossChainAggregatorFromEnv() *aggregator.CrossChainAggregator {
	raw := strings.ToLower(strings.TrimSpace(os.Getenv("SWAP_CROSSCHAIN_PROVIDERS")))
	switch raw {
	case "none", "mock", "off", "false", "0":
		log.Printf("cross-chain providers disabled")
		return aggregator.NewCrossChainAggregator()
	}

	names := []string{"lifi"}
	if raw != "" {
		names = parseProviderList(raw)
	} else if strings.TrimSpace(os.Getenv("SWAP_RANGO_API_KEY")) != "" {
		names = append(names, "rango")
	}
	providers := make([]aggregator.NamedProvider, 0, len(names))
	for _, name := range names {
		switch name {
		case "lifi":
			providers = append(providers, aggregator.NamedProvider{
				Name:     "lifi",
				Provider: lifi.New(lifi.ConfigFromEnv()),
			})
		case "rango":
			providers = append(providers, aggregator.NamedProvider{
				Name:     "rango",
				Provider: rango.New(rango.ConfigFromEnv()),
			})
		default:
			log.Printf("unknown cross-chain provider %q; skipping", name)
		}
	}
	if len(providers) == 0 {
		return aggregator.NewCrossChainAggregator()
	}
	namesOut := make([]string, 0, len(providers))
	for _, p := range providers {
		namesOut = append(namesOut, p.Name)
	}
	log.Printf("using cross-chain providers: %v", namesOut)
	return aggregator.NewCrossChainAggregator(providers...)
}
