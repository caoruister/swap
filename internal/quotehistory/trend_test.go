package quotehistory

import (
	"testing"
	"time"

	"github.com/lfaoro/swap/internal/models"
)

func trendSnapshot(at time.Time, amounts map[string]string, best string) Snapshot {
	quotes := make([]Observation, 0, len(amounts))
	for provider, amount := range amounts {
		quotes = append(quotes, Observation{
			Provider:   provider,
			Executable: true,
			AmountOut:  amount,
		})
	}
	quotes = append(quotes, Observation{Provider: "demo", Executable: false, AmountOut: "999999"})
	return Snapshot{
		RecordedAt:   at,
		FromChainID:  "eip155:1",
		ToChainID:    "solana:5eykt4UsFv8P8NJdTREpY1vzqKqZKvdp",
		FromToken:    models.TokenRef{ChainID: "eip155:1", Address: "native", Symbol: "ETH", Decimals: 18},
		ToToken:      models.TokenRef{ChainID: "solana:5eykt4UsFv8P8NJdTREpY1vzqKqZKvdp", Address: "EPjFWdd5AufqSSqeM2qN1xzybapC8G4wEGGkZwyTDt1v", Symbol: "USDC", Decimals: 6},
		BestProvider: best,
		Quotes:       quotes,
	}
}

func TestTrendAggregatesBuckets(t *testing.T) {
	base := time.Date(2026, 12, 23, 0, 0, 0, 0, time.UTC)
	store, err := NewStore(Options{Max: 50, TTL: 24 * time.Hour})
	if err != nil {
		t.Fatalf("NewStore: %v", err)
	}
	store.now = func() time.Time { return base.Add(3 * time.Hour) }

	mustRecord := func(snapshot Snapshot) {
		t.Helper()
		if err := store.Record(snapshot); err != nil {
			t.Fatalf("Record: %v", err)
		}
	}
	mustRecord(trendSnapshot(base.Add(5*time.Minute), map[string]string{"lifi": "100", "bungee": "98"}, "lifi"))
	mustRecord(trendSnapshot(base.Add(35*time.Minute), map[string]string{"lifi": "101", "bungee": "97"}, "lifi"))
	mustRecord(trendSnapshot(base.Add(70*time.Minute), map[string]string{"lifi": "102", "bungee": "104"}, "bungee"))
	// Snapshot with only non-executable quotes must not contribute.
	mustRecord(Snapshot{
		RecordedAt: base.Add(80 * time.Minute),
		ToToken:    models.TokenRef{Decimals: 6},
		Quotes:     []Observation{{Provider: "demo", Executable: false, AmountOut: "1"}},
	})

	trend := store.Trend(Filter{FromChainID: "eip155:1"}, time.Hour)
	if trend.BucketSeconds != 3600 || trend.Samples != 3 {
		t.Fatalf("trend meta = %+v", trend)
	}
	if len(trend.Points) != 2 {
		t.Fatalf("points = %+v", trend.Points)
	}
	first := trend.Points[0]
	if !first.BucketStart.Equal(base) || first.Samples != 2 {
		t.Fatalf("first point = %+v", first)
	}
	if first.HighestAmountOut != "101" || first.LowestAmountOut != "97" || first.AverageAmountOut != "99" {
		t.Fatalf("first outputs = %+v", first)
	}
	if first.AverageBestAmountOut != "100.5" {
		t.Fatalf("first avg best = %q", first.AverageBestAmountOut)
	}
	if first.AverageSpreadPercent != "2.98" {
		t.Fatalf("first avg spread = %q", first.AverageSpreadPercent)
	}
	if first.BestProvider != "lifi" {
		t.Fatalf("first best provider = %q", first.BestProvider)
	}
	second := trend.Points[1]
	if !second.BucketStart.Equal(base.Add(time.Hour)) || second.Samples != 1 {
		t.Fatalf("second point = %+v", second)
	}
	if second.HighestAmountOut != "104" || second.LowestAmountOut != "102" || second.AverageAmountOut != "103" {
		t.Fatalf("second outputs = %+v", second)
	}
	if second.AverageSpreadPercent != "1.92" || second.BestProvider != "bungee" {
		t.Fatalf("second spread/provider = %+v", second)
	}
}

func TestTrendAutoBucketAndFilter(t *testing.T) {
	base := time.Date(2026, 12, 23, 18, 0, 0, 0, time.UTC)
	store, err := NewStore(Options{})
	if err != nil {
		t.Fatalf("NewStore: %v", err)
	}
	store.now = func() time.Time { return base.Add(time.Hour) }
	if err := store.Record(trendSnapshot(base, map[string]string{"lifi": "100"}, "lifi")); err != nil {
		t.Fatalf("Record: %v", err)
	}
	if err := store.Record(trendSnapshot(base.Add(10*time.Minute), map[string]string{"lifi": "105"}, "lifi")); err != nil {
		t.Fatalf("Record: %v", err)
	}

	trend := store.Trend(Filter{FromToken: "ETH", ToToken: "USDC"}, 0)
	if trend.BucketSeconds != 60 || len(trend.Points) != 2 {
		t.Fatalf("auto trend = %+v", trend)
	}
	if trend.Points[0].HighestAmountOut != "100" || trend.Points[1].HighestAmountOut != "105" {
		t.Fatalf("auto points = %+v", trend.Points)
	}
	if filtered := store.Trend(Filter{FromChainID: "eip155:42161"}, 0); filtered.Samples != 0 || len(filtered.Points) != 0 || filtered.Points == nil {
		t.Fatalf("filtered trend = %+v", filtered)
	}
	if empty := store.Trend(Filter{FromChainID: "eip155:1"}, time.Hour); empty.Samples != 2 || empty.Points[0].BestProvider != "lifi" {
		t.Fatalf("provider fallback = %+v", empty)
	}
}

func TestAutoTrendBucket(t *testing.T) {
	cases := []struct {
		span time.Duration
		want time.Duration
	}{
		{time.Minute, time.Minute},
		{3 * time.Hour, 5 * time.Minute},
		{12 * time.Hour, 15 * time.Minute},
		{48 * time.Hour, 30 * time.Minute},
		{5 * 24 * time.Hour, time.Hour},
		{20 * 24 * time.Hour, 6 * time.Hour},
		{60 * 24 * time.Hour, 24 * time.Hour},
	}
	for _, tc := range cases {
		if got := AutoTrendBucket(tc.span); got != tc.want {
			t.Errorf("AutoTrendBucket(%s) = %s want %s", tc.span, got, tc.want)
		}
	}
}
