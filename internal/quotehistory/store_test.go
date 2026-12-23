package quotehistory

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/lfaoro/swap/internal/models"
)

func testSnapshot(recordedAt time.Time, from, to, fromToken, toToken string, quotes ...Observation) Snapshot {
	return Snapshot{
		RecordedAt:  recordedAt,
		FromChainID: from,
		ToChainID:   to,
		FromToken:   models.TokenRef{ChainID: from, Symbol: fromToken, Decimals: 8},
		ToToken:     models.TokenRef{ChainID: to, Symbol: toToken, Decimals: 6},
		AmountIn:    "0.1",
		Side:        models.SideExactIn,
		Quotes:      quotes,
	}
}

func obs(provider, amountOut string, executable bool) Observation {
	return Observation{Provider: provider, Executable: executable, AmountOut: amountOut}
}

func TestFromResponseComputesSpreadAndDropsWalletData(t *testing.T) {
	req := models.QuoteRequest{
		FromChainID: "bip122:000000000019d6689c085ae165831e93",
		ToChainID:   "eip155:1",
		Amount:      "0.1",
		Sender:      "bc1qxy2kgdygjrsqtzq2n0yrf2493p83kkfjhx0wlh",
		Recipient:   "0x552008c0f6870c2f77e5cC1d2eb9bdff03e30Ea0",
		RefundTo:    "bc1qxy2kgdygjrsqtzq2n0yrf2493p83kkfjhx0wlh",
	}
	resp := models.QuoteResponse{
		RequestID:   "RQ-abc123",
		FromChainID: req.FromChainID,
		ToChainID:   req.ToChainID,
		FromToken:   models.TokenRef{Symbol: "BTC", Decimals: 8},
		ToToken:     models.TokenRef{Symbol: "USDT", Decimals: 6},
		Side:        models.SideExactIn,
		Quotes: []models.Quote{
			{Provider: "lifi", Executable: true, AmountOut: "9842.16", ETA: 720, Risk: models.RiskAssessment{Level: "low"}},
			{Provider: "bungee", Executable: true, AmountOut: "9816.32", ETA: 180},
			{Provider: "rango", Executable: false, AmountOut: "9900", ProviderType: "mock"},
		},
	}

	snapshot := FromResponse(req, resp)
	if snapshot.ID != "QS-abc123" {
		t.Fatalf("ID=%q want QS-abc123", snapshot.ID)
	}
	if snapshot.BestProvider != "lifi" || snapshot.BestAmountOut != "9842.16" {
		t.Fatalf("best = %q %q", snapshot.BestProvider, snapshot.BestAmountOut)
	}
	if snapshot.WorstAmountOut != "9816.32" || snapshot.Spread != "25.84" {
		t.Fatalf("worst=%q spread=%q", snapshot.WorstAmountOut, snapshot.Spread)
	}
	if snapshot.SpreadPercent != "0.26" {
		t.Fatalf("spread percent=%q want 0.26", snapshot.SpreadPercent)
	}
	if len(snapshot.Quotes) != 3 {
		t.Fatalf("observations len=%d want 3", len(snapshot.Quotes))
	}
	if snapshot.Quotes[2].Executable || snapshot.Quotes[2].ProviderType != "mock" {
		t.Fatalf("non-executable quote lost flags: %+v", snapshot.Quotes[2])
	}

	encoded, err := json.Marshal(snapshot)
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
	payload := string(encoded)
	for _, secret := range []string{req.Sender, req.Recipient} {
		if strings.Contains(payload, secret) {
			t.Fatalf("snapshot leaked wallet address %q: %s", secret, payload)
		}
	}
}

func TestStoreRecordListFilterAndPersistence(t *testing.T) {
	path := filepath.Join(t.TempDir(), "nested", "quote-history.jsonl")
	store, err := NewStore(Options{Path: path, Max: 3})
	if err != nil {
		t.Fatalf("new store: %v", err)
	}
	base := time.Date(2026, 12, 1, 12, 0, 0, 0, time.UTC)
	btcToEth := testSnapshot(base, "bitcoin", "eip155:1", "BTC", "USDT", obs("lifi", "9842.16", true))
	btcToEth.ID = "one"
	solToBase := testSnapshot(base.Add(time.Minute), "solana", "eip155:8453", "SOL", "USDC", obs("bungee", "120", true))
	solToBase.ID = "two"
	ethToBtc := testSnapshot(base.Add(2*time.Minute), "eip155:1", "bitcoin", "ETH", "BTC", obs("relay", "1.5", true))
	ethToBtc.ID = "three"
	extra := testSnapshot(base.Add(3*time.Minute), "eip155:1", "bitcoin", "ETH", "BTC", obs("relay", "1.6", true))
	extra.ID = "four"

	for _, snapshot := range []Snapshot{btcToEth, solToBase, ethToBtc, extra} {
		if err := store.Record(snapshot); err != nil {
			t.Fatalf("record %s: %v", snapshot.ID, err)
		}
	}

	all := store.List(Filter{}, 0)
	if len(all) != 3 {
		t.Fatalf("retained=%d want 3", len(all))
	}
	if all[0].ID != "four" || all[2].ID != "two" {
		t.Fatalf("newest-first order = %s ... %s", all[0].ID, all[2].ID)
	}

	filtered := store.List(Filter{FromChainID: "eip155:1", ToToken: "btc"}, 10)
	if len(filtered) != 2 || filtered[0].ID != "four" {
		t.Fatalf("filtered = %+v", filtered)
	}

	limited := store.List(Filter{FromChainID: "eip155:1"}, 1)
	if len(limited) != 1 || limited[0].ID != "four" {
		t.Fatalf("limited = %+v", limited)
	}

	byProvider := store.List(Filter{Provider: "BUNGEE"}, 10)
	if len(byProvider) != 1 || byProvider[0].ID != "two" {
		t.Fatalf("provider filtered = %+v", byProvider)
	}

	reloaded, err := NewStore(Options{Path: path, Max: 3})
	if err != nil {
		t.Fatalf("reload store: %v", err)
	}
	persisted := reloaded.List(Filter{}, 0)
	if len(persisted) != 3 || persisted[0].ID != "four" || persisted[2].ID != "two" {
		t.Fatalf("persisted = %+v", persisted)
	}
}

func TestStorePrunesExpiredSnapshots(t *testing.T) {
	now := time.Date(2026, 12, 1, 12, 0, 0, 0, time.UTC)
	store, err := NewStore(Options{TTL: time.Hour})
	if err != nil {
		t.Fatalf("new store: %v", err)
	}
	store.now = func() time.Time { return now }

	old := testSnapshot(now.Add(-2*time.Hour), "eip155:1", "eip155:1", "ETH", "USDC", obs("0x", "100", true))
	old.ID = "old"
	if err := store.Record(old); err != nil {
		t.Fatalf("record old: %v", err)
	}
	fresh := testSnapshot(now, "eip155:1", "eip155:1", "ETH", "USDC", obs("0x", "100", true))
	fresh.ID = "fresh"
	if err := store.Record(fresh); err != nil {
		t.Fatalf("record fresh: %v", err)
	}
	list := store.List(Filter{}, 0)
	if len(list) != 1 || list[0].ID != "fresh" {
		t.Fatalf("pruned list = %+v", list)
	}
}

func TestStoreLoadsExistingJSONLFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "history.jsonl")
	snapshot := testSnapshot(time.Now().UTC(), "eip155:1", "eip155:1", "ETH", "USDC", obs("0x", "100", true))
	snapshot.ID = "existing"
	line, err := json.Marshal(snapshot)
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
	if err := os.WriteFile(path, append(line, '\n'), 0o644); err != nil {
		t.Fatalf("write file: %v", err)
	}

	store, err := NewStore(Options{Path: path})
	if err != nil {
		t.Fatalf("new store: %v", err)
	}
	list := store.List(Filter{}, 0)
	if len(list) != 1 || list[0].ID != "existing" {
		t.Fatalf("loaded = %+v", list)
	}
}
