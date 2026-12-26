package main

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/lfaoro/swap/internal/directswap"
	"github.com/lfaoro/swap/internal/models"
)

func adminDirectOrdersRequest(t *testing.T, method, target string, body any) *http.Request {
	t.Helper()
	t.Setenv("SWAP_ADMIN_TOKEN", "test-admin-token")
	var reader *bytes.Reader
	if body != nil {
		encoded, err := json.Marshal(body)
		if err != nil {
			t.Fatalf("encode body: %v", err)
		}
		reader = bytes.NewReader(encoded)
	} else {
		reader = bytes.NewReader(nil)
	}
	req := httptest.NewRequest(method, target, reader)
	req.Header.Set("X-Admin-Token", "test-admin-token")
	return req
}

func TestAdminDirectOrdersListFiltersAndSanitizes(t *testing.T) {
	orders := withDirectOrderStore(t)
	now := time.Now().UTC()
	seeds := []directswap.Order{
		{
			ID:        "dso-recent-expired",
			Provider:  "changenow",
			Status:    directswap.StatusExpired,
			CreatedAt: now.Add(-time.Hour),
			Recipient: "TRecipientAddressShouldNotLeak",
			RefundTo:  "bc1qrefundshouldnotleak",
			Deposit:   directswap.DepositInstructions{Address: "bc1qdepositshouldnotleak"},
			FromToken: models.TokenRef{Symbol: "BTC"},
			ToToken:   models.TokenRef{Symbol: "USDT"},
		},
		{
			ID:        "dso-recent-completed",
			Provider:  "changenow",
			Status:    directswap.StatusCompleted,
			CreatedAt: now.Add(-2 * time.Hour),
			FromToken: models.TokenRef{Symbol: "BTC"},
			ToToken:   models.TokenRef{Symbol: "USDT"},
		},
		{
			ID:        "dso-old-expired",
			Provider:  "changenow",
			Status:    directswap.StatusExpired,
			CreatedAt: now.Add(-72 * time.Hour),
			FromToken: models.TokenRef{Symbol: "ETH"},
			ToToken:   models.TokenRef{Symbol: "BTC"},
		},
		{
			ID:        "dso-recent-sideshift",
			Provider:  "sideshift",
			Status:    directswap.StatusAwaitingDeposit,
			CreatedAt: now.Add(-30 * time.Minute),
			FromToken: models.TokenRef{Symbol: "BTC"},
			ToToken:   models.TokenRef{Symbol: "USDT"},
		},
	}
	for _, seed := range seeds {
		if _, err := orders.Create(seed); err != nil {
			t.Fatalf("create order %s: %v", seed.ID, err)
		}
	}

	w := httptest.NewRecorder()
	adminDirectOrdersHandler(w, adminDirectOrdersRequest(t, http.MethodGet, "/v1/admin/direct/orders?window=24h&status=expired", nil))
	if w.Code != http.StatusOK {
		t.Fatalf("list status = %d body=%s", w.Code, w.Body.String())
	}
	body := w.Body.String()
	for _, secret := range []string{"TRecipientAddressShouldNotLeak", "bc1qrefundshouldnotleak", "bc1qdepositshouldnotleak"} {
		if strings.Contains(body, secret) {
			t.Fatalf("list response leaked %q: %s", secret, body)
		}
	}
	var resp adminDirectOrdersResponse
	if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if resp.Window != "24h" || resp.Total != 3 || resp.Matched != 1 || len(resp.Orders) != 1 {
		t.Fatalf("resp = %+v", resp)
	}
	if resp.Orders[0].ID != "dso-recent-expired" || resp.Orders[0].FromToken != "BTC" || resp.Orders[0].ToToken != "USDT" {
		t.Fatalf("order item = %+v", resp.Orders[0])
	}
	if resp.Counts[directswap.StatusExpired] != 1 || resp.Counts[directswap.StatusCompleted] != 1 || resp.Counts[directswap.StatusAwaitingDeposit] != 1 {
		t.Fatalf("counts = %+v", resp.Counts)
	}

	w = httptest.NewRecorder()
	adminDirectOrdersHandler(w, adminDirectOrdersRequest(t, http.MethodGet, "/v1/admin/direct/orders?window=all&provider=changenow&limit=1", nil))
	if w.Code != http.StatusOK {
		t.Fatalf("list status = %d", w.Code)
	}
	var limited adminDirectOrdersResponse
	if err := json.Unmarshal(w.Body.Bytes(), &limited); err != nil {
		t.Fatalf("decode limited: %v", err)
	}
	if limited.Total != 4 || limited.Matched != 3 || len(limited.Orders) != 1 {
		t.Fatalf("limited = %+v", limited)
	}
	if limited.Orders[0].ID != "dso-recent-expired" {
		t.Fatalf("expected newest order first, got %+v", limited.Orders[0].ID)
	}

	w = httptest.NewRecorder()
	adminDirectOrdersHandler(w, adminDirectOrdersRequest(t, http.MethodGet, "/v1/admin/direct/orders?window=2h", nil))
	if w.Code != http.StatusBadRequest {
		t.Fatalf("invalid window status = %d", w.Code)
	}
	w = httptest.NewRecorder()
	adminDirectOrdersHandler(w, adminDirectOrdersRequest(t, http.MethodGet, "/v1/admin/direct/orders?limit=500", nil))
	if w.Code != http.StatusBadRequest {
		t.Fatalf("invalid limit status = %d", w.Code)
	}
	w = httptest.NewRecorder()
	adminDirectOrdersHandler(w, httptest.NewRequest(http.MethodGet, "/v1/admin/direct/orders", nil))
	if w.Code != http.StatusUnauthorized {
		t.Fatalf("missing token status = %d", w.Code)
	}
}

func TestAdminDirectOrdersPurgeValidatesAndRemoves(t *testing.T) {
	orders := withDirectOrderStore(t)
	now := time.Now().UTC()
	for i, seed := range []directswap.Order{
		{ID: "dso-expired-1", Provider: "changenow", Status: directswap.StatusExpired, CreatedAt: now.Add(-48 * time.Hour)},
		{ID: "dso-expired-2", Provider: "changenow", Status: directswap.StatusExpired, CreatedAt: now.Add(-10 * time.Minute)},
		{ID: "dso-sideshift-expired", Provider: "sideshift", Status: directswap.StatusExpired, CreatedAt: now.Add(-48 * time.Hour)},
		{ID: "dso-completed", Provider: "changenow", Status: directswap.StatusCompleted, CreatedAt: now.Add(-48 * time.Hour)},
		{ID: "dso-awaiting", Provider: "changenow", Status: directswap.StatusAwaitingDeposit, CreatedAt: now.Add(-48 * time.Hour)},
	} {
		if _, err := orders.Create(seed); err != nil {
			t.Fatalf("create order %d: %v", i, err)
		}
	}

	// Non-terminal statuses and empty selections are rejected.
	for _, body := range []map[string]any{
		{},
		{"statuses": []string{"awaiting_deposit"}},
		{"statuses": []string{"completed", "confirming"}},
		{"statuses": []string{"expired"}, "older_than_hours": -1},
	} {
		w := httptest.NewRecorder()
		adminDirectOrdersPurgeHandler(w, adminDirectOrdersRequest(t, http.MethodPost, "/v1/admin/direct/orders/purge", body))
		if w.Code != http.StatusBadRequest {
			t.Fatalf("purge %v status = %d body=%s", body, w.Code, w.Body.String())
		}
	}
	if got := len(orders.All()); got != 5 {
		t.Fatalf("orders after rejected purges = %d, want 5", got)
	}

	// Dry run reports matches without deleting.
	w := httptest.NewRecorder()
	adminDirectOrdersPurgeHandler(w, adminDirectOrdersRequest(t, http.MethodPost, "/v1/admin/direct/orders/purge", map[string]any{
		"statuses":         []string{"expired"},
		"provider":         "changenow",
		"older_than_hours": 24,
		"dry_run":          true,
	}))
	if w.Code != http.StatusOK {
		t.Fatalf("dry run status = %d body=%s", w.Code, w.Body.String())
	}
	var dry adminPurgeOrdersResponse
	if err := json.Unmarshal(w.Body.Bytes(), &dry); err != nil {
		t.Fatalf("decode dry run: %v", err)
	}
	if !dry.DryRun || dry.Matched != 1 || dry.Removed != 0 || len(dry.IDs) != 1 || dry.IDs[0] != "dso-expired-1" {
		t.Fatalf("dry run = %+v", dry)
	}
	if got := len(orders.All()); got != 5 {
		t.Fatalf("orders after dry run = %d, want 5", got)
	}

	// Real purge removes only the matching expired ChangeNOW order older than 24h.
	w = httptest.NewRecorder()
	adminDirectOrdersPurgeHandler(w, adminDirectOrdersRequest(t, http.MethodPost, "/v1/admin/direct/orders/purge", map[string]any{
		"statuses":         []string{"expired"},
		"provider":         "changenow",
		"older_than_hours": 24,
	}))
	if w.Code != http.StatusOK {
		t.Fatalf("purge status = %d body=%s", w.Code, w.Body.String())
	}
	var purged adminPurgeOrdersResponse
	if err := json.Unmarshal(w.Body.Bytes(), &purged); err != nil {
		t.Fatalf("decode purge: %v", err)
	}
	if purged.Removed != 1 || purged.Matched != 1 || len(purged.IDs) != 1 || purged.IDs[0] != "dso-expired-1" {
		t.Fatalf("purge = %+v", purged)
	}
	remaining := map[string]bool{}
	for _, order := range orders.All() {
		remaining[order.ID] = true
	}
	if remaining["dso-expired-1"] {
		t.Fatal("dso-expired-1 should have been removed")
	}
	for _, id := range []string{"dso-expired-2", "dso-sideshift-expired", "dso-completed", "dso-awaiting"} {
		if !remaining[id] {
			t.Fatalf("%s should remain (remaining=%v)", id, remaining)
		}
	}
	if purged.Remaining[directswap.StatusExpired] != 2 || purged.Remaining[directswap.StatusCompleted] != 1 || purged.Remaining[directswap.StatusAwaitingDeposit] != 1 {
		t.Fatalf("remaining counts = %+v", purged.Remaining)
	}

	w = httptest.NewRecorder()
	adminDirectOrdersPurgeHandler(w, httptest.NewRequest(http.MethodPost, "/v1/admin/direct/orders/purge", bytes.NewReader([]byte(`{"statuses":["expired"]}`))))
	if w.Code != http.StatusUnauthorized {
		t.Fatalf("missing token status = %d body=%s", w.Code, w.Body.String())
	}
}
