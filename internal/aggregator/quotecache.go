package aggregator

import (
	"context"
	"encoding/json"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/lfaoro/swap/internal/chains"
	"github.com/lfaoro/swap/internal/models"
	"github.com/lfaoro/swap/internal/tokens"
)

const defaultQuoteCacheEntries = 256

// quoteCache reuses provider quote responses for identical requests for a short
// window and collapses concurrent duplicates into a single upstream call. It
// exists to keep provider rate limits (Relay's default quota is 50 rpm per app)
// from being burned by repeated quote-only requests for the same pair/amount.
type quoteCache struct {
	ttl time.Duration
	max int
	now func() time.Time

	mu      sync.Mutex
	entries map[string]*quoteCacheEntry
}

type quoteCacheEntry struct {
	ready    chan struct{}
	loaded   bool
	expires  time.Time
	quotes   []models.Quote
	warnings []string
	err      error
}

func newQuoteCache(ttl time.Duration, max int) *quoteCache {
	if max <= 0 {
		max = defaultQuoteCacheEntries
	}
	return &quoteCache{
		ttl:     ttl,
		max:     max,
		now:     time.Now,
		entries: make(map[string]*quoteCacheEntry),
	}
}

// getOrLoad returns the cached result for key when it is still fresh, joins an
// in-flight call for the same key, or performs load and caches successful
// results. Failures are never cached.
func (c *quoteCache) getOrLoad(ctx context.Context, key string, load func() ([]models.Quote, []string, error)) ([]models.Quote, []string, error) {
	if c == nil || c.ttl <= 0 {
		return load()
	}

	c.mu.Lock()
	now := c.now()
	entry, ok := c.entries[key]
	if ok && entry.loaded && !now.Before(entry.expires) {
		delete(c.entries, key)
		ok = false
	}
	if ok && entry.loaded {
		quotes := cloneQuotes(entry.quotes)
		warnings := append([]string(nil), entry.warnings...)
		c.mu.Unlock()
		return quotes, warnings, nil
	}
	if !ok {
		entry = &quoteCacheEntry{ready: make(chan struct{})}
		c.entries[key] = entry
		c.mu.Unlock()

		quotes, warnings, err := load()

		c.mu.Lock()
		entry.loaded = true
		entry.warnings = append([]string(nil), warnings...)
		if err == nil {
			entry.quotes = cloneQuotes(quotes)
			entry.expires = c.cacheableUntil(quotes, c.now())
			if entry.expires.IsZero() {
				delete(c.entries, key)
			} else {
				c.evictLocked()
			}
		} else {
			entry.err = err
			delete(c.entries, key)
		}
		close(entry.ready)
		c.mu.Unlock()

		return quotes, warnings, err
	}
	c.mu.Unlock()

	select {
	case <-entry.ready:
		if entry.err != nil {
			return nil, append([]string(nil), entry.warnings...), entry.err
		}
		return cloneQuotes(entry.quotes), append([]string(nil), entry.warnings...), nil
	case <-ctx.Done():
		return nil, nil, ctx.Err()
	}
}

// cacheableUntil returns the expiry for a successful result, capped so a cached
// quote never outlives the shortest provider expiry it carries.
func (c *quoteCache) cacheableUntil(quotes []models.Quote, now time.Time) time.Time {
	expires := now.Add(c.ttl)
	const expiryMargin = 5 * time.Second
	for _, q := range quotes {
		if q.ExpiresAt == nil {
			continue
		}
		if limit := q.ExpiresAt.Add(-expiryMargin); limit.Before(expires) {
			expires = limit
		}
	}
	if !expires.After(now) {
		return time.Time{}
	}
	return expires
}

// evictLocked drops expired entries and, when still over capacity, the entries
// closest to expiry. In-flight entries are never evicted.
func (c *quoteCache) evictLocked() {
	if len(c.entries) <= c.max {
		return
	}
	now := c.now()
	for key, entry := range c.entries {
		if entry.loaded && !now.Before(entry.expires) {
			delete(c.entries, key)
		}
	}
	for len(c.entries) > c.max {
		oldestKey := ""
		var oldest time.Time
		for key, entry := range c.entries {
			if !entry.loaded {
				continue
			}
			if oldestKey == "" || entry.expires.Before(oldest) {
				oldestKey, oldest = key, entry.expires
			}
		}
		if oldestKey == "" {
			return
		}
		delete(c.entries, oldestKey)
	}
}

// quoteCacheKey identifies a provider quote call. Every request field that can
// change a provider response is included so cached quotes are never reused for
// a different pair, amount, address or fee.
func quoteCacheKey(name string, req models.QuoteRequest, fromChain, toChain chains.Chain, fromToken, toToken tokens.Token) string {
	return strings.Join([]string{
		strings.ToLower(strings.TrimSpace(name)),
		fromChain.ID,
		toChain.ID,
		fromToken.ChainID,
		strings.ToLower(strings.TrimSpace(fromToken.Address)),
		strings.ToUpper(strings.TrimSpace(fromToken.Symbol)),
		strconv.Itoa(fromToken.Decimals),
		toToken.ChainID,
		strings.ToLower(strings.TrimSpace(toToken.Address)),
		strings.ToUpper(strings.TrimSpace(toToken.Symbol)),
		strconv.Itoa(toToken.Decimals),
		strings.TrimSpace(req.Amount),
		string(req.Side),
		strconv.FormatFloat(req.Slippage, 'f', -1, 64),
		strconv.FormatFloat(req.IntegratorFee, 'f', -1, 64),
		strings.ToLower(strings.TrimSpace(req.Sender)),
		strings.ToLower(strings.TrimSpace(req.Recipient)),
		strings.ToLower(strings.TrimSpace(req.RefundTo)),
		strings.ToLower(strings.TrimSpace(req.Taker)),
		strconv.FormatBool(req.Payment),
	}, "|")
}

func cloneQuotes(quotes []models.Quote) []models.Quote {
	if quotes == nil {
		return nil
	}
	out := make([]models.Quote, len(quotes))
	for i, q := range quotes {
		out[i] = cloneQuote(q)
	}
	return out
}

func cloneQuote(q models.Quote) models.Quote {
	if q.Route != nil {
		q.Route = append([]models.RouteStep(nil), q.Route...)
	}
	if q.Risk.Flags != nil {
		q.Risk.Flags = append([]string(nil), q.Risk.Flags...)
	}
	if q.Warnings != nil {
		q.Warnings = append([]string(nil), q.Warnings...)
	}
	if q.TX != nil {
		q.TX = append(json.RawMessage(nil), q.TX...)
	}
	if q.Raw != nil {
		q.Raw = append(json.RawMessage(nil), q.Raw...)
	}
	if q.ExpiresAt != nil {
		expires := *q.ExpiresAt
		q.ExpiresAt = &expires
	}
	return q
}
