package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/lfaoro/swap/internal/directswap"
	"github.com/lfaoro/swap/internal/funnel"
	"github.com/lfaoro/swap/internal/models"
	"github.com/lfaoro/swap/internal/quotehistory"
)

func withFunnelStore(t *testing.T) *funnel.Store {
	t.Helper()
	store, err := funnel.NewStore(funnel.Options{})
	if err != nil {
		t.Fatalf("new funnel store: %v", err)
	}
	previous := funnelStore
	funnelStore = store
	t.Cleanup(func() { funnelStore = previous })
	return store
}

func withDirectOrderStore(t *testing.T) *directswap.Store {
	t.Helper()
	store, err := directswap.NewStore(directswap.StoreOptions{})
	if err != nil {
		t.Fatalf("new direct order store: %v", err)
	}
	previous := directOrderStore
	directOrderStore = store
	t.Cleanup(func() { directOrderStore = previous })
	return store
}

func recordFunnelSnapshot(t *testing.T, store *quotehistory.Store, source string, at time.Time) {
	t.Helper()
	snapshot := quotehistory.Snapshot{
		RecordedAt:  at,
		Source:      source,
		FromChainID: "eip155:1",
		ToChainID:   "eip155:42161",
		AmountIn:    "1",
		Quotes:      []quotehistory.Observation{{Provider: "lifi", Executable: true, AmountOut: "100"}},
	}
	if err := store.Record(snapshot); err != nil {
		t.Fatalf("record snapshot: %v", err)
	}
}

func TestBuildFunnelResponseSummarizesStagesAndOutcomes(t *testing.T) {
	quotes := withQuoteHistoryStore(t)
	events := withFunnelStore(t)
	orders := withDirectOrderStore(t)
	now := time.Now().UTC()

	recordFunnelSnapshot(t, quotes, quotehistory.SourceWallet, now.Add(-time.Minute))
	recordFunnelSnapshot(t, quotes, quotehistory.SourceWallet, now.Add(-2*time.Minute))
	recordFunnelSnapshot(t, quotes, quotehistory.SourceWallet, now.Add(-48*time.Hour))
	recordFunnelSnapshot(t, quotes, quotehistory.SourceDirect, now.Add(-time.Minute))

	if err := events.Record(funnel.StageBuild, funnel.SourceWallet); err != nil {
		t.Fatalf("record build 1: %v", err)
	}
	if err := events.Record(funnel.StageBuild, funnel.SourceWallet); err != nil {
		t.Fatalf("record build 2: %v", err)
	}

	withTrackingRecords(t,
		models.SwapRecord{
			SwapStatusResponse: models.SwapStatusResponse{ID: "tr-done", Provider: "lifi", TxHash: "0x1", Status: models.SwapStatusDone},
			CreatedAt:          now.Add(-time.Minute),
		},
		models.SwapRecord{
			SwapStatusResponse: models.SwapStatusResponse{ID: "tr-pending", Provider: "relay", TxHash: "0x2", Status: models.SwapStatusPending},
			CreatedAt:          now.Add(-time.Minute),
		},
		models.SwapRecord{
			SwapStatusResponse: models.SwapStatusResponse{ID: "tr-old-failed", Provider: "lifi", TxHash: "0x3", Status: models.SwapStatusFailed},
			CreatedAt:          now.Add(-48 * time.Hour),
		},
	)

	statuses := []string{
		directswap.StatusAwaitingDeposit,
		directswap.StatusExpired,
		directswap.StatusConfirming,
		directswap.StatusCompleted,
		directswap.StatusFailed,
		directswap.StatusRefunded,
	}
	for i, status := range statuses {
		if _, err := orders.Create(directswap.Order{
			ID:        fmt.Sprintf("dso-%d", i),
			Provider:  "acme",
			Status:    status,
			CreatedAt: now.Add(-time.Minute),
		}); err != nil {
			t.Fatalf("create order %d: %v", i, err)
		}
	}
	if _, err := orders.Create(directswap.Order{
		ID:        "dso-old",
		Provider:  "acme",
		Status:    directswap.StatusCompleted,
		CreatedAt: now.Add(-48 * time.Hour),
	}); err != nil {
		t.Fatalf("create old order: %v", err)
	}

	resp := buildFunnelResponse(now, "24h", now.Add(-24*time.Hour))
	if resp.Window != "24h" || resp.Since == nil {
		t.Fatalf("resp window = %q since=%v", resp.Window, resp.Since)
	}
	if len(resp.Stages) != 5 {
		t.Fatalf("stages = %+v", resp.Stages)
	}
	wantStages := []funnelStage{
		{Stage: "quotes", Wallet: 2, Direct: 1, Total: 3},
		{Stage: "intent", Wallet: 0, Direct: 0, Total: 0, ConversionPercent: "0.00"},
		{Stage: "selected", Wallet: 2, Direct: 6, Total: 8, ConversionPercent: "266.67"},
		{Stage: "submitted", Wallet: 2, Direct: 4, Total: 6, ConversionPercent: "75.00"},
		{Stage: "settled", Wallet: 1, Direct: 1, Total: 2, ConversionPercent: "33.33"},
	}
	for i, want := range wantStages {
		got := resp.Stages[i]
		if got.Stage != want.Stage || got.Wallet != want.Wallet || got.Direct != want.Direct || got.Total != want.Total || got.ConversionPercent != want.ConversionPercent {
			t.Fatalf("stage %d = %+v want %+v", i, got, want)
		}
	}
	if resp.Wallet.Tracked != 2 || resp.Wallet.Done != 1 || resp.Wallet.Pending != 1 || resp.Wallet.Failed != 0 {
		t.Fatalf("wallet outcomes = %+v", resp.Wallet)
	}
	if resp.Direct.Orders != 6 || resp.Direct.AwaitingDeposit != 1 || resp.Direct.ExpiredUnpaid != 1 || resp.Direct.PaidInProgress != 1 || resp.Direct.Completed != 1 || resp.Direct.Failed != 1 || resp.Direct.Refunded != 1 {
		t.Fatalf("direct outcomes = %+v", resp.Direct)
	}

	all := buildFunnelResponse(now, "all", time.Time{})
	if all.Since != nil {
		t.Fatalf("all window since = %v want nil", all.Since)
	}
	if all.Stages[0].Total != 4 || all.Wallet.Tracked != 3 || all.Direct.Orders != 7 {
		t.Fatalf("all window stages = %+v wallet=%+v direct=%+v", all.Stages, all.Wallet, all.Direct)
	}
}

func TestFunnelHandlerAuthAndWindowValidation(t *testing.T) {
	withQuoteHistoryStore(t)
	withFunnelStore(t)
	withDirectOrderStore(t)
	withTrackingRecords(t)

	w := httptest.NewRecorder()
	funnelHandler(w, httptest.NewRequest(http.MethodPost, "/v1/admin/funnel", nil))
	if w.Code != http.StatusMethodNotAllowed {
		t.Fatalf("POST status=%d want 405", w.Code)
	}

	w = httptest.NewRecorder()
	funnelHandler(w, httptest.NewRequest(http.MethodGet, "/v1/admin/funnel", nil))
	if w.Code != http.StatusForbidden {
		t.Fatalf("disabled admin status=%d want 403", w.Code)
	}

	t.Setenv("SWAP_ADMIN_TOKEN", "funnel-admin-token")
	w = httptest.NewRecorder()
	funnelHandler(w, httptest.NewRequest(http.MethodGet, "/v1/admin/funnel", nil))
	if w.Code != http.StatusUnauthorized {
		t.Fatalf("missing token status=%d want 401", w.Code)
	}

	req := httptest.NewRequest(http.MethodGet, "/v1/admin/funnel?window=5m", nil)
	req.Header.Set("X-Admin-Token", "funnel-admin-token")
	w = httptest.NewRecorder()
	funnelHandler(w, req)
	if w.Code != http.StatusBadRequest {
		t.Fatalf("bad window status=%d want 400 body=%s", w.Code, w.Body.String())
	}

	req = httptest.NewRequest(http.MethodGet, "/v1/admin/funnel?window=24h", nil)
	req.Header.Set("X-Admin-Token", "funnel-admin-token")
	w = httptest.NewRecorder()
	funnelHandler(w, req)
	if w.Code != http.StatusOK {
		t.Fatalf("status=%d want 200 body=%s", w.Code, w.Body.String())
	}
	var resp funnelResponse
	if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if resp.Window != "24h" || len(resp.Stages) != 5 {
		t.Fatalf("resp = %+v", resp)
	}
}
