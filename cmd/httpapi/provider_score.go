package main

import (
	"fmt"
	"net/http"
	"os"
	"sort"
	"strings"
	"time"

	"github.com/lfaoro/swap/internal/models"
	"github.com/lfaoro/swap/internal/providerscore"
	"github.com/lfaoro/swap/internal/quotehistory"
)

// providerBlocklist holds providers disabled by the operator for a known
// security risk. Blocklisted providers are skipped during quoting and are
// excluded from normal provider scoring.
var providerBlocklist = map[string]struct{}{}

func loadProviderBlocklistFromEnv() map[string]struct{} {
	return parseProviderBlocklist(os.Getenv("SWAP_PROVIDER_BLOCKLIST"))
}

func parseProviderBlocklist(raw string) map[string]struct{} {
	out := map[string]struct{}{}
	parts := strings.FieldsFunc(strings.ToLower(strings.TrimSpace(raw)), func(r rune) bool {
		switch r {
		case ',', ';', ' ', '\t', '\n':
			return true
		default:
			return false
		}
	})
	for _, part := range parts {
		if name := strings.TrimSpace(part); name != "" {
			out[name] = struct{}{}
		}
	}
	return out
}

func isProviderBlocked(name string) bool {
	if len(providerBlocklist) == 0 {
		return false
	}
	_, ok := providerBlocklist[strings.ToLower(strings.TrimSpace(name))]
	return ok
}

func blockedProviderNames() []string {
	if len(providerBlocklist) == 0 {
		return []string{}
	}
	out := make([]string, 0, len(providerBlocklist))
	for name := range providerBlocklist {
		out = append(out, name)
	}
	sort.Strings(out)
	return out
}

// filterBlockedQuotes removes quotes from blocklisted providers and returns
// warnings describing which providers were excluded.
func filterBlockedQuotes(quotes []models.Quote) ([]models.Quote, []string) {
	if len(providerBlocklist) == 0 || len(quotes) == 0 {
		return quotes, nil
	}
	filtered := make([]models.Quote, 0, len(quotes))
	blocked := map[string]struct{}{}
	for _, quote := range quotes {
		if isProviderBlocked(quote.Provider) {
			blocked[strings.ToLower(strings.TrimSpace(quote.Provider))] = struct{}{}
			continue
		}
		filtered = append(filtered, quote)
	}
	if len(blocked) == 0 {
		return filtered, nil
	}
	warnings := make([]string, 0, len(blocked))
	for name := range blocked {
		warnings = append(warnings, fmt.Sprintf("provider %s is disabled and was excluded from quotes", name))
	}
	sort.Strings(warnings)
	return filtered, warnings
}

type providerScoreResponse struct {
	Providers      []providerscore.ProviderScore `json:"providers"`
	Weights        providerscore.Weights         `json:"weights"`
	MinimumSamples providerscore.MinimumSamples  `json:"minimum_samples"`
	GeneratedAt    time.Time                     `json:"generated_at"`
}

func providerScoreHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeJSONError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}
	scores := collectProviderScores()
	writeJSON(w, http.StatusOK, providerScoreResponse{
		Providers:      scores,
		Weights:        providerscore.DefaultWeights,
		MinimumSamples: providerscore.DefaultMinimumSamples,
		GeneratedAt:    time.Now().UTC(),
	})
}

// currentProviderScoreMap returns rated active provider scores keyed by
// lowercase provider name. Unrated or disabled providers are omitted so they
// cannot influence ranking.
func currentProviderScoreMap() map[string]float64 {
	scores := collectProviderScores()
	out := make(map[string]float64, len(scores))
	for _, score := range scores {
		if !score.Rated || score.Status != providerscore.StatusActive {
			continue
		}
		out[strings.ToLower(strings.TrimSpace(score.Provider))] = score.Score
	}
	return out
}

func collectProviderScores() []providerscore.ProviderScore {
	kinds := map[string]string{}
	if crossChainAggregator != nil {
		for _, name := range crossChainAggregator.Providers() {
			if key := strings.ToLower(strings.TrimSpace(name)); key != "" {
				kinds[key] = "crosschain"
			}
		}
	}
	for _, name := range sameChainProviders() {
		if key := strings.ToLower(strings.TrimSpace(name)); key != "" {
			kinds[key] = "same_chain"
		}
	}
	if directSwapRegistry != nil {
		for _, name := range directSwapRegistry.Names() {
			if key := strings.ToLower(strings.TrimSpace(name)); key != "" {
				kinds[key] = "direct"
			}
		}
	}
	candidates := make(map[string]struct{}, len(kinds)+len(providerBlocklist))
	for name := range kinds {
		candidates[name] = struct{}{}
	}
	for name := range providerBlocklist {
		candidates[name] = struct{}{}
	}

	quoteStats := map[string]quotehistory.ProviderStats{}
	if quoteHistoryStore != nil {
		for _, source := range []string{quotehistory.SourceWallet, quotehistory.SourceDirect} {
			stats := quoteHistoryStore.Stats(quotehistory.Filter{Source: source})
			for _, item := range stats.Providers {
				key := strings.ToLower(strings.TrimSpace(item.Provider))
				if key == "" {
					continue
				}
				quoteStats[key] = item
				candidates[key] = struct{}{}
			}
		}
	}

	trackingSummaries := map[string]providerscore.TrackingSummary{}
	if trackingService != nil {
		for name, summary := range providerscore.SummarizeTracking(trackingService.All()) {
			trackingSummaries[name] = summary
			candidates[name] = struct{}{}
		}
	}
	if directOrderStore != nil {
		orders := directOrderStore.All()
		outcomes := make([]providerscore.OrderOutcome, 0, len(orders))
		for _, order := range orders {
			outcomes = append(outcomes, providerscore.OrderOutcome{
				Provider:        order.Provider,
				Status:          order.Status,
				CreatedAt:       order.CreatedAt,
				UpdatedAt:       order.UpdatedAt,
				QuotedAmountOut: order.QuotedAmountOut,
				AmountOut:       order.AmountOut,
				RefundTXHash:    order.RefundTXHash,
			})
		}
		for name, summary := range providerscore.SummarizeOrderOutcomes(outcomes) {
			trackingSummaries[name] = summary
			candidates[name] = struct{}{}
		}
	}

	opsStats := map[string]providerscore.OpsStats{}
	if appMetrics != nil {
		for provider, operations := range appMetrics.ProviderStats() {
			key := strings.ToLower(strings.TrimSpace(provider))
			if key == "" {
				continue
			}
			var total providerscore.OpsStats
			for _, op := range operations {
				total.Requests += op.Requests
				total.Errors += op.Errors
			}
			opsStats[key] = total
			candidates[key] = struct{}{}
		}
	}

	names := make([]string, 0, len(candidates))
	for name := range candidates {
		names = append(names, name)
	}
	sort.Strings(names)

	scores := make([]providerscore.ProviderScore, 0, len(names))
	for _, name := range names {
		scores = append(scores, providerscore.Evaluate(providerscore.Input{
			Provider: name,
			Kind:     kinds[name],
			Blocked:  isProviderBlocked(name),
			Quotes:   quoteStats[name],
			Tracking: trackingSummaries[name],
			Ops:      opsStats[name],
		}))
	}
	providerscore.Sort(scores)
	return scores
}
