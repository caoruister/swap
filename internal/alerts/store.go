// Package alerts stores user-created quote conditions and evaluates whether a
// current executable quote satisfies them. Alerts are anonymous: no email,
// wallet address or other user identifier is stored.
package alerts

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/lfaoro/swap/internal/models"
)

const (
	StatusActive    = "active"
	StatusTriggered = "triggered"

	// DefaultMaxAlerts bounds the number of stored alerts.
	DefaultMaxAlerts = 500

	// SourceWallet evaluates alerts against wallet-signable swap routes.
	SourceWallet = "wallet"
	// SourceDirect evaluates alerts against direct-transfer provider quotes.
	SourceDirect = "direct"
)

// NormalizeSource validates an alert quote source.
func NormalizeSource(raw string) (string, error) {
	switch source := strings.ToLower(strings.TrimSpace(raw)); source {
	case "", SourceWallet:
		return SourceWallet, nil
	case SourceDirect:
		return SourceDirect, nil
	default:
		return "", fmt.Errorf("unsupported source %q; use wallet or direct", raw)
	}
}

// EffectiveSource returns the alert source, treating legacy alerts without a
// source as wallet alerts.
func EffectiveSource(raw string) string {
	source := strings.ToLower(strings.TrimSpace(raw))
	if source == "" {
		return SourceWallet
	}
	return source
}

// Conditions are the thresholds an executable quote must meet to trigger an
// alert. Every configured condition must match.
type Conditions struct {
	MinAmountOut string `json:"min_amount_out,omitempty"`
	MinRate      string `json:"min_rate,omitempty"`
	MaxFeeUSD    string `json:"max_fee_usd,omitempty"`
	MaxETA       int    `json:"max_eta_seconds,omitempty"`
}

// IsEmpty reports whether no condition is configured.
func (c Conditions) IsEmpty() bool {
	return strings.TrimSpace(c.MinAmountOut) == "" &&
		strings.TrimSpace(c.MinRate) == "" &&
		strings.TrimSpace(c.MaxFeeUSD) == "" &&
		c.MaxETA <= 0
}

// QuoteSnapshot is the best executable quote observed when an alert was checked.
type QuoteSnapshot struct {
	Provider     string    `json:"provider"`
	QuoteID      string    `json:"quote_id,omitempty"`
	Source       string    `json:"source,omitempty"`
	Fixed        *bool     `json:"fixed,omitempty"`
	KycRating    string    `json:"kyc_rating,omitempty"`
	AmountOut    string    `json:"amount_out"`
	AmountOutUSD string    `json:"amount_out_usd,omitempty"`
	Rate         string    `json:"rate"`
	FeeUSD       string    `json:"fee_usd,omitempty"`
	ETA          int       `json:"eta_seconds,omitempty"`
	RiskLevel    string    `json:"risk_level,omitempty"`
	RiskFlags    []string  `json:"risk_flags,omitempty"`
	ObservedAt   time.Time `json:"observed_at"`
}

// Notification records one alert trigger.
type Notification struct {
	TriggeredAt time.Time      `json:"triggered_at"`
	Message     string         `json:"message"`
	Quote       *QuoteSnapshot `json:"quote,omitempty"`
}

// Alert is a stored quote condition for one pair and amount.
type Alert struct {
	ID            string          `json:"id"`
	CreatedAt     time.Time       `json:"created_at"`
	UpdatedAt     time.Time       `json:"updated_at"`
	FromChainID   string          `json:"from_chain_id"`
	ToChainID     string          `json:"to_chain_id"`
	FromToken     models.TokenRef `json:"from_token"`
	ToToken       models.TokenRef `json:"to_token"`
	Amount        string          `json:"amount"`
	Source        string          `json:"source,omitempty"`
	Strategy      string          `json:"strategy,omitempty"`
	Conditions    Conditions      `json:"conditions"`
	Status        string          `json:"status"`
	TriggeredAt   *time.Time      `json:"triggered_at,omitempty"`
	LastCheckedAt *time.Time      `json:"last_checked_at,omitempty"`
	LastError     string          `json:"last_error,omitempty"`
	LastQuote     *QuoteSnapshot  `json:"last_quote,omitempty"`
	Notifications []Notification  `json:"notifications,omitempty"`
}

// ErrNotFound is returned when an alert id does not exist.
var ErrNotFound = errors.New("alert not found")

// ErrLimitReached is returned when the store has reached its maximum size.
var ErrLimitReached = errors.New("alert limit reached")

// Options configures an alert store.
type Options struct {
	// Path enables atomic JSON persistence when non-empty.
	Path string
	// Max bounds stored alerts. Zero uses DefaultMaxAlerts.
	Max int
}

// Store keeps alerts in memory with optional JSON persistence.
type Store struct {
	mu     sync.RWMutex
	path   string
	max    int
	now    func() time.Time
	alerts map[string]Alert
}

// NewStore creates an alert store, loading persisted alerts from disk.
func NewStore(opts Options) (*Store, error) {
	s := &Store{
		path:   strings.TrimSpace(opts.Path),
		max:    opts.Max,
		now:    func() time.Time { return time.Now().UTC() },
		alerts: make(map[string]Alert),
	}
	if s.max <= 0 {
		s.max = DefaultMaxAlerts
	}
	if s.path == "" {
		return s, nil
	}
	if err := s.load(); err != nil {
		return nil, err
	}
	return s, nil
}

// Path returns the configured persistence path.
func (s *Store) Path() string {
	if s == nil {
		return ""
	}
	return s.path
}

func (s *Store) load() error {
	data, err := os.ReadFile(s.path)
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	if err != nil {
		return fmt.Errorf("read alert store %s: %w", s.path, err)
	}
	if strings.TrimSpace(string(data)) == "" {
		return nil
	}
	var list []Alert
	if err := json.Unmarshal(data, &list); err != nil {
		return fmt.Errorf("decode alert store %s: %w", s.path, err)
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, alert := range list {
		if alert.ID == "" {
			continue
		}
		if alert.Status == "" {
			alert.Status = StatusActive
		}
		s.alerts[alert.ID] = alert
	}
	return nil
}

// Create stores a new alert, assigning an id and timestamps when missing.
func (s *Store) Create(alert Alert) (Alert, error) {
	if s == nil {
		return Alert{}, fmt.Errorf("alert store is not configured")
	}
	now := s.now().UTC()
	if alert.ID == "" {
		id, err := newAlertID()
		if err != nil {
			return Alert{}, err
		}
		alert.ID = id
	}
	if alert.CreatedAt.IsZero() {
		alert.CreatedAt = now
	}
	alert.UpdatedAt = now
	if alert.Status == "" {
		alert.Status = StatusActive
	}

	s.mu.Lock()
	defer s.mu.Unlock()
	if _, exists := s.alerts[alert.ID]; !exists && len(s.alerts) >= s.max {
		return Alert{}, ErrLimitReached
	}
	s.alerts[alert.ID] = alert
	if err := s.saveLocked(); err != nil {
		return Alert{}, err
	}
	return alert, nil
}

// Get returns an alert by id.
func (s *Store) Get(id string) (Alert, bool) {
	if s == nil {
		return Alert{}, false
	}
	id = strings.TrimSpace(id)
	if id == "" {
		return Alert{}, false
	}
	s.mu.RLock()
	defer s.mu.RUnlock()
	alert, ok := s.alerts[id]
	return alert, ok
}

// List returns alerts for the given ids in the requested order. Empty ids
// return an empty list.
func (s *Store) List(ids []string) []Alert {
	if s == nil || len(ids) == 0 {
		return []Alert{}
	}
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := make([]Alert, 0, len(ids))
	seen := make(map[string]struct{}, len(ids))
	for _, id := range ids {
		id = strings.TrimSpace(id)
		if id == "" {
			continue
		}
		if _, dup := seen[id]; dup {
			continue
		}
		seen[id] = struct{}{}
		alert, ok := s.alerts[id]
		if !ok {
			continue
		}
		out = append(out, alert)
	}
	return out
}

// ListActive returns all active alerts ordered by creation time (oldest first).
func (s *Store) ListActive() []Alert {
	if s == nil {
		return []Alert{}
	}
	s.mu.RLock()
	out := make([]Alert, 0, len(s.alerts))
	for _, alert := range s.alerts {
		if alert.Status == StatusActive {
			out = append(out, alert)
		}
	}
	s.mu.RUnlock()
	sort.SliceStable(out, func(i, j int) bool {
		if out[i].CreatedAt.Equal(out[j].CreatedAt) {
			return out[i].ID < out[j].ID
		}
		return out[i].CreatedAt.Before(out[j].CreatedAt)
	})
	return out
}

// Update mutates an alert atomically and persists the result.
func (s *Store) Update(id string, fn func(*Alert) error) (Alert, error) {
	if s == nil {
		return Alert{}, fmt.Errorf("alert store is not configured")
	}
	id = strings.TrimSpace(id)
	if id == "" {
		return Alert{}, ErrNotFound
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	alert, ok := s.alerts[id]
	if !ok {
		return Alert{}, ErrNotFound
	}
	if err := fn(&alert); err != nil {
		return Alert{}, err
	}
	alert.ID = id
	alert.UpdatedAt = s.now().UTC()
	s.alerts[id] = alert
	if err := s.saveLocked(); err != nil {
		return Alert{}, err
	}
	return alert, nil
}

// Rearm reactivates a triggered alert and clears its notification list.
func (s *Store) Rearm(id string) (Alert, error) {
	return s.Update(id, func(alert *Alert) error {
		alert.Status = StatusActive
		alert.TriggeredAt = nil
		alert.LastError = ""
		alert.Notifications = nil
		return nil
	})
}

// Delete removes an alert.
func (s *Store) Delete(id string) (bool, error) {
	if s == nil {
		return false, nil
	}
	id = strings.TrimSpace(id)
	if id == "" {
		return false, nil
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.alerts[id]; !ok {
		return false, nil
	}
	delete(s.alerts, id)
	if err := s.saveLocked(); err != nil {
		return false, err
	}
	return true, nil
}

// Len returns the number of stored alerts.
func (s *Store) Len() int {
	if s == nil {
		return 0
	}
	s.mu.RLock()
	defer s.mu.RUnlock()
	return len(s.alerts)
}

func (s *Store) saveLocked() error {
	if s.path == "" {
		return nil
	}
	dir := filepath.Dir(s.path)
	if dir != "." && dir != "" {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			return fmt.Errorf("create alert store directory: %w", err)
		}
	}
	list := make([]Alert, 0, len(s.alerts))
	for _, alert := range s.alerts {
		list = append(list, alert)
	}
	sort.Slice(list, func(i, j int) bool {
		if list[i].CreatedAt.Equal(list[j].CreatedAt) {
			return list[i].ID < list[j].ID
		}
		return list[i].CreatedAt.Before(list[j].CreatedAt)
	})
	data, err := json.MarshalIndent(list, "", "  ")
	if err != nil {
		return fmt.Errorf("encode alert store: %w", err)
	}
	tmp, err := os.CreateTemp(dir, ".swap-alerts-*.tmp")
	if err != nil {
		return fmt.Errorf("create alert store temp file: %w", err)
	}
	tmpName := tmp.Name()
	cleanup := func() {
		_ = tmp.Close()
		_ = os.Remove(tmpName)
	}
	if _, err := tmp.Write(data); err != nil {
		cleanup()
		return fmt.Errorf("write alert store: %w", err)
	}
	if err := tmp.Chmod(0o600); err != nil {
		cleanup()
		return fmt.Errorf("chmod alert store: %w", err)
	}
	if err := tmp.Close(); err != nil {
		_ = os.Remove(tmpName)
		return fmt.Errorf("close alert store: %w", err)
	}
	if err := os.Rename(tmpName, s.path); err != nil {
		_ = os.Remove(tmpName)
		return fmt.Errorf("replace alert store: %w", err)
	}
	return nil
}

func newAlertID() (string, error) {
	buf := make([]byte, 12)
	if _, err := rand.Read(buf); err != nil {
		return "", fmt.Errorf("generate alert id: %w", err)
	}
	return "alt-" + hex.EncodeToString(buf), nil
}
