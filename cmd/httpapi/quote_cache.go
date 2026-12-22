package main

import (
	"sync"
	"time"

	"github.com/lfaoro/swap/internal/models"
)

const defaultQuoteCacheTTL = 2 * time.Minute

type quoteCacheEntry struct {
	quote     models.Quote
	expiresAt time.Time
}

type quoteCache struct {
	mu      sync.Mutex
	entries map[string]quoteCacheEntry
	now     func() time.Time
	ttl     time.Duration
}

func newQuoteCache() *quoteCache {
	return &quoteCache{
		entries: make(map[string]quoteCacheEntry),
		now:     time.Now,
		ttl:     defaultQuoteCacheTTL,
	}
}

var quoteCacheStore = newQuoteCache()

func (c *quoteCache) Store(quotes []models.Quote) {
	if c == nil || len(quotes) == 0 {
		return
	}
	now := c.now()
	c.mu.Lock()
	defer c.mu.Unlock()
	for _, quote := range quotes {
		id := quote.ID
		if id == "" {
			continue
		}
		expires := now.Add(c.ttl)
		if quote.ExpiresAt != nil && !quote.ExpiresAt.IsZero() && quote.ExpiresAt.Before(expires) {
			expires = *quote.ExpiresAt
		}
		if !expires.After(now) {
			continue
		}
		copy := quote
		c.entries[id] = quoteCacheEntry{quote: copy, expiresAt: expires}
	}
	c.pruneLocked(now)
}

func (c *quoteCache) Get(id string) (models.Quote, bool) {
	if c == nil || id == "" {
		return models.Quote{}, false
	}
	now := c.now()
	c.mu.Lock()
	defer c.mu.Unlock()
	c.pruneLocked(now)
	entry, ok := c.entries[id]
	if !ok || !entry.expiresAt.After(now) {
		return models.Quote{}, false
	}
	return entry.quote, true
}

func (c *quoteCache) pruneLocked(now time.Time) {
	for id, entry := range c.entries {
		if !entry.expiresAt.After(now) {
			delete(c.entries, id)
		}
	}
}
