package tracking

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/lfaoro/swap/internal/models"
)

func TestStoreFilePersistsAcrossInstances(t *testing.T) {
	path := filepath.Join(t.TempDir(), "nested", "tracking.json")
	store, err := NewStore(path)
	if err != nil {
		t.Fatalf("NewStore: %v", err)
	}
	now := time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)
	rec := models.SwapRecord{
		SwapStatusResponse: models.SwapStatusResponse{
			ID:        "swp-1",
			Provider:  "lifi",
			TxHash:    "0xabc",
			Status:    models.SwapStatusPending,
			UpdatedAt: now,
		},
		Sender:    "0xSENDER",
		CreatedAt: now,
	}
	if err := store.Upsert(rec); err != nil {
		t.Fatalf("Upsert: %v", err)
	}
	if _, err := os.Stat(path); err != nil {
		t.Fatalf("tracking file not created: %v", err)
	}

	reloaded, err := NewStore(path)
	if err != nil {
		t.Fatalf("reload NewStore: %v", err)
	}
	if reloaded.Len() != 1 {
		t.Fatalf("reloaded len = %d want 1", reloaded.Len())
	}
	got, ok := reloaded.Get("swp-1")
	if !ok || got.Provider != "lifi" || got.TxHash != "0xabc" || got.Sender != "0xSENDER" {
		t.Fatalf("reloaded record = %+v ok=%v", got, ok)
	}
}

func TestStoreListBySenderOrdersAndLimits(t *testing.T) {
	store, _ := NewStore("")
	t0 := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	records := []models.SwapRecord{
		{SwapStatusResponse: models.SwapStatusResponse{ID: "old", Provider: "lifi"}, Sender: "0xAbC", CreatedAt: t0},
		{SwapStatusResponse: models.SwapStatusResponse{ID: "other", Provider: "lifi"}, Sender: "0xdef", CreatedAt: t0.Add(time.Hour)},
		{SwapStatusResponse: models.SwapStatusResponse{ID: "new", Provider: "rango"}, Sender: "0xabc", CreatedAt: t0.Add(2 * time.Hour)},
	}
	for _, rec := range records {
		if err := store.Upsert(rec); err != nil {
			t.Fatalf("Upsert: %v", err)
		}
	}
	list := store.ListBySender("0xABC", 10)
	if len(list) != 2 || list[0].ID != "new" || list[1].ID != "old" {
		t.Fatalf("list = %+v", list)
	}
	limited := store.ListBySender("0xabc", 1)
	if len(limited) != 1 || limited[0].ID != "new" {
		t.Fatalf("limited = %+v", limited)
	}
	if got := store.ListBySender("", 10); len(got) != 0 {
		t.Fatalf("empty address list = %+v", got)
	}
}

func TestStoreGetAndValidation(t *testing.T) {
	store, _ := NewStore("")
	if _, ok := store.Get("missing"); ok {
		t.Fatal("missing record should not exist")
	}
	if err := store.Upsert(models.SwapRecord{}); err == nil {
		t.Fatal("expected error for missing id")
	}
}
