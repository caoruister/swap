// Package apikeys provides API key authentication, per-key rate limiting and
// usage accounting for external API clients.
package apikeys

import (
	"crypto/subtle"
	"fmt"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/lfaoro/swap/internal/ratelimit"
)

// Key is a configured API client credential.
type Key struct {
	Value        string
	Label        string
	RateLimitRPM int
}

// Usage summarizes requests made with one API key.
type Usage struct {
	Label        string     `json:"label"`
	Requests     uint64     `json:"requests"`
	Errors       uint64     `json:"errors"`
	Quotes       uint64     `json:"quotes"`
	Builds       uint64     `json:"builds"`
	RateLimitRPM int        `json:"rate_limit_rpm"`
	LastUsedAt   *time.Time `json:"last_used_at,omitempty"`
}

type usageCounter struct {
	requests   uint64
	errors     uint64
	quotes     uint64
	builds     uint64
	lastUsedAt *time.Time
}

// Registry authenticates API keys and tracks per-key quotas and usage.
type Registry struct {
	keys       []Key
	defaultRPM int
	window     time.Duration
	now        func() time.Time

	mu       sync.Mutex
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

// New creates a registry for the configured keys. defaultRPM applies to keys
// without an explicit per-key limit; a non-positive value disables the default
// limit.
func New(keys []Key, defaultRPM int, window time.Duration) *Registry {
	if window <= 0 {
		window = time.Minute
	}
	if defaultRPM < 0 {
		defaultRPM = 0
	}
	r := &Registry{
		keys:       append([]Key(nil), keys...),
		defaultRPM: defaultRPM,
		window:     window,
		now:        time.Now,
		limiters:   make(map[string]*ratelimit.Limiter),
		usage:      make(map[string]*usageCounter),
	}
	for _, key := range r.keys {
		r.usage[key.Label] = &usageCounter{}
	}
	return r
}

// Keys returns the configured key count.
func (r *Registry) Keys() int {
	if r == nil {
		return 0
	}
	return len(r.keys)
}

// Authenticate finds a matching key using constant-time comparisons.
func (r *Registry) Authenticate(token string) (Key, bool) {
	if r == nil || strings.TrimSpace(token) == "" {
		return Key{}, false
	}
	token = strings.TrimSpace(token)
	var matched Key
	found := false
	for _, key := range r.keys {
		if subtle.ConstantTimeCompare([]byte(token), []byte(key.Value)) == 1 {
			matched = key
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

// Record records one completed request for the key.
func (r *Registry) Record(label, path string, status int) {
	if r == nil {
		return
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	counter := r.usage[label]
	if counter == nil {
		counter = &usageCounter{}
		r.usage[label] = counter
	}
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
	now := r.now().UTC()
	counter.lastUsedAt = &now
}

// Usage returns a sorted snapshot of all configured key usage.
func (r *Registry) Usage() []Usage {
	if r == nil {
		return []Usage{}
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	out := make([]Usage, 0, len(r.keys))
	for _, key := range r.keys {
		counter := r.usage[key.Label]
		if counter == nil {
			counter = &usageCounter{}
		}
		item := Usage{
			Label:        key.Label,
			Requests:     counter.requests,
			Errors:       counter.errors,
			Quotes:       counter.quotes,
			Builds:       counter.builds,
			RateLimitRPM: r.Limit(key),
		}
		if counter.lastUsedAt != nil {
			last := *counter.lastUsedAt
			item.LastUsedAt = &last
		}
		out = append(out, item)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Label < out[j].Label })
	return out
}

// UsageForKey returns usage for a single configured label.
func (r *Registry) UsageForKey(label string) (Usage, bool) {
	for _, item := range r.Usage() {
		if item.Label == label {
			return item, true
		}
	}
	return Usage{}, false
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
