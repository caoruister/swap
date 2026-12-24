package quotehistory

import (
	"testing"
	"time"

	"github.com/lfaoro/swap/internal/models"
)

func pairSnapshot(recordedAt time.Time, quotes ...Observation) Snapshot {
	snapshot := Snapshot{
		RecordedAt:  recordedAt,
		FromChainID: "eip155:1",
		ToChainID:   "eip155:1",
		FromToken:   models.TokenRef{Symbol: "ETH", Decimals: 18},
		ToToken:     models.TokenRef{Symbol: "USDC", Decimals: 6},
		AmountIn:    "1",
		Side:        models.SideExactIn,
		Quotes:      quotes,
	}
	snapshot.computeSpread()
	return snapshot
}

func TestStatsAggregatesProviderWinRates(t *testing.T) {
	store, err := NewStore(Options{})
	if err != nil {
		t.Fatalf("new store: %v", err)
	}
	base := time.Date(2026, 12, 1, 12, 0, 0, 0, time.UTC)
	snapshots := []Snapshot{
		pairSnapshot(base,
			Observation{Provider: "0x", Executable: true, AmountOut: "100", ETA: 30},
			Observation{Provider: "paraswap", Executable: true, AmountOut: "98", ETA: 60},
		),
		pairSnapshot(base.Add(time.Minute),
			Observation{Provider: "0x", Executable: true, AmountOut: "101", ETA: 30},
			Observation{Provider: "paraswap", Executable: true, AmountOut: "102", ETA: 60},
		),
		pairSnapshot(base.Add(2*time.Minute),
			Observation{Provider: "0x", Executable: true, AmountOut: "99", ETA: 30},
			Observation{Provider: "paraswap", Executable: true, AmountOut: "97", ETA: 60},
		),
	}
	for _, snapshot := range snapshots {
		if err := store.Record(snapshot); err != nil {
			t.Fatalf("record: %v", err)
		}
	}

	stats := store.Stats(Filter{FromChainID: "eip155:1", ToChainID: "eip155:1", FromToken: "eth", ToToken: "usdc"})
	if stats.Summary.Samples != 3 {
		t.Fatalf("samples=%d want 3", stats.Summary.Samples)
	}
	if stats.Summary.BestAmountOut != "102" {
		t.Fatalf("best amount=%q want 102", stats.Summary.BestAmountOut)
	}
	if stats.Summary.LowestBestAmountOut != "99" {
		t.Fatalf("lowest best amount=%q want 99", stats.Summary.LowestBestAmountOut)
	}
	if stats.Summary.AverageBestAmountOut != "100.333333" {
		t.Fatalf("avg best amount=%q want 100.333333", stats.Summary.AverageBestAmountOut)
	}
	if stats.Summary.AverageSpread != "1.666667" || stats.Summary.MaxSpread != "2" {
		t.Fatalf("spread avg=%q max=%q", stats.Summary.AverageSpread, stats.Summary.MaxSpread)
	}
	if stats.Summary.AverageSpreadPercent != "1.67" {
		t.Fatalf("spread pct=%q want 1.67", stats.Summary.AverageSpreadPercent)
	}
	if stats.Summary.BestProvider != "0x" {
		t.Fatalf("best provider=%q want 0x", stats.Summary.BestProvider)
	}
	if len(stats.Providers) != 2 {
		t.Fatalf("providers len=%d want 2", len(stats.Providers))
	}
	leader := stats.Providers[0]
	if leader.Provider != "0x" || leader.Wins != 2 || leader.WinRate != "66.67" {
		t.Fatalf("leader = %+v", leader)
	}
	if leader.AverageAmountOut != "100" || leader.BestAmountOut != "101" || leader.AverageETA != 30 {
		t.Fatalf("leader amounts = %+v", leader)
	}
	if leader.Observations != 3 || leader.Quotes != 3 || leader.ExecutableRate != "100" {
		t.Fatalf("leader counts = %+v", leader)
	}
	runnerUp := stats.Providers[1]
	if runnerUp.Provider != "paraswap" || runnerUp.Wins != 1 || runnerUp.WinRate != "33.33" {
		t.Fatalf("runner up = %+v", runnerUp)
	}
	if runnerUp.AverageAmountOut != "99" || runnerUp.BestAmountOut != "102" {
		t.Fatalf("runner up amounts = %+v", runnerUp)
	}
	if !leader.LastQuotedAt.Equal(base.Add(2 * time.Minute)) {
		t.Fatalf("LastQuotedAt=%v", leader.LastQuotedAt)
	}
	if !stats.Summary.FirstRecordedAt.Equal(base) || !stats.Summary.LastRecordedAt.Equal(base.Add(2*time.Minute)) {
		t.Fatalf("summary times = %v .. %v", stats.Summary.FirstRecordedAt, stats.Summary.LastRecordedAt)
	}
}

func TestStatsExcludesNonExecutableAndHonorsFilter(t *testing.T) {
	store, err := NewStore(Options{})
	if err != nil {
		t.Fatalf("new store: %v", err)
	}
	base := time.Date(2026, 12, 1, 12, 0, 0, 0, time.UTC)
	withExecutable := pairSnapshot(base,
		Observation{Provider: "0x", Executable: true, AmountOut: "100"},
		Observation{Provider: "mock", Executable: false, AmountOut: "50000"},
	)
	mockOnly := pairSnapshot(base.Add(time.Minute),
		Observation{Provider: "mock", Executable: false, AmountOut: "50000"},
	)
	otherPair := Snapshot{
		RecordedAt:  base.Add(2 * time.Minute),
		FromChainID: "solana:5eykt4UsFv8P8NJdTREpY1vzqKqZKvdp",
		ToChainID:   "eip155:8453",
		FromToken:   models.TokenRef{Symbol: "SOL", Decimals: 9},
		ToToken:     models.TokenRef{Symbol: "USDC", Decimals: 6},
		AmountIn:    "1",
		Quotes:      []Observation{{Provider: "bungee", Executable: true, AmountOut: "150"}},
	}
	otherPair.computeSpread()
	for _, snapshot := range []Snapshot{withExecutable, mockOnly, otherPair} {
		if err := store.Record(snapshot); err != nil {
			t.Fatalf("record: %v", err)
		}
	}

	stats := store.Stats(Filter{FromChainID: "eip155:1"})
	if stats.Summary.Samples != 1 {
		t.Fatalf("samples=%d want 1 (only snapshots with executable quotes)", stats.Summary.Samples)
	}
	if stats.Summary.BestAmountOut != "100" {
		t.Fatalf("best=%q want 100", stats.Summary.BestAmountOut)
	}
	var mock ProviderStats
	for _, provider := range stats.Providers {
		if provider.Provider == "mock" {
			mock = provider
		}
	}
	if mock.Quotes != 0 || mock.Wins != 0 || mock.Observations != 2 || mock.ExecutableRate != "0" {
		t.Fatalf("mock stats = %+v", mock)
	}

	byProvider := store.Stats(Filter{Provider: "bungee"})
	if byProvider.Summary.Samples != 1 || byProvider.Summary.BestProvider != "bungee" {
		t.Fatalf("provider filter stats = %+v", byProvider.Summary)
	}

	recent := store.Stats(Filter{Since: base.Add(90 * time.Second)})
	if recent.Summary.Samples != 1 || recent.Summary.BestAmountOut != "150" {
		t.Fatalf("since filter stats = %+v", recent.Summary)
	}

	empty := store.Stats(Filter{FromChainID: "eip155:56"})
	if empty.Summary.Samples != 0 || len(empty.Providers) != 0 {
		t.Fatalf("empty stats = %+v", empty)
	}
}

func TestStatsCountsRiskyExecutableQuotes(t *testing.T) {
	store, err := NewStore(Options{})
	if err != nil {
		t.Fatalf("new store: %v", err)
	}
	base := time.Date(2026, 12, 1, 12, 0, 0, 0, time.UTC)
	snapshot := pairSnapshot(base,
		Observation{Provider: "lifi", Executable: true, AmountOut: "100", RiskLevel: "low"},
		Observation{Provider: "lifi", Executable: true, AmountOut: "99", RiskLevel: "high"},
		Observation{Provider: "lifi", Executable: false, AmountOut: "90", RiskLevel: "high"},
	)
	if err := store.Record(snapshot); err != nil {
		t.Fatalf("record: %v", err)
	}
	stats := store.Stats(Filter{})
	if len(stats.Providers) != 1 {
		t.Fatalf("providers = %+v", stats.Providers)
	}
	lifi := stats.Providers[0]
	if lifi.Quotes != 2 || lifi.RiskyQuotes != 1 {
		t.Fatalf("quotes=%d risky=%d want 2/1", lifi.Quotes, lifi.RiskyQuotes)
	}
}

func TestStatsSeparatesProviderSpecificRiskFlags(t *testing.T) {
	store, err := NewStore(Options{})
	if err != nil {
		t.Fatalf("new store: %v", err)
	}
	base := time.Date(2026, 12, 1, 12, 0, 0, 0, time.UTC)
	snapshot := pairSnapshot(base,
		Observation{Provider: "changenow", Executable: true, AmountOut: "100", RiskLevel: "medium", RiskFlags: []string{"third_party_custody", "non_atomic"}},
		Observation{Provider: "changenow", Executable: true, AmountOut: "99", RiskLevel: "medium", RiskFlags: []string{"third_party_custody", "non_atomic", "high_kyc"}},
		Observation{Provider: "changenow", Executable: true, AmountOut: "98", RiskLevel: "medium"},
		Observation{Provider: "changenow", Executable: true, AmountOut: "97", RiskLevel: "low", RiskFlags: []string{"high_kyc"}},
	)
	if err := store.Record(snapshot); err != nil {
		t.Fatalf("record: %v", err)
	}
	stats := store.Stats(Filter{})
	provider := stats.Providers[0]
	if provider.Quotes != 4 || provider.RiskyQuotes != 3 || provider.ProviderRiskQuotes != 2 {
		t.Fatalf("quotes=%d risky=%d provider_risk=%d want 4/3/2", provider.Quotes, provider.RiskyQuotes, provider.ProviderRiskQuotes)
	}
}
