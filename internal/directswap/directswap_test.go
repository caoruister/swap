package directswap

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/lfaoro/swap/internal/chains"
	"github.com/lfaoro/swap/internal/tokens"
)

type stubProvider struct {
	name         string
	quote        ProviderQuote
	quoteErr     error
	order        ProviderOrder
	orderErr     error
	status       ProviderOrder
	statusErr    error
	lastQuoteReq QuoteRequest
	lastOrderReq ProviderOrderRequest
	lastStatusID string
}

func (s *stubProvider) Name() string { return s.name }

func (s *stubProvider) Quote(_ context.Context, req QuoteRequest) (ProviderQuote, error) {
	s.lastQuoteReq = req
	return s.quote, s.quoteErr
}

func (s *stubProvider) CreateOrder(_ context.Context, req ProviderOrderRequest) (ProviderOrder, error) {
	s.lastOrderReq = req
	return s.order, s.orderErr
}

func (s *stubProvider) OrderStatus(_ context.Context, providerOrderID string) (ProviderOrder, error) {
	s.lastStatusID = providerOrderID
	return s.status, s.statusErr
}

func resolvedRequest(t *testing.T) ResolvedRequest {
	t.Helper()
	fromChain, ok := chains.ByID("bip122:000000000019d6689c085ae165831e93")
	if !ok {
		t.Fatal("missing bitcoin chain")
	}
	toChain, ok := chains.ByID("tron:728126428")
	if !ok {
		t.Fatal("missing tron chain")
	}
	fromToken, ok := tokens.Find(fromChain.ID, "BTC")
	if !ok {
		t.Fatal("missing BTC token")
	}
	toToken, ok := tokens.Find(toChain.ID, "USDT")
	if !ok {
		t.Fatal("missing TRON USDT token")
	}
	return ResolvedRequest{
		FromChain: fromChain,
		ToChain:   toChain,
		FromToken: fromToken,
		ToToken:   toToken,
		Amount:    "0.1",
		Recipient: "T9yD14Nj9j7xAB4dbGeiX9h8unkKHxuWwb",
		RefundTo:  "bc1qw508d6qejxtdg4y5r3zarvary0c5xw7kv8f3t4",
	}
}

func TestFetchQuotesNormalizesAndSorts(t *testing.T) {
	req := resolvedRequest(t)
	kycTrue := true
	expires := time.Now().Add(20 * time.Minute).UTC().Truncate(time.Second)
	providers := []Provider{
		&stubProvider{name: "slow", quote: ProviderQuote{
			QuoteID:   "q-slow",
			AmountOut: "9800",
			MinAmount: "0.01",
			MaxAmount: "5",
			ETA:       900,
			Fixed:     true,
			ExpiresAt: &expires,
		}},
		&stubProvider{name: "down", quoteErr: errors.New("timeout")},
		&stubProvider{name: "best", quote: ProviderQuote{
			QuoteID:      "q-best",
			AmountOut:    "9842.16",
			AmountOutUSD: "9842.16",
			ETA:          720,
			Fixed:        false,
			KycRating:    "low",
			KycRequired:  &kycTrue,
			RefundPolicy: "refunds to refund address",
			TermsURL:     "https://provider.example/terms",
			Warnings:     []string{"rate lock 60s"},
		}},
	}

	quotes, warnings := FetchQuotes(context.Background(), providers, req)
	if len(quotes) != 2 {
		t.Fatalf("quotes = %d want 2 (warnings %v)", len(quotes), warnings)
	}
	if quotes[0].Provider != "best" || quotes[0].AmountOut != "9842.16" {
		t.Fatalf("best quote = %+v", quotes[0])
	}
	if quotes[1].Provider != "slow" {
		t.Fatalf("second quote = %+v", quotes[1])
	}
	if quotes[0].AmountIn != "0.1" || quotes[0].FromToken.Symbol != "BTC" || quotes[0].ToToken.Symbol != "USDT" {
		t.Fatalf("quote context = %+v", quotes[0])
	}
	if quotes[0].Rate != "98421.6" {
		t.Fatalf("rate = %q want 98421.6", quotes[0].Rate)
	}
	if !quotes[0].Custodial || !quotes[0].Executable || quotes[0].ProviderType != "direct" {
		t.Fatalf("quote flags = %+v", quotes[0])
	}
	if quotes[0].Risk.Level != "medium" || !contains(quotes[0].Risk.Flags, "third_party_custody") || !contains(quotes[0].Risk.Flags, "kyc_required") || !contains(quotes[0].Risk.Flags, "floating_rate") {
		t.Fatalf("quote risk = %+v", quotes[0].Risk)
	}
	if quotes[1].Risk.Level != "medium" || contains(quotes[1].Risk.Flags, "floating_rate") {
		t.Fatalf("fixed quote risk = %+v", quotes[1].Risk)
	}
	var sawDown bool
	for _, warning := range warnings {
		if strings.Contains(warning, "direct provider down unavailable") {
			sawDown = true
		}
	}
	if !sawDown {
		t.Fatalf("warnings = %v", warnings)
	}
	best := BestQuote(quotes)
	if best == nil || best.Provider != "best" {
		t.Fatalf("best quote = %+v", best)
	}
}

func TestValidateAmountBounds(t *testing.T) {
	quote := Quote{MinAmount: "0.01", MaxAmount: "5"}
	if err := ValidateAmount(quote, "0.1", "BTC"); err != nil {
		t.Fatalf("within bounds: %v", err)
	}
	if err := ValidateAmount(quote, "0.001", "BTC"); !errors.Is(err, ErrAmountBelowMinimum) {
		t.Fatalf("below minimum error = %v", err)
	}
	if err := ValidateAmount(quote, "6", "BTC"); !errors.Is(err, ErrAmountAboveMaximum) {
		t.Fatalf("above maximum error = %v", err)
	}
	if err := ValidateAmount(Quote{}, "6", "BTC"); err != nil {
		t.Fatalf("unbounded quote should accept any amount: %v", err)
	}
}

func TestOrderLifecycle(t *testing.T) {
	req := resolvedRequest(t)
	now := time.Date(2026, 12, 24, 1, 0, 0, 0, time.UTC)
	expires := now.Add(15 * time.Minute)
	quote := Quote{
		Provider:     "acme",
		AmountIn:     "0.1",
		AmountOut:    "9842.16",
		ETA:          720,
		RefundPolicy: "quote refund policy",
		ExpiresAt:    &expires,
	}
	order, err := BuildOrder(req, quote, ProviderOrder{
		ProviderOrderID: "acme-1",
		Status:          "waiting_for_deposit",
		DepositAddress:  "bc1qdepositaddress",
		DepositMemo:     "memo-1",
		AmountIn:        "0.1",
		AmountOut:       "9842.16",
		AmountOutUSD:    "9842.16",
	}, now)
	if err != nil {
		t.Fatalf("BuildOrder: %v", err)
	}
	if order.Status != StatusAwaitingDeposit || order.Provider != "acme" || !order.Custodial {
		t.Fatalf("order = %+v", order)
	}
	if order.Deposit.Address != "bc1qdepositaddress" || order.Deposit.Amount != "0.1" || order.Deposit.Asset != "BTC" || order.Deposit.Network != "Bitcoin" {
		t.Fatalf("deposit = %+v", order.Deposit)
	}
	if order.RefundPolicy != "quote refund policy" || order.Recipient != req.Recipient || order.RefundTo != req.RefundTo {
		t.Fatalf("order metadata = %+v", order)
	}

	ApplyProviderStatus(&order, ProviderOrder{Status: "completed", PayoutTXHash: "0xabc", AmountOut: "9842.5"}, now.Add(5*time.Minute))
	if order.Status != StatusCompleted || order.PayoutTXHash != "0xabc" || order.AmountOut != "9842.5" {
		t.Fatalf("updated order = %+v", order)
	}
	if !IsTerminal(order.Status) {
		t.Fatalf("completed should be terminal")
	}

	expired := order
	expired.Status = StatusAwaitingDeposit
	ApplyExpiry(&expired, expires.Add(time.Minute))
	if expired.Status != StatusExpired {
		t.Fatalf("expiry status = %q", expired.Status)
	}

	if _, err := BuildOrder(req, quote, ProviderOrder{ProviderOrderID: "acme-2"}, now); err == nil {
		t.Fatal("missing deposit address should fail")
	}
	if _, err := BuildOrder(req, quote, ProviderOrder{DepositAddress: "bc1q"}, now); err == nil {
		t.Fatal("missing provider order id should fail")
	}
}

func TestNormalizeStatus(t *testing.T) {
	cases := map[string]string{
		"":                    StatusAwaitingDeposit,
		"Waiting":             StatusAwaitingDeposit,
		"deposited":           StatusConfirming,
		"exchanging_funds":    StatusProcessing,
		"withdrawing":         StatusSending,
		"finished":            StatusCompleted,
		"cancelled":           StatusFailed,
		"expired":             StatusExpired,
		"refund_completed":    StatusRefunded,
		"custom_provider_val": "custom_provider_val",
	}
	for raw, want := range cases {
		if got := NormalizeStatus(raw); got != want {
			t.Errorf("NormalizeStatus(%q) = %q want %q", raw, got, want)
		}
	}
}

func TestStorePersistenceAndLimits(t *testing.T) {
	path := filepath.Join(t.TempDir(), "orders.json")
	// Reloading uses the store's real clock for TTL pruning, so the fixture
	// must be relative to now rather than a fixed calendar date.
	now := time.Now().UTC().Truncate(time.Second)
	store, err := NewStore(StoreOptions{Path: path, Max: 2, TTL: 24 * time.Hour})
	if err != nil {
		t.Fatalf("NewStore: %v", err)
	}
	store.now = func() time.Time { return now }

	order, err := store.Create(Order{Provider: "acme", Status: StatusAwaitingDeposit, CreatedAt: now})
	if err != nil {
		t.Fatalf("Create: %v", err)
	}
	if !strings.HasPrefix(order.ID, "dso-") || len(order.ID) != len("dso-")+32 {
		t.Fatalf("order id = %q", order.ID)
	}
	order.Status = StatusConfirming
	if err := store.Update(order); err != nil {
		t.Fatalf("Update: %v", err)
	}
	if _, err := store.Create(Order{Provider: "acme"}); err != nil {
		t.Fatalf("second Create: %v", err)
	}
	if _, err := store.Create(Order{Provider: "acme"}); !errors.Is(err, ErrOrderLimitReached) {
		t.Fatalf("limit error = %v", err)
	}

	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read store: %v", err)
	}
	var persisted []Order
	if err := json.Unmarshal(data, &persisted); err != nil {
		t.Fatalf("decode store: %v", err)
	}
	if len(persisted) != 2 {
		t.Fatalf("persisted orders = %d want 2", len(persisted))
	}

	reloaded, err := NewStore(StoreOptions{Path: path, Max: 2, TTL: 24 * time.Hour})
	if err != nil {
		t.Fatalf("reload store: %v", err)
	}
	reloaded.now = func() time.Time { return now.Add(2 * time.Hour) }
	got, ok := reloaded.Get(order.ID)
	if !ok || got.Status != StatusConfirming {
		t.Fatalf("reloaded order = %+v (ok=%v)", got, ok)
	}
	if err := reloaded.Update(Order{}); !errors.Is(err, ErrOrderNotFound) {
		t.Fatalf("missing update error = %v", err)
	}

	reloaded.now = func() time.Time { return now.Add(30 * time.Hour) }
	if _, ok := reloaded.Get(order.ID); !ok {
		t.Fatal("Get does not drop on TTL; save does")
	}
	if err := reloaded.Update(got); err != nil {
		t.Fatalf("Update after TTL: %v", err)
	}
	if _, ok := reloaded.Get(order.ID); ok {
		t.Fatal("order should be pruned after TTL on save")
	}
}

func TestStoreFindByIdempotencyKey(t *testing.T) {
	path := filepath.Join(t.TempDir(), "orders.json")
	store, err := NewStore(StoreOptions{Path: path, Max: 10})
	if err != nil {
		t.Fatalf("NewStore: %v", err)
	}
	created, err := store.Create(Order{Provider: "acme", Status: StatusAwaitingDeposit, IdempotencyKey: "key-1"})
	if err != nil {
		t.Fatalf("Create: %v", err)
	}
	got, ok := store.FindByIdempotencyKey("key-1")
	if !ok || got.ID != created.ID || got.IdempotencyKey != "key-1" {
		t.Fatalf("find = %+v (ok=%v)", got, ok)
	}
	if _, ok := store.FindByIdempotencyKey("missing"); ok {
		t.Fatal("expected no match for unknown key")
	}
	if _, ok := store.FindByIdempotencyKey("  "); ok {
		t.Fatal("expected no match for empty key")
	}

	reloaded, err := NewStore(StoreOptions{Path: path, Max: 10})
	if err != nil {
		t.Fatalf("reload: %v", err)
	}
	got, ok = reloaded.FindByIdempotencyKey("key-1")
	if !ok || got.ID != created.ID {
		t.Fatalf("reloaded find = %+v (ok=%v)", got, ok)
	}
}

func TestHTTPProviderContract(t *testing.T) {
	var sawAuth string
	expires := time.Now().Add(15 * time.Minute).UTC().Truncate(time.Second)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		sawAuth = r.Header.Get("Authorization")
		switch {
		case r.Method == http.MethodPost && r.URL.Path == "/quote":
			var body httpQuoteRequest
			if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
				t.Errorf("decode quote request: %v", err)
			}
			if body.FromSymbol != "BTC" || body.ToSymbol != "USDT" || body.Amount != "0.1" {
				t.Errorf("quote request body = %+v", body)
			}
			_, _ = w.Write([]byte(`{
			  "provider_quote_id":"q-1",
			  "amount_out":"9842.16",
			  "amount_out_usd":"9842.16",
			  "min_amount":"0.01",
			  "max_amount":"5",
			  "eta_seconds":720,
			  "expires_at":"` + expires.Format(time.RFC3339) + `",
			  "fixed":true,
			  "kyc_rating":"low",
			  "refund_policy":"refund policy",
			  "terms_url":"https://provider.example/terms",
			  "warnings":["rate lock"]
			}`))
		case r.Method == http.MethodPost && r.URL.Path == "/orders":
			var body httpOrderRequest
			if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
				t.Errorf("decode order request: %v", err)
			}
			if body.ProviderQuoteID != "q-1" || body.Recipient == "" {
				t.Errorf("order request body = %+v", body)
			}
			_, _ = w.Write([]byte(`{
			  "provider_order_id":"po-1",
			  "status":"awaiting_deposit",
			  "deposit_address":"bc1qdeposit",
			  "deposit_memo":"memo-7",
			  "deposit_memo_required":true,
			  "amount_in":"0.1",
			  "amount_out":"9842.16",
			  "eta_seconds":720,
			  "expires_at":"` + expires.Format(time.RFC3339) + `"
			}`))
		case r.Method == http.MethodGet && r.URL.Path == "/orders/po-1":
			_, _ = w.Write([]byte(`{"provider_order_id":"po-1","status":"completed","payout_tx_hash":"0xpayout","amount_out":"9842.5"}`))
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer srv.Close()

	provider, err := NewHTTPProvider(HTTPProviderConfig{Name: "Acme", BaseURL: srv.URL, APIKey: "secret"})
	if err != nil {
		t.Fatalf("NewHTTPProvider: %v", err)
	}
	if provider.Name() != "acme" {
		t.Fatalf("name = %q", provider.Name())
	}
	quote, err := provider.Quote(context.Background(), QuoteRequest{
		FromChainID: "bip122:000000000019d6689c085ae165831e93",
		ToChainID:   "tron:728126428",
		FromToken:   "native",
		ToToken:     "TR7NHqjeKQxGTCi8q8ZY4pL8otSzgjLj6t",
		FromSymbol:  "BTC",
		ToSymbol:    "USDT",
		Amount:      "0.1",
	})
	if err != nil {
		t.Fatalf("Quote: %v", err)
	}
	if sawAuth != "Bearer secret" {
		t.Fatalf("Authorization = %q", sawAuth)
	}
	if quote.QuoteID != "q-1" || quote.AmountOut != "9842.16" || !quote.Fixed || quote.ExpiresAt == nil || !quote.ExpiresAt.Equal(expires) {
		t.Fatalf("quote = %+v", quote)
	}

	order, err := provider.CreateOrder(context.Background(), ProviderOrderRequest{QuoteID: "q-1", Amount: "0.1", Recipient: "T9yD14Nj9j7xAB4dbGeiX9h8unkKHxuWwb"})
	if err != nil {
		t.Fatalf("CreateOrder: %v", err)
	}
	if order.ProviderOrderID != "po-1" || order.DepositAddress != "bc1qdeposit" || !order.DepositMemoRequired || order.DepositMemo != "memo-7" {
		t.Fatalf("order = %+v", order)
	}

	status, err := provider.OrderStatus(context.Background(), "po-1")
	if err != nil {
		t.Fatalf("OrderStatus: %v", err)
	}
	if status.Status != "completed" || status.PayoutTXHash != "0xpayout" {
		t.Fatalf("status = %+v", status)
	}
	if _, err := provider.OrderStatus(context.Background(), ""); err == nil {
		t.Fatal("empty provider order id should fail")
	}
	if _, err := NewHTTPProvider(HTTPProviderConfig{Name: "acme"}); err == nil {
		t.Fatal("missing base URL should fail")
	}

	errorSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusBadGateway)
		_, _ = w.Write([]byte("upstream exploded"))
	}))
	defer errorSrv.Close()
	broken, _ := NewHTTPProvider(HTTPProviderConfig{Name: "broken", BaseURL: errorSrv.URL})
	if _, err := broken.Quote(context.Background(), QuoteRequest{}); err == nil || !strings.Contains(err.Error(), "502") {
		t.Fatalf("error quote err = %v", err)
	}
}

func contains(values []string, want string) bool {
	for _, value := range values {
		if value == want {
			return true
		}
	}
	return false
}
