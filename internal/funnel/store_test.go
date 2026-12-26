package funnel

import (
	"path/filepath"
	"testing"
	"time"
)

func TestStoreRecordCountAndPrune(t *testing.T) {
	store, err := NewStore(Options{Max: 5, TTL: time.Hour})
	if err != nil {
		t.Fatalf("NewStore: %v", err)
	}
	now := time.Date(2026, 12, 26, 12, 0, 0, 0, time.UTC)
	store.now = func() time.Time { return now }

	if err := store.Record(StageBuild, SourceWallet); err != nil {
		t.Fatalf("Record: %v", err)
	}
	now = now.Add(30 * time.Minute)
	if err := store.Record(StageBuild, SourceWallet); err != nil {
		t.Fatalf("Record: %v", err)
	}
	if err := store.Record(StageBuild, "other"); err != nil {
		t.Fatalf("Record: %v", err)
	}
	if err := store.Record("  ", SourceWallet); err != nil {
		t.Fatalf("Record blank stage: %v", err)
	}

	if got := store.Count(StageBuild, SourceWallet, time.Time{}); got != 2 {
		t.Fatalf("wallet build count = %d want 2", got)
	}
	if got := store.Count(StageBuild, "", time.Time{}); got != 3 {
		t.Fatalf("all source build count = %d want 3", got)
	}
	if got := store.Count(StageBuild, SourceWallet, now); got != 1 {
		t.Fatalf("since count = %d want 1", got)
	}

	// Retention drops events once they are older than TTL.
	now = now.Add(2 * time.Hour)
	if err := store.Record(StageBuild, SourceWallet); err != nil {
		t.Fatalf("Record after TTL: %v", err)
	}
	if got := store.Count(StageBuild, "", time.Time{}); got != 1 {
		t.Fatalf("retained count after TTL = %d want 1", got)
	}

	// Max bounds the retained event count.
	for i := 0; i < 8; i++ {
		if err := store.Record(StageBuild, SourceWallet); err != nil {
			t.Fatalf("Record %d: %v", i, err)
		}
	}
	if got := store.Count(StageBuild, "", time.Time{}); got != 5 {
		t.Fatalf("retained count after max = %d want 5", got)
	}
}

func TestStorePersistsEvents(t *testing.T) {
	path := filepath.Join(t.TempDir(), "funnel.jsonl")
	store, err := NewStore(Options{Path: path, Max: 10, TTL: 24 * time.Hour})
	if err != nil {
		t.Fatalf("NewStore: %v", err)
	}
	if got := store.Path(); got != path {
		t.Fatalf("path = %q want %q", got, path)
	}
	if err := store.Record(StageBuild, SourceWallet); err != nil {
		t.Fatalf("Record: %v", err)
	}
	if err := store.Record(StageBuild, SourceWallet); err != nil {
		t.Fatalf("Record: %v", err)
	}

	reloaded, err := NewStore(Options{Path: path, Max: 10, TTL: 24 * time.Hour})
	if err != nil {
		t.Fatalf("reload: %v", err)
	}
	if got := reloaded.Count(StageBuild, SourceWallet, time.Time{}); got != 2 {
		t.Fatalf("reloaded count = %d want 2", got)
	}
}
