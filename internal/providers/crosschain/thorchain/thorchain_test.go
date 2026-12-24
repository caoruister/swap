package thorchain

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	"github.com/lfaoro/swap/internal/chains"
	"github.com/lfaoro/swap/internal/models"
	"github.com/lfaoro/swap/internal/tokens"
)

func resolvePair(t *testing.T, fromChainID, fromToken, toChainID, toToken string) (chains.Chain, chains.Chain, tokens.Token, tokens.Token) {
	t.Helper()
	fromChain, ok := chains.Resolve(fromChainID)
	if !ok {
		t.Fatalf("resolve from chain %q", fromChainID)
	}
	toChain, ok := chains.Resolve(toChainID)
	if !ok {
		t.Fatalf("resolve to chain %q", toChainID)
	}
	from, ok := tokens.Find(fromChain.ID, fromToken)
	if !ok {
		t.Fatalf("find from token %q", fromToken)
	}
	to, ok := tokens.Find(toChain.ID, toToken)
	if !ok {
		t.Fatalf("find to token %q", toToken)
	}
	return fromChain, toChain, from, to
}

func TestGetQuotesParsesTHORChainQuoteAsComparisonOnly(t *testing.T) {
	var gotQuery url.Values
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/thorchain/quote/swap" {
			t.Fatalf("path = %q", r.URL.Path)
		}
		gotQuery = r.URL.Query()
		w.Header().Set("Content-Type", "application/json")
		_, _ = io.WriteString(w, `{
			"inbound_address": "ltc1q5m8pswvmxw60ff3q6trpth7tvjrxld9mfrsuw6",
			"memo": "=:s:9WzDXwBbmkg8ZTbNMqUxvQRAyrZzDsGYdLVL9zYtAWWM",
			"expiry": 1798100494,
			"expected_amount_out": "15000000000",
			"inbound_confirmation_seconds": 150,
			"outbound_delay_seconds": 6,
			"total_swap_seconds": 156,
			"warning": "Do not cache this response.",
			"fees": {"total": "1000000", "outbound": "500000", "liquidity": "500000", "slippage_bps": 19, "total_bps": 78}
		}`)
	}))
	defer srv.Close()

	provider := New(Config{BaseURL: srv.URL, Affiliate: "swapmesh", AffiliateBps: 10})
	fromChain, toChain, fromToken, toToken := resolvePair(t, "litecoin", "LTC", "solana", "SOL")
	req := models.QuoteRequest{Amount: "1", Recipient: "9WzDXwBbmkg8ZTbNMqUxvQRAyrZzDsGYdLVL9zYtAWWM"}

	quotes, warnings, err := provider.GetQuotes(context.Background(), req, fromChain, toChain, fromToken, toToken)
	if err != nil {
		t.Fatalf("GetQuotes: %v", err)
	}
	if len(warnings) != 0 {
		t.Fatalf("warnings = %v", warnings)
	}
	if len(quotes) != 1 {
		t.Fatalf("quotes = %+v", quotes)
	}
	q := quotes[0]
	if q.Provider != "thorchain" || q.ProviderType != "crosschain" || q.Executable {
		t.Fatalf("quote identity = %+v", q)
	}
	if q.AmountIn != "1" || q.AmountInBaseUnits != "100000000" {
		t.Fatalf("amount in = %q / %q", q.AmountIn, q.AmountInBaseUnits)
	}
	if q.AmountOut != "150" || q.AmountOutBaseUnits != "150000000000" {
		t.Fatalf("amount out = %q / %q", q.AmountOut, q.AmountOutBaseUnits)
	}
	if q.ETA != 156 || q.ExpiresAt == nil || q.ExpiresAt.Unix() != 1798100494 {
		t.Fatalf("timing = eta %d expires %v", q.ETA, q.ExpiresAt)
	}
	if len(q.Route) != 1 || q.Route[0].Provider != "THORChain" || q.Route[0].AmountOut != "150" {
		t.Fatalf("route = %+v", q.Route)
	}
	if len(q.Risk.Flags) == 0 || q.Risk.Flags[0] != "quote_only" {
		t.Fatalf("risk = %+v", q.Risk)
	}
	if len(q.Warnings) == 0 || !strings.Contains(q.Warnings[0], "quote-only") {
		t.Fatalf("warnings = %v", q.Warnings)
	}
	if len(q.Raw) == 0 || !strings.HasPrefix(q.ID, "thorchain-") {
		t.Fatalf("id/raw = %q / %q", q.ID, string(q.Raw))
	}

	if gotQuery.Get("from_asset") != "LTC.LTC" || gotQuery.Get("to_asset") != "SOL.SOL" {
		t.Fatalf("asset query = %v", gotQuery)
	}
	if gotQuery.Get("amount") != "100000000" {
		t.Fatalf("amount query = %q", gotQuery.Get("amount"))
	}
	if gotQuery.Get("destination") != "9WzDXwBbmkg8ZTbNMqUxvQRAyrZzDsGYdLVL9zYtAWWM" {
		t.Fatalf("destination query = %q", gotQuery.Get("destination"))
	}
	if gotQuery.Get("affiliate") != "swapmesh" || gotQuery.Get("affiliate_bps") != "10" {
		t.Fatalf("affiliate query = %v", gotQuery)
	}
}

func TestGetQuotesSkipsUnsupportedAndHaltedPairs(t *testing.T) {
	called := false
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		called = true
		w.Header().Set("Content-Type", "application/json")
		_, _ = io.WriteString(w, `{"code":3,"message":"failed to simulate swap: trading is halted, can't process swap: invalid request"}`)
	}))
	defer srv.Close()
	provider := New(Config{BaseURL: srv.URL})

	fromChain, toChain, fromToken, toToken := resolvePair(t, "tron", "USDT", "bitcoin", "BTC")
	quotes, warnings, err := provider.GetQuotes(context.Background(), models.QuoteRequest{Amount: "100"}, fromChain, toChain, fromToken, toToken)
	if err != nil || len(quotes) != 0 || len(warnings) != 0 || called {
		t.Fatalf("unsupported pair = quotes %v warnings %v err %v called %v", quotes, warnings, err, called)
	}

	fromChain, toChain, fromToken, toToken = resolvePair(t, "bitcoin", "BTC", "ethereum", "ETH")
	quotes, warnings, err = provider.GetQuotes(context.Background(), models.QuoteRequest{Amount: "0.1"}, fromChain, toChain, fromToken, toToken)
	if err != nil || len(quotes) != 0 || len(warnings) != 0 || !called {
		t.Fatalf("halted pair = quotes %v warnings %v err %v called %v", quotes, warnings, err, called)
	}
}

func TestGetQuotesSkipsHaltedHTTP400(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusBadRequest)
		_, _ = io.WriteString(w, `{"code":3,"message":"failed to simulate swap: failed to simulate handler: trading is halted, can't process swap: invalid request","details":[]}`)
	}))
	defer srv.Close()
	provider := New(Config{BaseURL: srv.URL})
	fromChain, toChain, fromToken, toToken := resolvePair(t, "bitcoin", "BTC", "ethereum", "ETH")
	quotes, warnings, err := provider.GetQuotes(context.Background(), models.QuoteRequest{Amount: "0.1"}, fromChain, toChain, fromToken, toToken)
	if err != nil || len(quotes) != 0 || len(warnings) != 0 {
		t.Fatalf("halted 400 = quotes %v warnings %v err %v", quotes, warnings, err)
	}
}

func TestGetQuotesReturnsUnexpectedProviderErrors(t *testing.T) {
	for name, body := range map[string]struct {
		status int
		body   string
	}{
		"provider error code": {status: http.StatusOK, body: `{"code":3,"message":"something went wrong"}`},
		"http failure":        {status: http.StatusInternalServerError, body: `upstream unavailable`},
		"invalid json":        {status: http.StatusOK, body: `not-json`},
	} {
		t.Run(name, func(t *testing.T) {
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.WriteHeader(body.status)
				_, _ = io.WriteString(w, body.body)
			}))
			defer srv.Close()
			provider := New(Config{BaseURL: srv.URL})
			fromChain, toChain, fromToken, toToken := resolvePair(t, "litecoin", "LTC", "solana", "SOL")
			if _, _, err := provider.GetQuotes(context.Background(), models.QuoteRequest{Amount: "1"}, fromChain, toChain, fromToken, toToken); err == nil {
				t.Fatal("expected error")
			}
		})
	}
}
