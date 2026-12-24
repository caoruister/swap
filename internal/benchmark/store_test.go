package benchmark

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestRecordPersistenceAndSummary(t *testing.T) {
	path := filepath.Join(t.TempDir(), "nested", "benchmark.jsonl")
	store, err := NewStore(Options{Path: path, Max: 10})
	if err != nil {
		t.Fatalf("NewStore: %v", err)
	}
	base := time.Date(2026, 12, 24, 10, 0, 0, 0, time.UTC)
	first, err := store.Record(Sample{
		RecordedAt:              base,
		Wallet:                  " OKX ",
		FromChainID:             "bip122:000000000019d6689c085ae165831e93",
		ToChainID:               "tron:728126428",
		FromChainName:           "Bitcoin",
		ToChainName:             "Tron",
		FromToken:               "btc",
		ToToken:                 "usdt",
		Amount:                  "0.1",
		WalletAmountOut:         "100",
		SwapMeshWalletAmountOut: "102",
		SwapMeshWalletProvider:  "LI.FI",
		SwapMeshDirectAmountOut: "104",
		SwapMeshDirectProvider:  "changenow",
		Method:                  "script",
	})
	if err != nil {
		t.Fatalf("Record first: %v", err)
	}
	if first.ID == "" || first.Wallet != "okx" || first.FromToken != "BTC" || first.Method != "script" {
		t.Fatalf("normalized sample = %+v", first)
	}
	if _, err := store.Record(Sample{
		RecordedAt:              base.Add(time.Minute),
		Wallet:                  "okx",
		FromChainID:             "bip122:000000000019d6689c085ae165831e93",
		ToChainID:               "tron:728126428",
		FromChainName:           "Bitcoin",
		ToChainName:             "Tron",
		FromToken:               "BTC",
		ToToken:                 "USDT",
		Amount:                  "0.1",
		WalletAmountOut:         "100",
		SwapMeshWalletAmountOut: "100",
		SwapMeshWalletProvider:  "lifi",
		SwapMeshDirectAmountOut: "98",
		SwapMeshDirectProvider:  "changenow",
	}); err != nil {
		t.Fatalf("Record second: %v", err)
	}
	if _, err := store.Record(Sample{
		RecordedAt:      base.Add(2 * time.Minute),
		Wallet:          "metamask",
		FromChainID:     "eip155:1",
		ToChainID:       "bitcoin",
		FromChainName:   "Ethereum",
		ToChainName:     "Bitcoin",
		FromToken:       "ETH",
		ToToken:         "BTC",
		Amount:          "1",
		WalletAmountOut: "0.05",
	}); err != nil {
		t.Fatalf("Record third: %v", err)
	}
	if _, err := os.Stat(path); err != nil {
		t.Fatalf("benchmark file not created: %v", err)
	}

	reloaded, err := NewStore(Options{Path: path, Max: 10})
	if err != nil {
		t.Fatalf("reload: %v", err)
	}
	samples := reloaded.Samples()
	if len(samples) != 3 {
		t.Fatalf("reloaded samples = %d want 3", len(samples))
	}
	summary := reloaded.Summary(10)
	if summary.Totals.Samples != 3 || summary.Totals.Wallets != 2 || summary.Totals.Pairs != 2 {
		t.Fatalf("totals = %+v", summary.Totals)
	}
	if summary.Totals.SwapMeshBetter != 1 || summary.Totals.SwapMeshBetterPercent != "33.33" {
		t.Fatalf("better totals = %+v", summary.Totals)
	}
	if summary.Totals.AverageBestDiffPercent != "2.00" {
		t.Fatalf("average best diff = %q want 2.00", summary.Totals.AverageBestDiffPercent)
	}
	if len(summary.Wallets) != 2 || summary.Wallets[0].Wallet != "metamask" || summary.Wallets[1].Wallet != "okx" {
		t.Fatalf("wallets = %+v", summary.Wallets)
	}
	okx := summary.Wallets[1]
	if okx.Samples != 2 || okx.SwapMeshBetter != 1 || okx.SwapMeshBetterPercent != "50.00" {
		t.Fatalf("okx summary = %+v", okx)
	}
	if okx.AvgWalletRouteDiffPercent != "1.00" || okx.AvgDirectRouteDiffPercent != "1.00" || okx.AvgBestDiffPercent != "2.00" {
		t.Fatalf("okx diffs = %+v", okx)
	}
	if okx.WalletRouteSamples != 2 || okx.DirectRouteSamples != 2 {
		t.Fatalf("okx route sample counts = %+v", okx)
	}
	if len(summary.Pairs) != 2 || summary.Pairs[0].Samples != 2 || summary.Pairs[0].FromChainID != "bip122:000000000019d6689c085ae165831e93" {
		t.Fatalf("pairs = %+v", summary.Pairs)
	}
	if summary.Pairs[0].AverageWalletAmountOut != "100" || summary.Pairs[0].AverageSwapMeshWalletOut != "101" || summary.Pairs[0].AverageSwapMeshDirectOut != "101" {
		t.Fatalf("pair averages = %+v", summary.Pairs[0])
	}
	if len(summary.Recent) != 3 || summary.Recent[0].Wallet != "metamask" || summary.Recent[0].SwapMeshBestAmountOut != "" {
		t.Fatalf("recent = %+v", summary.Recent)
	}
	if summary.Recent[1].SwapMeshBestAmountOut != "100" || summary.Recent[1].SwapMeshBestProvider != "lifi" || summary.Recent[1].SwapMeshBetter {
		t.Fatalf("recent second = %+v", summary.Recent[1])
	}
	if summary.Recent[2].SwapMeshBestAmountOut != "104" || summary.Recent[2].BestDiffPercent != "4.00" || !summary.Recent[2].SwapMeshBetter {
		t.Fatalf("recent first = %+v", summary.Recent[2])
	}
}

func TestRecordBoundsSamplesAndRewritesFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "benchmark.jsonl")
	store, err := NewStore(Options{Path: path, Max: 2})
	if err != nil {
		t.Fatalf("NewStore: %v", err)
	}
	base := time.Date(2026, 12, 24, 10, 0, 0, 0, time.UTC)
	for i := 0; i < 3; i++ {
		if _, err := store.Record(Sample{
			RecordedAt:      base.Add(time.Duration(i) * time.Minute),
			Wallet:          "okx",
			FromChainID:     "eip155:1",
			ToChainID:       "eip155:1",
			FromToken:       "ETH",
			ToToken:         "USDC",
			Amount:          "1",
			WalletAmountOut: "100",
		}); err != nil {
			t.Fatalf("record %d: %v", i, err)
		}
	}
	if got := store.Samples(); len(got) != 2 || !got[0].RecordedAt.Equal(base.Add(time.Minute)) {
		t.Fatalf("bounded samples = %+v", got)
	}
	reloaded, err := NewStore(Options{Path: path, Max: 2})
	if err != nil {
		t.Fatalf("reload: %v", err)
	}
	if got := reloaded.Samples(); len(got) != 2 || !got[0].RecordedAt.Equal(base.Add(time.Minute)) {
		t.Fatalf("reloaded bounded samples = %+v", got)
	}
}

func TestNormalizeWalletLabel(t *testing.T) {
	got, err := NormalizeWalletLabel(" MetaMask ")
	if err != nil || got != "metamask" {
		t.Fatalf("NormalizeWalletLabel = (%q, %v)", got, err)
	}
	for _, bad := range []string{"", "bad wallet", "wallet!", "this-label-is-far-too-long-to-accept-here"} {
		if _, err := NormalizeWalletLabel(bad); err == nil {
			t.Errorf("NormalizeWalletLabel(%q) should fail", bad)
		}
	}
}
