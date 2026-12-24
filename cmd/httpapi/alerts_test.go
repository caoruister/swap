package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"

	"github.com/lfaoro/swap/internal/alerts"
)

func withAlertStore(t *testing.T) *alerts.Store {
	t.Helper()
	store, err := alerts.NewStore(alerts.Options{})
	if err != nil {
		t.Fatalf("new alert store: %v", err)
	}
	previous := alertStore
	alertStore = store
	t.Cleanup(func() { alertStore = previous })
	return store
}

func createAlertForTest(t *testing.T, body string) alerts.Alert {
	t.Helper()
	req := httptest.NewRequest(http.MethodPost, "/v1/alerts", strings.NewReader(body))
	w := httptest.NewRecorder()
	alertsHandler(w, req)
	if w.Code != http.StatusCreated {
		t.Fatalf("create alert status=%d body=%s", w.Code, w.Body.String())
	}
	var resp alertResponse
	if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
		t.Fatalf("decode alert: %v", err)
	}
	return resp.Alert
}

func TestAlertCreateValidation(t *testing.T) {
	withAlertStore(t)
	cases := []string{
		`{`,
		`{"from_chain_id":"unknown","from_token":"ETH","to_token":"USDC","amount":"1","conditions":{"min_amount_out":"1"}}`,
		`{"from_chain_id":"eip155:1","to_chain_id":"unknown","from_token":"ETH","to_token":"USDC","amount":"1","conditions":{"min_amount_out":"1"}}`,
		`{"from_chain_id":"eip155:1","from_token":"NOPE","to_token":"USDC","amount":"1","conditions":{"min_amount_out":"1"}}`,
		`{"from_chain_id":"eip155:1","from_token":"ETH","to_token":"ETH","amount":"1","conditions":{"min_amount_out":"1"}}`,
		`{"from_chain_id":"eip155:1","from_token":"ETH","to_token":"USDC","amount":"0","conditions":{"min_amount_out":"1"}}`,
		`{"from_chain_id":"eip155:1","from_token":"ETH","to_token":"USDC","amount":"1","strategy":"warp","conditions":{"min_amount_out":"1"}}`,
		`{"from_chain_id":"eip155:1","from_token":"ETH","to_token":"USDC","amount":"1","conditions":{}}`,
		`{"from_chain_id":"eip155:1","from_token":"ETH","to_token":"USDC","amount":"1","conditions":{"min_amount_out":"0"}}`,
		`{"from_chain_id":"eip155:1","from_token":"ETH","to_token":"USDC","amount":"1","conditions":{"max_fee_usd":"abc"}}`,
	}
	for _, body := range cases {
		req := httptest.NewRequest(http.MethodPost, "/v1/alerts", strings.NewReader(body))
		w := httptest.NewRecorder()
		alertsHandler(w, req)
		if w.Code != http.StatusBadRequest {
			t.Errorf("body=%s status=%d want 400 body=%s", body, w.Code, w.Body.String())
		}
	}
	w := httptest.NewRecorder()
	alertsHandler(w, httptest.NewRequest(http.MethodPut, "/v1/alerts", nil))
	if w.Code != http.StatusMethodNotAllowed {
		t.Fatalf("PUT status=%d want 405", w.Code)
	}
}

func TestAlertLifecycleCreateGetCheckRearmDelete(t *testing.T) {
	withAlertStore(t)
	withStubProvider(t, &apiStubProvider{
		quotes: []Quote{{
			Provider:   "paraswap",
			AmountFrom: "1000000000000000000",
			AmountTo:   "2000000000",
			Fixed:      "False",
			Eta:        1,
			Waste:      "0.13",
		}},
	})

	created := createAlertForTest(t, `{
		"from_chain_id":"ethereum",
		"to_chain_id":"eip155:1",
		"from_token":"ETH",
		"to_token":"USDC",
		"amount":"1",
		"strategy":"fastest",
		"conditions":{"min_amount_out":"1900","max_fee_usd":"1","max_eta_seconds":120}
	}`)
	if !strings.HasPrefix(created.ID, "alt-") {
		t.Fatalf("alert id = %q", created.ID)
	}
	if created.Status != alerts.StatusActive || created.FromChainID != "eip155:1" || created.ToChainID != "eip155:1" {
		t.Fatalf("created alert = %+v", created)
	}
	if created.FromToken.Symbol != "ETH" || created.ToToken.Symbol != "USDC" || created.ToToken.Decimals != 6 {
		t.Fatalf("created tokens = %+v / %+v", created.FromToken, created.ToToken)
	}
	if created.Amount != "1" || created.Strategy != "fastest" {
		t.Fatalf("created request = %+v", created)
	}

	// GET by id.
	w := httptest.NewRecorder()
	alertsHandler(w, httptest.NewRequest(http.MethodGet, "/v1/alerts?ids="+created.ID+",missing", nil))
	if w.Code != http.StatusOK {
		t.Fatalf("list status=%d body=%s", w.Code, w.Body.String())
	}
	var list alertListResponse
	if err := json.Unmarshal(w.Body.Bytes(), &list); err != nil {
		t.Fatalf("decode list: %v", err)
	}
	if len(list.Alerts) != 1 || list.Alerts[0].ID != created.ID {
		t.Fatalf("list alerts = %+v", list.Alerts)
	}

	// Check triggers the alert.
	checkReq := httptest.NewRequest(http.MethodPost, "/v1/alerts/check", strings.NewReader(`{"ids":["`+created.ID+`"]}`))
	checkReq.Header.Set("Content-Type", "application/json")
	checkW := httptest.NewRecorder()
	alertCheckHandler(checkW, checkReq)
	if checkW.Code != http.StatusOK {
		t.Fatalf("check status=%d body=%s", checkW.Code, checkW.Body.String())
	}
	var checked alertCheckResponse
	if err := json.Unmarshal(checkW.Body.Bytes(), &checked); err != nil {
		t.Fatalf("decode check: %v", err)
	}
	if checked.Checked != 1 || len(checked.Alerts) != 1 {
		t.Fatalf("checked = %+v", checked)
	}
	alert := checked.Alerts[0]
	if alert.Status != alerts.StatusTriggered || alert.TriggeredAt == nil {
		t.Fatalf("triggered alert = %+v", alert)
	}
	if len(alert.Notifications) != 1 || alert.LastQuote == nil {
		t.Fatalf("notifications = %+v / %+v", alert.Notifications, alert.LastQuote)
	}
	if alert.LastQuote.Provider != "paraswap" || alert.LastQuote.AmountOut != "2000" || alert.LastQuote.Rate != "2000" || alert.LastQuote.FeeUSD != "0.13" || alert.LastQuote.ETA != 60 {
		t.Fatalf("last quote = %+v", alert.LastQuote)
	}
	if alert.LastError != "" {
		t.Fatalf("last error = %q", alert.LastError)
	}

	// Rearm returns the alert to active.
	rearmReq := httptest.NewRequest(http.MethodPost, "/v1/alerts/rearm", strings.NewReader(`{"id":"`+created.ID+`"}`))
	rearmReq.Header.Set("Content-Type", "application/json")
	rearmW := httptest.NewRecorder()
	alertRearmHandler(rearmW, rearmReq)
	if rearmW.Code != http.StatusOK {
		t.Fatalf("rearm status=%d body=%s", rearmW.Code, rearmW.Body.String())
	}
	var rearmed alertResponse
	if err := json.Unmarshal(rearmW.Body.Bytes(), &rearmed); err != nil {
		t.Fatalf("decode rearm: %v", err)
	}
	if rearmed.Alert.Status != alerts.StatusActive || len(rearmed.Alert.Notifications) != 0 {
		t.Fatalf("rearmed alert = %+v", rearmed.Alert)
	}

	// DELETE removes the alert.
	delW := httptest.NewRecorder()
	alertsHandler(delW, httptest.NewRequest(http.MethodDelete, "/v1/alerts?id="+created.ID, nil))
	if delW.Code != http.StatusOK {
		t.Fatalf("delete status=%d body=%s", delW.Code, delW.Body.String())
	}
	w = httptest.NewRecorder()
	alertsHandler(w, httptest.NewRequest(http.MethodGet, "/v1/alerts?id="+created.ID, nil))
	var after alertListResponse
	if err := json.Unmarshal(w.Body.Bytes(), &after); err != nil {
		t.Fatalf("decode after: %v", err)
	}
	if len(after.Alerts) != 0 {
		t.Fatalf("deleted alert still listed: %+v", after.Alerts)
	}
}

func TestAlertCheckStaysActiveWhenConditionsUnmet(t *testing.T) {
	withAlertStore(t)
	withStubProvider(t, &apiStubProvider{
		quotes: []Quote{{
			Provider:   "paraswap",
			AmountFrom: "1000000000000000000",
			AmountTo:   "2000000000",
			Fixed:      "False",
			Eta:        1,
			Waste:      "0.13",
		}},
	})
	created := createAlertForTest(t, `{
		"from_chain_id":"eip155:1",
		"from_token":"ETH",
		"to_token":"USDC",
		"amount":"1",
		"conditions":{"min_amount_out":"3000"}
	}`)
	updated, checked := checkAlertsByIDs(httptest.NewRequest(http.MethodGet, "/", nil).Context(), []string{created.ID})
	if checked != 1 || len(updated) != 1 {
		t.Fatalf("checked=%d updated=%+v", checked, updated)
	}
	alert := updated[0]
	if alert.Status != alerts.StatusActive || alert.TriggeredAt != nil || len(alert.Notifications) != 0 {
		t.Fatalf("unmet alert should stay active: %+v", alert)
	}
	if !strings.Contains(alert.LastError, "below target 3000") {
		t.Fatalf("last error = %q", alert.LastError)
	}
	if alert.LastQuote == nil || alert.LastQuote.AmountOut != "2000" {
		t.Fatalf("last quote = %+v", alert.LastQuote)
	}
}

func TestAlertHandlerQueryAndBodyValidation(t *testing.T) {
	withAlertStore(t)
	withStubProvider(t, &apiStubProvider{})

	w := httptest.NewRecorder()
	alertsHandler(w, httptest.NewRequest(http.MethodGet, "/v1/alerts", nil))
	if w.Code != http.StatusBadRequest {
		t.Fatalf("GET without ids status=%d want 400", w.Code)
	}
	var tooManyIDs []string
	for i := 0; i < 25; i++ {
		tooManyIDs = append(tooManyIDs, "id-"+strconv.Itoa(i))
	}
	tooMany := strings.Join(tooManyIDs, ",")
	w = httptest.NewRecorder()
	alertsHandler(w, httptest.NewRequest(http.MethodGet, "/v1/alerts?ids="+tooMany, nil))
	if w.Code != http.StatusBadRequest {
		t.Fatalf("GET too many ids status=%d want 400", w.Code)
	}
	w = httptest.NewRecorder()
	alertsHandler(w, httptest.NewRequest(http.MethodDelete, "/v1/alerts?id=missing", nil))
	if w.Code != http.StatusNotFound {
		t.Fatalf("DELETE missing status=%d want 404", w.Code)
	}

	w = httptest.NewRecorder()
	alertCheckHandler(w, httptest.NewRequest(http.MethodGet, "/v1/alerts/check", nil))
	if w.Code != http.StatusMethodNotAllowed {
		t.Fatalf("GET check status=%d want 405", w.Code)
	}
	w = httptest.NewRecorder()
	alertCheckHandler(w, httptest.NewRequest(http.MethodPost, "/v1/alerts/check", strings.NewReader(`{}`)))
	if w.Code != http.StatusBadRequest {
		t.Fatalf("check without ids status=%d want 400", w.Code)
	}
	w = httptest.NewRecorder()
	alertRearmHandler(w, httptest.NewRequest(http.MethodPost, "/v1/alerts/rearm", strings.NewReader(`{"id":"missing"}`)))
	if w.Code != http.StatusNotFound {
		t.Fatalf("rearm missing status=%d want 404", w.Code)
	}
}

func TestAlertCheckGroupsIdenticalRequests(t *testing.T) {
	withAlertStore(t)
	withStubProvider(t, &apiStubProvider{
		quotes: []Quote{{
			Provider:   "paraswap",
			AmountFrom: "1000000000000000000",
			AmountTo:   "2000000000",
			Fixed:      "False",
			Eta:        1,
			Waste:      "0.13",
		}},
	})
	first := createAlertForTest(t, `{"from_chain_id":"eip155:1","from_token":"ETH","to_token":"USDC","amount":"1","conditions":{"min_amount_out":"1900"}}`)
	second := createAlertForTest(t, `{"from_chain_id":"eip155:1","from_token":"ETH","to_token":"USDC","amount":"1","conditions":{"min_amount_out":"2050"}}`)
	updated, checked := checkAlertsByIDs(httptest.NewRequest(http.MethodGet, "/", nil).Context(), []string{first.ID, second.ID})
	if checked != 2 || len(updated) != 2 {
		t.Fatalf("checked=%d updated=%+v", checked, updated)
	}
	if updated[0].Status != alerts.StatusTriggered {
		t.Fatalf("first alert should trigger: %+v", updated[0])
	}
	if updated[1].Status != alerts.StatusActive || updated[1].LastError == "" {
		t.Fatalf("second alert should stay active: %+v", updated[1])
	}
}

func TestDirectAlertCreateAndCheck(t *testing.T) {
	withAlertStore(t)
	provider := newDirectQuoteProvider("acme", "9842.16", 720)
	provider.quote.KycRating = "low"
	withDirectRegistry(t, provider)

	created := createAlertForTest(t, `{
		"from_chain_id":"bip122:000000000019d6689c085ae165831e93",
		"from_token":"BTC",
		"to_chain_id":"tron:728126428",
		"to_token":"USDT",
		"amount":"0.1",
		"source":"direct",
		"conditions":{"min_amount_out":"9000","max_eta_seconds":900}
	}`)
	if created.Source != alerts.SourceDirect {
		t.Fatalf("source = %q want direct", created.Source)
	}
	updated, checked := checkAlertsByIDs(httptest.NewRequest(http.MethodGet, "/", nil).Context(), []string{created.ID})
	if checked != 1 || len(updated) != 1 {
		t.Fatalf("checked=%d updated=%+v", checked, updated)
	}
	alert := updated[0]
	if alert.Status != alerts.StatusTriggered || alert.LastQuote == nil {
		t.Fatalf("direct alert should trigger: %+v", alert)
	}
	if alert.LastQuote.Source != alerts.SourceDirect || alert.LastQuote.Provider != "acme" || alert.LastQuote.AmountOut != "9842.16" {
		t.Fatalf("last quote = %+v", alert.LastQuote)
	}
	if alert.LastQuote.Fixed == nil || !*alert.LastQuote.Fixed || alert.LastQuote.KycRating != "low" {
		t.Fatalf("direct quote details = %+v", alert.LastQuote)
	}
	if len(alert.LastQuote.RiskFlags) == 0 {
		t.Fatalf("expected direct risk flags, got %+v", alert.LastQuote)
	}
}

func TestDirectAlertValidation(t *testing.T) {
	withAlertStore(t)
	withDirectRegistry(t, newDirectQuoteProvider("acme", "9842.16", 720))
	for _, body := range []string{
		`{"from_chain_id":"bip122:000000000019d6689c085ae165831e93","from_token":"BTC","to_chain_id":"tron:728126428","to_token":"USDT","amount":"0.1","source":"bridge","conditions":{"min_amount_out":"9000"}}`,
		`{"from_chain_id":"bip122:000000000019d6689c085ae165831e93","from_token":"BTC","to_chain_id":"tron:728126428","to_token":"USDT","amount":"0.1","source":"direct","conditions":{"max_fee_usd":"5"}}`,
	} {
		req := httptest.NewRequest(http.MethodPost, "/v1/alerts", strings.NewReader(body))
		w := httptest.NewRecorder()
		alertsHandler(w, req)
		if w.Code != http.StatusBadRequest {
			t.Fatalf("body=%s status=%d want 400 body=%s", body, w.Code, w.Body.String())
		}
	}
}
