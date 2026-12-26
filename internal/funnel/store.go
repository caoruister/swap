// Package funnel records server-observed swap funnel stage events (for example
// wallet swap builds) that are not already persisted by other stores.
package funnel

import (
	"bufio"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"
)

const (
	// StageBuild marks a wallet-signed swap transaction built by /v1/swap/build.
	StageBuild = "build"
	// StageIntent marks a client-reported execution intent: a wallet connect
	// attempt or opening the direct transfer flow.
	StageIntent = "intent"
	// SourceWallet marks events from the wallet-signed execution flow.
	SourceWallet = "wallet"
	// SourceDirect marks events from the direct-transfer (no wallet) flow.
	SourceDirect = "direct"

	// DefaultMaxEvents bounds the in-memory and on-disk event count.
	DefaultMaxEvents = 10000
	// DefaultRetention drops events older than this duration.
	DefaultRetention = 30 * 24 * time.Hour
)

// Event is one funnel stage occurrence.
type Event struct {
	Stage  string    `json:"stage"`
	Source string    `json:"source"`
	At     time.Time `json:"at"`
}

// Options configures an event store.
type Options struct {
	// Path enables newline-delimited JSON persistence when non-empty.
	Path string
	// Max bounds retained events. Zero uses DefaultMaxEvents.
	Max int
	// TTL drops events older than this duration. Zero uses DefaultRetention.
	TTL time.Duration
}

// Store keeps funnel events in memory with optional JSONL persistence.
type Store struct {
	mu     sync.Mutex
	path   string
	max    int
	ttl    time.Duration
	now    func() time.Time
	events []Event
}

// NewStore creates an event store, loading any persisted events from disk.
func NewStore(opts Options) (*Store, error) {
	s := &Store{
		path: strings.TrimSpace(opts.Path),
		max:  opts.Max,
		ttl:  opts.TTL,
		now:  func() time.Time { return time.Now().UTC() },
	}
	if s.max <= 0 {
		s.max = DefaultMaxEvents
	}
	if s.ttl <= 0 {
		s.ttl = DefaultRetention
	}
	if s.path == "" {
		return s, nil
	}
	if err := s.load(); err != nil {
		return nil, err
	}
	return s, nil
}

// Path returns the configured persistence path (empty for in-memory stores).
func (s *Store) Path() string {
	if s == nil {
		return ""
	}
	return s.path
}

func (s *Store) load() error {
	file, err := os.Open(s.path)
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	if err != nil {
		return fmt.Errorf("read funnel events %s: %w", s.path, err)
	}
	defer file.Close()

	loaded := make([]Event, 0, 128)
	scanner := bufio.NewScanner(file)
	scanner.Buffer(make([]byte, 0, 16<<10), 256<<10)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" {
			continue
		}
		var event Event
		if err := json.Unmarshal([]byte(line), &event); err != nil {
			continue
		}
		if event.Stage == "" || event.At.IsZero() {
			continue
		}
		loaded = append(loaded, event)
	}
	if err := scanner.Err(); err != nil {
		return fmt.Errorf("read funnel events %s: %w", s.path, err)
	}

	s.mu.Lock()
	defer s.mu.Unlock()
	s.events = loaded
	s.pruneLocked(s.now())
	return nil
}

// Record appends one stage event, applies retention limits and persists it when
// a path is configured.
func (s *Store) Record(stage, source string) error {
	if s == nil {
		return nil
	}
	stage = strings.ToLower(strings.TrimSpace(stage))
	source = strings.ToLower(strings.TrimSpace(source))
	if stage == "" {
		return nil
	}
	now := s.now().UTC()
	event := Event{Stage: stage, Source: source, At: now}

	s.mu.Lock()
	defer s.mu.Unlock()
	s.events = append(s.events, event)
	pruned := s.pruneLocked(now)
	if len(s.events) > s.max {
		s.events = s.events[len(s.events)-s.max:]
		pruned = true
	}
	if s.path == "" {
		return nil
	}
	if pruned {
		return s.rewriteLocked()
	}
	return s.appendLocked(event)
}

// Count returns how many events match stage/source at or after since. An empty
// source matches every source; a zero since matches all retained events.
func (s *Store) Count(stage, source string, since time.Time) int {
	if s == nil {
		return 0
	}
	stage = strings.ToLower(strings.TrimSpace(stage))
	source = strings.ToLower(strings.TrimSpace(source))
	s.mu.Lock()
	defer s.mu.Unlock()
	count := 0
	for _, event := range s.events {
		if event.Stage != stage {
			continue
		}
		if source != "" && event.Source != source {
			continue
		}
		if !since.IsZero() && event.At.Before(since) {
			continue
		}
		count++
	}
	return count
}

func (s *Store) pruneLocked(now time.Time) bool {
	if len(s.events) == 0 || s.ttl <= 0 {
		return false
	}
	cutoff := now.Add(-s.ttl)
	kept := make([]Event, 0, len(s.events))
	removed := false
	for _, event := range s.events {
		if event.At.Before(cutoff) {
			removed = true
			continue
		}
		kept = append(kept, event)
	}
	s.events = kept
	return removed
}

func (s *Store) appendLocked(event Event) error {
	line, err := json.Marshal(event)
	if err != nil {
		return fmt.Errorf("encode funnel event: %w", err)
	}
	if err := os.MkdirAll(filepath.Dir(s.path), 0o755); err != nil {
		return fmt.Errorf("create funnel dir: %w", err)
	}
	file, err := os.OpenFile(s.path, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o644)
	if err != nil {
		return fmt.Errorf("open funnel events %s: %w", s.path, err)
	}
	if _, err := file.Write(append(line, '\n')); err != nil {
		_ = file.Close()
		return fmt.Errorf("write funnel events %s: %w", s.path, err)
	}
	return file.Close()
}

func (s *Store) rewriteLocked() error {
	if err := os.MkdirAll(filepath.Dir(s.path), 0o755); err != nil {
		return fmt.Errorf("create funnel dir: %w", err)
	}
	tmp, err := os.CreateTemp(filepath.Dir(s.path), ".funnel-*")
	if err != nil {
		return fmt.Errorf("create funnel temp file: %w", err)
	}
	writer := bufio.NewWriter(tmp)
	for _, event := range s.events {
		line, err := json.Marshal(event)
		if err != nil {
			_ = tmp.Close()
			_ = os.Remove(tmp.Name())
			return fmt.Errorf("encode funnel event: %w", err)
		}
		if _, err := writer.Write(append(line, '\n')); err != nil {
			_ = tmp.Close()
			_ = os.Remove(tmp.Name())
			return fmt.Errorf("write funnel temp file: %w", err)
		}
	}
	if err := writer.Flush(); err != nil {
		_ = tmp.Close()
		_ = os.Remove(tmp.Name())
		return fmt.Errorf("flush funnel temp file: %w", err)
	}
	if err := tmp.Close(); err != nil {
		_ = os.Remove(tmp.Name())
		return fmt.Errorf("close funnel temp file: %w", err)
	}
	if err := os.Rename(tmp.Name(), s.path); err != nil {
		_ = os.Remove(tmp.Name())
		return fmt.Errorf("replace funnel events %s: %w", s.path, err)
	}
	return nil
}
