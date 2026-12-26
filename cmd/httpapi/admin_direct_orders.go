package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/lfaoro/swap/internal/directswap"
)

const (
	adminDirectOrdersDefaultLimit = 50
	adminDirectOrdersMaxLimit     = 200
	// adminDirectOrdersDefaultWindow keeps the default listing focused on
	// recent deposit-address orders; use window=all for the full store.
	adminDirectOrdersDefaultWindow = "7d"
)

type adminDirectOrderItem struct {
	ID              string     `json:"id"`
	Provider        string     `json:"provider"`
	ProviderOrderID string     `json:"provider_order_id,omitempty"`
	Status          string     `json:"status"`
	FromChainID     string     `json:"from_chain_id"`
	ToChainID       string     `json:"to_chain_id"`
	FromToken       string     `json:"from_token"`
	ToToken         string     `json:"to_token"`
	AmountIn        string     `json:"amount_in"`
	AmountOut       string     `json:"amount_out"`
	QuotedAmountOut string     `json:"quoted_amount_out,omitempty"`
	CreatedAt       time.Time  `json:"created_at"`
	UpdatedAt       time.Time  `json:"updated_at"`
	ExpiresAt       *time.Time `json:"expires_at,omitempty"`
	LastCheckedAt   *time.Time `json:"last_checked_at,omitempty"`
	PayoutTXHash    string     `json:"payout_tx_hash,omitempty"`
	RefundTXHash    string     `json:"refund_tx_hash,omitempty"`
	FailureReason   string     `json:"failure_reason,omitempty"`
	LastError       string     `json:"last_error,omitempty"`
}

type adminDirectOrdersResponse struct {
	GeneratedAt time.Time              `json:"generated_at"`
	Window      string                 `json:"window"`
	Since       *time.Time             `json:"since,omitempty"`
	Status      string                 `json:"status,omitempty"`
	Provider    string                 `json:"provider,omitempty"`
	Limit       int                    `json:"limit"`
	Total       int                    `json:"total"`
	Matched     int                    `json:"matched"`
	Counts      map[string]int         `json:"counts"`
	Orders      []adminDirectOrderItem `json:"orders"`
}

// adminDirectOrdersItem strips recipient, refund and deposit addresses so the
// admin listing never exposes user wallet addresses.
func adminDirectOrdersItem(order directswap.Order) adminDirectOrderItem {
	return adminDirectOrderItem{
		ID:              order.ID,
		Provider:        order.Provider,
		ProviderOrderID: order.ProviderOrderID,
		Status:          order.Status,
		FromChainID:     order.FromChainID,
		ToChainID:       order.ToChainID,
		FromToken:       order.FromToken.Symbol,
		ToToken:         order.ToToken.Symbol,
		AmountIn:        order.AmountIn,
		AmountOut:       order.AmountOut,
		QuotedAmountOut: order.QuotedAmountOut,
		CreatedAt:       order.CreatedAt,
		UpdatedAt:       order.UpdatedAt,
		ExpiresAt:       order.ExpiresAt,
		LastCheckedAt:   order.LastCheckedAt,
		PayoutTXHash:    order.PayoutTXHash,
		RefundTXHash:    order.RefundTXHash,
		FailureReason:   order.FailureReason,
		LastError:       order.LastError,
	}
}

func adminDirectOrdersHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeJSONError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}
	if !adminAuthConfigured() {
		writeJSONError(w, http.StatusForbidden, "admin API is disabled; set SWAP_ADMIN_TOKEN")
		return
	}
	if !isAdminRequest(r) {
		writeJSONError(w, http.StatusUnauthorized, "valid X-Admin-Token required")
		return
	}
	if directOrderStore == nil {
		writeJSONError(w, http.StatusServiceUnavailable, "direct order store is not configured")
		return
	}
	query := r.URL.Query()
	now := time.Now().UTC()
	window := strings.ToLower(strings.TrimSpace(query.Get("window")))
	if window == "" {
		window = adminDirectOrdersDefaultWindow
	}
	if window != "all" && window != "24h" && window != "7d" && window != "30d" {
		writeJSONError(w, http.StatusBadRequest, "window must be 24h, 7d, 30d or all")
		return
	}
	var since time.Time
	switch window {
	case "24h":
		since = now.Add(-24 * time.Hour)
	case "7d":
		since = now.Add(-7 * 24 * time.Hour)
	case "30d":
		since = now.Add(-30 * 24 * time.Hour)
	}
	statusFilter := ""
	if raw := strings.TrimSpace(query.Get("status")); raw != "" {
		statusFilter = directswap.NormalizeStatus(raw)
	}
	providerFilter := strings.ToLower(strings.TrimSpace(query.Get("provider")))
	limit := adminDirectOrdersDefaultLimit
	if raw := strings.TrimSpace(query.Get("limit")); raw != "" {
		parsed, err := strconv.Atoi(raw)
		if err != nil || parsed <= 0 || parsed > adminDirectOrdersMaxLimit {
			writeJSONError(w, http.StatusBadRequest, fmt.Sprintf("limit must be between 1 and %d", adminDirectOrdersMaxLimit))
			return
		}
		limit = parsed
	}

	counts := map[string]int{}
	matched := make([]directswap.Order, 0)
	total := 0
	for _, order := range directOrderStore.All() {
		if !since.IsZero() && order.CreatedAt.Before(since) {
			continue
		}
		total++
		if providerFilter != "" && !strings.EqualFold(strings.TrimSpace(order.Provider), providerFilter) {
			continue
		}
		counts[order.Status]++
		if statusFilter != "" && directswap.NormalizeStatus(order.Status) != statusFilter {
			continue
		}
		matched = append(matched, order)
	}
	sort.SliceStable(matched, func(i, j int) bool {
		if !matched[i].CreatedAt.Equal(matched[j].CreatedAt) {
			return matched[i].CreatedAt.After(matched[j].CreatedAt)
		}
		return matched[i].ID > matched[j].ID
	})
	items := make([]adminDirectOrderItem, 0, limit)
	for _, order := range matched {
		if len(items) >= limit {
			break
		}
		items = append(items, adminDirectOrdersItem(order))
	}
	resp := adminDirectOrdersResponse{
		GeneratedAt: now,
		Window:      window,
		Status:      statusFilter,
		Provider:    providerFilter,
		Limit:       limit,
		Total:       total,
		Matched:     len(matched),
		Counts:      counts,
		Orders:      items,
	}
	if !since.IsZero() {
		sinceUTC := since.UTC()
		resp.Since = &sinceUTC
	}
	writeJSON(w, http.StatusOK, resp)
}

type adminPurgeOrdersRequest struct {
	Statuses       []string `json:"statuses"`
	Provider       string   `json:"provider,omitempty"`
	OlderThanHours *float64 `json:"older_than_hours,omitempty"`
	DryRun         bool     `json:"dry_run,omitempty"`
}

type adminPurgeOrdersResponse struct {
	GeneratedAt time.Time      `json:"generated_at"`
	DryRun      bool           `json:"dry_run"`
	Statuses    []string       `json:"statuses"`
	Provider    string         `json:"provider,omitempty"`
	OlderThan   string         `json:"older_than_hours,omitempty"`
	Matched     int            `json:"matched"`
	Removed     int            `json:"removed"`
	IDs         []string       `json:"ids"`
	Remaining   map[string]int `json:"remaining_by_status"`
}

func purgeableOrderStatus(status string) bool {
	switch directswap.NormalizeStatus(status) {
	case directswap.StatusCompleted, directswap.StatusFailed, directswap.StatusExpired, directswap.StatusRefunded:
		return true
	default:
		return false
	}
}

func adminDirectOrdersPurgeHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeJSONError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}
	if !adminAuthConfigured() {
		writeJSONError(w, http.StatusForbidden, "admin API is disabled; set SWAP_ADMIN_TOKEN")
		return
	}
	if !isAdminRequest(r) {
		writeJSONError(w, http.StatusUnauthorized, "valid X-Admin-Token required")
		return
	}
	if directOrderStore == nil {
		writeJSONError(w, http.StatusServiceUnavailable, "direct order store is not configured")
		return
	}
	r.Body = http.MaxBytesReader(w, r.Body, 8<<10)
	var req adminPurgeOrdersRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSONError(w, http.StatusBadRequest, "invalid request body")
		return
	}
	if len(req.Statuses) == 0 {
		writeJSONError(w, http.StatusBadRequest, "statuses is required; only terminal statuses can be purged: expired, failed, refunded, completed")
		return
	}
	statuses := make([]string, 0, len(req.Statuses))
	statusSet := make(map[string]struct{}, len(req.Statuses))
	for _, raw := range req.Statuses {
		status := directswap.NormalizeStatus(raw)
		if status == "" {
			continue
		}
		if !purgeableOrderStatus(status) {
			writeJSONError(w, http.StatusBadRequest, fmt.Sprintf("status %q is not terminal; only expired, failed, refunded and completed orders can be purged", raw))
			return
		}
		if _, seen := statusSet[status]; seen {
			continue
		}
		statusSet[status] = struct{}{}
		statuses = append(statuses, status)
	}
	if len(statuses) == 0 {
		writeJSONError(w, http.StatusBadRequest, "statuses is required; only terminal statuses can be purged: expired, failed, refunded, completed")
		return
	}
	sort.Strings(statuses)
	olderThanHours := 0.0
	if req.OlderThanHours != nil {
		if *req.OlderThanHours < 0 {
			writeJSONError(w, http.StatusBadRequest, "older_than_hours must be zero or positive")
			return
		}
		olderThanHours = *req.OlderThanHours
	}
	provider := strings.ToLower(strings.TrimSpace(req.Provider))
	now := time.Now().UTC()
	cutoff := time.Time{}
	if olderThanHours > 0 {
		cutoff = now.Add(-time.Duration(olderThanHours * float64(time.Hour)))
	}
	match := func(order directswap.Order) bool {
		if _, ok := statusSet[directswap.NormalizeStatus(order.Status)]; !ok {
			return false
		}
		if provider != "" && !strings.EqualFold(strings.TrimSpace(order.Provider), provider) {
			return false
		}
		if !cutoff.IsZero() && order.CreatedAt.After(cutoff) {
			return false
		}
		return true
	}
	remaining := map[string]int{}
	matchedIDs := make([]string, 0)
	for _, order := range directOrderStore.All() {
		if match(order) {
			matchedIDs = append(matchedIDs, order.ID)
			continue
		}
		remaining[order.Status]++
	}
	resp := adminPurgeOrdersResponse{
		GeneratedAt: now,
		DryRun:      req.DryRun,
		Statuses:    statuses,
		Provider:    provider,
		Matched:     len(matchedIDs),
		IDs:         []string{},
		Remaining:   remaining,
	}
	if olderThanHours > 0 {
		resp.OlderThan = strconv.FormatFloat(olderThanHours, 'f', -1, 64)
	}
	if req.DryRun {
		resp.IDs = matchedIDs
		sort.Strings(resp.IDs)
		writeJSON(w, http.StatusOK, resp)
		return
	}
	removed, err := directOrderStore.DeleteMatching(match)
	if err != nil {
		writeJSONError(w, http.StatusInternalServerError, "failed to purge direct orders")
		return
	}
	sort.Strings(removed)
	resp.Removed = len(removed)
	resp.IDs = removed
	resp.Matched = len(removed)
	writeJSON(w, http.StatusOK, resp)
}
