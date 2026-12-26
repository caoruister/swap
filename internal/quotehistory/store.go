// Package quotehistory stores sanitized multi-provider quote snapshots used
// for historical quote analysis, provider comparison and benchmarking.
//
// Snapshots retain only normalized quote metrics: chain/token identifiers,
// amounts, fees, ETA, risk flags and provider names. Wallet addresses, sender
// and recipient fields and raw provider payloads are deliberately excluded.
package quotehistory

import (
	"bufio"
	"encoding/json"
	"errors"
	"fmt"
	"math/big"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/lfaoro/swap/internal/models"
)

const (
	// DefaultMaxSnapshots bounds the in-memory and on-disk history size.
	DefaultMaxSnapshots = 5000
	// DefaultRetention is the default age limit for retained snapshots.
	DefaultRetention = 7 * 24 * time.Hour
	// SourceWallet marks snapshots recorded from wallet-signable swap quotes.
	SourceWallet = "wallet"
	// SourceDirect marks snapshots recorded from direct-transfer quotes.
	SourceDirect = "direct"
)

// Observation is a single provider quote captured within a snapshot.
type Observation struct {
	Provider        string              `json:"provider"`
	ProviderType    string              `json:"provider_type,omitempty"`
	Executable      bool                `json:"executable"`
	Fixed           bool                `json:"fixed,omitempty"`
	KycRating       string              `json:"kyc_rating,omitempty"`
	AmountOut       string              `json:"amount_out"`
	AmountOutUSD    string              `json:"amount_out_usd,omitempty"`
	NetAmountOutUSD string              `json:"net_amount_out_usd,omitempty"`
	AmountOutMin    string              `json:"amount_out_min,omitempty"`
	Fees            models.FeeBreakdown `json:"fees,omitempty"`
	ETA             int                 `json:"eta_seconds,omitempty"`
	PriceImpact     string              `json:"price_impact,omitempty"`
	RiskLevel       string              `json:"risk_level,omitempty"`
	RiskFlags       []string            `json:"risk_flags,omitempty"`
	RouteSteps      int                 `json:"route_steps,omitempty"`
}

// Snapshot captures every provider quote returned for one quote request.
type Snapshot struct {
	ID             string           `json:"id"`
	RecordedAt     time.Time        `json:"recorded_at"`
	Source         string           `json:"source,omitempty"`
	FromChainID    string           `json:"from_chain_id"`
	ToChainID      string           `json:"to_chain_id"`
	FromToken      models.TokenRef  `json:"from_token"`
	ToToken        models.TokenRef  `json:"to_token"`
	AmountIn       string           `json:"amount_in"`
	Side           models.QuoteSide `json:"side,omitempty"`
	Strategy       string           `json:"strategy,omitempty"`
	BestProvider   string           `json:"best_provider,omitempty"`
	BestAmountOut  string           `json:"best_amount_out,omitempty"`
	WorstAmountOut string           `json:"worst_amount_out,omitempty"`
	Spread         string           `json:"spread,omitempty"`
	SpreadPercent  string           `json:"spread_percent,omitempty"`
	Quotes         []Observation    `json:"quotes"`
}

// FromResponse builds a sanitized snapshot from a unified quote response.
func FromResponse(req models.QuoteRequest, resp models.QuoteResponse) Snapshot {
	snapshot := Snapshot{
		RecordedAt:  time.Now().UTC(),
		Source:      SourceWallet,
		FromChainID: resp.FromChainID,
		ToChainID:   resp.ToChainID,
		FromToken:   resp.FromToken,
		ToToken:     resp.ToToken,
		AmountIn:    req.Amount,
		Side:        resp.Side,
		Strategy:    resp.Strategy,
	}
	if id := strings.TrimSpace(resp.RequestID); id != "" {
		snapshot.ID = "QS-" + strings.TrimPrefix(id, "RQ-")
	}
	for _, q := range resp.Quotes {
		var riskFlags []string
		if len(q.Risk.Flags) > 0 {
			riskFlags = append([]string(nil), q.Risk.Flags...)
		}
		snapshot.Quotes = append(snapshot.Quotes, Observation{
			Provider:        q.Provider,
			ProviderType:    q.ProviderType,
			Executable:      q.Executable,
			Fixed:           q.Fixed,
			KycRating:       q.KycRating,
			AmountOut:       q.AmountOut,
			AmountOutUSD:    q.AmountOutUSD,
			NetAmountOutUSD: q.NetAmountOutUSD,
			AmountOutMin:    q.AmountOutMin,
			Fees:            q.Fees,
			ETA:             q.ETA,
			PriceImpact:     q.PriceImpact,
			RiskLevel:       q.Risk.Level,
			RiskFlags:       riskFlags,
			RouteSteps:      len(q.Route),
		})
	}
	snapshot.computeSpread()
	return snapshot
}

// NewSnapshot finalizes a snapshot built from normalized observations by
// assigning a timestamp when missing and computing best/worst output and
// spread across executable quotes.
func NewSnapshot(snapshot Snapshot) Snapshot {
	if snapshot.RecordedAt.IsZero() {
		snapshot.RecordedAt = time.Now().UTC()
	}
	snapshot.RecordedAt = snapshot.RecordedAt.UTC()
	snapshot.Source = strings.ToLower(strings.TrimSpace(snapshot.Source))
	snapshot.Quotes = append([]Observation(nil), snapshot.Quotes...)
	snapshot.computeSpread()
	return snapshot
}

func (s *Snapshot) computeSpread() {
	decimals := s.ToToken.Decimals
	if decimals <= 0 {
		decimals = 18
	}
	var best, worst *big.Rat
	var bestProvider string
	for _, q := range s.Quotes {
		if !q.Executable {
			continue
		}
		amount, err := parseRat(q.AmountOut)
		if err != nil {
			continue
		}
		if best == nil || amount.Cmp(best) > 0 {
			best = amount
			bestProvider = q.Provider
		}
		if worst == nil || amount.Cmp(worst) < 0 {
			worst = amount
		}
	}
	if best == nil {
		return
	}
	s.BestProvider = bestProvider
	s.BestAmountOut = formatRat(best, decimals)
	s.WorstAmountOut = formatRat(worst, decimals)
	spread := new(big.Rat).Sub(best, worst)
	s.Spread = formatRat(spread, decimals)
	if best.Sign() > 0 {
		percent := new(big.Rat).Quo(spread, best)
		percent.Mul(percent, big.NewRat(100, 1))
		s.SpreadPercent = formatRat(percent, 2)
	}
}

// Options configures a snapshot store.
type Options struct {
	// Path enables newline-delimited JSON persistence when non-empty.
	Path string
	// Max bounds retained snapshots. Zero uses DefaultMaxSnapshots.
	Max int
	// TTL drops snapshots older than this duration. Zero disables the age limit.
	TTL time.Duration
}

// Store keeps quote snapshots in memory with optional JSONL persistence.
type Store struct {
	mu        sync.Mutex
	path      string
	max       int
	ttl       time.Duration
	now       func() time.Time
	seq       uint64
	snapshots []Snapshot
}

// NewStore creates a snapshot store, loading any persisted history from disk.
func NewStore(opts Options) (*Store, error) {
	s := &Store{
		path: strings.TrimSpace(opts.Path),
		max:  opts.Max,
		ttl:  opts.TTL,
		now:  func() time.Time { return time.Now().UTC() },
	}
	if s.max <= 0 {
		s.max = DefaultMaxSnapshots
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
		return fmt.Errorf("read quote history %s: %w", s.path, err)
	}
	defer file.Close()

	loaded := make([]Snapshot, 0, 128)
	scanner := bufio.NewScanner(file)
	scanner.Buffer(make([]byte, 0, 64<<10), 1<<20)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" {
			continue
		}
		var snapshot Snapshot
		if err := json.Unmarshal([]byte(line), &snapshot); err != nil {
			continue
		}
		if snapshot.RecordedAt.IsZero() {
			continue
		}
		loaded = append(loaded, snapshot)
	}
	if err := scanner.Err(); err != nil {
		return fmt.Errorf("read quote history %s: %w", s.path, err)
	}

	s.mu.Lock()
	defer s.mu.Unlock()
	s.snapshots = loaded
	s.pruneLocked(s.now())
	return nil
}

// Record appends a snapshot, applies retention limits and persists it when a
// path is configured.
func (s *Store) Record(snapshot Snapshot) error {
	if s == nil {
		return nil
	}
	now := s.now().UTC()
	if snapshot.RecordedAt.IsZero() {
		snapshot.RecordedAt = now
	}
	snapshot.RecordedAt = snapshot.RecordedAt.UTC()
	if len(snapshot.Quotes) == 0 {
		return nil
	}
	snapshot.Quotes = append([]Observation(nil), snapshot.Quotes...)

	s.mu.Lock()
	defer s.mu.Unlock()
	if snapshot.ID == "" {
		s.seq++
		snapshot.ID = fmt.Sprintf("QS-%d-%d", now.Unix(), s.seq)
	}
	s.snapshots = append(s.snapshots, snapshot)
	pruned := s.pruneLocked(now)
	if len(s.snapshots) > s.max {
		s.snapshots = s.snapshots[len(s.snapshots)-s.max:]
		pruned = true
	}
	if s.path == "" {
		return nil
	}
	if pruned {
		return s.rewriteLocked()
	}
	return s.appendLocked(snapshot)
}

func (s *Store) pruneLocked(now time.Time) bool {
	if len(s.snapshots) == 0 {
		return false
	}
	var cutoff time.Time
	if s.ttl > 0 {
		cutoff = now.Add(-s.ttl)
	}
	kept := make([]Snapshot, 0, len(s.snapshots))
	removed := false
	for _, snapshot := range s.snapshots {
		if !cutoff.IsZero() && snapshot.RecordedAt.Before(cutoff) {
			removed = true
			continue
		}
		kept = append(kept, snapshot)
	}
	s.snapshots = kept
	return removed
}

func (s *Store) appendLocked(snapshot Snapshot) error {
	line, err := json.Marshal(snapshot)
	if err != nil {
		return fmt.Errorf("encode quote snapshot: %w", err)
	}
	if err := os.MkdirAll(filepath.Dir(s.path), 0o755); err != nil {
		return fmt.Errorf("create quote history dir: %w", err)
	}
	file, err := os.OpenFile(s.path, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o644)
	if err != nil {
		return fmt.Errorf("open quote history %s: %w", s.path, err)
	}
	if _, err := file.Write(append(line, '\n')); err != nil {
		_ = file.Close()
		return fmt.Errorf("write quote history %s: %w", s.path, err)
	}
	return file.Close()
}

func (s *Store) rewriteLocked() error {
	if err := os.MkdirAll(filepath.Dir(s.path), 0o755); err != nil {
		return fmt.Errorf("create quote history dir: %w", err)
	}
	tmp, err := os.CreateTemp(filepath.Dir(s.path), ".quote-history-*")
	if err != nil {
		return fmt.Errorf("create quote history temp file: %w", err)
	}
	writer := bufio.NewWriter(tmp)
	for _, snapshot := range s.snapshots {
		line, err := json.Marshal(snapshot)
		if err != nil {
			_ = tmp.Close()
			_ = os.Remove(tmp.Name())
			return fmt.Errorf("encode quote snapshot: %w", err)
		}
		if _, err := writer.Write(append(line, '\n')); err != nil {
			_ = tmp.Close()
			_ = os.Remove(tmp.Name())
			return fmt.Errorf("write quote history temp file: %w", err)
		}
	}
	if err := writer.Flush(); err != nil {
		_ = tmp.Close()
		_ = os.Remove(tmp.Name())
		return fmt.Errorf("flush quote history temp file: %w", err)
	}
	if err := tmp.Close(); err != nil {
		_ = os.Remove(tmp.Name())
		return fmt.Errorf("close quote history temp file: %w", err)
	}
	if err := os.Rename(tmp.Name(), s.path); err != nil {
		_ = os.Remove(tmp.Name())
		return fmt.Errorf("replace quote history %s: %w", s.path, err)
	}
	return nil
}

// Filter narrows snapshot queries. Empty fields match everything.
type Filter struct {
	FromChainID string
	ToChainID   string
	FromToken   string
	ToToken     string
	Provider    string
	Source      string
	Since       time.Time
}

func (f Filter) matches(snapshot Snapshot) bool {
	if f.FromChainID != "" && !strings.EqualFold(snapshot.FromChainID, f.FromChainID) {
		return false
	}
	if f.ToChainID != "" && !strings.EqualFold(snapshot.ToChainID, f.ToChainID) {
		return false
	}
	if f.FromToken != "" && !tokenMatches(snapshot.FromToken, f.FromToken) {
		return false
	}
	if f.ToToken != "" && !tokenMatches(snapshot.ToToken, f.ToToken) {
		return false
	}
	if !f.Since.IsZero() && snapshot.RecordedAt.Before(f.Since) {
		return false
	}
	if f.Provider != "" && !snapshotHasProvider(snapshot, f.Provider) {
		return false
	}
	if source := strings.ToLower(strings.TrimSpace(f.Source)); source != "" && snapshotSource(snapshot) != source {
		return false
	}
	return true
}

func snapshotSource(snapshot Snapshot) string {
	source := strings.ToLower(strings.TrimSpace(snapshot.Source))
	if source == "" {
		return SourceWallet
	}
	return source
}

func tokenMatches(ref models.TokenRef, want string) bool {
	return strings.EqualFold(ref.Symbol, want) || strings.EqualFold(ref.Address, want)
}

func snapshotHasProvider(snapshot Snapshot, provider string) bool {
	for _, q := range snapshot.Quotes {
		if strings.EqualFold(q.Provider, provider) {
			return true
		}
	}
	return false
}

func (s *Store) filterLocked(filter Filter) []Snapshot {
	matched := make([]Snapshot, 0, len(s.snapshots))
	for _, snapshot := range s.snapshots {
		if filter.matches(snapshot) {
			matched = append(matched, snapshot)
		}
	}
	return matched
}

// List returns matching snapshots newest first. A limit <= 0 returns every
// match.
func (s *Store) List(filter Filter, limit int) []Snapshot {
	if s == nil {
		return []Snapshot{}
	}
	s.mu.Lock()
	matched := s.filterLocked(filter)
	s.mu.Unlock()
	if limit > 0 && len(matched) > limit {
		matched = matched[len(matched)-limit:]
	}
	out := make([]Snapshot, 0, len(matched))
	for i := len(matched) - 1; i >= 0; i-- {
		out = append(out, matched[i])
	}
	return out
}

// Count returns the number of snapshots matching the filter.
func (s *Store) Count(filter Filter) int {
	if s == nil {
		return 0
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	count := 0
	for i := range s.snapshots {
		if filter.matches(s.snapshots[i]) {
			count++
		}
	}
	return count
}

func parseRat(value string) (*big.Rat, error) {
	v := strings.TrimSpace(value)
	if v == "" {
		return nil, fmt.Errorf("empty amount")
	}
	r, ok := new(big.Rat).SetString(v)
	if !ok {
		return nil, fmt.Errorf("invalid decimal amount %q", value)
	}
	if r.Sign() < 0 {
		return nil, fmt.Errorf("negative amount %q", value)
	}
	return r, nil
}

// formatRat renders a rational as a trimmed decimal string with the given
// number of fractional digits, rounding half-up for non-negative values.
func formatRat(r *big.Rat, decimals int) string {
	if r == nil {
		return ""
	}
	if decimals < 0 {
		decimals = 0
	}
	negative := r.Sign() < 0
	abs := new(big.Rat).Abs(r)
	scale := new(big.Int).Exp(big.NewInt(10), big.NewInt(int64(decimals)), nil)
	scaled := new(big.Rat).Mul(abs, new(big.Rat).SetInt(scale))
	num := new(big.Int).Set(scaled.Num())
	den := scaled.Denom()
	quotient := new(big.Int).Quo(num, den)
	remainder := new(big.Int).Rem(num, den)
	if new(big.Int).Mul(remainder, big.NewInt(2)).Cmp(den) >= 0 {
		quotient.Add(quotient, big.NewInt(1))
	}
	digits := quotient.String()
	if decimals > 0 {
		if len(digits) <= decimals {
			digits = strings.Repeat("0", decimals-len(digits)+1) + digits
		}
		intPart := digits[:len(digits)-decimals]
		fracPart := strings.TrimRight(digits[len(digits)-decimals:], "0")
		if fracPart != "" {
			digits = intPart + "." + fracPart
		} else {
			digits = intPart
		}
	}
	if negative && digits != "0" {
		return "-" + digits
	}
	return digits
}
