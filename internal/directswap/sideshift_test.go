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
			if got := r.Header.Get("x-user-ip"); got != "203.0.113.9" {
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

	ctx := WithUserIP(context.Background(), "203.0.113.9")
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
		_, _ = w.Write([]byte(`{"error":{"message":"Only variable orders can be created for this settle method","code":"BAD_USER_INPUT"}}`))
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
	if err == nil || !strings.Contains(err.Error(), "Only variable orders") || !strings.Contains(err.Error(), "BAD_USER_INPUT") {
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
