package feerecord

import (
	"testing"
	"time"
)

func TestKeyNormalizesRouteFields(t *testing.T) {
	a := Key(" OKX ", "0xAbC", "eip155:1", "eip155:42161", "eth", "usdc", "0.1000")
	b := Key("okx", "0xabc", "EIP155:1", "eip155:42161", "ETH", "USDC", "0.1")
	if a != b {
		t.Fatalf("keys differ: %q vs %q", a, b)
	}
	if c := Key("okx", "0xabc", "eip155:1", "eip155:42161", "ETH", "USDC", "1"); c == a {
		t.Fatalf("different amounts should not share a key: %q", c)
	}
}

func TestLedgerRecordLookupAndExpiry(t *testing.T) {
	now := time.Date(2026, 12, 26, 12, 0, 0, 0, time.UTC)
	ledger := NewLedger(Options{TTL: time.Minute, Now: func() time.Time { return now }})

	key := Key("okx", "0xabc", "eip155:1", "eip155:1", "ETH", "USDC", "1")
	ledger.Record(key, Snapshot{Provider: "okx", AmountIn: "1", AmountInUSD: "1557.39", FeeUSD: "1.56"})

	snap, ok := ledger.Lookup(key)
	if !ok || snap.FeeUSD != "1.56" || snap.AmountInUSD != "1557.39" {
		t.Fatalf("lookup = %+v ok=%v", snap, ok)
	}
	if ledger.entries[key].snapshot.RecordedAt.IsZero() {
		t.Fatalf("recorded_at not defaulted: %+v", ledger.entries[key].snapshot)
	}

	now = now.Add(2 * time.Minute)
	if _, ok := ledger.Lookup(key); ok {
		t.Fatal("expired snapshot should not be returned")
	}
	if ledger.Len() != 0 {
		t.Fatalf("expired entries not pruned: len=%d", ledger.Len())
	}
}

func TestLedgerEvictsOldestWhenFull(t *testing.T) {
	now := time.Date(2026, 12, 26, 12, 0, 0, 0, time.UTC)
	ledger := NewLedger(Options{Max: 2, TTL: time.Hour, Now: func() time.Time { return now }})

	ledger.Record("a", Snapshot{FeeUSD: "1"})
	now = now.Add(time.Second)
	ledger.Record("b", Snapshot{FeeUSD: "2"})
	now = now.Add(time.Second)
	ledger.Record("c", Snapshot{FeeUSD: "3"})

	if ledger.Len() != 2 {
		t.Fatalf("len = %d, want 2", ledger.Len())
	}
	if _, ok := ledger.Lookup("a"); ok {
		t.Fatal("oldest entry should be evicted")
	}
	if _, ok := ledger.Lookup("c"); !ok {
		t.Fatal("newest entry should be kept")
	}
}

func TestNilLedgerIsSafe(t *testing.T) {
	var ledger *Ledger
	ledger.Record("a", Snapshot{})
	if _, ok := ledger.Lookup("a"); ok {
		t.Fatal("nil ledger should not return snapshots")
	}
	if ledger.Len() != 0 {
		t.Fatal("nil ledger should report zero entries")
	}
}
