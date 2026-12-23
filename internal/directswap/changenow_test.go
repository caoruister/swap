package directswap

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func newChangeNOWTestServer(t *testing.T, handler func(w http.ResponseWriter, r *http.Request, body []byte)) *httptest.Server {
	t.Helper()
	return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, err := io.ReadAll(r.Body)
		if err != nil {
			t.Fatalf("read body: %v", err)
		}
		handler(w, r, body)
	}))
}

func TestChangeNOWProviderV2QuoteOrderAndStatus(t *testing.T) {
	var orderBody changeNOWCreateOrderRequest
	server := newChangeNOWTestServer(t, func(w http.ResponseWriter, r *http.Request, body []byte) {
		if got := r.Header.Get("x-changenow-api-key"); got != "test-key" {
			t.Fatalf("x-changenow-api-key = %q", got)
		}
		w.Header().Set("Content-Type", "application/json")
		switch {
		case r.Method == http.MethodGet && r.URL.Path == "/v2/exchange/estimated-amount":
			query := r.URL.Query()
			if query.Get("fromCurrency") != "btc" || query.Get("toCurrency") != "usdt" ||
				query.Get("fromNetwork") != "btc" || query.Get("toNetwork") != "trx" ||
				query.Get("fromAmount") != "0.1" || query.Get("flow") != "fixed-rate" ||
				query.Get("type") != "direct" || query.Get("useRateId") != "true" {
				t.Fatalf("quote query = %s", r.URL.RawQuery)
			}
			_, _ = w.Write([]byte(`{"fromAmount":0.1,"toAmount":4654.01,"rate":46540.1,"rateId":"rate-1","validUntil":"2026-12-23T18:15:00Z","transactionSpeedForecast":"1-15","warningMessage":null}`))
		case r.Method == http.MethodGet && r.URL.Path == "/v2/exchange/range":
			query := r.URL.Query()
			if query.Get("fromCurrency") != "btc" || query.Get("toCurrency") != "usdt" ||
				query.Get("fromNetwork") != "btc" || query.Get("toNetwork") != "trx" || query.Get("flow") != "fixed-rate" {
				t.Fatalf("range query = %s", r.URL.RawQuery)
			}
			_, _ = w.Write([]byte(`{"minAmount":0.001,"maxAmount":10}`))
		case r.Method == http.MethodPost && r.URL.Path == "/v2/exchange":
			if err := json.Unmarshal(body, &orderBody); err != nil {
				t.Fatalf("decode order body: %v", err)
			}
			w.WriteHeader(http.StatusCreated)
			_, _ = w.Write([]byte(`{"id":"cn-order-1","status":"new","flow":"fixed-rate","type":"direct","fromAmount":0.1,"toAmount":4654.01,"payinAddress":"bc1qdeposit","payinExtraId":"memo-1","payoutAddress":"T9yD14Nj9j7xAB4dbGeiX9h8unkKHxuWwb","refundAddress":"bc1qw508d6qejxtdg4y5r3zarvary0c5xw7kv8f3t4","rateId":"rate-1","validUntil":"2026-12-23T18:15:00Z","transactionSpeedForecast":"1-15"}`))
		case r.Method == http.MethodGet && r.URL.Path == "/v2/exchange/by-id":
			if got := r.URL.Query().Get("id"); got != "cn-order-1" {
				t.Fatalf("status id = %q", got)
			}
			_, _ = w.Write([]byte(`{"id":"cn-order-1","status":"finished","flow":"fixed-rate","fromAmount":0.1,"toAmount":4654.01,"payinHash":"btc-tx","payoutHash":"trx-tx","transactionSpeedForecast":"1-15"}`))
		default:
			t.Fatalf("unexpected request %s %s", r.Method, r.URL.RequestURI())
		}
	})
	defer server.Close()

	provider, err := NewChangeNOWProvider(ChangeNOWConfig{BaseURL: server.URL, APIKey: "test-key"})
	if err != nil {
		t.Fatalf("NewChangeNOWProvider: %v", err)
	}
	if provider.Name() != "changenow" {
		t.Fatalf("name = %q", provider.Name())
	}

	req := QuoteRequest{
		FromChainID: "bip122:000000000019d6689c085ae165831e93",
		ToChainID:   "tron:728126428",
		FromToken:   "native",
		ToToken:     "TR7NHqjeKQxGTCi8q8ZY4pL8otSzgjLj6t",
		FromSymbol:  "BTC",
		ToSymbol:    "USDT",
		Amount:      "0.1",
	}
	quote, err := provider.Quote(context.Background(), req)
	if err != nil {
		t.Fatalf("Quote: %v", err)
	}
	if quote.QuoteID != "rate-1" || quote.AmountOut != "4654.01" || quote.MinAmount != "0.001" || quote.MaxAmount != "10" || !quote.Fixed || quote.QuoteOnly || quote.ETA != 900 {
		t.Fatalf("quote = %+v", quote)
	}
	if quote.ExpiresAt == nil || !quote.ExpiresAt.Equal(time.Date(2026, 12, 23, 18, 15, 0, 0, time.UTC)) {
		t.Fatalf("expires = %v", quote.ExpiresAt)
	}

	order, err := provider.CreateOrder(context.Background(), ProviderOrderRequest{
		QuoteID:     quote.QuoteID,
		FromChainID: req.FromChainID,
		ToChainID:   req.ToChainID,
		FromToken:   req.FromToken,
		ToToken:     req.ToToken,
		FromSymbol:  req.FromSymbol,
		ToSymbol:    req.ToSymbol,
		Amount:      req.Amount,
		Recipient:   "T9yD14Nj9j7xAB4dbGeiX9h8unkKHxuWwb",
		RefundTo:    "bc1qw508d6qejxtdg4y5r3zarvary0c5xw7kv8f3t4",
	})
	if err != nil {
		t.Fatalf("CreateOrder: %v", err)
	}
	if orderBody.FromCurrency != "btc" || orderBody.ToCurrency != "usdt" || orderBody.FromNetwork != "btc" || orderBody.ToNetwork != "trx" ||
		orderBody.FromAmount != "0.1" || orderBody.Address != "T9yD14Nj9j7xAB4dbGeiX9h8unkKHxuWwb" || orderBody.RefundAddress != "bc1qw508d6qejxtdg4y5r3zarvary0c5xw7kv8f3t4" ||
		orderBody.Flow != "fixed-rate" || orderBody.Type != "direct" || orderBody.RateID != "rate-1" {
		t.Fatalf("order request = %+v", orderBody)
	}
	if order.ProviderOrderID != "cn-order-1" || order.Status != StatusAwaitingDeposit || order.DepositAddress != "bc1qdeposit" || order.DepositMemo != "memo-1" || !order.DepositMemoRequired || order.AmountIn != "0.1" || order.AmountOut != "4654.01" || order.ETA != 900 {
		t.Fatalf("order = %+v", order)
	}

	status, err := provider.OrderStatus(context.Background(), "cn-order-1")
	if err != nil {
		t.Fatalf("OrderStatus: %v", err)
	}
	if status.Status != StatusCompleted || status.PayoutTXHash != "trx-tx" {
		t.Fatalf("status = %+v", status)
	}
}

func TestChangeNOWProviderStandardFallback(t *testing.T) {
	var orderBody changeNOWCreateOrderRequest
	server := newChangeNOWTestServer(t, func(w http.ResponseWriter, r *http.Request, body []byte) {
		w.Header().Set("Content-Type", "application/json")
		switch {
		case r.Method == http.MethodGet && r.URL.Path == "/v2/exchange/estimated-amount":
			if r.URL.Query().Get("flow") == "fixed-rate" {
				w.WriteHeader(http.StatusBadRequest)
				_, _ = w.Write([]byte(`{"error":"flow_not_supported","message":"fixed rate is not available for this pair"}`))
				return
			}
			if r.URL.Query().Get("flow") != "standard" || r.URL.Query().Get("useRateId") != "false" {
				t.Fatalf("standard query = %s", r.URL.RawQuery)
			}
			_, _ = w.Write([]byte(`{"fromAmount":"100","toAmount":"98.5","transactionSpeedForecast":"5-20"}`))
		case r.Method == http.MethodGet && r.URL.Path == "/v2/exchange/range":
			_, _ = w.Write([]byte(`{"minAmount":10,"maxAmount":10000}`))
		case r.Method == http.MethodPost && r.URL.Path == "/v2/exchange":
			if err := json.Unmarshal(body, &orderBody); err != nil {
				t.Fatalf("decode order body: %v", err)
			}
			_, _ = w.Write([]byte(`{"id":"cn-std-1","status":"waiting","flow":"standard","fromAmount":100,"toAmount":98.5,"payinAddress":"TDeposit","payoutAddress":"11111111111111111111111111111111"}`))
		default:
			t.Fatalf("unexpected request %s %s", r.Method, r.URL.RequestURI())
		}
	})
	defer server.Close()

	provider, err := NewChangeNOWProvider(ChangeNOWConfig{BaseURL: server.URL, APIKey: "test-key"})
	if err != nil {
		t.Fatalf("NewChangeNOWProvider: %v", err)
	}
	req := QuoteRequest{
		FromChainID: "tron:728126428",
		ToChainID:   "solana:5eykt4UsFv8P8NJdTREpY1vzqKqZKvdp",
		FromToken:   "TR7NHqjeKQxGTCi8q8ZY4pL8otSzgjLj6t",
		ToToken:     "EPjFWdd5AufqSSqeM2qN1xzybapC8G4wEGGkZwyTDt1v",
		FromSymbol:  "USDT",
		ToSymbol:    "USDC",
		Amount:      "100",
	}
	quote, err := provider.Quote(context.Background(), req)
	if err != nil {
		t.Fatalf("Quote: %v", err)
	}
	if quote.Fixed || quote.QuoteID != "" || quote.AmountOut != "98.5" || quote.MinAmount != "10" || quote.MaxAmount != "10000" || quote.ETA != 1200 {
		t.Fatalf("standard quote = %+v", quote)
	}
	if len(quote.Warnings) == 0 || !strings.Contains(quote.Warnings[0], "standard-rate") {
		t.Fatalf("standard warnings = %v", quote.Warnings)
	}
	order, err := provider.CreateOrder(context.Background(), ProviderOrderRequest{
		FromChainID: req.FromChainID,
		ToChainID:   req.ToChainID,
		FromToken:   req.FromToken,
		ToToken:     req.ToToken,
		FromSymbol:  req.FromSymbol,
		ToSymbol:    req.ToSymbol,
		Amount:      req.Amount,
		Recipient:   "11111111111111111111111111111111",
	})
	if err != nil {
		t.Fatalf("CreateOrder: %v", err)
	}
	if orderBody.Flow != "standard" || orderBody.RateID != "" || order.ProviderOrderID != "cn-std-1" || order.Status != StatusAwaitingDeposit {
		t.Fatalf("standard order request=%+v order=%+v", orderBody, order)
	}
}

func TestChangeNOWProviderQuoteOnlyV1Fallback(t *testing.T) {
	server := newChangeNOWTestServer(t, func(w http.ResponseWriter, r *http.Request, _ []byte) {
		if got := r.Header.Get("x-changenow-api-key"); got != "" {
			t.Fatalf("api key header should be empty in v1 fallback, got %q", got)
		}
		w.Header().Set("Content-Type", "application/json")
		switch r.URL.Path {
		case "/v1/exchange-amount/0.1/btc_usdttrc20":
			_, _ = w.Write([]byte(`{"estimatedAmount":4652.565521,"transactionSpeedForecast":"1-15","warningMessage":"Rate is indicative"}`))
		case "/v1/exchange-range/btc_usdttrc20":
			_, _ = w.Write([]byte(`{"minAmount":0.00023313,"maxAmount":null}`))
		default:
			t.Fatalf("unexpected request %s %s", r.Method, r.URL.RequestURI())
		}
	})
	defer server.Close()

	provider, err := NewChangeNOWProvider(ChangeNOWConfig{BaseURL: server.URL})
	if err != nil {
		t.Fatalf("NewChangeNOWProvider: %v", err)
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
	if !quote.QuoteOnly || quote.Fixed || quote.AmountOut != "4652.565521" || quote.MinAmount != "0.00023313" || quote.MaxAmount != "" || quote.ETA != 900 {
		t.Fatalf("quote = %+v", quote)
	}
	if len(quote.Warnings) < 2 || !strings.Contains(quote.Warnings[0], "informational only") || !strings.Contains(quote.Warnings[1], "indicative") {
		t.Fatalf("warnings = %v", quote.Warnings)
	}
	if _, err := provider.CreateOrder(context.Background(), ProviderOrderRequest{Recipient: "T9yD14Nj9j7xAB4dbGeiX9h8unkKHxuWwb"}); err == nil || !strings.Contains(err.Error(), "API key") {
		t.Fatalf("quote-only CreateOrder error = %v", err)
	}
	if _, err := provider.OrderStatus(context.Background(), "id"); err == nil || !strings.Contains(err.Error(), "API key") {
		t.Fatalf("quote-only OrderStatus error = %v", err)
	}
}

func TestChangeNOWProviderValidationAndErrors(t *testing.T) {
	if _, err := NewChangeNOWProvider(ChangeNOWConfig{BaseURL: "://bad"}); err == nil {
		t.Fatal("invalid base URL should fail")
	}
	provider, err := NewChangeNOWProvider(ChangeNOWConfig{BaseURL: "https://api.example", APIKey: "key"})
	if err != nil {
		t.Fatalf("NewChangeNOWProvider: %v", err)
	}
	if _, err := provider.Quote(context.Background(), QuoteRequest{
		FromChainID: "eip155:1",
		ToChainID:   "eip155:1",
		FromToken:   "0x0000000000000000000000000000000000000001",
		ToToken:     "0xa0b86991c6218b36c1d19d4a2e9eb0ce3606eb48",
		FromSymbol:  "UNKNOWN",
		ToSymbol:    "USDC",
		Amount:      "1",
	}); err == nil || !strings.Contains(err.Error(), "does not support") {
		t.Fatalf("unsupported asset error = %v", err)
	}
	quoteOnly, err := NewChangeNOWProvider(ChangeNOWConfig{BaseURL: "https://api.example"})
	if err != nil {
		t.Fatalf("NewChangeNOWProvider quote-only: %v", err)
	}
	if _, err := quoteOnly.CreateOrder(context.Background(), ProviderOrderRequest{
		Recipient: "T9yD14Nj9j7xAB4dbGeiX9h8unkKHxuWwb",
	}); err == nil || !strings.Contains(err.Error(), "API key") {
		t.Fatalf("missing key CreateOrder error = %v", err)
	}

	server := newChangeNOWTestServer(t, func(w http.ResponseWriter, r *http.Request, _ []byte) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusUnauthorized)
		_, _ = w.Write([]byte(`{"message":"invalid api key"}`))
	})
	defer server.Close()
	authProvider, err := NewChangeNOWProvider(ChangeNOWConfig{BaseURL: server.URL, APIKey: "bad-key"})
	if err != nil {
		t.Fatalf("NewChangeNOWProvider: %v", err)
	}
	_, err = authProvider.Quote(context.Background(), QuoteRequest{
		FromChainID: "bip122:000000000019d6689c085ae165831e93",
		ToChainID:   "tron:728126428",
		FromToken:   "native",
		ToToken:     "TR7NHqjeKQxGTCi8q8ZY4pL8otSzgjLj6t",
		FromSymbol:  "BTC",
		ToSymbol:    "USDT",
		Amount:      "0.1",
	})
	if err == nil || !strings.Contains(err.Error(), "invalid api key") {
		t.Fatalf("auth error = %v", err)
	}

	errorServer := newChangeNOWTestServer(t, func(w http.ResponseWriter, r *http.Request, _ []byte) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusBadRequest)
		_, _ = w.Write([]byte(`{"error":"deposit_too_small","message":"Out of min amount 12.9"}`))
	})
	defer errorServer.Close()
	errorProvider, err := NewChangeNOWProvider(ChangeNOWConfig{BaseURL: errorServer.URL, APIKey: "key"})
	if err != nil {
		t.Fatalf("NewChangeNOWProvider: %v", err)
	}
	_, err = errorProvider.Quote(context.Background(), QuoteRequest{
		FromChainID: "tron:728126428",
		ToChainID:   "bip122:000000000019d6689c085ae165831e93",
		FromToken:   "TR7NHqjeKQxGTCi8q8ZY4pL8otSzgjLj6t",
		ToToken:     "native",
		FromSymbol:  "USDT",
		ToSymbol:    "BTC",
		Amount:      "0.1",
	})
	if err == nil || !strings.Contains(err.Error(), "deposit_too_small") || !strings.Contains(err.Error(), "Out of min amount") {
		t.Fatalf("provider error = %v", err)
	}
}

func TestChangeNOWStatusMappingAndETA(t *testing.T) {
	cases := map[string]string{
		"new":        StatusAwaitingDeposit,
		"waiting":    StatusAwaitingDeposit,
		"confirming": StatusConfirming,
		"verifying":  StatusProcessing,
		"exchanging": StatusProcessing,
		"sending":    StatusSending,
		"finished":   StatusCompleted,
		"refunded":   StatusRefunded,
		"failed":     StatusFailed,
		"expired":    StatusExpired,
	}
	for raw, want := range cases {
		if got := changeNOWOrderStatus(raw); got != want {
			t.Errorf("changeNOWOrderStatus(%q) = %q want %q", raw, got, want)
		}
	}
	if got := parseChangeNOWETA("1-15"); got != 900 {
		t.Errorf("parseChangeNOWETA(1-15) = %d", got)
	}
	if got := parseChangeNOWETA("5"); got != 300 {
		t.Errorf("parseChangeNOWETA(5) = %d", got)
	}
	if got := parseChangeNOWETA(""); got != 0 {
		t.Errorf("parseChangeNOWETA(empty) = %d", got)
	}
}

func TestNormalizeQuoteMarksQuoteOnlyNonExecutable(t *testing.T) {
	req := resolvedRequest(t)
	quote, err := normalizeQuote("changenow", req, ProviderQuote{AmountOut: "4652.56", QuoteOnly: true, KycRating: "medium"})
	if err != nil {
		t.Fatalf("normalizeQuote: %v", err)
	}
	if quote.Executable {
		t.Fatalf("quote-only quote should not be executable: %+v", quote)
	}
	executable, err := normalizeQuote("changenow", req, ProviderQuote{AmountOut: "4652.56", Fixed: true})
	if err != nil {
		t.Fatalf("normalizeQuote executable: %v", err)
	}
	if !executable.Executable {
		t.Fatalf("normal quote should be executable: %+v", executable)
	}
}
