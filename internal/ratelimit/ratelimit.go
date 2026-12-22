// Package ratelimit provides a small in-memory fixed-window rate limiter.
package ratelimit

import (
	"strings"
	"sync"
	"time"
)

type bucket struct {
	resetAt time.Time
	count   int
}

// Limiter limits requests per key within a fixed time window.
type Limiter struct {
	mu         sync.Mutex
	limit      int
	window     time.Duration
	buckets    map[string]*bucket
	now        func() time.Time
	maxBuckets int
}

// New creates a limiter allowing limit requests per window per key.
// A non-positive limit disables limiting.
func New(limit int, window time.Duration) *Limiter {
	if window <= 0 {
		window = time.Minute
	}
	if limit < 0 {
		limit = 0
	}
	return &Limiter{
		limit:      limit,
		window:     window,
		buckets:    make(map[string]*bucket),
		now:        time.Now,
		maxBuckets: 10000,
	}
}

// Limit returns the configured request limit per window.
func (l *Limiter) Limit() int {
	if l == nil {
		return 0
	}
	return l.limit
}

// Window returns the configured window duration.
func (l *Limiter) Window() time.Duration {
	if l == nil {
		return 0
	}
	return l.window
}

// Allow consumes one request for key. It returns whether the request is
// allowed, the remaining quota in the current window, and how long to wait
// before retrying when denied.
func (l *Limiter) Allow(key string) (allowed bool, remaining int, retryAfter time.Duration) {
	if l == nil || l.limit <= 0 {
		return true, -1, 0
	}
	key = strings.TrimSpace(key)
	if key == "" {
		key = "unknown"
	}
	now := l.now()
	l.mu.Lock()
	defer l.mu.Unlock()

	if len(l.buckets) >= l.maxBuckets {
		l.cleanupLocked(now)
	}
	b, ok := l.buckets[key]
	if !ok || !now.Before(b.resetAt) {
		b = &bucket{resetAt: now.Add(l.window)}
		l.buckets[key] = b
	}
	if b.count >= l.limit {
		retry := b.resetAt.Sub(now)
		if retry < 0 {
			retry = 0
		}
		return false, 0, retry
	}
	b.count++
	remaining = l.limit - b.count
	if remaining < 0 {
		remaining = 0
	}
	return true, remaining, 0
}

func (l *Limiter) cleanupLocked(now time.Time) {
	for key, b := range l.buckets {
		if !now.Before(b.resetAt) {
			delete(l.buckets, key)
		}
	}
}
