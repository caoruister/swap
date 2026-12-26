// Package feerecord keeps the platform fee quoted for a wallet swap build so
// the execution tracking request, which arrives after the transaction is
// broadcast, can attribute the fee that was charged.
package feerecord

import (
	"strings"
	"sync"
	"time"

	"github.com/lfaoro/swap/internal/pricing"
)

const (
	// DefaultTTL bounds how long a build snapshot can be matched. Users sign,
	// broadcast and wait for a receipt before the swap is tracked, so the
	// window must outlive a slow confirmation.
	DefaultTTL = 2 * time.Hour
	// DefaultMax caps memory use of the in-memory ledger.
	DefaultMax = 4096
)

// Snapshot is the fee data captured when a swap was built.
type Snapshot struct {
	Provider    string
	AmountIn    string
	AmountInUSD string
	FeeUSD      string
	RecordedAt  time.Time
}

// Key identifies a wallet swap request independently of the transaction hash so
// the tracking call can find the build that produced it.
func Key(provider, sender, fromChainID, toChainID, fromSymbol, toSymbol, amountIn string) string {
	amount, err := pricing.NormalizeDecimalString(amountIn)
	if err != nil {
		amount = strings.TrimSpace(amountIn)
	}
	parts := []string{
		strings.ToLower(strings.TrimSpace(provider)),
		strings.ToLower(strings.TrimSpace(sender)),
		strings.ToLower(strings.TrimSpace(fromChainID)),
		strings.ToLower(strings.TrimSpace(toChainID)),
		strings.ToUpper(strings.TrimSpace(fromSymbol)),
		strings.ToUpper(strings.TrimSpace(toSymbol)),
		amount,
	}
	return strings.Join(parts, "|")
}

type entry struct {
	snapshot  Snapshot
	expiresAt time.Time
}

// Options configures a Ledger.
type Options struct {
	TTL time.Duration
	Max int
	Now func() time.Time
}

// Ledger is an in-memory store of recent build fee snapshots.
type Ledger struct {
	mu      sync.Mutex
	entries map[string]entry
	ttl     time.Duration
	max     int
	now     func() time.Time
}

// NewLedger creates a ledger, replacing non-positive options with defaults.
func NewLedger(opts Options) *Ledger {
	if opts.TTL <= 0 {
		opts.TTL = DefaultTTL
	}
	if opts.Max <= 0 {
		opts.Max = DefaultMax
	}
	if opts.Now == nil {
		opts.Now = time.Now
	}
	return &Ledger{
		entries: make(map[string]entry),
		ttl:     opts.TTL,
		max:     opts.Max,
		now:     opts.Now,
	}
}

// Record stores the fee snapshot for key, evicting expired entries first.
func (l *Ledger) Record(key string, snapshot Snapshot) {
	if l == nil || key == "" {
		return
	}
	now := l.now()
	l.mu.Lock()
	defer l.mu.Unlock()
	l.pruneLocked(now)
	if _, exists := l.entries[key]; !exists && len(l.entries) >= l.max {
		l.evictOldestLocked()
	}
	if snapshot.RecordedAt.IsZero() {
		snapshot.RecordedAt = now.UTC()
	}
	l.entries[key] = entry{snapshot: snapshot, expiresAt: now.Add(l.ttl)}
}

// Lookup returns the most recent snapshot for key.
func (l *Ledger) Lookup(key string) (Snapshot, bool) {
	if l == nil || key == "" {
		return Snapshot{}, false
	}
	now := l.now()
	l.mu.Lock()
	defer l.mu.Unlock()
	l.pruneLocked(now)
	e, ok := l.entries[key]
	if !ok || !e.expiresAt.After(now) {
		return Snapshot{}, false
	}
	return e.snapshot, true
}

// Len reports the number of live entries.
func (l *Ledger) Len() int {
	if l == nil {
		return 0
	}
	now := l.now()
	l.mu.Lock()
	defer l.mu.Unlock()
	l.pruneLocked(now)
	return len(l.entries)
}

func (l *Ledger) pruneLocked(now time.Time) {
	for key, e := range l.entries {
		if !e.expiresAt.After(now) {
			delete(l.entries, key)
		}
	}
}

func (l *Ledger) evictOldestLocked() {
	var oldestKey string
	var oldest time.Time
	for key, e := range l.entries {
		if oldestKey == "" || e.expiresAt.Before(oldest) {
			oldestKey = key
			oldest = e.expiresAt
		}
	}
	if oldestKey != "" {
		delete(l.entries, oldestKey)
	}
}
