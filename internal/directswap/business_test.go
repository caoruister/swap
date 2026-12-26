package directswap

import (
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"net/http"
	"testing"
)

func TestIsBusinessErrorClassification(t *testing.T) {
	cases := []struct {
		name string
		err  error
		want bool
	}{
		{name: "nil", err: nil, want: false},
		{name: "generic", err: errors.New("boom"), want: false},
		{name: "sideshift amount too low", err: &sideShiftAPIError{StatusCode: http.StatusBadRequest, Code: "AMOUNT_TOO_LOW", Message: "Amount too low"}, want: true},
		{name: "sideshift server error", err: &sideShiftAPIError{StatusCode: http.StatusInternalServerError, Message: "boom"}, want: false},
		{name: "sideshift 500 quote unavailable minimum", err: &sideShiftAPIError{StatusCode: http.StatusInternalServerError, Code: "QUOTE_UNAVAILABLE", Message: "Amount too low. Minimum deposit amount: 33.5."}, want: true},
		{name: "sideshift 500 service unavailable", err: &sideShiftAPIError{StatusCode: http.StatusServiceUnavailable, Code: "SERVICE_UNAVAILABLE", Message: "service unavailable"}, want: false},
		{name: "changenow 500 amount limit", err: &changeNOWAPIError{StatusCode: http.StatusInternalServerError, Code: "amount_too_small", Message: "Amount is too small"}, want: true},
		{name: "sideshift rate limited", err: &sideShiftAPIError{StatusCode: http.StatusTooManyRequests, Message: "slow down"}, want: false},
		{name: "sideshift auth error", err: &sideShiftAPIError{StatusCode: http.StatusUnauthorized, Message: "bad signature"}, want: false},
		{name: "changenow range error", err: &changeNOWAPIError{StatusCode: http.StatusUnprocessableEntity, Code: "amount_too_small", Message: "amount too small"}, want: true},
		{name: "changenow unavailable", err: &changeNOWAPIError{StatusCode: http.StatusServiceUnavailable, Message: "maintenance"}, want: false},
		{name: "local unsupported chain", err: businessErrorf("sideshift does not support chain foo"), want: true},
		{name: "wrapped business error", err: fmt.Errorf("quote failed: %w", businessErrorf("bad amount")), want: true},
	}
	for _, tc := range cases {
		if got := IsBusinessError(tc.err); got != tc.want {
			t.Errorf("%s: IsBusinessError = %v, want %v", tc.name, got, tc.want)
		}
	}
}

func TestSideShiftQuoteBusinessError(t *testing.T) {
	pub, priv, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatalf("generate key: %v", err)
	}
	status := http.StatusBadRequest
	body := `{"error":{"message":"Amount too low","code":"AMOUNT_TOO_LOW"}}`
	server := testSideShiftServer(t, pub, func(w http.ResponseWriter, r *http.Request, _ []byte) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(status)
		_, _ = w.Write([]byte(body))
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
	req := QuoteRequest{
		FromChainID: "ton:-239",
		ToChainID:   "tron:728126428",
		FromToken:   "native",
		ToToken:     "TR7NHqjeKQxGTCi8q8ZY4pL8otSzgjLj6t",
		FromSymbol:  "TON",
		ToSymbol:    "USDT",
		Amount:      "10",
	}
	if _, err := provider.Quote(context.Background(), req); err == nil || !IsBusinessError(err) {
		t.Fatalf("400 quote error = %v, want business error", err)
	}

	status = http.StatusInternalServerError
	body = `{"error":{"message":"Amount too low. Minimum deposit amount: 33.5.","code":"QUOTE_UNAVAILABLE"}}`
	if _, err := provider.Quote(context.Background(), req); err == nil || !IsBusinessError(err) {
		t.Fatalf("500 quote-unavailable error = %v, want business error", err)
	}

	status = http.StatusInternalServerError
	body = `{"error":{"message":"internal error","code":"INTERNAL"}}`
	if _, err := provider.Quote(context.Background(), req); err == nil || IsBusinessError(err) {
		t.Fatalf("500 internal error = %v, want availability error", err)
	}
}

func TestSideShiftUnsupportedChainIsBusinessError(t *testing.T) {
	pub, priv, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatalf("generate key: %v", err)
	}
	_ = pub
	provider, err := NewSideShiftProvider(SideShiftConfig{
		BaseURL:     "https://example.invalid",
		AffiliateID: "aff-1",
		SecretKey:   hex.EncodeToString(priv.Seed()),
	})
	if err != nil {
		t.Fatalf("NewSideShiftProvider: %v", err)
	}
	_, err = provider.Quote(context.Background(), QuoteRequest{
		FromChainID: "chain:unknown",
		ToChainID:   "tron:728126428",
		FromToken:   "native",
		ToToken:     "TR7NHqjeKQxGTCi8q8ZY4pL8otSzgjLj6t",
		FromSymbol:  "FOO",
		ToSymbol:    "USDT",
		Amount:      "1",
	})
	if err == nil || !IsBusinessError(err) {
		t.Fatalf("unsupported chain error = %v, want business error", err)
	}
}
