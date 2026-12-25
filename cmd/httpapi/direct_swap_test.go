package main

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/lfaoro/swap/internal/directswap"
	"github.com/lfaoro/swap/internal/quotehistory"
)

const (
	testTronRecipient = "T9yD14Nj9j7xAB4dbGeiX9h8unkKHxuWwb"
	testBTCRefund     = "bc1qw508d6qejxtdg4y5r3zarvary0c5xw7kv8f3t4"
)

type stubDirectProvider struct {
	name      string
	mu        sync.Mutex
	quote     directswap.ProviderQuote
	quoteErr  error
	order     directswap.ProviderOrder
	orderErr  error
	status    directswap.ProviderOrder
	statusErr error
	quoteReqs []directswap.QuoteRequest
	orderReqs []directswap.ProviderOrderRequest
	statusIDs []string
}

func (s *stubDirectProvider) Name() string { return s.name }

func (s *stubDirectProvider) Quote(_ context.Context, req directswap.QuoteRequest) (directswap.ProviderQuote, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.quoteReqs = append(s.quoteReqs, req)
	return s.quote, s.quoteErr
}

func (s *stubDirectProvider) CreateOrder(_ context.Context, req directswap.ProviderOrderRequest) (directswap.ProviderOrder, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.orderReqs = append(s.orderReqs, req)
	return s.order, s.orderErr
}

func (s *stubDirectProvider) OrderStatus(_ context.Context, providerOrderID string) (directswap.ProviderOrder, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.statusIDs = append(s.statusIDs, providerOrderID)
	return s.status, s.statusErr
}

func withDirectRegistry(t *testing.T, providers ...directswap.Provider) *directswap.Store {
	t.Helper()
	oldRegistry := directSwapRegistry
	oldStore := directOrderStore
	directSwapRegistry = directswap.NewRegistry(providers...)
	store, err := directswap.NewStore(directswap.StoreOptions{})
	if err != nil {
		t.Fatalf("NewStore: %v", err)
	}
	directOrderStore = store
	t.Cleanup(func() {
		directSwapRegistry = oldRegistry
		directOrderStore = oldStore
	})
	return store
}

func newDirectQuoteProvider(name, amountOut string, eta int) *stubDirectProvider {
	return &stubDirectProvider{
		name: name,
		quote: directswap.ProviderQuote{
			QuoteID:      "q-" + name,
			AmountOut:    amountOut,
			AmountOutUSD: amountOut,
			MinAmount:    "0.01",
			MaxAmount:    "5",
			ETA:          eta,
			Fixed:        true,
		},
		order: directswap.ProviderOrder{
			ProviderOrderID:     "po-" + name,
			Status:              "awaiting_deposit",
			DepositAddress:      "bc1qdeposit" + name,
			DepositMemo:         "memo-" + name,
			DepositMemoRequired: true,
			AmountIn:            "0.1",
			AmountOut:           amountOut,
			AmountOutUSD:        amountOut,
			ETA:                 eta,
		},
	}
}

func directQuoteBody(extra string) string {
	body := `{"from_chain_id":"bip122:000000000019d6689c085ae165831e93","from_token":"BTC","to_chain_id":"tron:728126428","to_token":"USDT","amount":"0.1","recipient":"` + testTronRecipient + `"`
	if extra != "" {
		body += "," + extra
	}
	return body + "}"
}

func TestDirectProvidersHandler(t *testing.T) {
	withDirectRegistry(t, newDirectQuoteProvider("acme", "9842.16", 720))

	req := httptest.NewRequest(http.MethodGet, "/v1/direct/providers", nil)
	w := httptest.NewRecorder()
	directProvidersHandler(w, req)
	if w.Code != http.StatusOK {
		t.Fatalf("status=%d body=%s", w.Code, w.Body.String())
	}
	var resp directProvidersResponse
	if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if len(resp.Providers) != 1 {
		t.Fatalf("providers = %+v", resp.Providers)
	}
	info := resp.Providers[0]
	if info.Name != "acme" || info.Status != "active" || !info.Custodial || !info.DirectTransfer {
		t.Fatalf("provider info = %+v", info)
	}
	if len(resp.Disclosures) == 0 {
		t.Fatal("expected disclosures")
	}

	oldBlocklist := providerBlocklist
	providerBlocklist = map[string]struct{}{"acme": {}}
	t.Cleanup(func() { providerBlocklist = oldBlocklist })
	w = httptest.NewRecorder()
	directProvidersHandler(w, httptest.NewRequest(http.MethodGet, "/v1/direct/providers", nil))
	if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if resp.Providers[0].Status != "disabled" {
		t.Fatalf("blocklisted provider status = %q", resp.Providers[0].Status)
	}

	w = httptest.NewRecorder()
	directProvidersHandler(w, httptest.NewRequest(http.MethodPost, "/v1/direct/providers", nil))
	if w.Code != http.StatusMethodNotAllowed {
		t.Fatalf("POST status = %d want 405", w.Code)
	}
}

func TestDirectQuotesHandlerValidation(t *testing.T) {
	withDirectRegistry(t, newDirectQuoteProvider("acme", "9842.16", 720))

	cases := []struct {
		name   string
		method string
		body   string
		want   int
	}{
		{name: "method", method: http.MethodGet, body: "", want: http.StatusMethodNotAllowed},
		{name: "invalid json", method: http.MethodPost, body: "{", want: http.StatusBadRequest},
		{name: "missing chain", method: http.MethodPost, body: `{"from_token":"BTC","to_token":"USDT","amount":"0.1"}`, want: http.StatusBadRequest},
		{name: "unknown chain", method: http.MethodPost, body: `{"from_chain_id":"mars","from_token":"BTC","to_token":"USDT","amount":"0.1"}`, want: http.StatusBadRequest},
		{name: "unknown from token", method: http.MethodPost, body: `{"from_chain_id":"bip122:000000000019d6689c085ae165831e93","from_token":"NOPE","to_token":"USDT","amount":"0.1"}`, want: http.StatusBadRequest},
		{name: "unknown to token", method: http.MethodPost, body: `{"from_chain_id":"bip122:000000000019d6689c085ae165831e93","from_token":"BTC","to_chain_id":"tron:728126428","to_token":"NOPE","amount":"0.1"}`, want: http.StatusBadRequest},
		{name: "same token", method: http.MethodPost, body: `{"from_chain_id":"bip122:000000000019d6689c085ae165831e93","from_token":"BTC","to_token":"BTC","amount":"1"}`, want: http.StatusBadRequest},
		{name: "bad amount", method: http.MethodPost, body: `{"from_chain_id":"bip122:000000000019d6689c085ae165831e93","from_token":"BTC","to_chain_id":"tron:728126428","to_token":"USDT","amount":"abc"}`, want: http.StatusBadRequest},
		{name: "invalid recipient", method: http.MethodPost, body: `{"from_chain_id":"bip122:000000000019d6689c085ae165831e93","from_token":"BTC","to_chain_id":"tron:728126428","to_token":"USDT","amount":"0.1","recipient":"nope"}`, want: http.StatusBadRequest},
		{name: "invalid refund", method: http.MethodPost, body: `{"from_chain_id":"bip122:000000000019d6689c085ae165831e93","from_token":"BTC","to_chain_id":"tron:728126428","to_token":"USDT","amount":"0.1","refund_to":"x"}`, want: http.StatusBadRequest},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			req := httptest.NewRequest(tc.method, "/v1/direct/quotes", strings.NewReader(tc.body))
			req.Header.Set("Content-Type", "application/json")
			w := httptest.NewRecorder()
			directQuotesHandler(w, req)
			if w.Code != tc.want {
				t.Fatalf("status=%d want %d body=%s", w.Code, tc.want, w.Body.String())
			}
		})
	}
}

func TestDirectQuotesHandlerComparesProviders(t *testing.T) {
	slow := newDirectQuoteProvider("slow", "9800", 900)
	best := newDirectQuoteProvider("best", "9842.16", 720)
	withDirectRegistry(t, slow, best)

	req := httptest.NewRequest(http.MethodPost, "/v1/direct/quotes", strings.NewReader(directQuoteBody(`"refund_to":"`+testBTCRefund+`"`)))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	directQuotesHandler(w, req)
	if w.Code != http.StatusOK {
		t.Fatalf("status=%d body=%s", w.Code, w.Body.String())
	}
	if id := w.Header().Get("X-Request-Id"); !strings.HasPrefix(id, "RQ-") {
		t.Fatalf("X-Request-Id = %q", id)
	}
	var resp directQuotesResponse
	if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if resp.FromChainID != "bip122:000000000019d6689c085ae165831e93" || resp.ToChainID != "tron:728126428" {
		t.Fatalf("response context = %+v", resp)
	}
	if resp.FromToken.Symbol != "BTC" || resp.ToToken.Symbol != "USDT" || resp.Amount != "0.1" {
		t.Fatalf("response tokens = %+v", resp)
	}
	if len(resp.Quotes) != 2 || resp.Quotes[0].Provider != "best" || resp.Quotes[1].Provider != "slow" {
		t.Fatalf("quotes = %+v", resp.Quotes)
	}
	if resp.BestProvider != "best" || resp.Quotes[0].AmountOut != "9842.16" {
		t.Fatalf("best = %q / %+v", resp.BestProvider, resp.Quotes[0])
	}
	if !resp.Quotes[0].Custodial || len(resp.Disclosures) == 0 {
		t.Fatalf("disclosures/custody = %+v", resp)
	}
	slow.mu.Lock()
	defer slow.mu.Unlock()
	if len(slow.quoteReqs) != 1 || slow.quoteReqs[0].FromSymbol != "BTC" || slow.quoteReqs[0].ToNetwork != "tron" || slow.quoteReqs[0].RefundTo != testBTCRefund {
		t.Fatalf("provider quote request = %+v", slow.quoteReqs)
	}
}

func TestDirectQuotesHandlerRecordsSanitizedHistory(t *testing.T) {
	store := withQuoteHistoryStore(t)
	slow := newDirectQuoteProvider("slow", "9800", 900)
	best := newDirectQuoteProvider("best", "9842.16", 720)
	withDirectRegistry(t, slow, best)

	req := httptest.NewRequest(http.MethodPost, "/v1/direct/quotes", strings.NewReader(directQuoteBody(`"refund_to":"`+testBTCRefund+`"`)))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	directQuotesHandler(w, req)
	if w.Code != http.StatusOK {
		t.Fatalf("status=%d body=%s", w.Code, w.Body.String())
	}

	snapshots := store.List(quotehistory.Filter{Source: quotehistory.SourceDirect}, 10)
	if len(snapshots) != 1 {
		t.Fatalf("direct snapshots=%d want 1", len(snapshots))
	}
	snapshot := snapshots[0]
	if snapshot.Source != quotehistory.SourceDirect || !strings.HasPrefix(snapshot.ID, "DS-") {
		t.Fatalf("snapshot source/id = %q / %q", snapshot.Source, snapshot.ID)
	}
	if snapshot.BestProvider != "best" || snapshot.BestAmountOut != "9842.16" || len(snapshot.Quotes) != 2 {
		t.Fatalf("snapshot = %+v", snapshot)
	}
	if snapshot.FromChainID != "bip122:000000000019d6689c085ae165831e93" || snapshot.ToChainID != "tron:728126428" || snapshot.AmountIn != "0.1" {
		t.Fatalf("snapshot context = %+v", snapshot)
	}
	if walletSnapshots := store.List(quotehistory.Filter{Source: quotehistory.SourceWallet}, 10); len(walletSnapshots) != 0 {
		t.Fatalf("direct snapshot should not appear in wallet source: %+v", walletSnapshots)
	}
	encoded, err := json.Marshal(snapshot)
	if err != nil {
		t.Fatalf("marshal snapshot: %v", err)
	}
	if strings.Contains(string(encoded), testTronRecipient) || strings.Contains(string(encoded), testBTCRefund) {
		t.Fatalf("direct snapshot leaked recipient/refund address: %s", encoded)
	}
}

func TestDirectQuotesHandlerWithoutProviders(t *testing.T) {
	withDirectRegistry(t)

	req := httptest.NewRequest(http.MethodPost, "/v1/direct/quotes", strings.NewReader(directQuoteBody("")))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	directQuotesHandler(w, req)
	if w.Code != http.StatusOK {
		t.Fatalf("status=%d body=%s", w.Code, w.Body.String())
	}
	var resp directQuotesResponse
	if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if len(resp.Quotes) != 0 || resp.BestProvider != "" {
		t.Fatalf("quotes = %+v", resp.Quotes)
	}
	if len(resp.Warnings) == 0 || !strings.Contains(strings.Join(resp.Warnings, " "), "no direct transfer providers are configured") {
		t.Fatalf("warnings = %v", resp.Warnings)
	}
}

func TestDirectOrderCreateAndStatusLifecycle(t *testing.T) {
	provider := newDirectQuoteProvider("acme", "9842.16", 720)
	provider.status = directswap.ProviderOrder{
		ProviderOrderID: "po-acme",
		Status:          "completed",
		PayoutTXHash:    "0xpayout",
		AmountOut:       "9842.5",
		AmountOutUSD:    "9842.5",
	}
	store := withDirectRegistry(t, provider)

	req := httptest.NewRequest(http.MethodPost, "/v1/direct/orders", strings.NewReader(directQuoteBody(`"refund_to":"`+testBTCRefund+`"`)))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	directOrdersHandler(w, req)
	if w.Code != http.StatusCreated {
		t.Fatalf("status=%d body=%s", w.Code, w.Body.String())
	}
	var resp directOrderResponse
	if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
		t.Fatalf("decode: %v", err)
	}
	order := resp.Order
	if !strings.HasPrefix(order.ID, "dso-") || order.Status != directswap.StatusAwaitingDeposit {
		t.Fatalf("order = %+v", order)
	}
	if order.Provider != "acme" || order.ProviderOrderID != "po-acme" || order.QuotedAmountOut != "9842.16" {
		t.Fatalf("order provider = %+v", order)
	}
	if order.Deposit.Address != "bc1qdepositacme" || order.Deposit.Memo != "memo-acme" || !order.Deposit.MemoRequired || order.Deposit.Amount != "0.1" || order.Deposit.Asset != "BTC" || order.Deposit.Network != "Bitcoin" {
		t.Fatalf("deposit = %+v", order.Deposit)
	}
	if order.Recipient != testTronRecipient || order.RefundTo != testBTCRefund || !order.Custodial {
		t.Fatalf("order addresses/custody = %+v", order)
	}
	if len(resp.Disclosures) == 0 {
		t.Fatal("expected disclosures")
	}
	stored, ok := store.Get(order.ID)
	if !ok || stored.Status != directswap.StatusAwaitingDeposit {
		t.Fatalf("stored order = %+v (ok=%v)", stored, ok)
	}
	provider.mu.Lock()
	if len(provider.orderReqs) != 1 || provider.orderReqs[0].QuoteID != "q-acme" || provider.orderReqs[0].Recipient != testTronRecipient {
		t.Fatalf("provider order request = %+v", provider.orderReqs)
	}
	provider.mu.Unlock()

	// Status refresh completes the order.
	w = httptest.NewRecorder()
	directOrdersHandler(w, httptest.NewRequest(http.MethodGet, "/v1/direct/orders?id="+order.ID, nil))
	if w.Code != http.StatusOK {
		t.Fatalf("GET status=%d body=%s", w.Code, w.Body.String())
	}
	if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
		t.Fatalf("decode GET: %v", err)
	}
	if resp.Order.Status != directswap.StatusCompleted || resp.Order.PayoutTXHash != "0xpayout" || resp.Order.AmountOut != "9842.5" {
		t.Fatalf("refreshed order = %+v", resp.Order)
	}
	if resp.Order.LastCheckedAt == nil {
		t.Fatal("expected last_checked_at")
	}
	updated, _ := store.Get(order.ID)
	if updated.Status != directswap.StatusCompleted {
		t.Fatalf("stored status = %q", updated.Status)
	}
	provider.mu.Lock()
	if len(provider.statusIDs) != 1 || provider.statusIDs[0] != "po-acme" {
		t.Fatalf("status ids = %v", provider.statusIDs)
	}
	provider.mu.Unlock()

	// Terminal orders do not re-poll the provider.
	w = httptest.NewRecorder()
	directOrdersHandler(w, httptest.NewRequest(http.MethodGet, "/v1/direct/orders?id="+order.ID, nil))
	if w.Code != http.StatusOK {
		t.Fatalf("GET completed status=%d", w.Code)
	}
	provider.mu.Lock()
	if len(provider.statusIDs) != 1 {
		t.Fatalf("terminal order should not refresh, status calls = %v", provider.statusIDs)
	}
	provider.mu.Unlock()

	// Validation and not-found cases.
	for _, tc := range []struct {
		name   string
		method string
		target string
		want   int
	}{
		{name: "missing id", method: http.MethodGet, target: "/v1/direct/orders", want: http.StatusBadRequest},
		{name: "unknown id", method: http.MethodGet, target: "/v1/direct/orders?id=dso-nope", want: http.StatusNotFound},
		{name: "method", method: http.MethodDelete, target: "/v1/direct/orders?id=" + order.ID, want: http.StatusMethodNotAllowed},
	} {
		t.Run(tc.name, func(t *testing.T) {
			w := httptest.NewRecorder()
			directOrdersHandler(w, httptest.NewRequest(tc.method, tc.target, nil))
			if w.Code != tc.want {
				t.Fatalf("status=%d want %d body=%s", w.Code, tc.want, w.Body.String())
			}
		})
	}
}

func TestDirectOrderCreateIdempotency(t *testing.T) {
	provider := newDirectQuoteProvider("acme", "9842.16", 720)
	store := withDirectRegistry(t, provider)

	post := func(body string, headers map[string]string) *httptest.ResponseRecorder {
		req := httptest.NewRequest(http.MethodPost, "/v1/direct/orders", strings.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
		for k, v := range headers {
			req.Header.Set(k, v)
		}
		w := httptest.NewRecorder()
		directOrdersHandler(w, req)
		return w
	}

	body := directQuoteBody(`"provider":"acme","idempotency_key":"order-key-1"`)
	first := post(body, nil)
	if first.Code != http.StatusCreated {
		t.Fatalf("first create status=%d body=%s", first.Code, first.Body.String())
	}
	var firstResp directOrderResponse
	if err := json.Unmarshal(first.Body.Bytes(), &firstResp); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if firstResp.Order.IdempotencyKey != "order-key-1" || firstResp.Replayed {
		t.Fatalf("first response = %+v", firstResp)
	}
	if stored, ok := store.Get(firstResp.Order.ID); !ok || stored.IdempotencyKey != "order-key-1" {
		t.Fatalf("stored order = %+v (ok=%v)", stored, ok)
	}

	// Same key and same payload replays the existing order instead of creating
	// a second provider deposit order.
	replay := post(body, nil)
	if replay.Code != http.StatusOK {
		t.Fatalf("replay status=%d body=%s", replay.Code, replay.Body.String())
	}
	var replayResp directOrderResponse
	if err := json.Unmarshal(replay.Body.Bytes(), &replayResp); err != nil {
		t.Fatalf("decode replay: %v", err)
	}
	if !replayResp.Replayed || replayResp.Order.ID != firstResp.Order.ID {
		t.Fatalf("replay response = %+v", replayResp)
	}
	// The header form selects the same idempotency key as the body field.
	headerReplay := post(directQuoteBody(`"provider":"acme"`), map[string]string{"Idempotency-Key": "order-key-1"})
	if headerReplay.Code != http.StatusOK {
		t.Fatalf("header replay status=%d body=%s", headerReplay.Code, headerReplay.Body.String())
	}
	provider.mu.Lock()
	if len(provider.orderReqs) != 1 {
		t.Fatalf("provider order calls = %d, want 1", len(provider.orderReqs))
	}
	provider.mu.Unlock()

	// Same key with a different amount is a conflict, not a silent replay.
	conflict := post(directQuoteBody(`"provider":"acme","amount":"0.2","idempotency_key":"order-key-1"`), nil)
	if conflict.Code != http.StatusConflict {
		t.Fatalf("conflict status=%d body=%s", conflict.Code, conflict.Body.String())
	}
	if len(store.All()) != 1 {
		t.Fatalf("orders stored = %d, want 1", len(store.All()))
	}

	// A new key creates a second order.
	second := post(directQuoteBody(`"provider":"acme","idempotency_key":"order-key-2"`), nil)
	if second.Code != http.StatusCreated {
		t.Fatalf("second key status=%d body=%s", second.Code, second.Body.String())
	}
	// Invalid keys are rejected.
	invalid := post(directQuoteBody(`"provider":"acme","idempotency_key":"bad key!"`), nil)
	if invalid.Code != http.StatusBadRequest {
		t.Fatalf("invalid key status=%d body=%s", invalid.Code, invalid.Body.String())
	}
	// Requests without a key keep the old behaviour.
	noKey := post(directQuoteBody(`"provider":"acme"`), nil)
	if noKey.Code != http.StatusCreated {
		t.Fatalf("no key status=%d body=%s", noKey.Code, noKey.Body.String())
	}
}

func TestDirectOrderCreateValidation(t *testing.T) {
	provider := newDirectQuoteProvider("acme", "9842.16", 720)
	withDirectRegistry(t, provider)

	post := func(body string) *httptest.ResponseRecorder {
		req := httptest.NewRequest(http.MethodPost, "/v1/direct/orders", strings.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
		w := httptest.NewRecorder()
		directOrdersHandler(w, req)
		return w
	}

	// Missing recipient is rejected for orders.
	body := `{"from_chain_id":"bip122:000000000019d6689c085ae165831e93","from_token":"BTC","to_chain_id":"tron:728126428","to_token":"USDT","amount":"0.1"}`
	if w := post(body); w.Code != http.StatusBadRequest {
		t.Fatalf("missing recipient status=%d", w.Code)
	}
	// Unknown provider.
	if w := post(directQuoteBody(`"provider":"nope"`)); w.Code != http.StatusBadRequest {
		t.Fatalf("unknown provider status=%d body=%s", w.Code, w.Body.String())
	}
	// Below the provider minimum.
	if w := post(directQuoteBody(`"amount":"0.001"`)); w.Code != http.StatusBadRequest {
		t.Fatalf("min amount status=%d body=%s", w.Code, w.Body.String())
	}
	// Above the provider maximum.
	if w := post(directQuoteBody(`"amount":"9"`)); w.Code != http.StatusBadRequest {
		t.Fatalf("max amount status=%d body=%s", w.Code, w.Body.String())
	}

	// Explicit provider and provider error mapping.
	provider.orderErr = errors.New("provider offline")
	if w := post(directQuoteBody(`"provider":"acme"`)); w.Code != http.StatusBadGateway {
		t.Fatalf("provider error status=%d body=%s", w.Code, w.Body.String())
	}

	// No providers configured.
	directSwapRegistry = directswap.NewRegistry()
	if w := post(directQuoteBody("")); w.Code != http.StatusServiceUnavailable {
		t.Fatalf("no providers status=%d body=%s", w.Code, w.Body.String())
	}
}

func TestDirectOrderBlocklistAndStoreLimit(t *testing.T) {
	provider := newDirectQuoteProvider("acme", "9842.16", 720)
	store := withDirectRegistry(t, provider)
	oldBlocklist := providerBlocklist
	providerBlocklist = map[string]struct{}{"acme": {}}
	t.Cleanup(func() { providerBlocklist = oldBlocklist })

	req := httptest.NewRequest(http.MethodPost, "/v1/direct/orders", strings.NewReader(directQuoteBody(`"provider":"acme"`)))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	directOrdersHandler(w, req)
	if w.Code != http.StatusBadRequest || !strings.Contains(w.Body.String(), "disabled") {
		t.Fatalf("blocked provider status=%d body=%s", w.Code, w.Body.String())
	}

	providerBlocklist = map[string]struct{}{}
	limitStore, err := directswap.NewStore(directswap.StoreOptions{Max: 1})
	if err != nil {
		t.Fatalf("NewStore: %v", err)
	}
	if _, err := limitStore.Create(directswap.Order{Provider: "acme"}); err != nil {
		t.Fatalf("seed order: %v", err)
	}
	directOrderStore = limitStore
	req = httptest.NewRequest(http.MethodPost, "/v1/direct/orders", strings.NewReader(directQuoteBody("")))
	req.Header.Set("Content-Type", "application/json")
	w = httptest.NewRecorder()
	directOrdersHandler(w, req)
	if w.Code != http.StatusServiceUnavailable || !strings.Contains(w.Body.String(), "limit reached") {
		t.Fatalf("limit status=%d body=%s", w.Code, w.Body.String())
	}
	_ = store
}

func TestDirectOrderExpiryAndRefreshFailure(t *testing.T) {
	provider := newDirectQuoteProvider("acme", "9842.16", 720)
	past := time.Now().Add(-time.Minute).UTC()
	provider.order.ExpiresAt = &past
	withDirectRegistry(t, provider)

	req := httptest.NewRequest(http.MethodPost, "/v1/direct/orders", strings.NewReader(directQuoteBody("")))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	directOrdersHandler(w, req)
	if w.Code != http.StatusCreated {
		t.Fatalf("status=%d body=%s", w.Code, w.Body.String())
	}
	var resp directOrderResponse
	if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if resp.Order.Status != directswap.StatusExpired {
		t.Fatalf("expired order status = %q", resp.Order.Status)
	}

	provider2 := newDirectQuoteProvider("acme", "9842.16", 720)
	provider2.statusErr = errors.New("status timeout")
	withDirectRegistry(t, provider2)
	req = httptest.NewRequest(http.MethodPost, "/v1/direct/orders", strings.NewReader(directQuoteBody("")))
	req.Header.Set("Content-Type", "application/json")
	w = httptest.NewRecorder()
	directOrdersHandler(w, req)
	if w.Code != http.StatusCreated {
		t.Fatalf("create status=%d body=%s", w.Code, w.Body.String())
	}
	var created directOrderResponse
	if err := json.Unmarshal(w.Body.Bytes(), &created); err != nil {
		t.Fatalf("decode: %v", err)
	}
	w = httptest.NewRecorder()
	directOrdersHandler(w, httptest.NewRequest(http.MethodGet, "/v1/direct/orders?id="+created.Order.ID, nil))
	if w.Code != http.StatusOK {
		t.Fatalf("GET status=%d body=%s", w.Code, w.Body.String())
	}
	var refreshed directOrderResponse
	if err := json.Unmarshal(w.Body.Bytes(), &refreshed); err != nil {
		t.Fatalf("decode GET: %v", err)
	}
	if refreshed.Order.Status != directswap.StatusAwaitingDeposit {
		t.Fatalf("status should stay last known, got %q", refreshed.Order.Status)
	}
	if refreshed.Order.LastError == "" || len(refreshed.Warnings) == 0 {
		t.Fatalf("refresh failure = %+v warnings=%v", refreshed.Order, refreshed.Warnings)
	}
}

func TestParseDirectProviderNamesAndRegistryFromEnv(t *testing.T) {
	names := parseDirectProviderNames(" Acme, e2e-direct;acme,,bad!@#,")
	if len(names) != 2 || names[0] != "acme" || names[1] != "e2e-direct" {
		t.Fatalf("names = %v", names)
	}
	if directEnvKey("e2e-direct") != "E2E_DIRECT" {
		t.Fatalf("env key = %q", directEnvKey("e2e-direct"))
	}

	t.Setenv("SWAP_DIRECT_PROVIDERS", "acme,missing-url,e2e-direct")
	t.Setenv("SWAP_DIRECT_URL_ACME", "http://127.0.0.1:9/direct")
	t.Setenv("SWAP_DIRECT_URL_E2E_DIRECT", "http://127.0.0.1:9/direct2")
	t.Setenv("SWAP_DIRECT_API_KEY_ACME", "secret")
	t.Setenv("SWAP_DIRECT_TIMEOUT_SECONDS", "5")
	registry := newDirectSwapRegistryFromEnv()
	if got := registry.Names(); len(got) != 2 || got[0] != "acme" || got[1] != "e2e-direct" {
		t.Fatalf("registry names = %v", got)
	}

	oldRegistry := directSwapRegistry
	directSwapRegistry = nil
	t.Cleanup(func() { directSwapRegistry = oldRegistry })
	w := httptest.NewRecorder()
	configHandler(w, httptest.NewRequest(http.MethodGet, "/v1/config", nil))
	var cfg publicConfigResponse
	if err := json.Unmarshal(w.Body.Bytes(), &cfg); err != nil {
		t.Fatalf("decode config: %v", err)
	}
	if cfg.DirectTransferEnabled || len(cfg.DirectTransferProviders) != 0 {
		t.Fatalf("config direct providers = %+v", cfg)
	}
}

func TestNewDirectSwapRegistryFromEnvRegistersChangeNOW(t *testing.T) {
	t.Setenv("SWAP_DIRECT_PROVIDERS", "changenow")
	t.Setenv("SWAP_CHANGENOW_API_KEY", "")
	t.Setenv("SWAP_CHANGENOW_BASE_URL", "")
	registry := newDirectSwapRegistryFromEnv()
	if !registry.HasProviders() {
		t.Fatal("expected changenow provider to be registered without an API key")
	}
	names := registry.Names()
	if len(names) != 1 || names[0] != "changenow" {
		t.Fatalf("names = %v", names)
	}
	if _, ok := registry.Get("changenow"); !ok {
		t.Fatal("missing changenow provider")
	}
}

func TestNewDirectSwapRegistryFromEnvRegistersSideShift(t *testing.T) {
	t.Setenv("SWAP_DIRECT_PROVIDERS", "sideshift")
	t.Setenv("SWAP_SIDESHIFT_AFFILIATE_ID", "aff-test")
	t.Setenv("SWAP_SIDESHIFT_SECRET_KEY", strings.Repeat("0", 64))
	registry := newDirectSwapRegistryFromEnv()
	if !registry.HasProviders() {
		t.Fatal("expected sideshift provider to be registered")
	}
	names := registry.Names()
	if len(names) != 1 || names[0] != "sideshift" {
		t.Fatalf("names = %v", names)
	}
	if _, ok := registry.Get("sideshift"); !ok {
		t.Fatal("missing sideshift provider")
	}

	t.Setenv("SWAP_SIDESHIFT_SECRET_KEY", "")
	registry = newDirectSwapRegistryFromEnv()
	if registry.HasProviders() {
		t.Fatalf("provider without secret should be skipped, names=%v", registry.Names())
	}
}
