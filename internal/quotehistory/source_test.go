package quotehistory

import (
	"testing"
	"time"

	"github.com/lfaoro/swap/internal/models"
)

func TestSourceFilterAndNewSnapshot(t *testing.T) {
	store, err := NewStore(Options{})
	if err != nil {
		t.Fatalf("new store: %v", err)
	}
	base := time.Date(2026, 12, 24, 10, 0, 0, 0, time.UTC)
	if err := store.Record(NewSnapshot(Snapshot{
		RecordedAt:  base,
		Source:      SourceDirect,
		FromChainID: "bip122:000000000019d6689c085ae165831e93",
		ToChainID:   "tron:728126428",
		FromToken:   models.TokenRef{Symbol: "BTC", Decimals: 8},
		ToToken:     models.TokenRef{Symbol: "USDT", Decimals: 6},
		Quotes: []Observation{
			{Provider: "sideshift", Executable: true, AmountOut: "4650"},
			{Provider: "changenow", Executable: true, AmountOut: "4670"},
			{Provider: "quoteonly", Executable: false, AmountOut: "4800"},
		},
	})); err != nil {
		t.Fatalf("record direct: %v", err)
	}
	if err := store.Record(NewSnapshot(Snapshot{
		RecordedAt:  base.Add(time.Minute),
		Source:      SourceWallet,
		FromChainID: "eip155:1",
		ToChainID:   "eip155:1",
		FromToken:   models.TokenRef{Symbol: "ETH", Decimals: 18},
		ToToken:     models.TokenRef{Symbol: "USDC", Decimals: 6},
		Quotes:      []Observation{{Provider: "lifi", Executable: true, AmountOut: "2000"}},
	})); err != nil {
		t.Fatalf("record wallet: %v", err)
	}
	// Legacy snapshots without a source are treated as wallet snapshots.
	if err := store.Record(Snapshot{
		RecordedAt:  base.Add(2 * time.Minute),
		FromChainID: "eip155:1",
		ToChainID:   "eip155:1",
		FromToken:   models.TokenRef{Symbol: "ETH", Decimals: 18},
		ToToken:     models.TokenRef{Symbol: "USDC", Decimals: 6},
		Quotes:      []Observation{{Provider: "0x", Executable: true, AmountOut: "1990"}},
	}); err != nil {
		t.Fatalf("record legacy: %v", err)
	}

	direct := store.List(Filter{Source: SourceDirect}, 10)
	if len(direct) != 1 || direct[0].Source != SourceDirect || direct[0].BestProvider != "changenow" || direct[0].BestAmountOut != "4670" {
		t.Fatalf("direct snapshots = %+v", direct)
	}
	wallet := store.List(Filter{Source: SourceWallet}, 10)
	if len(wallet) != 2 {
		t.Fatalf("wallet snapshots = %+v", wallet)
	}
	all := store.List(Filter{}, 10)
	if len(all) != 3 {
		t.Fatalf("all snapshots = %+v", all)
	}
	stats := store.Stats(Filter{Source: SourceDirect})
	if len(stats.Providers) != 3 || stats.Summary.Samples != 1 || stats.Summary.BestProvider != "changenow" {
		t.Fatalf("direct stats = %+v", stats)
	}
	compare := store.Compare(Filter{Source: SourceDirect})
	if len(compare) != 1 || compare[0].FromToken != "BTC" || compare[0].ToToken != "USDT" {
		t.Fatalf("direct compare = %+v", compare)
	}
}
