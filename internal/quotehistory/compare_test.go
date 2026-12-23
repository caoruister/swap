package quotehistory

import (
	"testing"
	"time"

	"github.com/lfaoro/swap/internal/models"
)

func TestCompareGroupsRoutesByPair(t *testing.T) {
	store, err := NewStore(Options{})
	if err != nil {
		t.Fatalf("new store: %v", err)
	}
	base := time.Date(2026, 12, 1, 12, 0, 0, 0, time.UTC)
	ethUsdc := []Snapshot{
		pairSnapshot(base,
			Observation{Provider: "0x", Executable: true, AmountOut: "100", ETA: 30},
			Observation{Provider: "paraswap", Executable: true, AmountOut: "99", ETA: 60},
		),
		pairSnapshot(base.Add(time.Minute),
			Observation{Provider: "0x", Executable: true, AmountOut: "101", ETA: 30},
			Observation{Provider: "paraswap", Executable: true, AmountOut: "100", ETA: 60},
		),
	}
	solUsdc := Snapshot{
		RecordedAt:  base.Add(2 * time.Minute),
		FromChainID: "solana:5eykt4UsFv8P8NJdTREpY1vzqKqZKvdp",
		ToChainID:   "eip155:8453",
		FromToken:   models.TokenRef{Symbol: "SOL", Decimals: 9},
		ToToken:     models.TokenRef{Symbol: "USDC", Decimals: 6},
		Quotes:      []Observation{{Provider: "bungee", Executable: true, AmountOut: "150"}},
	}
	solUsdc.computeSpread()
	nonExecutable := Snapshot{
		RecordedAt:  base.Add(3 * time.Minute),
		FromChainID: "tron:728126428",
		ToChainID:   "tron:728126428",
		FromToken:   models.TokenRef{Symbol: "USDT", Decimals: 6},
		ToToken:     models.TokenRef{Symbol: "TRX", Decimals: 6},
		Quotes:      []Observation{{Provider: "demo", Executable: false, AmountOut: "1"}},
	}
	for _, snapshot := range append(ethUsdc, solUsdc, nonExecutable) {
		if err := store.Record(snapshot); err != nil {
			t.Fatalf("record: %v", err)
		}
	}

	pairs := store.Compare(Filter{})
	if len(pairs) != 2 {
		t.Fatalf("pairs = %+v", pairs)
	}
	first := pairs[0]
	if first.FromToken != "ETH" || first.ToToken != "USDC" || first.Summary.Samples != 2 {
		t.Fatalf("first pair = %+v", first)
	}
	if first.Summary.BestProvider != "0x" || first.Summary.AverageSpreadPercent != "1" {
		t.Fatalf("first summary = %+v", first.Summary)
	}
	if len(first.Providers) != 2 || first.Providers[0].Provider != "0x" || first.Providers[0].Wins != 2 {
		t.Fatalf("first providers = %+v", first.Providers)
	}
	second := pairs[1]
	if second.FromToken != "SOL" || second.ToToken != "USDC" || second.Summary.Samples != 1 {
		t.Fatalf("second pair = %+v", second)
	}

	recent := store.Compare(Filter{Since: base.Add(90 * time.Second)})
	if len(recent) != 1 || recent[0].FromToken != "SOL" {
		t.Fatalf("recent pairs = %+v", recent)
	}
	if filtered := store.Compare(Filter{FromChainID: "eip155:56"}); len(filtered) != 0 || filtered == nil {
		t.Fatalf("empty compare = %+v", filtered)
	}
	var nilStore *Store
	if got := nilStore.Compare(Filter{}); got == nil || len(got) != 0 {
		t.Fatalf("nil store compare = %+v", got)
	}
}
