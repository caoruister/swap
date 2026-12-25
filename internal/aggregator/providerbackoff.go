package aggregator

import (
	"strings"
	"sync"
	"time"
)

// providerBackoff pauses a provider for a cooldown window after an upstream
// rate limit (HTTP 429) so a throttled API is not called on every quote request
// while it recovers.
type providerBackoff struct {
	cooldown time.Duration
	now      func() time.Time

	mu    sync.Mutex
	until map[string]time.Time
}

func newProviderBackoff(cooldown time.Duration) *providerBackoff {
	return &providerBackoff{
		cooldown: cooldown,
		now:      time.Now,
		until:    make(map[string]time.Time),
	}
}

// remaining reports how much cooldown is left for a provider, or zero when the
// provider may be called.
func (b *providerBackoff) remaining(provider string) time.Duration {
	if b == nil || b.cooldown <= 0 {
		return 0
	}
	key := strings.ToLower(strings.TrimSpace(provider))
	b.mu.Lock()
	defer b.mu.Unlock()
	until, ok := b.until[key]
	if !ok {
		return 0
	}
	left := until.Sub(b.now())
	if left <= 0 {
		delete(b.until, key)
		return 0
	}
	return left
}

// trip pauses a provider for the configured cooldown.
func (b *providerBackoff) trip(provider string) {
	if b == nil || b.cooldown <= 0 {
		return
	}
	key := strings.ToLower(strings.TrimSpace(provider))
	b.mu.Lock()
	b.until[key] = b.now().Add(b.cooldown)
	b.mu.Unlock()
}
