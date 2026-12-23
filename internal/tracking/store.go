// Package tracking stores and polls cross-chain swap status records.
package tracking

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"

	"github.com/lfaoro/swap/internal/models"
)

// Store keeps swap records in memory and optionally persists them to a JSON
// file so history survives process restarts.
type Store struct {
	mu      sync.RWMutex
	path    string
	records map[string]models.SwapRecord
}

// NewStore creates a store. When path is empty records are memory-only.
func NewStore(path string) (*Store, error) {
	s := &Store{
		path:    strings.TrimSpace(path),
		records: make(map[string]models.SwapRecord),
	}
	if s.path == "" {
		return s, nil
	}
	if err := s.load(); err != nil {
		return nil, err
	}
	return s, nil
}

func (s *Store) load() error {
	data, err := os.ReadFile(s.path)
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	if err != nil {
		return fmt.Errorf("read tracking store %s: %w", s.path, err)
	}
	if strings.TrimSpace(string(data)) == "" {
		return nil
	}
	var records []models.SwapRecord
	if err := json.Unmarshal(data, &records); err != nil {
		return fmt.Errorf("decode tracking store %s: %w", s.path, err)
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, rec := range records {
		if rec.ID != "" {
			s.records[rec.ID] = rec
		}
	}
	return nil
}

// Upsert inserts or replaces a record and persists it when configured.
func (s *Store) Upsert(rec models.SwapRecord) error {
	if strings.TrimSpace(rec.ID) == "" {
		return fmt.Errorf("tracking record id is required")
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	s.records[rec.ID] = rec
	if s.path == "" {
		return nil
	}
	return s.saveLocked()
}

// Get returns a record by tracking id.
func (s *Store) Get(id string) (models.SwapRecord, bool) {
	id = strings.TrimSpace(id)
	if id == "" {
		return models.SwapRecord{}, false
	}
	s.mu.RLock()
	defer s.mu.RUnlock()
	rec, ok := s.records[id]
	return rec, ok
}

// FindBySenderTxHash returns an existing record matching sender and tx hash.
// Sender comparison is case-insensitive; transaction hashes are exact.
func (s *Store) FindBySenderTxHash(sender, txHash string) (models.SwapRecord, bool) {
	if s == nil {
		return models.SwapRecord{}, false
	}
	sender = strings.TrimSpace(sender)
	txHash = strings.TrimSpace(txHash)
	if sender == "" || txHash == "" {
		return models.SwapRecord{}, false
	}
	s.mu.RLock()
	defer s.mu.RUnlock()
	for _, rec := range s.records {
		if strings.EqualFold(strings.TrimSpace(rec.Sender), sender) &&
			strings.TrimSpace(rec.TxHash) == txHash {
			return rec, true
		}
	}
	return models.SwapRecord{}, false
}

// ListBySender returns records sent from address, newest first.
func (s *Store) ListBySender(address string, limit int) []models.SwapRecord {
	if s == nil {
		return []models.SwapRecord{}
	}
	address = strings.TrimSpace(address)
	if address == "" {
		return []models.SwapRecord{}
	}
	s.mu.RLock()
	out := make([]models.SwapRecord, 0)
	for _, rec := range s.records {
		if strings.EqualFold(strings.TrimSpace(rec.Sender), address) {
			out = append(out, rec)
		}
	}
	s.mu.RUnlock()
	sort.SliceStable(out, func(i, j int) bool {
		if out[i].CreatedAt.Equal(out[j].CreatedAt) {
			return out[i].ID > out[j].ID
		}
		return out[i].CreatedAt.After(out[j].CreatedAt)
	})
	if limit > 0 && len(out) > limit {
		out = out[:limit]
	}
	return out
}

// All returns every stored record, newest first.
func (s *Store) All() []models.SwapRecord {
	if s == nil {
		return []models.SwapRecord{}
	}
	s.mu.RLock()
	out := make([]models.SwapRecord, 0, len(s.records))
	for _, rec := range s.records {
		out = append(out, rec)
	}
	s.mu.RUnlock()
	sort.SliceStable(out, func(i, j int) bool {
		if out[i].CreatedAt.Equal(out[j].CreatedAt) {
			return out[i].ID > out[j].ID
		}
		return out[i].CreatedAt.After(out[j].CreatedAt)
	})
	return out
}

// Len returns the number of stored records.
func (s *Store) Len() int {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return len(s.records)
}

func (s *Store) saveLocked() error {
	dir := filepath.Dir(s.path)
	if dir != "." && dir != "" {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			return fmt.Errorf("create tracking directory: %w", err)
		}
	}
	records := make([]models.SwapRecord, 0, len(s.records))
	for _, rec := range s.records {
		records = append(records, rec)
	}
	sort.Slice(records, func(i, j int) bool {
		if records[i].CreatedAt.Equal(records[j].CreatedAt) {
			return records[i].ID < records[j].ID
		}
		return records[i].CreatedAt.Before(records[j].CreatedAt)
	})
	data, err := json.MarshalIndent(records, "", "  ")
	if err != nil {
		return fmt.Errorf("encode tracking store: %w", err)
	}
	tmp, err := os.CreateTemp(dir, ".swap-tracking-*.tmp")
	if err != nil {
		return fmt.Errorf("create tracking temp file: %w", err)
	}
	tmpName := tmp.Name()
	cleanup := func() {
		_ = tmp.Close()
		_ = os.Remove(tmpName)
	}
	if _, err := tmp.Write(data); err != nil {
		cleanup()
		return fmt.Errorf("write tracking store: %w", err)
	}
	if err := tmp.Chmod(0o600); err != nil {
		cleanup()
		return fmt.Errorf("chmod tracking store: %w", err)
	}
	if err := tmp.Close(); err != nil {
		_ = os.Remove(tmpName)
		return fmt.Errorf("close tracking store: %w", err)
	}
	if err := os.Rename(tmpName, s.path); err != nil {
		_ = os.Remove(tmpName)
		return fmt.Errorf("replace tracking store: %w", err)
	}
	return nil
}
