package directswap

import (
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"
	"time"
)

func testSideShiftServer(t *testing.T, pub ed25519.PublicKey, handler func(w http.ResponseWriter, r *http.Request, body []byte)) *httptest.Server {
	t.Helper()
	return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, err := io.ReadAll(r.Body)
		if err != nil {
			t.Fatalf("read body: %v", err)
		}
		timestamp := r.Header.Get("x-sideshift-timestamp")
		if timestamp == "" {
			t.Fatalf("missing timestamp header")
		}
		if _, err := strconv.ParseInt(timestamp, 10, 64); err != nil {
			t.Fatalf("invalid timestamp %q: %v", timestamp, err)
		}
		if got := r.Header.Get("x-sideshift-key"); got != hex.EncodeToString(pub) {
			t.Fatalf("x-sideshift-key = %q want %q", got, hex.EncodeToString(pub))
		}
		sig, err := hex.DecodeString(r.Header.Get("x-sideshift-signature"))
		if err != nil {
			t.Fatalf("decode signature: %v", err)
		}
		message := timestamp + strings.ToUpper(r.Method) + r.URL.RequestURI() + string(body)
		if !ed25519.Verify(pub, []byte(message), sig) {
			t.Fatalf("invalid signature for %s %s body=%s", r.Method, r.URL.RequestURI(), body)
		}
		handler(w, r, body)
	}))
}

func TestSideShiftProviderQuoteOrderAndStatus(t *testing.T) {
	pub, priv, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatalf("generate key: %v", err)
	}
	var quoteBody sideShiftQuoteRequest
	server := testSideShiftServer(t, pub, func(w http.ResponseWriter, r *http.Request, body []byte) {
		switch {
		case r.Method == http.MethodPost && r.URL.Path == "/api/v2/quotes":
			if got := r.Header.Get("x-user-ip"); got != "93.184.216.34" {
				t.Fatalf("x-user-ip = %q", got)
			}
			if err := json.Unmarshal(body, &quoteBody); err != nil {
				t.Fatalf("decode quote body: %v", err)
			}
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusCreated)
			_, _ = w.Write([]byte(`{"id":"quote-1","createdAt":"2026-12-23T18:00:00Z","depositCoin":"BTC","settleCoin":"USDT","depositNetwork":"bitcoin","settleNetwork":"tron","expiresAt":"2026-12-23T18:15:00Z","depositAmount":"0.1","settleAmount":"4604.44","rate":"46044.4","affiliateId":"aff-1"}`))
		case r.Method == http.MethodPost && r.URL.Path == "/api/v2/shifts/fixed":
			var req sideShiftOrderRequest
			if err := json.Unmarshal(body, &req); err != nil {
				t.Fatalf("decode order body: %v", err)
			}
			if req.AffiliateID != "aff-1" || req.QuoteID != "quote-1" || req.SettleAddress != "T9yD14Nj9j7xAB4dbGeiX9h8unkKHxuWwb" || req.RefundAddress != "bc1qw508d6qejxtdg4y5r3zarvary0c5xw7kv8f3t4" {
				t.Fatalf("order request = %+v", req)
			}
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusCreated)
			_, _ = w.Write([]byte(`{"id":"shift-1","createdAt":"2026-12-23T18:00:05Z","depositCoin":"BTC","settleCoin":"USDT","depositNetwork":"bitcoin","settleNetwork":"tron","depositAddress":"bc1qdeposit","depositMemo":"memo-1","settleAddress":"T9yD14Nj9j7xAB4dbGeiX9h8unkKHxuWwb","refundAddress":"bc1qw508d6qejxtdg4y5r3zarvary0c5xw7kv8f3t4","type":"fixed","quoteId":"quote-1","depositAmount":"0.1","settleAmount":"4604.44","expiresAt":"2026-12-23T18:15:00Z","status":"waiting","averageShiftSeconds":"44.6","rate":"46044.4"}`))
		case r.Method == http.MethodGet && r.URL.Path == "/api/v2/shifts/shift-1":
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`{"id":"shift-1","depositCoin":"BTC","settleCoin":"USDT","depositNetwork":"bitcoin","settleNetwork":"tron","depositAddress":"bc1qdeposit","settleAddress":"T9yD14Nj9j7xAB4dbGeiX9h8unkKHxuWwb","depositAmount":"0.1","settleAmount":"4604.44","expiresAt":"2026-12-23T18:15:00Z","status":"settled","averageShiftSeconds":"44.6","rate":"46044.4","settleHash":"0xsettletx","updatedAt":"2026-12-23T18:05:00Z"}`))
		default:
			t.Fatalf("unexpected request %s %s", r.Method, r.URL.Path)
		}
	})
	defer server.Close()

	provider, err := NewSideShiftProvider(SideShiftConfig{
		BaseURL:     server.URL,
		AffiliateID: "aff-1",
		SecretKey:   hex.EncodeToString(priv.Seed()),
	})
	if err != nil {
		t.Fatalf("NewSideShiftProvider: %v", err)
	}
	if provider.Name() != "sideshift" {
		t.Fatalf("name = %q", provider.Name())
	}

	ctx := WithUserIP(context.Background(), "93.184.216.34")
	quote, err := provider.Quote(ctx, QuoteRequest{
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
	if quoteBody.AffiliateID != "aff-1" || quoteBody.DepositCoin != "btc" || quoteBody.DepositNetwork != "bitcoin" || quoteBody.SettleCoin != "TR7NHqjeKQxGTCi8q8ZY4pL8otSzgjLj6t" || quoteBody.SettleNetwork != "tron" || quoteBody.DepositAmount != "0.1" {
		t.Fatalf("quote request = %+v", quoteBody)
	}
	if quote.QuoteID != "quote-1" || quote.AmountOut != "4604.44" || !quote.Fixed || quote.RefundPolicy == "" || quote.TermsURL == "" || quote.KycRating != "medium" {
		t.Fatalf("quote = %+v", quote)
	}
	if quote.ExpiresAt == nil || !quote.ExpiresAt.Equal(time.Date(2026, 12, 23, 18, 15, 0, 0, time.UTC)) {
		t.Fatalf("expires = %v", quote.ExpiresAt)
	}

	order, err := provider.CreateOrder(ctx, ProviderOrderRequest{
		QuoteID:   "quote-1",
		Recipient: "T9yD14Nj9j7xAB4dbGeiX9h8unkKHxuWwb",
		RefundTo:  "bc1qw508d6qejxtdg4y5r3zarvary0c5xw7kv8f3t4",
	})
	if err != nil {
		t.Fatalf("CreateOrder: %v", err)
	}
	if order.ProviderOrderID != "shift-1" || order.Status != StatusAwaitingDeposit || order.DepositAddress != "bc1qdeposit" || order.DepositMemo != "memo-1" || !order.DepositMemoRequired || order.AmountIn != "0.1" || order.AmountOut != "4604.44" || order.ETA != 45 {
		t.Fatalf("order = %+v", order)
	}

	status, err := provider.OrderStatus(ctx, "shift-1")
	if err != nil {
		t.Fatalf("OrderStatus: %v", err)
	}
	if status.Status != StatusCompleted || status.PayoutTXHash != "0xsettletx" {
		t.Fatalf("status = %+v", status)
	}
}

func TestSideShiftProviderValidationAndErrors(t *testing.T) {
	if _, err := NewSideShiftProvider(SideShiftConfig{}); err == nil || !strings.Contains(err.Error(), "affiliate") {
		t.Fatalf("missing affiliate error = %v", err)
	}
	if _, err := NewSideShiftProvider(SideShiftConfig{AffiliateID: "aff", SecretKey: "xyz"}); err == nil {
		t.Fatal("invalid secret should fail")
	}
	if _, err := NewSideShiftProvider(SideShiftConfig{AffiliateID: "aff", SecretKey: "0011"}); err == nil {
		t.Fatal("short secret should fail")
	}
	pub, priv, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatalf("generate key: %v", err)
	}
	server := testSideShiftServer(t, pub, func(w http.ResponseWriter, r *http.Request, _ []byte) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusBadRequest)
		_, _ = w.Write([]byte(`{"error":{"message":"Invalid coin","code":"BAD_USER_INPUT"}}`))
	})
	defer server.Close()
	provider, err := NewSideShiftProvider(SideShiftConfig{BaseURL: server.URL, AffiliateID: "aff", SecretKey: hex.EncodeToString(priv.Seed())})
	if err != nil {
		t.Fatalf("NewSideShiftProvider: %v", err)
	}
	_, err = provider.Quote(context.Background(), QuoteRequest{
		FromChainID: "tron:728126428", ToChainID: "solana:5eykt4UsFv8P8NJdTREpY1vzqKqZKvdp",
		FromToken: "TR7NHqjeKQxGTCi8q8ZY4pL8otSzgjLj6t", ToToken: "EPjFWdd5AufqSSqeM2qN1xzybapC8G4wEGGkZwyTDt1v",
		FromSymbol: "USDT", ToSymbol: "USDC", Amount: "100",
	})
	if err == nil || !strings.Contains(err.Error(), "Invalid coin") || !strings.Contains(err.Error(), "BAD_USER_INPUT") {
		t.Fatalf("error = %v", err)
	}
	if _, err := provider.Quote(context.Background(), QuoteRequest{FromChainID: "unknown", FromSymbol: "BTC", Amount: "1"}); err == nil {
		t.Fatal("unsupported chain should fail")
	}
}

func TestSideShiftStatusMapping(t *testing.T) {
	cases := map[string]string{
		"waiting":    StatusAwaitingDeposit,
		"pending":    StatusConfirming,
		"multiple":   StatusConfirming,
		"processing": StatusProcessing,
		"review":     StatusProcessing,
		"settling":   StatusSending,
		"settled":    StatusCompleted,
		"refund":     StatusRefunded,
		"refunding":  StatusRefunded,
		"refunded":   StatusRefunded,
		"expired":    StatusExpired,
		"cancelled":  StatusFailed,
	}
	for raw, want := range cases {
		if got := sideShiftOrderStatus(raw); got != want {
			t.Errorf("sideShiftOrderStatus(%q) = %q want %q", raw, got, want)
		}
	}
}

func TestSideShiftProviderVariableFallback(t *testing.T) {
	pub, priv, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatalf("generate key: %v", err)
	}
	var variableBody sideShiftVariableOrderRequest
	server := testSideShiftServer(t, pub, func(w http.ResponseWriter, r *http.Request, body []byte) {
		w.Header().Set("Content-Type", "application/json")
		switch {
		case r.Method == http.MethodPost && r.URL.Path == "/api/v2/quotes":
			w.WriteHeader(http.StatusBadRequest)
			_, _ = w.Write([]byte(`{"error":{"message":"Only variable orders can be created for this settle method","code":"BAD_USER_INPUT"}}`))
		case r.Method == http.MethodGet && strings.HasPrefix(r.URL.Path, "/api/v2/pair/"):
			if r.URL.RawQuery != "amount=100" {
				t.Fatalf("pair query = %q", r.URL.RawQuery)
			}
			_, _ = w.Write([]byte(`{"min":"10","max":"10000","rate":"0.98","depositCoin":"USDT","settleCoin":"USDC","depositNetwork":"tron","settleNetwork":"solana"}`))
		case r.Method == http.MethodPost && r.URL.Path == "/api/v2/shifts/variable":
			if err := json.Unmarshal(body, &variableBody); err != nil {
				t.Fatalf("decode variable order: %v", err)
			}
			w.WriteHeader(http.StatusCreated)
			_, _ = w.Write([]byte(`{"id":"var-shift-1","createdAt":"2026-12-23T18:00:05Z","type":"variable","depositCoin":"USDT","settleCoin":"USDC","depositNetwork":"tron","settleNetwork":"solana","depositAddress":"TDeposit","settleAddress":"11111111111111111111111111111111","status":"waiting","averageShiftSeconds":"45.8","expiresAt":"2026-12-30T18:00:05Z"}`))
		default:
			t.Fatalf("unexpected request %s %s", r.Method, r.URL.Path)
		}
	})
	defer server.Close()

	provider, err := NewSideShiftProvider(SideShiftConfig{BaseURL: server.URL, AffiliateID: "aff-1", SecretKey: hex.EncodeToString(priv.Seed())})
	if err != nil {
		t.Fatalf("NewSideShiftProvider: %v", err)
	}
	req := QuoteRequest{
		FromChainID: "tron:728126428", ToChainID: "solana:5eykt4UsFv8P8NJdTREpY1vzqKqZKvdp",
		FromToken: "TR7NHqjeKQxGTCi8q8ZY4pL8otSzgjLj6t", ToToken: "EPjFWdd5AufqSSqeM2qN1xzybapC8G4wEGGkZwyTDt1v",
		FromSymbol: "USDT", ToSymbol: "USDC", Amount: "100",
		Recipient: "11111111111111111111111111111111", RefundTo: "T9yD14Nj9j7xAB4dbGeiX9h8unkKHxuWwb",
	}
	quote, err := provider.Quote(context.Background(), req)
	if err != nil {
		t.Fatalf("variable Quote: %v", err)
	}
	if quote.Fixed || quote.QuoteID != "" || quote.AmountOut != "98" || quote.MinAmount != "10" || quote.MaxAmount != "10000" || len(quote.Warnings) == 0 {
		t.Fatalf("variable quote = %+v", quote)
	}
	if !strings.Contains(quote.Warnings[0], "variable-rate") {
		t.Fatalf("variable warnings = %v", quote.Warnings)
	}

	order, err := provider.CreateOrder(context.Background(), ProviderOrderRequest{
		QuoteID:     quote.QuoteID,
		FromChainID: req.FromChainID, ToChainID: req.ToChainID,
		FromToken: req.FromToken, ToToken: req.ToToken,
		FromSymbol: req.FromSymbol, ToSymbol: req.ToSymbol,
		Amount: req.Amount, Recipient: req.Recipient, RefundTo: req.RefundTo,
	})
	if err != nil {
		t.Fatalf("variable CreateOrder: %v", err)
	}
	if variableBody.AffiliateID != "aff-1" || variableBody.DepositNetwork != "tron" || variableBody.SettleNetwork != "solana" || variableBody.SettleAddress != "11111111111111111111111111111111" || variableBody.RefundAddress != "T9yD14Nj9j7xAB4dbGeiX9h8unkKHxuWwb" {
		t.Fatalf("variable order request = %+v", variableBody)
	}
	if variableBody.DepositCoin != "TR7NHqjeKQxGTCi8q8ZY4pL8otSzgjLj6t" || variableBody.SettleCoin != "EPjFWdd5AufqSSqeM2qN1xzybapC8G4wEGGkZwyTDt1v" {
		t.Fatalf("variable order coins = %+v", variableBody)
	}
	if order.ProviderOrderID != "var-shift-1" || order.Status != StatusAwaitingDeposit || order.DepositAddress != "TDeposit" || order.ETA != 46 {
		t.Fatalf("variable order = %+v", order)
	}
	if len(order.Warnings) == 0 || !strings.Contains(order.Warnings[0], "variable-rate shift") {
		t.Fatalf("variable order warnings = %v", order.Warnings)
	}
}

func TestMultiplyDecimalStrings(t *testing.T) {
	cases := []struct {
		a, b, want string
	}{
		{"0.1", "0.98", "0.098"},
		{"100", "0.0000204287", "0.00204287"},
		{"1", "1", "1"},
	}
	for _, tc := range cases {
		got, err := multiplyDecimalStrings(tc.a, tc.b)
		if err != nil || got != tc.want {
			t.Errorf("multiplyDecimalStrings(%q, %q) = (%q, %v) want %q", tc.a, tc.b, got, err, tc.want)
		}
	}
	for _, pair := range [][2]string{{"0", "1"}, {"-1", "2"}, {"abc", "1"}} {
		if _, err := multiplyDecimalStrings(pair[0], pair[1]); err == nil {
			t.Errorf("multiplyDecimalStrings(%q, %q) expected error", pair[0], pair[1])
		}
	}
}

func TestSideShiftAssetMapping(t *testing.T) {
	cases := []struct {
		chainID, address, symbol string
		wantCoin, wantNetwork    string
	}{
		{"litecoin:mainnet", "native", "LTC", "ltc", "litecoin"},
		{"ton:-239", "EQCxE6mUtQJKFnGfaROTKOt1lZbDiiX1kCixRv7Nw2Id_sDs", "USDT", "EQCxE6mUtQJKFnGfaROTKOt1lZbDiiX1kCixRv7Nw2Id_sDs", "ton"},
	}
	for _, tc := range cases {
		coin, network, err := sideShiftAsset(tc.chainID, tc.address, tc.symbol)
		if err != nil || coin != tc.wantCoin || network != tc.wantNetwork {
			t.Errorf("sideShiftAsset(%q, %q, %q) = (%q, %q, %v)", tc.chainID, tc.address, tc.symbol, coin, network, err)
		}
	}
}

func TestSideShiftQuoteOmitsReservedUserIP(t *testing.T) {
	pub, priv, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatalf("generate key: %v", err)
	}
	requests := 0
	server := testSideShiftServer(t, pub, func(w http.ResponseWriter, r *http.Request, body []byte) {
		requests++
		if got := r.Header.Get("x-user-ip"); got != "" {
			t.Fatalf("x-user-ip = %q; want header omitted for internal caller", got)
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusCreated)
		_, _ = w.Write([]byte(`{"id":"quote-1","depositAmount":"0.1","settleAmount":"4604.44","rate":"46044.4","expiresAt":"2026-12-23T18:15:00Z"}`))
	})
	defer server.Close()

	provider, err := NewSideShiftProvider(SideShiftConfig{
		BaseURL:     server.URL,
		AffiliateID: "aff-1",
		SecretKey:   hex.EncodeToString(priv.Seed()),
	})
	if err != nil {
		t.Fatalf("NewSideShiftProvider: %v", err)
	}
	for _, ip := range []string{"", "127.0.0.1", "::1", "10.0.0.5", "172.17.0.1", "192.168.1.10", "100.64.0.1", "203.0.113.9", "not-an-ip"} {
		ctx := WithUserIP(context.Background(), ip)
		if _, err := provider.Quote(ctx, QuoteRequest{
			FromChainID: "bip122:000000000019d6689c085ae165831e93",
			ToChainID:   "tron:728126428",
			FromToken:   "native",
			ToToken:     "TR7NHqjeKQxGTCi8q8ZY4pL8otSzgjLj6t",
			FromSymbol:  "BTC",
			ToSymbol:    "USDT",
			Amount:      "0.1",
		}); err != nil {
			t.Fatalf("Quote with user IP %q: %v", ip, err)
		}
	}
	if requests != 9 {
		t.Fatalf("requests = %d want 9", requests)
	}
}

func TestPublicEndUserIP(t *testing.T) {
	cases := map[string]string{
		"93.184.216.34":   "93.184.216.34",
		" 8.8.8.8 ":       "8.8.8.8",
		"2606:4700::1111": "2606:4700::1111",
		"::ffff:8.8.8.8":  "8.8.8.8",
		"":                "",
		"unknown":         "",
		"127.0.0.1":       "",
		"::1":             "",
		"10.0.0.1":        "",
		"172.17.0.1":      "",
		"192.168.1.10":    "",
		"169.254.1.1":     "",
		"100.64.0.1":      "",
		"192.0.2.10":      "",
		"198.18.0.5":      "",
		"198.51.100.7":    "",
		"203.0.113.9":     "",
		"255.255.255.255": "",
		"fc00::1":         "",
		"fe80::1":         "",
		"2001:db8::1":     "",
	}
	for raw, want := range cases {
		if got := publicEndUserIP(raw); got != want {
			t.Errorf("publicEndUserIP(%q) = %q want %q", raw, got, want)
		}
	}
}
