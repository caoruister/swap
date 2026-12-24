package main

import (
	"fmt"
	"log"
	"net/http"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/lfaoro/swap/internal/chains"
	"github.com/lfaoro/swap/internal/models"
	"github.com/lfaoro/swap/internal/quotehistory"
)

const (
	quoteHistoryDefaultLimit = 50
	quoteHistoryMaxLimit     = 200
)

// quoteHistoryStore keeps sanitized snapshots of every successful multi-provider
// quote fan-out. It is configured at startup from SWAP_QUOTE_HISTORY_* env vars.
var quoteHistoryStore *quotehistory.Store

func newQuoteHistoryStoreFromEnv() *quotehistory.Store {
	opts := quotehistory.Options{
		Path: strings.TrimSpace(os.Getenv("SWAP_QUOTE_HISTORY_FILE")),
		Max:  quotehistory.DefaultMaxSnapshots,
		TTL:  quotehistory.DefaultRetention,
	}
	if raw := strings.TrimSpace(os.Getenv("SWAP_QUOTE_HISTORY_MAX")); raw != "" {
		if v, err := strconv.Atoi(raw); err == nil && v > 0 {
			opts.Max = v
		}
	}
	if raw := strings.TrimSpace(os.Getenv("SWAP_QUOTE_HISTORY_TTL_HOURS")); raw != "" {
		if v, err := strconv.Atoi(raw); err == nil && v >= 0 {
			opts.TTL = time.Duration(v) * time.Hour
		}
	}
	store, err := quotehistory.NewStore(opts)
	if err != nil {
		log.Printf("quote history store %q unavailable (%v); using in-memory store", opts.Path, err)
		opts.Path = ""
		store, _ = quotehistory.NewStore(opts)
	}
	if opts.Path != "" {
		log.Printf("quote history store: %s (max=%d ttl=%s)", opts.Path, opts.Max, opts.TTL)
	} else {
		log.Printf("quote history store: in-memory (max=%d ttl=%s)", opts.Max, opts.TTL)
	}
	return store
}

func recordQuoteSnapshot(req models.QuoteRequest, resp *models.QuoteResponse) {
	store := quoteHistoryStore
	if store == nil || resp == nil || len(resp.Quotes) == 0 {
		return
	}
	if err := store.Record(quotehistory.FromResponse(req, *resp)); err != nil {
		log.Printf("quote history: record failed: %v", err)
	}
}

func quoteHistoryHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeJSONError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}
	filter, err := quoteHistoryFilterFromQuery(r)
	if err != nil {
		writeJSONError(w, http.StatusBadRequest, err.Error())
		return
	}
	limit := quoteHistoryDefaultLimit
	if raw := strings.TrimSpace(r.URL.Query().Get("limit")); raw != "" {
		parsed, err := strconv.Atoi(raw)
		if err != nil || parsed <= 0 {
			writeJSONError(w, http.StatusBadRequest, "limit must be a positive integer")
			return
		}
		limit = parsed
		if limit > quoteHistoryMaxLimit {
			limit = quoteHistoryMaxLimit
		}
	}
	snapshots := quoteHistoryStore.List(filter, limit)
	if snapshots == nil {
		snapshots = []quotehistory.Snapshot{}
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"count":     len(snapshots),
		"snapshots": snapshots,
	})
}

func quoteStatsHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeJSONError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}
	filter, err := quoteHistoryFilterFromQuery(r)
	if err != nil {
		writeJSONError(w, http.StatusBadRequest, err.Error())
		return
	}
	stats := quoteHistoryStore.Stats(filter)
	if stats.Providers == nil {
		stats.Providers = []quotehistory.ProviderStats{}
	}
	writeJSON(w, http.StatusOK, stats)
}

func quoteHistoryFilterFromQuery(r *http.Request) (quotehistory.Filter, error) {
	query := r.URL.Query()
	filter := quotehistory.Filter{
		FromToken: strings.TrimSpace(firstNonEmpty(query.Get("from_token"), query.Get("token_from"))),
		ToToken:   strings.TrimSpace(firstNonEmpty(query.Get("to_token"), query.Get("token_to"))),
		Provider:  strings.ToLower(strings.TrimSpace(query.Get("provider"))),
	}
	if raw := strings.TrimSpace(firstNonEmpty(query.Get("from_chain_id"), query.Get("from_chain"), query.Get("chain_from"))); raw != "" {
		chain, ok := chains.Resolve(raw)
		if !ok {
			return filter, fmt.Errorf("unsupported from_chain_id %q", raw)
		}
		filter.FromChainID = chain.ID
	}
	if raw := strings.TrimSpace(firstNonEmpty(query.Get("to_chain_id"), query.Get("to_chain"), query.Get("chain_to"))); raw != "" {
		chain, ok := chains.Resolve(raw)
		if !ok {
			return filter, fmt.Errorf("unsupported to_chain_id %q", raw)
		}
		filter.ToChainID = chain.ID
	}
	if raw := strings.TrimSpace(firstNonEmpty(query.Get("since"), query.Get("from_time"))); raw != "" {
		since, err := time.Parse(time.RFC3339, raw)
		if err != nil {
			return filter, fmt.Errorf("since must be an RFC3339 timestamp")
		}
		filter.Since = since
	}
	switch source := strings.ToLower(strings.TrimSpace(query.Get("source"))); source {
	case "", "all":
	case quotehistory.SourceWallet, quotehistory.SourceDirect:
		filter.Source = source
	default:
		return filter, fmt.Errorf("unsupported source %q; use wallet or direct", query.Get("source"))
	}
	return filter, nil
}
