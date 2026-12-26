package directswap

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
)

const (
	// DefaultMaxOrders bounds the number of stored direct-transfer orders.
	DefaultMaxOrders = 500
	// DefaultOrderTTL drops orders older than this after they are read or
	// persisted.
	DefaultOrderTTL = 168 * time.Hour
)

var (
	// ErrOrderNotFound is returned when an order id does not exist.
	ErrOrderNotFound = errors.New("direct order not found")
	// ErrOrderLimitReached is returned when the store is full.
	ErrOrderLimitReached = errors.New("direct order limit reached")
)

// StoreOptions configures an order store.
type StoreOptions struct {
	// Path enables atomic JSON persistence when non-empty.
	Path string
	// Max bounds stored orders. Zero uses DefaultMaxOrders.
	Max int
	// TTL drops orders older than this duration. Zero uses DefaultOrderTTL.
	TTL time.Duration
}

// Store keeps direct-transfer orders in memory with optional JSON persistence.
type Store struct {
	mu     sync.RWMutex
	path   string
	max    int
	ttl    time.Duration
	now    func() time.Time
	orders map[string]Order
}

// NewStore creates an order store, loading persisted orders from disk.
func NewStore(opts StoreOptions) (*Store, error) {
	s := &Store{
		path:   strings.TrimSpace(opts.Path),
		max:    opts.Max,
		ttl:    opts.TTL,
		now:    func() time.Time { return time.Now().UTC() },
		orders: make(map[string]Order),
	}
	if s.max <= 0 {
		s.max = DefaultMaxOrders
	}
	if s.ttl <= 0 {
		s.ttl = DefaultOrderTTL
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
		return fmt.Errorf("read direct order store %s: %w", s.path, err)
	}
	if strings.TrimSpace(string(data)) == "" {
		return nil
	}
	var list []Order
	if err := json.Unmarshal(data, &list); err != nil {
		return fmt.Errorf("decode direct order store %s: %w", s.path, err)
	}
	now := s.now().UTC()
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, order := range list {
		if order.ID == "" {
			continue
		}
		if order.Status == "" {
			order.Status = StatusAwaitingDeposit
		}
		if s.expiredLocked(order, now) {
			continue
		}
		s.orders[order.ID] = order
	}
	return nil
}

// Create stores a new order, assigning an id and timestamps when missing.
func (s *Store) Create(order Order) (Order, error) {
	if s == nil {
		return Order{}, fmt.Errorf("direct order store is not configured")
	}
	now := s.now().UTC()
	if order.ID == "" {
		id, err := newOrderID()
		if err != nil {
			return Order{}, err
		}
		order.ID = id
	}
	if order.CreatedAt.IsZero() {
		order.CreatedAt = now
	}
	order.UpdatedAt = now

	s.mu.Lock()
	defer s.mu.Unlock()
	if _, exists := s.orders[order.ID]; !exists && len(s.orders) >= s.max {
		return Order{}, ErrOrderLimitReached
	}
	s.orders[order.ID] = order
	if err := s.saveLocked(); err != nil {
		return Order{}, err
	}
	return order, nil
}

// FindByIdempotencyKey returns the order created with the given client
// idempotency key, if any.
func (s *Store) FindByIdempotencyKey(key string) (Order, bool) {
	if s == nil {
		return Order{}, false
	}
	key = strings.TrimSpace(key)
	if key == "" {
		return Order{}, false
	}
	s.mu.RLock()
	defer s.mu.RUnlock()
	var found Order
	ok := false
	for _, order := range s.orders {
		if order.IdempotencyKey != key {
			continue
		}
		if !ok || order.CreatedAt.Before(found.CreatedAt) {
			found = order
			ok = true
		}
	}
	return found, ok
}

// Get returns an order by id.
func (s *Store) Get(id string) (Order, bool) {
	if s == nil {
		return Order{}, false
	}
	id = strings.TrimSpace(id)
	if id == "" {
		return Order{}, false
	}
	s.mu.RLock()
	defer s.mu.RUnlock()
	order, ok := s.orders[id]
	return order, ok
}

// Update replaces an existing order and refreshes its UpdatedAt timestamp.
func (s *Store) Update(order Order) error {
	if s == nil {
		return fmt.Errorf("direct order store is not configured")
	}
	order.ID = strings.TrimSpace(order.ID)
	if order.ID == "" {
		return ErrOrderNotFound
	}
	now := s.now().UTC()
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, exists := s.orders[order.ID]; !exists {
		return ErrOrderNotFound
	}
	order.UpdatedAt = now
	s.orders[order.ID] = order
	return s.saveLocked()
}

// DeleteMatching removes every stored order for which match returns true and
// persists the store once afterwards. It returns the removed order ids sorted
// ascending.
func (s *Store) DeleteMatching(match func(Order) bool) ([]string, error) {
	if s == nil {
		return nil, fmt.Errorf("direct order store is not configured")
	}
	if match == nil {
		return nil, nil
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	removed := make([]string, 0)
	for id, order := range s.orders {
		if match(order) {
			removed = append(removed, id)
			delete(s.orders, id)
		}
	}
	if len(removed) == 0 {
		return removed, nil
	}
	sort.Strings(removed)
	if err := s.saveLocked(); err != nil {
		return nil, err
	}
	return removed, nil
}

// All returns copies of stored orders ordered by creation time then id.
func (s *Store) All() []Order {
	if s == nil {
		return []Order{}
	}
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := make([]Order, 0, len(s.orders))
	for _, order := range s.orders {
		out = append(out, order)
	}
	sort.SliceStable(out, func(i, j int) bool {
		if !out[i].CreatedAt.Equal(out[j].CreatedAt) {
			return out[i].CreatedAt.Before(out[j].CreatedAt)
		}
		return out[i].ID < out[j].ID
	})
	return out
}

func (s *Store) expiredLocked(order Order, now time.Time) bool {
	if order.CreatedAt.IsZero() {
		return false
	}
	return now.Sub(order.CreatedAt) > s.ttl
}

func (s *Store) saveLocked() error {
	if s.path == "" {
		return nil
	}
	now := s.now().UTC()
	list := make([]Order, 0, len(s.orders))
	for id, order := range s.orders {
		if s.expiredLocked(order, now) {
			delete(s.orders, id)
			continue
		}
		list = append(list, order)
	}
	data, err := json.MarshalIndent(list, "", "  ")
	if err != nil {
		return fmt.Errorf("encode direct order store: %w", err)
	}
	dir := filepath.Dir(s.path)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return fmt.Errorf("create direct order store dir: %w", err)
	}
	tmp, err := os.CreateTemp(dir, ".direct-orders-*.tmp")
	if err != nil {
		return fmt.Errorf("create direct order store temp file: %w", err)
	}
	tmpName := tmp.Name()
	if _, err := tmp.Write(data); err != nil {
		_ = tmp.Close()
		_ = os.Remove(tmpName)
		return fmt.Errorf("write direct order store: %w", err)
	}
	if err := tmp.Close(); err != nil {
		_ = os.Remove(tmpName)
		return fmt.Errorf("close direct order store: %w", err)
	}
	if err := os.Rename(tmpName, s.path); err != nil {
		_ = os.Remove(tmpName)
		return fmt.Errorf("replace direct order store: %w", err)
	}
	return nil
}

func newOrderID() (string, error) {
	buf := make([]byte, 16)
	if _, err := rand.Read(buf); err != nil {
		return "", fmt.Errorf("generate order id: %w", err)
	}
	return "dso-" + hex.EncodeToString(buf), nil
}
