package main

import (
	"net/http"
	"sort"
	"strings"
	"time"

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
	DirectProviders     []string             `json:"direct_providers,omitempty"`
	ObservedSince       string               `json:"observed_since,omitempty"`
}

func providerHealthV2Handler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeJSONError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}
	crossChain := []string{}
	if crossChainAggregator != nil {
		crossChain = append(crossChain, crossChainAggregator.CrossChainProviders()...)
	}
	sameChain := sameChainProviders()
	direct := []string{}
	if directSwapRegistry != nil && directSwapRegistry.HasProviders() {
		direct = append(direct, directSwapRegistry.Names()...)
	}
	var stats map[string]map[string]metrics.ProviderStats
	if appMetrics != nil {
		stats = appMetrics.ProviderStats()
	}
	providers := make([]providerHealthItem, 0, len(crossChain)+len(sameChain)+len(direct))
	add := func(names []string, kind string) {
		for _, name := range names {
			providers = append(providers, providerHealthItem{
				Name:       name,
				Kind:       kind,
				Configured: true,
				Operations: stats[strings.ToLower(strings.TrimSpace(name))],
			})
		}
	}
	add(crossChain, "crosschain")
	add(direct, "direct")
	add(sameChain, "same_chain")
	sort.SliceStable(providers, func(i, j int) bool {
		if providers[i].Kind != providers[j].Kind {
			return providers[i].Kind < providers[j].Kind
		}
		return providers[i].Name < providers[j].Name
	})
	observedSince := ""
	if appMetrics != nil {
		if started := appMetrics.StartedAt(); !started.IsZero() {
			observedSince = started.UTC().Format(time.RFC3339)
		}
	}
	writeJSON(w, http.StatusOK, providerHealthResponse{
		Providers:           providers,
		CrossChainProviders: crossChain,
		SameChainProviders:  sameChain,
		DirectProviders:     direct,
		ObservedSince:       observedSince,
	})
}
