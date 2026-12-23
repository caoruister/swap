// Package apikeys provides API key authentication, per-key rate limiting and
// usage accounting for external API clients.
package apikeys

import (
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/lfaoro/swap/internal/ratelimit"
)

var (
	ErrDuplicateLabel   = errors.New("API key label already exists")
	ErrInvalidLabel     = errors.New("invalid API key label")
	ErrInvalidRateLimit = errors.New("invalid API key rate limit")
	ErrKeyNotFound      = errors.New("API key not found")
	ErrEnvironmentKey   = errors.New("API key is managed by SWAP_API_KEYS environment")
	ErrManagedKeysOff   = errors.New("SWAP_API_KEYS_FILE is not configured")
)

// Key is a configured API client credential.
type Key struct {
	Value        string
	Label        string
	RateLimitRPM int
}

type keyEntry struct {
	label     string
	hash      [32]byte
	rpm       int
	source    string
	createdAt time.Time
}

// KeyInfo is the non-secret metadata for an API key.
type KeyInfo struct {
	Label        string     `json:"label"`
	Fingerprint  string     `json:"fingerprint"`
	RateLimitRPM int        `json:"rate_limit_rpm"`
	Source       string     `json:"source"`
	CreatedAt    *time.Time `json:"created_at,omitempty"`
}

type managedKeyRecord struct {
	Label        string    `json:"label"`
	Hash         string    `json:"hash"`
	RateLimitRPM int       `json:"rate_limit_rpm"`
	CreatedAt    time.Time `json:"created_at"`
}

// UsageCounts is one set of API usage counters.
type UsageCounts struct {
	Requests uint64 `json:"requests"`
	Errors   uint64 `json:"errors"`
	Quotes   uint64 `json:"quotes"`
	Builds   uint64 `json:"builds"`
}

// Usage summarizes requests made with one API key.
type Usage struct {
	Label        string                 `json:"label"`
	Requests     uint64                 `json:"requests"`
	Errors       uint64                 `json:"errors"`
	Quotes       uint64                 `json:"quotes"`
	Builds       uint64                 `json:"builds"`
	RateLimitRPM int                    `json:"rate_limit_rpm"`
	LastUsedAt   *time.Time             `json:"last_used_at,omitempty"`
	Months       map[string]UsageCounts `json:"months,omitempty"`
}

type usageCounter struct {
	requests   uint64
	errors     uint64
	quotes     uint64
	builds     uint64
	lastUsedAt *time.Time
	months     map[string]UsageCounts
}

func (c *usageCounter) counts() UsageCounts {
	if c == nil {
		return UsageCounts{}
	}
	return UsageCounts{
		Requests: c.requests,
		Errors:   c.errors,
		Quotes:   c.quotes,
		Builds:   c.builds,
	}
}

// Registry authenticates API keys and tracks per-key quotas and usage.
type Registry struct {
	defaultRPM int
	window     time.Duration
	now        func() time.Time
	usagePath  string
	keysPath   string

	mu       sync.Mutex
	keys     []keyEntry
	limiters map[string]*ratelimit.Limiter
	usage    map[string]*usageCounter
}

// ParseKeys parses SWAP_API_KEYS entries in the form
// key[:label[:rpm]], separated by commas.
func ParseKeys(raw string) ([]Key, error) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return nil, nil
	}
	var keys []Key
	seenValues := map[string]struct{}{}
	seenLabels := map[string]struct{}{}
	for index, entry := range strings.Split(raw, ",") {
		entry = strings.TrimSpace(entry)
		if entry == "" {
			continue
		}
		parts := strings.SplitN(entry, ":", 3)
		value := strings.TrimSpace(parts[0])
		if value == "" {
			return nil, fmt.Errorf("SWAP_API_KEYS entry %d has an empty key", index+1)
		}
		if len(value) < 8 {
			return nil, fmt.Errorf("SWAP_API_KEYS entry %d key must be at least 8 characters", index+1)
		}
		label := fmt.Sprintf("key-%d", len(keys)+1)
		if len(parts) >= 2 && strings.TrimSpace(parts[1]) != "" {
			label = strings.TrimSpace(parts[1])
		}
		rpm := 0
		if len(parts) >= 3 && strings.TrimSpace(parts[2]) != "" {
			parsed, err := strconv.Atoi(strings.TrimSpace(parts[2]))
			if err != nil || parsed <= 0 {
				return nil, fmt.Errorf("SWAP_API_KEYS entry %d rpm must be a positive integer", index+1)
			}
			rpm = parsed
		}
		if _, exists := seenValues[value]; exists {
			return nil, fmt.Errorf("SWAP_API_KEYS contains a duplicate key")
		}
		if _, exists := seenLabels[label]; exists {
			return nil, fmt.Errorf("SWAP_API_KEYS contains a duplicate label %q", label)
		}
		seenValues[value] = struct{}{}
		seenLabels[label] = struct{}{}
		keys = append(keys, Key{Value: value, Label: label, RateLimitRPM: rpm})
	}
	return keys, nil
}

// New creates a memory-only registry. defaultRPM applies to keys without an
// explicit per-key limit; a non-positive value disables the default limit.
func New(keys []Key, defaultRPM int, window time.Duration) *Registry {
	if window <= 0 {
		window = time.Minute
	}
	if defaultRPM < 0 {
		defaultRPM = 0
	}
	r := &Registry{
		defaultRPM: defaultRPM,
		window:     window,
		now:        time.Now,
		limiters:   make(map[string]*ratelimit.Limiter),
		usage:      make(map[string]*usageCounter),
	}
	for index, key := range keys {
		label := strings.TrimSpace(key.Label)
		if label == "" {
			label = fmt.Sprintf("key-%d", index+1)
		}
		r.keys = append(r.keys, keyEntry{
			label:  label,
			hash:   sha256.Sum256([]byte(key.Value)),
			rpm:    key.RateLimitRPM,
			source: "env",
		})
		r.usage[label] = &usageCounter{}
	}
	return r
}

// NewWithPath creates a registry with optional persistent usage counters.
func NewWithPath(keys []Key, defaultRPM int, window time.Duration, path string) (*Registry, error) {
	return NewWithOptions(keys, defaultRPM, window, path, "")
}

// NewWithOptions creates a registry with optional usage persistence and managed
// key persistence.
func NewWithOptions(keys []Key, defaultRPM int, window time.Duration, usagePath, keysPath string) (*Registry, error) {
	r := New(keys, defaultRPM, window)
	r.usagePath = strings.TrimSpace(usagePath)
	r.keysPath = strings.TrimSpace(keysPath)
	if r.keysPath != "" {
		if err := r.loadManagedKeys(); err != nil {
			return nil, err
		}
	}
	if r.usagePath != "" {
		if err := r.loadUsage(); err != nil {
			return nil, err
		}
	}
	return r, nil
}

func (r *Registry) loadUsage() error {
	data, err := os.ReadFile(r.usagePath)
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	if err != nil {
		return fmt.Errorf("read usage store %s: %w", r.usagePath, err)
	}
	if strings.TrimSpace(string(data)) == "" {
		return nil
	}
	var items []Usage
	if err := json.Unmarshal(data, &items); err != nil {
		return fmt.Errorf("decode usage store %s: %w", r.usagePath, err)
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	for _, item := range items {
		label := strings.TrimSpace(item.Label)
		if label == "" {
			continue
		}
		counter := &usageCounter{
			requests: item.Requests,
			errors:   item.Errors,
			quotes:   item.Quotes,
			builds:   item.Builds,
		}
		if item.LastUsedAt != nil {
			last := *item.LastUsedAt
			counter.lastUsedAt = &last
		}
		if len(item.Months) > 0 {
			counter.months = make(map[string]UsageCounts, len(item.Months))
			for month, counts := range item.Months {
				counter.months[month] = counts
			}
		}
		r.usage[label] = counter
	}
	return nil
}

func (r *Registry) loadManagedKeys() error {
	data, err := os.ReadFile(r.keysPath)
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	if err != nil {
		return fmt.Errorf("read API key store %s: %w", r.keysPath, err)
	}
	if strings.TrimSpace(string(data)) == "" {
		return nil
	}
	var records []managedKeyRecord
	if err := json.Unmarshal(data, &records); err != nil {
		return fmt.Errorf("decode API key store %s: %w", r.keysPath, err)
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	existing := make(map[string]struct{}, len(r.keys))
	for _, entry := range r.keys {
		existing[entry.label] = struct{}{}
	}
	for _, rec := range records {
		label := strings.TrimSpace(rec.Label)
		if label == "" {
			continue
		}
		if _, exists := existing[label]; exists {
			return fmt.Errorf("managed API key label %q conflicts with another key", label)
		}
		rawHash, err := hex.DecodeString(strings.TrimSpace(rec.Hash))
		if err != nil || len(rawHash) != sha256.Size {
			return fmt.Errorf("managed API key %q has an invalid hash", label)
		}
		var hash [32]byte
		copy(hash[:], rawHash)
		r.keys = append(r.keys, keyEntry{
			label:     label,
			hash:      hash,
			rpm:       rec.RateLimitRPM,
			source:    "managed",
			createdAt: rec.CreatedAt,
		})
		if _, ok := r.usage[label]; !ok {
			r.usage[label] = &usageCounter{}
		}
		existing[label] = struct{}{}
	}
	return nil
}

func (r *Registry) Persistent() bool {
	return r != nil && r.usagePath != ""
}

// CanManageKeys reports whether created keys can be persisted.
func (r *Registry) CanManageKeys() bool {
	return r != nil && r.keysPath != ""
}

// Keys returns the configured key count.
func (r *Registry) Keys() int {
	if r == nil {
		return 0
	}
	return len(r.keys)
}

// Authenticate finds a matching key using constant-time comparisons of its
// SHA-256 hash.
func (r *Registry) Authenticate(token string) (Key, bool) {
	if r == nil || strings.TrimSpace(token) == "" {
		return Key{}, false
	}
	sum := sha256.Sum256([]byte(strings.TrimSpace(token)))
	r.mu.Lock()
	defer r.mu.Unlock()
	var matched Key
	found := false
	for _, entry := range r.keys {
		if subtle.ConstantTimeCompare(sum[:], entry.hash[:]) == 1 {
			matched = Key{Label: entry.label, RateLimitRPM: entry.rpm}
			found = true
		}
	}
	return matched, found
}

// Limit returns the effective requests-per-minute quota for a key.
func (r *Registry) Limit(key Key) int {
	if r == nil {
		return 0
	}
	if key.RateLimitRPM > 0 {
		return key.RateLimitRPM
	}
	return r.defaultRPM
}

func (r *Registry) effectiveRPM(entry keyEntry) int {
	if entry.rpm > 0 {
		return entry.rpm
	}
	return r.defaultRPM
}

func (r *Registry) limiterFor(key Key) *ratelimit.Limiter {
	r.mu.Lock()
	defer r.mu.Unlock()
	if limiter, ok := r.limiters[key.Label]; ok {
		return limiter
	}
	rpm := r.Limit(key)
	var limiter *ratelimit.Limiter
	if rpm > 0 {
		limiter = ratelimit.New(rpm, r.window)
	}
	r.limiters[key.Label] = limiter
	return limiter
}

// Allow consumes one request for the key.
func (r *Registry) Allow(key Key) (allowed bool, remaining int, retryAfter time.Duration) {
	if r == nil {
		return true, -1, 0
	}
	limiter := r.limiterFor(key)
	if limiter == nil {
		return true, -1, 0
	}
	return limiter.Allow(key.Label)
}

// Record records one completed request for the key and persists counters when
// a usage file is configured.
func (r *Registry) Record(label, path string, status int) error {
	if r == nil {
		return nil
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	counter := r.usage[label]
	if counter == nil {
		counter = &usageCounter{}
		r.usage[label] = counter
	}
	now := r.now().UTC()
	month := now.Format("2006-01")
	counter.requests++
	if status >= 400 {
		counter.errors++
	}
	switch path {
	case "/v1/quotes":
		counter.quotes++
	case "/v1/swap/build":
		counter.builds++
	}
	counter.lastUsedAt = &now
	if counter.months == nil {
		counter.months = make(map[string]UsageCounts)
	}
	counts := counter.months[month]
	counts.Requests++
	if status >= 400 {
		counts.Errors++
	}
	switch path {
	case "/v1/quotes":
		counts.Quotes++
	case "/v1/swap/build":
		counts.Builds++
	}
	counter.months[month] = counts
	if r.usagePath == "" {
		return nil
	}
	return r.saveUsageLocked()
}

func (r *Registry) labelsLocked() []string {
	labelSet := make(map[string]struct{}, len(r.keys)+len(r.usage))
	for _, key := range r.keys {
		labelSet[key.label] = struct{}{}
	}
	for label := range r.usage {
		labelSet[label] = struct{}{}
	}
	labels := make([]string, 0, len(labelSet))
	for label := range labelSet {
		labels = append(labels, label)
	}
	sort.Strings(labels)
	return labels
}

func (r *Registry) usageLocked(month string) []Usage {
	rateLimits := make(map[string]int, len(r.keys))
	for _, entry := range r.keys {
		rateLimits[entry.label] = r.effectiveRPM(entry)
	}
	labels := r.labelsLocked()
	out := make([]Usage, 0, len(labels))
	for _, label := range labels {
		counter := r.usage[label]
		item := Usage{
			Label:        label,
			RateLimitRPM: rateLimits[label],
		}
		if month == "" {
			counts := counter.counts()
			item.Requests = counts.Requests
			item.Errors = counts.Errors
			item.Quotes = counts.Quotes
			item.Builds = counts.Builds
			if counter != nil && counter.lastUsedAt != nil {
				last := *counter.lastUsedAt
				item.LastUsedAt = &last
			}
			if counter != nil && len(counter.months) > 0 {
				item.Months = make(map[string]UsageCounts, len(counter.months))
				for key, counts := range counter.months {
					item.Months[key] = counts
				}
			}
		} else if counter != nil {
			counts := counter.months[month]
			item.Requests = counts.Requests
			item.Errors = counts.Errors
			item.Quotes = counts.Quotes
			item.Builds = counts.Builds
		}
		out = append(out, item)
	}
	return out
}

// Usage returns a sorted snapshot of all API key usage.
func (r *Registry) Usage() []Usage {
	if r == nil {
		return []Usage{}
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.usageLocked("")
}

// UsageForMonth returns usage counters filtered to a YYYY-MM month.
func (r *Registry) UsageForMonth(month string) []Usage {
	if r == nil {
		return []Usage{}
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.usageLocked(strings.TrimSpace(month))
}

// UsageForKey returns usage for a single label.
func (r *Registry) UsageForKey(label string) (Usage, bool) {
	for _, item := range r.Usage() {
		if item.Label == label {
			return item, true
		}
	}
	return Usage{}, false
}

// UsageForKeyMonth returns monthly usage for a single label.
func (r *Registry) UsageForKeyMonth(label, month string) (Usage, bool) {
	for _, item := range r.UsageForMonth(month) {
		if item.Label == label {
			return item, true
		}
	}
	return Usage{}, false
}

// KeyInfos returns non-secret metadata for configured environment and managed
// keys.
func (r *Registry) KeyInfos() []KeyInfo {
	if r == nil {
		return []KeyInfo{}
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	out := make([]KeyInfo, 0, len(r.keys))
	for _, entry := range r.keys {
		info := KeyInfo{
			Label:        entry.label,
			Fingerprint:  hex.EncodeToString(entry.hash[:8]),
			RateLimitRPM: r.effectiveRPM(entry),
			Source:       entry.source,
		}
		if !entry.createdAt.IsZero() {
			created := entry.createdAt.UTC()
			info.CreatedAt = &created
		}
		out = append(out, info)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Label < out[j].Label })
	return out
}

func validLabel(label string) bool {
	if label == "" || len(label) > 64 {
		return false
	}
	for _, r := range label {
		switch {
		case r >= 'a' && r <= 'z', r >= 'A' && r <= 'Z', r >= '0' && r <= '9':
		case r == '-', r == '_', r == '.':
		default:
			return false
		}
	}
	return true
}

func (r *Registry) labelExistsLocked(label string) bool {
	if _, ok := r.usage[label]; ok {
		return true
	}
	for _, entry := range r.keys {
		if entry.label == label {
			return true
		}
	}
	return false
}

// CreateKey creates and persists a new managed API key. The plaintext key is
// returned once and never stored.
func (r *Registry) CreateKey(label string, rpm int) (string, KeyInfo, error) {
	if r == nil || r.keysPath == "" {
		return "", KeyInfo{}, ErrManagedKeysOff
	}
	if rpm < 0 || rpm > 1_000_000 {
		return "", KeyInfo{}, ErrInvalidRateLimit
	}
	label = strings.TrimSpace(label)
	r.mu.Lock()
	defer r.mu.Unlock()
	if label == "" {
		for index := 1; ; index++ {
			candidate := fmt.Sprintf("key-%d", index)
			if !r.labelExistsLocked(candidate) {
				label = candidate
				break
			}
		}
	}
	if !validLabel(label) {
		return "", KeyInfo{}, ErrInvalidLabel
	}
	if r.labelExistsLocked(label) {
		return "", KeyInfo{}, ErrDuplicateLabel
	}
	secretBytes := make([]byte, 32)
	if _, err := rand.Read(secretBytes); err != nil {
		return "", KeyInfo{}, fmt.Errorf("generate API key: %w", err)
	}
	secret := "swp_" + hex.EncodeToString(secretBytes)
	entry := keyEntry{
		label:     label,
		hash:      sha256.Sum256([]byte(secret)),
		rpm:       rpm,
		source:    "managed",
		createdAt: r.now().UTC(),
	}
	r.keys = append(r.keys, entry)
	r.usage[label] = &usageCounter{}
	delete(r.limiters, label)
	if err := r.saveManagedKeysLocked(); err != nil {
		r.keys = r.keys[:len(r.keys)-1]
		delete(r.usage, label)
		return "", KeyInfo{}, err
	}
	return secret, KeyInfo{
		Label:        entry.label,
		Fingerprint:  hex.EncodeToString(entry.hash[:8]),
		RateLimitRPM: r.effectiveRPM(entry),
		Source:       entry.source,
		CreatedAt:    &entry.createdAt,
	}, nil
}

// DeleteKey removes a managed API key while keeping its historical usage.
func (r *Registry) DeleteKey(label string) error {
	if r == nil || r.keysPath == "" {
		return ErrManagedKeysOff
	}
	label = strings.TrimSpace(label)
	r.mu.Lock()
	defer r.mu.Unlock()
	index := -1
	for i, entry := range r.keys {
		if entry.label == label {
			index = i
			break
		}
	}
	if index < 0 {
		return ErrKeyNotFound
	}
	if r.keys[index].source == "env" {
		return ErrEnvironmentKey
	}
	removed := r.keys[index]
	r.keys = append(r.keys[:index], r.keys[index+1:]...)
	delete(r.limiters, label)
	if err := r.saveManagedKeysLocked(); err != nil {
		r.keys = append(r.keys, keyEntry{})
		copy(r.keys[index+1:], r.keys[index:])
		r.keys[index] = removed
		return err
	}
	return nil
}

func writeFileAtomic(path string, data []byte) error {
	dir := filepath.Dir(path)
	if dir != "." && dir != "" {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			return fmt.Errorf("create storage directory: %w", err)
		}
	}
	tmp, err := os.CreateTemp(dir, ".swap-store-*.tmp")
	if err != nil {
		return fmt.Errorf("create temp file: %w", err)
	}
	tmpName := tmp.Name()
	cleanup := func() {
		_ = tmp.Close()
		_ = os.Remove(tmpName)
	}
	if _, err := tmp.Write(data); err != nil {
		cleanup()
		return fmt.Errorf("write file: %w", err)
	}
	if err := tmp.Chmod(0o600); err != nil {
		cleanup()
		return fmt.Errorf("chmod file: %w", err)
	}
	if err := tmp.Close(); err != nil {
		_ = os.Remove(tmpName)
		return fmt.Errorf("close file: %w", err)
	}
	if err := os.Rename(tmpName, path); err != nil {
		_ = os.Remove(tmpName)
		return fmt.Errorf("replace file: %w", err)
	}
	return nil
}

func (r *Registry) saveUsageLocked() error {
	items := r.usageLocked("")
	data, err := json.MarshalIndent(items, "", "  ")
	if err != nil {
		return fmt.Errorf("encode usage store: %w", err)
	}
	return writeFileAtomic(r.usagePath, data)
}

func (r *Registry) saveManagedKeysLocked() error {
	records := make([]managedKeyRecord, 0)
	for _, entry := range r.keys {
		if entry.source != "managed" {
			continue
		}
		records = append(records, managedKeyRecord{
			Label:        entry.label,
			Hash:         hex.EncodeToString(entry.hash[:]),
			RateLimitRPM: entry.rpm,
			CreatedAt:    entry.createdAt.UTC(),
		})
	}
	sort.Slice(records, func(i, j int) bool { return records[i].Label < records[j].Label })
	data, err := json.MarshalIndent(records, "", "  ")
	if err != nil {
		return fmt.Errorf("encode API key store: %w", err)
	}
	return writeFileAtomic(r.keysPath, data)
}

// PrometheusMetrics renders per-key usage counters in Prometheus format.
func (r *Registry) PrometheusMetrics() string {
	usage := r.Usage()
	if len(usage) == 0 {
		return ""
	}
	var b strings.Builder
	b.WriteString("# HELP swap_api_key_requests_total API key requests by label and outcome.\n# TYPE swap_api_key_requests_total counter\n")
	for _, item := range usage {
		ok := item.Requests
		if item.Errors <= ok {
			ok -= item.Errors
		} else {
			ok = 0
		}
		label := escapeLabel(item.Label)
		fmt.Fprintf(&b, "swap_api_key_requests_total{label=%s,outcome=\"ok\"} %d\n", label, ok)
		fmt.Fprintf(&b, "swap_api_key_requests_total{label=%s,outcome=\"error\"} %d\n", label, item.Errors)
	}
	b.WriteString("# HELP swap_api_key_quotes_total API key quote requests.\n# TYPE swap_api_key_quotes_total counter\n")
	for _, item := range usage {
		fmt.Fprintf(&b, "swap_api_key_quotes_total{label=%s} %d\n", escapeLabel(item.Label), item.Quotes)
	}
	b.WriteString("# HELP swap_api_key_builds_total API key swap build requests.\n# TYPE swap_api_key_builds_total counter\n")
	for _, item := range usage {
		fmt.Fprintf(&b, "swap_api_key_builds_total{label=%s} %d\n", escapeLabel(item.Label), item.Builds)
	}
	return b.String()
}

func escapeLabel(value string) string {
	replacer := strings.NewReplacer("\\", "\\\\", "\"", "\\\"", "\n", "\\n")
	return `"` + replacer.Replace(value) + `"`
}
