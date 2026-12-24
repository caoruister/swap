package main

import (
	"net/http"
	"time"

	"github.com/lfaoro/swap/internal/chains"
	"github.com/lfaoro/swap/internal/quotehistory"
)

type quoteComparePair struct {
	FromChainID   string                       `json:"from_chain_id"`
	ToChainID     string                       `json:"to_chain_id"`
	FromToken     string                       `json:"from_token"`
	ToToken       string                       `json:"to_token"`
	FromChainName string                       `json:"from_chain_name,omitempty"`
	ToChainName   string                       `json:"to_chain_name,omitempty"`
	Summary       quotehistory.Summary         `json:"summary"`
	Providers     []quotehistory.ProviderStats `json:"providers"`
}

type quoteCompareResponse struct {
	Since  string             `json:"since,omitempty"`
	Source string             `json:"source,omitempty"`
	Pairs  []quoteComparePair `json:"pairs"`
}

func quoteCompareHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeJSONError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}
	filter, err := quoteHistoryFilterFromQuery(r)
	if err != nil {
		writeJSONError(w, http.StatusBadRequest, err.Error())
		return
	}
	comparisons := quoteHistoryStore.Compare(filter)
	pairs := make([]quoteComparePair, 0, len(comparisons))
	for _, comparison := range comparisons {
		providers := comparison.Providers
		if providers == nil {
			providers = []quotehistory.ProviderStats{}
		}
		pair := quoteComparePair{
			FromChainID: comparison.FromChainID,
			ToChainID:   comparison.ToChainID,
			FromToken:   comparison.FromToken,
			ToToken:     comparison.ToToken,
			Summary:     comparison.Summary,
			Providers:   providers,
		}
		if chain, ok := chains.ByID(comparison.FromChainID); ok {
			pair.FromChainName = chain.Name
		}
		if chain, ok := chains.ByID(comparison.ToChainID); ok {
			pair.ToChainName = chain.Name
		}
		pairs = append(pairs, pair)
	}
	resp := quoteCompareResponse{Source: filter.Source, Pairs: pairs}
	if !filter.Since.IsZero() {
		resp.Since = filter.Since.UTC().Format(time.RFC3339)
	}
	writeJSON(w, http.StatusOK, resp)
}
