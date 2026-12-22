package main

import (
	"net/http"
	"sort"
	"strings"

	"github.com/lfaoro/swap/internal/metrics"
)

type providerHealthItem struct {
	Name       string                           `json:"name"`
	Kind       string                           `json:"kind"`
	Configured bool                             `json:"configured"`
	Operations map[string]metrics.ProviderStats `json:"operations,omitempty"`
}

type providerHealthResponse struct {
	Providers           []providerHealthItem `json:"providers"`
	CrossChainProviders []string             `json:"cross_chain_providers"`
	SameChainProviders  []string             `json:"same_chain_providers"`
}

func providerHealthV2Handler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeJSONError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}
	crossChain := []string{}
	if crossChainAggregator != nil {
		crossChain = append(crossChain, crossChainAggregator.Providers()...)
	}
	sameChain := sameChainProviders()
	var stats map[string]map[string]metrics.ProviderStats
	if appMetrics != nil {
		stats = appMetrics.ProviderStats()
	}
	providers := make([]providerHealthItem, 0, len(crossChain)+len(sameChain))
	for _, name := range crossChain {
		providers = append(providers, providerHealthItem{
			Name:       name,
			Kind:       "crosschain",
			Configured: true,
			Operations: stats[strings.ToLower(strings.TrimSpace(name))],
		})
	}
	for _, name := range sameChain {
		providers = append(providers, providerHealthItem{
			Name:       name,
			Kind:       "same_chain",
			Configured: true,
			Operations: stats[strings.ToLower(strings.TrimSpace(name))],
		})
	}
	sort.SliceStable(providers, func(i, j int) bool {
		if providers[i].Kind != providers[j].Kind {
			return providers[i].Kind < providers[j].Kind
		}
		return providers[i].Name < providers[j].Name
	})
	writeJSON(w, http.StatusOK, providerHealthResponse{
		Providers:           providers,
		CrossChainProviders: crossChain,
		SameChainProviders:  sameChain,
	})
}
