package quotehistory

import (
	"math/big"
	"sort"
	"strings"
	"time"

	"github.com/lfaoro/swap/internal/models"
)

// Summary aggregates output and spread metrics across matching snapshots.
type Summary struct {
	Samples              int       `json:"samples"`
	FirstRecordedAt      time.Time `json:"first_recorded_at,omitempty"`
	LastRecordedAt       time.Time `json:"last_recorded_at,omitempty"`
	BestAmountOut        string    `json:"best_amount_out,omitempty"`
	AverageBestAmountOut string    `json:"average_best_amount_out,omitempty"`
	LowestBestAmountOut  string    `json:"lowest_best_amount_out,omitempty"`
	AverageSpread        string    `json:"average_spread,omitempty"`
	MaxSpread            string    `json:"max_spread,omitempty"`
	AverageSpreadPercent string    `json:"average_spread_percent,omitempty"`
	BestProvider         string    `json:"best_provider,omitempty"`
}

// ProviderStats summarizes one provider's quotes across matching snapshots.
type ProviderStats struct {
	Provider           string    `json:"provider"`
	Observations       int       `json:"observations"`
	Quotes             int       `json:"quotes"`
	RiskyQuotes        int       `json:"risky_quotes,omitempty"`
	ProviderRiskQuotes int       `json:"provider_risk_quotes,omitempty"`
	Wins               int       `json:"wins"`
	WinRate            string    `json:"win_rate"`
	BestAmountOut      string    `json:"best_amount_out,omitempty"`
	AverageAmountOut   string    `json:"average_amount_out,omitempty"`
	AverageETA         int       `json:"average_eta_seconds,omitempty"`
	ExecutableRate     string    `json:"executable_rate,omitempty"`
	LastQuotedAt       time.Time `json:"last_quoted_at,omitempty"`
}

// Stats is the response payload for historical provider comparison.
type Stats struct {
	Summary   Summary         `json:"summary"`
	Providers []ProviderStats `json:"providers"`
}

type providerAccumulator struct {
	provider      string
	observations  int
	quotes        int
	risky         int
	providerRisky int
	wins          int
	sumAmount     *big.Rat
	bestAmount    *big.Rat
	sumETA        int
	etaCount      int
	lastQuotedAt  time.Time
}

// PairComparison groups historical summary and provider stats for one route.
type PairComparison struct {
	FromChainID string          `json:"from_chain_id"`
	ToChainID   string          `json:"to_chain_id"`
	FromToken   string          `json:"from_token"`
	ToToken     string          `json:"to_token"`
	Summary     Summary         `json:"summary"`
	Providers   []ProviderStats `json:"providers"`
}

// Stats aggregates matching snapshots into per-provider and per-pair metrics.
// Only executable quotes contribute to output, spread and win metrics.
func (s *Store) Stats(filter Filter) Stats {
	if s == nil {
		return Stats{Providers: []ProviderStats{}}
	}
	s.mu.Lock()
	snapshots := s.filterLocked(filter)
	s.mu.Unlock()
	return statsFromSnapshots(snapshots)
}

// Compare aggregates matching snapshots into one comparison entry per route.
// Routes are ordered by sample count, then most recently recorded, then route
// identifiers. Routes without executable quotes are omitted.
func (s *Store) Compare(filter Filter) []PairComparison {
	if s == nil {
		return []PairComparison{}
	}
	s.mu.Lock()
	snapshots := s.filterLocked(filter)
	s.mu.Unlock()

	type comparisonGroup struct {
		fromChainID string
		toChainID   string
		fromToken   string
		toToken     string
		snapshots   []Snapshot
	}
	groups := map[string]*comparisonGroup{}
	order := make([]string, 0)
	for _, snapshot := range snapshots {
		fromToken := comparisonToken(snapshot.FromToken)
		toToken := comparisonToken(snapshot.ToToken)
		key := strings.ToLower(strings.Join([]string{
			strings.TrimSpace(snapshot.FromChainID),
			strings.TrimSpace(snapshot.ToChainID),
			fromToken,
			toToken,
		}, "|"))
		group, ok := groups[key]
		if !ok {
			group = &comparisonGroup{
				fromChainID: snapshot.FromChainID,
				toChainID:   snapshot.ToChainID,
				fromToken:   fromToken,
				toToken:     toToken,
			}
			groups[key] = group
			order = append(order, key)
		}
		group.snapshots = append(group.snapshots, snapshot)
	}

	out := make([]PairComparison, 0, len(groups))
	for _, key := range order {
		group := groups[key]
		stats := statsFromSnapshots(group.snapshots)
		if stats.Summary.Samples == 0 {
			continue
		}
		providers := stats.Providers
		if providers == nil {
			providers = []ProviderStats{}
		}
		out = append(out, PairComparison{
			FromChainID: group.fromChainID,
			ToChainID:   group.toChainID,
			FromToken:   group.fromToken,
			ToToken:     group.toToken,
			Summary:     stats.Summary,
			Providers:   providers,
		})
	}
	sort.SliceStable(out, func(i, j int) bool {
		if out[i].Summary.Samples != out[j].Summary.Samples {
			return out[i].Summary.Samples > out[j].Summary.Samples
		}
		if !out[i].Summary.LastRecordedAt.Equal(out[j].Summary.LastRecordedAt) {
			return out[i].Summary.LastRecordedAt.After(out[j].Summary.LastRecordedAt)
		}
		if out[i].FromChainID != out[j].FromChainID {
			return out[i].FromChainID < out[j].FromChainID
		}
		if out[i].ToChainID != out[j].ToChainID {
			return out[i].ToChainID < out[j].ToChainID
		}
		if out[i].FromToken != out[j].FromToken {
			return out[i].FromToken < out[j].FromToken
		}
		return out[i].ToToken < out[j].ToToken
	})
	return out
}

func comparisonToken(ref models.TokenRef) string {
	if symbol := strings.TrimSpace(ref.Symbol); symbol != "" {
		return symbol
	}
	if address := strings.TrimSpace(ref.Address); address != "" {
		return address
	}
	return "unknown"
}

func statsFromSnapshots(snapshots []Snapshot) Stats {
	out := Stats{Providers: []ProviderStats{}}
	if len(snapshots) == 0 {
		return out
	}

	accumulators := map[string]*providerAccumulator{}
	getAccumulator := func(name string) *providerAccumulator {
		key := providerKey(name)
		a, ok := accumulators[key]
		if !ok {
			a = &providerAccumulator{provider: key, sumAmount: new(big.Rat)}
			accumulators[key] = a
		}
		return a
	}

	decimals := 0
	bestSum := new(big.Rat)
	spreadSum := new(big.Rat)
	spreadPctSum := new(big.Rat)
	var bestMax, bestMin, spreadMax *big.Rat
	samples := 0
	var firstAt, lastAt time.Time

	for _, snapshot := range snapshots {
		if decimals <= 0 && snapshot.ToToken.Decimals > 0 {
			decimals = snapshot.ToToken.Decimals
		}
		if firstAt.IsZero() || snapshot.RecordedAt.Before(firstAt) {
			firstAt = snapshot.RecordedAt
		}
		if lastAt.IsZero() || snapshot.RecordedAt.After(lastAt) {
			lastAt = snapshot.RecordedAt
		}

		type executableQuote struct {
			provider string
			amount   *big.Rat
		}
		var executable []executableQuote
		var maxAmount, minAmount *big.Rat

		for _, obs := range snapshot.Quotes {
			acc := getAccumulator(obs.Provider)
			acc.observations++
			if snapshot.RecordedAt.After(acc.lastQuotedAt) {
				acc.lastQuotedAt = snapshot.RecordedAt
			}
			if !obs.Executable {
				continue
			}
			amount, err := parseRat(obs.AmountOut)
			if err != nil {
				continue
			}
			acc.quotes++
			if isRiskyObservation(obs) {
				acc.risky++
			}
			if isProviderRiskObservation(obs) {
				acc.providerRisky++
			}
			acc.sumAmount.Add(acc.sumAmount, amount)
			if acc.bestAmount == nil || amount.Cmp(acc.bestAmount) > 0 {
				acc.bestAmount = new(big.Rat).Set(amount)
			}
			if obs.ETA > 0 {
				acc.sumETA += obs.ETA
				acc.etaCount++
			}
			executable = append(executable, executableQuote{provider: acc.provider, amount: amount})
			if maxAmount == nil || amount.Cmp(maxAmount) > 0 {
				maxAmount = amount
			}
			if minAmount == nil || amount.Cmp(minAmount) < 0 {
				minAmount = amount
			}
		}
		if len(executable) == 0 || maxAmount == nil {
			continue
		}
		samples++

		winners := map[string]bool{}
		for _, item := range executable {
			if item.amount.Cmp(maxAmount) != 0 || winners[item.provider] {
				continue
			}
			winners[item.provider] = true
			getAccumulator(item.provider).wins++
		}

		bestSum.Add(bestSum, maxAmount)
		if bestMax == nil || maxAmount.Cmp(bestMax) > 0 {
			bestMax = new(big.Rat).Set(maxAmount)
		}
		if bestMin == nil || maxAmount.Cmp(bestMin) < 0 {
			bestMin = new(big.Rat).Set(maxAmount)
		}
		spread := new(big.Rat).Sub(maxAmount, minAmount)
		spreadSum.Add(spreadSum, spread)
		if spreadMax == nil || spread.Cmp(spreadMax) > 0 {
			spreadMax = new(big.Rat).Set(spread)
		}
		if maxAmount.Sign() > 0 {
			pct := new(big.Rat).Quo(spread, maxAmount)
			pct.Mul(pct, big.NewRat(100, 1))
			spreadPctSum.Add(spreadPctSum, pct)
		}
	}

	if samples == 0 {
		return out
	}
	if decimals <= 0 {
		decimals = 18
	}
	sampleRat := big.NewRat(int64(samples), 1)
	out.Summary = Summary{
		Samples:              samples,
		FirstRecordedAt:      firstAt,
		LastRecordedAt:       lastAt,
		BestAmountOut:        formatRat(bestMax, decimals),
		AverageBestAmountOut: formatRat(new(big.Rat).Quo(bestSum, sampleRat), decimals),
		LowestBestAmountOut:  formatRat(bestMin, decimals),
		AverageSpread:        formatRat(new(big.Rat).Quo(spreadSum, sampleRat), decimals),
		MaxSpread:            formatRat(spreadMax, decimals),
		AverageSpreadPercent: formatRat(new(big.Rat).Quo(spreadPctSum, sampleRat), 2),
	}

	type rankedProvider struct {
		stats ProviderStats
		avg   *big.Rat
	}
	ranked := make([]rankedProvider, 0, len(accumulators))
	for _, acc := range accumulators {
		stats := ProviderStats{
			Provider:           acc.provider,
			Observations:       acc.observations,
			Quotes:             acc.quotes,
			RiskyQuotes:        acc.risky,
			ProviderRiskQuotes: acc.providerRisky,
			Wins:               acc.wins,
			WinRate:            formatRat(ratioPercent(acc.wins, samples), 2),
			LastQuotedAt:       acc.lastQuotedAt,
		}
		var avg *big.Rat
		if acc.quotes > 0 {
			stats.BestAmountOut = formatRat(acc.bestAmount, decimals)
			avg = new(big.Rat).Quo(acc.sumAmount, big.NewRat(int64(acc.quotes), 1))
			stats.AverageAmountOut = formatRat(avg, decimals)
			stats.ExecutableRate = formatRat(ratioPercent(acc.quotes, acc.observations), 2)
			if acc.etaCount > 0 {
				stats.AverageETA = (acc.sumETA + acc.etaCount/2) / acc.etaCount
			}
		} else {
			stats.ExecutableRate = "0"
		}
		ranked = append(ranked, rankedProvider{stats: stats, avg: avg})
	}
	sort.SliceStable(ranked, func(i, j int) bool {
		if ranked[i].stats.Wins != ranked[j].stats.Wins {
			return ranked[i].stats.Wins > ranked[j].stats.Wins
		}
		if ranked[i].avg != nil && ranked[j].avg != nil {
			if cmp := ranked[i].avg.Cmp(ranked[j].avg); cmp != 0 {
				return cmp > 0
			}
		}
		return ranked[i].stats.Provider < ranked[j].stats.Provider
	})
	for _, item := range ranked {
		out.Providers = append(out.Providers, item.stats)
	}
	if len(ranked) > 0 && ranked[0].stats.Wins > 0 {
		out.Summary.BestProvider = ranked[0].stats.Provider
	}
	return out
}

func isRiskyObservation(obs Observation) bool {
	level := strings.ToLower(strings.TrimSpace(obs.RiskLevel))
	return level == "medium" || level == "high"
}

var inherentDirectRiskFlags = map[string]struct{}{
	"third_party_custody": {},
	"non_atomic":          {},
}

// isProviderRiskObservation reports whether a risky quote carries risk signals
// specific to the provider rather than the expected custody/non-atomic
// disclosures shared by all direct-transfer quotes.
func isProviderRiskObservation(obs Observation) bool {
	if !isRiskyObservation(obs) {
		return false
	}
	if len(obs.RiskFlags) == 0 {
		return true
	}
	for _, flag := range obs.RiskFlags {
		key := strings.ToLower(strings.TrimSpace(flag))
		if key == "" {
			continue
		}
		if _, inherent := inherentDirectRiskFlags[key]; !inherent {
			return true
		}
	}
	return false
}

func providerKey(name string) string {
	key := strings.ToLower(strings.TrimSpace(name))
	if key == "" {
		return "unknown"
	}
	return key
}

func ratioPercent(numerator, denominator int) *big.Rat {
	if denominator <= 0 {
		return new(big.Rat)
	}
	r := big.NewRat(int64(numerator), int64(denominator))
	return r.Mul(r, big.NewRat(100, 1))
}
