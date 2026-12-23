package main

import (
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/lfaoro/swap/internal/quotehistory"
)

type quoteTrendResponse struct {
	FromChainID string `json:"from_chain_id,omitempty"`
	ToChainID   string `json:"to_chain_id,omitempty"`
	FromToken   string `json:"from_token,omitempty"`
	ToToken     string `json:"to_token,omitempty"`
	quotehistory.Trend
}

func quoteTrendHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeJSONError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}
	filter, err := quoteHistoryFilterFromQuery(r)
	if err != nil {
		writeJSONError(w, http.StatusBadRequest, err.Error())
		return
	}
	bucket, err := parseTrendBucket(r.URL.Query().Get("bucket"))
	if err != nil {
		writeJSONError(w, http.StatusBadRequest, err.Error())
		return
	}
	trend := quoteHistoryStore.Trend(filter, bucket)
	if trend.Points == nil {
		trend.Points = []quotehistory.TrendPoint{}
	}
	writeJSON(w, http.StatusOK, quoteTrendResponse{
		FromChainID: filter.FromChainID,
		ToChainID:   filter.ToChainID,
		FromToken:   filter.FromToken,
		ToToken:     filter.ToToken,
		Trend:       trend,
	})
}

func parseTrendBucket(raw string) (time.Duration, error) {
	switch strings.ToLower(strings.TrimSpace(raw)) {
	case "", "auto":
		return 0, nil
	case "1m":
		return time.Minute, nil
	case "5m":
		return 5 * time.Minute, nil
	case "15m":
		return 15 * time.Minute, nil
	case "30m":
		return 30 * time.Minute, nil
	case "1h":
		return time.Hour, nil
	case "6h":
		return 6 * time.Hour, nil
	case "1d":
		return 24 * time.Hour, nil
	default:
		return 0, fmt.Errorf("unsupported bucket %q; use auto, 1m, 5m, 15m, 30m, 1h, 6h or 1d", raw)
	}
}
