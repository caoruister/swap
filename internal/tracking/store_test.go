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

func TestStoreFindBySenderTxHashUsesCaseInsensitiveSenderAndExactHash(t *testing.T) {
	store, _ := NewStore("")
	records := []models.SwapRecord{
		{SwapStatusResponse: models.SwapStatusResponse{ID: "one", Provider: "lifi", TxHash: "abcXYZ"}, Sender: "0xAbC"},
		{SwapStatusResponse: models.SwapStatusResponse{ID: "two", Provider: "lifi", TxHash: "abcxyz"}, Sender: "0xabc"},
	}
	for _, rec := range records {
		if err := store.Upsert(rec); err != nil {
			t.Fatalf("Upsert: %v", err)
		}
	}
	got, ok := store.FindBySenderTxHash("0xABC", "abcXYZ")
	if !ok || got.ID != "one" {
		t.Fatalf("exact hash lookup = %+v ok=%v", got, ok)
	}
	got, ok = store.FindBySenderTxHash("0xabc", "abcxyz")
	if !ok || got.ID != "two" {
		t.Fatalf("case-sensitive hash lookup = %+v ok=%v", got, ok)
	}
	if _, ok := store.FindBySenderTxHash("0xabc", "missing"); ok {
		t.Fatal("unexpected match for missing hash")
	}
}

func TestStoreAllReturnsNewestFirst(t *testing.T) {
	store, _ := NewStore("")
	t0 := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	for _, rec := range []models.SwapRecord{
		{SwapStatusResponse: models.SwapStatusResponse{ID: "old", Provider: "lifi"}, CreatedAt: t0},
		{SwapStatusResponse: models.SwapStatusResponse{ID: "new", Provider: "rango"}, CreatedAt: t0.Add(time.Hour)},
	} {
		if err := store.Upsert(rec); err != nil {
			t.Fatalf("Upsert: %v", err)
		}
	}
	all := store.All()
	if len(all) != 2 || all[0].ID != "new" || all[1].ID != "old" {
		t.Fatalf("All = %+v", all)
	}
	var nilStore *Store
	if len(nilStore.All()) != 0 {
		t.Fatal("nil store should return empty records")
	}
}
