package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/lfaoro/swap/internal/funnel"
	"github.com/lfaoro/swap/internal/quotehistory"
)

func TestClientEventsRecordFunnelIntent(t *testing.T) {
	events := withFunnelStore(t)

	post := func(body string) *httptest.ResponseRecorder {
		w := httptest.NewRecorder()
		clientEventsHandler(w, httptest.NewRequest(http.MethodPost, "/v1/events", strings.NewReader(body)))
		return w
	}

	if w := post(`{"event":"wallet_connect"}`); w.Code != http.StatusNoContent {
		t.Fatalf("wallet_connect status=%d body=%s", w.Code, w.Body.String())
	}
	if w := post(`{"event":"direct_open"}`); w.Code != http.StatusNoContent {
		t.Fatalf("direct_open status=%d body=%s", w.Code, w.Body.String())
	}
	if w := post(`{"event":"admin_delete_all"}`); w.Code != http.StatusBadRequest {
		t.Fatalf("unknown event status=%d want 400", w.Code)
	}
	if w := post(`not json`); w.Code != http.StatusBadRequest {
		t.Fatalf("invalid body status=%d want 400", w.Code)
	}
	w := httptest.NewRecorder()
	clientEventsHandler(w, httptest.NewRequest(http.MethodGet, "/v1/events", nil))
	if w.Code != http.StatusMethodNotAllowed {
		t.Fatalf("GET status=%d want 405", w.Code)
	}

	since := time.Now().UTC().Add(-time.Hour)
	if got := events.Count(funnel.StageIntent, funnel.SourceWallet, since); got != 1 {
		t.Fatalf("wallet intent events = %d want 1", got)
	}
	if got := events.Count(funnel.StageIntent, funnel.SourceDirect, since); got != 1 {
		t.Fatalf("direct intent events = %d want 1", got)
	}
}

func TestFunnelResponseConvertsFromIntentWhenRecorded(t *testing.T) {
	quotes := withQuoteHistoryStore(t)
	events := withFunnelStore(t)
	now := time.Now().UTC()

	recordFunnelSnapshot(t, quotes, quotehistory.SourceWallet, now.Add(-time.Minute))
	recordFunnelSnapshot(t, quotes, quotehistory.SourceWallet, now.Add(-2*time.Minute))
	if err := events.Record(funnel.StageIntent, funnel.SourceWallet); err != nil {
		t.Fatalf("record intent: %v", err)
	}
	if err := events.Record(funnel.StageBuild, funnel.SourceWallet); err != nil {
		t.Fatalf("record build: %v", err)
	}
	withTrackingRecords(t)

	resp := buildFunnelResponse(now, "24h", now.Add(-24*time.Hour))
	stages := map[string]funnelStage{}
	for _, stage := range resp.Stages {
		stages[stage.Stage] = stage
	}
	intent := stages["intent"]
	if intent.Wallet != 1 || intent.Direct != 0 || intent.Total != 1 || intent.ConversionPercent != "50.00" {
		t.Fatalf("intent stage = %+v", intent)
	}
	selected := stages["selected"]
	if selected.Total != 1 || selected.ConversionPercent != "100.00" {
		t.Fatalf("selected stage should convert from intent: %+v", selected)
	}
}

func TestFunnelHandlerIncludesIntentStageInPayload(t *testing.T) {
	withFunnelStore(t)
	withDirectOrderStore(t)
	withTrackingRecords(t)
	withQuoteHistoryStore(t)

	t.Setenv("SWAP_ADMIN_TOKEN", "funnel-intent-token")
	recordFunnelEvent(funnel.StageIntent, funnel.SourceDirect)

	req := httptest.NewRequest(http.MethodGet, "/v1/admin/funnel?window=24h", nil)
	req.Header.Set("X-Admin-Token", "funnel-intent-token")
	w := httptest.NewRecorder()
	funnelHandler(w, req)
	if w.Code != http.StatusOK {
		t.Fatalf("status=%d body=%s", w.Code, w.Body.String())
	}
	var resp funnelResponse
	if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
		t.Fatalf("decode: %v", err)
	}
	found := false
	for _, stage := range resp.Stages {
		if stage.Stage == "intent" {
			found = true
			if stage.Direct != 1 {
				t.Fatalf("intent stage = %+v want 1 direct", stage)
			}
		}
	}
	if !found {
		t.Fatalf("intent stage missing from %+v", resp.Stages)
	}
}
