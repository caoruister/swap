package lifi

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/lfaoro/swap/internal/chains"
	"github.com/lfaoro/swap/internal/models"
	"github.com/lfaoro/swap/internal/tokens"
)

const sampleQuoteJSON = `{
  "id": "0xabc123",
  "type": "lifi",
  "tool": "mayan",
  "toolDetails": {"key": "mayan", "name": "Mayan (Swift)"},
  "action": {
    "fromChainId": 42161,
    "toChainId": 1151111081099710,
    "fromToken": {"address": "0x0000000000000000000000000000000000000000", "symbol": "ETH", "decimals": 18, "chainId": 42161},
    "toToken": {"address": "EPjFWdd5AufqSSqeM2qN1xzybapC8G4wEGGkZwyTDt1v", "symbol": "USDC", "decimals": 6, "chainId": 1151111081099710},
    "fromAmount": "100000000000000000",
    "fromAddress": "0x552008c0f6870c2f77e5cC1d2eb9bdff03e30Ea0",
    "toAddress": "9WzDXwBbmkg8ZTbNMqUxvQRAyrZzDsGYdLVL9zYtAWWM",
    "slippage": 0.005
  },
  "estimate": {
    "tool": "mayan",
    "fromAmount": "100000000000000000",
    "fromAmountUSD": "147.0950",
    "toAmount": "146397573",
    "toAmountMin": "145665585",
    "toAmountUSD": "146.3594",
    "approvalAddress": "0x1231DEB6f5749EF6cE6943a275A1D3E7486F4EaE",
    "executionDuration": 6,
    "feeCosts": [
      {"name":"LIFI Fixed Fee","amount":"367700","amountUSD":"0.3677","included":true,"token":{"address":"0x0000000000000000000000000000000000000000","symbol":"ETH","decimals":18,"chainId":42161}}
    ],
    "gasCosts": [
      {"type":"SEND","estimate":"140000","amount":"176400000000000","amountUSD":"0.0139","token":{"address":"0x0000000000000000000000000000000000000000","symbol":"ETH","decimals":18,"chainId":42161}}
    ]
  },
  "includedSteps": [
    {
      "id":"step-1",
      "type":"protocol",
      "tool":"feeCollection",
      "toolDetails":{"key":"feeCollection","name":"Integrator Fee"},
      "action":{"fromChainId":42161,"toChainId":42161,"fromToken":{"address":"0x0000000000000000000000000000000000000000","symbol":"ETH","decimals":18},"toToken":{"address":"0x0000000000000000000000000000000000000000","symbol":"ETH","decimals":18},"fromAmount":"367700"},
      "estimate":{"fromAmount":"367700","toAmount":"367700","executionDuration":0}
    },
    {
      "id":"step-2",
      "type":"cross",
      "tool":"mayan",
      "toolDetails":{"key":"mayan","name":"Mayan (Swift)"},
      "action":{"fromChainId":42161,"toChainId":1151111081099710,"fromToken":{"address":"0x0000000000000000000000000000000000000000","symbol":"ETH","decimals":18},"toToken":{"address":"EPjFWdd5AufqSSqeM2qN1xzybapC8G4wEGGkZwyTDt1v","symbol":"USDC","decimals":6},"fromAmount":"100000000000000000"},
      "estimate":{"fromAmount":"100000000000000000","toAmount":"146397573","executionDuration":6}
    }
  ],
  "transactionRequest": {"to":"0x1231DEB6f5749EF6cE6943a275A1D3E7486F4EaE","data":"0xdeadbeef","value":"100000000000000000","from":"0x552008c0f6870c2f77e5cC1d2eb9bdff03e30Ea0","chainId":42161,"gasLimit":"250000"},
  "transactionId": "0xabc123"
}`

func testChainsAndTokens(t *testing.T) (chains.Chain, chains.Chain, tokens.Token, tokens.Token) {
	t.Helper()
	fromChain, ok := chains.Resolve("arbitrum")
	if !ok {
		t.Fatal("resolve arbitrum")
	}
	toChain, ok := chains.Resolve("solana")
	if !ok {
		t.Fatal("resolve solana")
	}
	fromToken, ok := tokens.Find(fromChain.ID, "ETH")
	if !ok {
		t.Fatal("find ETH on arbitrum")
	}
	toToken, ok := tokens.Find(toChain.ID, "USDC")
	if !ok {
		t.Fatal("find USDC on solana")
	}
	return fromChain, toChain, fromToken, toToken
}

func TestGetQuotesSuccess(t *testing.T) {
	var gotQuery map[string]string
	var gotHeader string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/v1/quote" {
			t.Errorf("path = %q, want /v1/quote", r.URL.Path)
		}
		gotQuery = map[string]string{}
		for key := range r.URL.Query() {
			gotQuery[key] = r.URL.Query().Get(key)
		}
		gotHeader = r.Header.Get("x-lifi-api-key")
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(sampleQuoteJSON))
	}))
	defer srv.Close()

	fromChain, toChain, fromToken, toToken := testChainsAndTokens(t)
	p := New(Config{BaseURL: srv.URL})
	req := models.QuoteRequest{
		Amount:    "0.1",
		Sender:    "0x552008c0f6870c2f77e5cC1d2eb9bdff03e30Ea0",
		Recipient: "9WzDXwBbmkg8ZTbNMqUxvQRAyrZzDsGYdLVL9zYtAWWM",
	}
	quotes, warnings, err := p.GetQuotes(context.Background(), req, fromChain, toChain, fromToken, toToken)
	if err != nil {
		t.Fatalf("GetQuotes: %v", err)
	}
	if len(warnings) != 0 {
		t.Fatalf("warnings = %v, want none", warnings)
	}
	if len(quotes) != 1 {
		t.Fatalf("quotes len=%d want 1", len(quotes))
	}

	wantQuery := map[string]string{
		"fromChain":   "42161",
		"toChain":     "1151111081099710",
		"fromToken":   "0x0000000000000000000000000000000000000000",
		"toToken":     "EPjFWdd5AufqSSqeM2qN1xzybapC8G4wEGGkZwyTDt1v",
		"fromAmount":  "100000000000000000",
		"fromAddress": req.Sender,
		"toAddress":   req.Recipient,
		"slippage":    "0.005",
	}
	for k, want := range wantQuery {
		if got := gotQuery[k]; got != want {
			t.Errorf("query %s = %q, want %q", k, got, want)
		}
	}
	if _, ok := gotQuery["integrator"]; ok {
		t.Errorf("unexpected integrator param %q", gotQuery["integrator"])
	}
	if gotHeader != "" {
		t.Errorf("unexpected API key header %q", gotHeader)
	}

	q := quotes[0]
	if q.ID != "lifi-0xabc123" || q.Provider != "lifi" || q.ProviderType != "crosschain" {
		t.Fatalf("quote identity = %+v", q)
	}
	if !q.Executable || q.Fixed {
		t.Fatalf("executable=%v fixed=%v", q.Executable, q.Fixed)
	}
	if q.AmountIn != "0.1" || q.AmountInBaseUnits != "100000000000000000" {
		t.Fatalf("amount in = %q / %q", q.AmountIn, q.AmountInBaseUnits)
	}
	if q.AmountOut != "146.397573" || q.AmountOutBaseUnits != "146397573" {
		t.Fatalf("amount out = %q / %q", q.AmountOut, q.AmountOutBaseUnits)
	}
	if q.AmountInUSD != "147.0950" || q.AmountOutUSD != "146.3594" {
		t.Fatalf("usd amounts = %q / %q", q.AmountInUSD, q.AmountOutUSD)
	}
	if q.ETA != 6 {
		t.Fatalf("ETA=%d want 6", q.ETA)
	}
	if q.Fees.GasUSD != "0.0139" || q.Fees.ProtocolFeeUSD != "0.3677" || q.Fees.TotalUSD != "0.3816" || q.Fees.GasRaw != "140000" {
		t.Fatalf("fees = %+v", q.Fees)
	}
	if len(q.Route) != 2 {
		t.Fatalf("route len=%d want 2: %+v", len(q.Route), q.Route)
	}
	if q.Route[0].Type != "protocol" || q.Route[0].Provider != "Integrator Fee" {
		t.Fatalf("route[0] = %+v", q.Route[0])
	}
	if q.Route[1].Type != "bridge" || q.Route[1].Provider != "Mayan (Swift)" {
		t.Fatalf("route[1] = %+v", q.Route[1])
	}
	if q.Route[1].FromChainID != fromChain.ID || q.Route[1].ToChainID != toChain.ID {
		t.Fatalf("route chains = %s -> %s", q.Route[1].FromChainID, q.Route[1].ToChainID)
	}
	if q.Route[1].AmountOut != "146.397573" || q.Route[1].ETA != 6 {
		t.Fatalf("route[1] amounts = %+v", q.Route[1])
	}
	if len(q.TX) == 0 || !strings.Contains(string(q.TX), "deadbeef") {
		t.Fatalf("tx = %s", string(q.TX))
	}
	if q.Risk.Level != "low" || q.ExpiresAt == nil {
		t.Fatalf("risk/expiry = %+v / %v", q.Risk, q.ExpiresAt)
	}
	if q.FromToken.Symbol != "ETH" || q.ToToken.Symbol != "USDC" {
		t.Fatalf("token refs = %+v / %+v", q.FromToken, q.ToToken)
	}
	if len(q.Raw) == 0 {
		t.Fatal("expected raw response to be stored")
	}
}

func TestGetQuotesPlaceholderAddresses(t *testing.T) {
	var gotQuery map[string]string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotQuery = map[string]string{}
		for key := range r.URL.Query() {
			gotQuery[key] = r.URL.Query().Get(key)
		}
		_, _ = w.Write([]byte(sampleQuoteJSON))
	}))
	defer srv.Close()

	fromChain, toChain, fromToken, toToken := testChainsAndTokens(t)
	p := New(Config{BaseURL: srv.URL})
	quotes, warnings, err := p.GetQuotes(context.Background(), models.QuoteRequest{Amount: "0.1"}, fromChain, toChain, fromToken, toToken)
	if err != nil {
		t.Fatalf("GetQuotes: %v", err)
	}
	if gotQuery["fromAddress"] != evmPlaceholder {
		t.Errorf("fromAddress = %q, want %q", gotQuery["fromAddress"], evmPlaceholder)
	}
	if gotQuery["toAddress"] != solPlaceholder {
		t.Errorf("toAddress = %q, want %q", gotQuery["toAddress"], solPlaceholder)
	}
	if len(warnings) != 2 {
		t.Fatalf("warnings = %v, want 2 placeholder warnings", warnings)
	}
	if len(quotes) != 1 || len(quotes[0].Warnings) != 2 {
		t.Fatalf("quote warnings not propagated: %+v", quotes)
	}
}

func TestGetQuotesSenderProvidedRecipientPlaceholder(t *testing.T) {
	var gotQuery map[string]string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotQuery = map[string]string{}
		for key := range r.URL.Query() {
			gotQuery[key] = r.URL.Query().Get(key)
		}
		_, _ = w.Write([]byte(sampleQuoteJSON))
	}))
	defer srv.Close()

	fromChain, toChain, fromToken, toToken := testChainsAndTokens(t)
	p := New(Config{BaseURL: srv.URL})
	sender := "0x552008c0f6870c2f77e5cC1d2eb9bdff03e30Ea0"
	_, warnings, err := p.GetQuotes(context.Background(), models.QuoteRequest{Amount: "0.1", Sender: sender}, fromChain, toChain, fromToken, toToken)
	if err != nil {
		t.Fatalf("GetQuotes: %v", err)
	}
	if gotQuery["fromAddress"] != sender {
		t.Errorf("fromAddress = %q want sender", gotQuery["fromAddress"])
	}
	if gotQuery["toAddress"] != solPlaceholder {
		t.Errorf("toAddress = %q want %q", gotQuery["toAddress"], solPlaceholder)
	}
	if len(warnings) != 1 {
		t.Fatalf("warnings = %v want 1", warnings)
	}
}

func TestGetQuotesAPIKeyFeeAndOrder(t *testing.T) {
	var gotQuery map[string]string
	var gotHeader string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotQuery = map[string]string{}
		for key := range r.URL.Query() {
			gotQuery[key] = r.URL.Query().Get(key)
		}
		gotHeader = r.Header.Get("x-lifi-api-key")
		_, _ = w.Write([]byte(sampleQuoteJSON))
	}))
	defer srv.Close()

	fromChain, toChain, fromToken, toToken := testChainsAndTokens(t)
	p := New(Config{
		BaseURL:    srv.URL,
		APIKey:     "secret-key",
		Integrator: "swap-test",
		FeePercent: 0.2,
		Order:      "cheapest",
	})
	req := models.QuoteRequest{
		Amount:    "0.1",
		Sender:    "0x552008c0f6870c2f77e5cC1d2eb9bdff03e30Ea0",
		Recipient: "9WzDXwBbmkg8ZTbNMqUxvQRAyrZzDsGYdLVL9zYtAWWM",
	}
	if _, _, err := p.GetQuotes(context.Background(), req, fromChain, toChain, fromToken, toToken); err != nil {
		t.Fatalf("GetQuotes: %v", err)
	}
	if gotHeader != "secret-key" {
		t.Errorf("API key header = %q", gotHeader)
	}
	if gotQuery["integrator"] != "swap-test" || gotQuery["fee"] != "0.002" {
		t.Errorf("integrator/fee = %q/%q", gotQuery["integrator"], gotQuery["fee"])
	}
	if gotQuery["order"] != "CHEAPEST" {
		t.Errorf("order = %q want CHEAPEST", gotQuery["order"])
	}

	req.IntegratorFee = 0.3
	req.Slippage = 1
	if _, _, err := p.GetQuotes(context.Background(), req, fromChain, toChain, fromToken, toToken); err != nil {
		t.Fatalf("GetQuotes with request fee: %v", err)
	}
	if gotQuery["fee"] != "0.003" {
		t.Errorf("request fee override = %q want 0.003", gotQuery["fee"])
	}
	if gotQuery["slippage"] != "0.01" {
		t.Errorf("slippage = %q want 0.01", gotQuery["slippage"])
	}
}

func TestGetQuotesFeeWithoutIntegrator(t *testing.T) {
	var gotQuery map[string]string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotQuery = map[string]string{}
		for key := range r.URL.Query() {
			gotQuery[key] = r.URL.Query().Get(key)
		}
		_, _ = w.Write([]byte(sampleQuoteJSON))
	}))
	defer srv.Close()

	fromChain, toChain, fromToken, toToken := testChainsAndTokens(t)
	p := New(Config{BaseURL: srv.URL, FeePercent: 0.2})
	req := models.QuoteRequest{
		Amount:    "0.1",
		Sender:    "0x552008c0f6870c2f77e5cC1d2eb9bdff03e30Ea0",
		Recipient: "9WzDXwBbmkg8ZTbNMqUxvQRAyrZzDsGYdLVL9zYtAWWM",
	}
	_, warnings, err := p.GetQuotes(context.Background(), req, fromChain, toChain, fromToken, toToken)
	if err != nil {
		t.Fatalf("GetQuotes: %v", err)
	}
	if _, ok := gotQuery["fee"]; ok {
		t.Errorf("unexpected fee param %q", gotQuery["fee"])
	}
	found := false
	for _, w := range warnings {
		if strings.Contains(w, "fee ignored") {
			found = true
		}
	}
	if !found {
		t.Fatalf("expected fee ignored warning, got %v", warnings)
	}
}

func TestGetQuotesNoTransactionRequest(t *testing.T) {
	body := strings.Replace(sampleQuoteJSON, `"transactionRequest": {"to":"0x1231DEB6f5749EF6cE6943a275A1D3E7486F4EaE","data":"0xdeadbeef","value":"100000000000000000","from":"0x552008c0f6870c2f77e5cC1d2eb9bdff03e30Ea0","chainId":42161,"gasLimit":"250000"},`, `"transactionRequest": null,`, 1)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(body))
	}))
	defer srv.Close()

	fromChain, toChain, fromToken, toToken := testChainsAndTokens(t)
	p := New(Config{BaseURL: srv.URL})
	quotes, _, err := p.GetQuotes(context.Background(), models.QuoteRequest{
		Amount:    "0.1",
		Sender:    "0x552008c0f6870c2f77e5cC1d2eb9bdff03e30Ea0",
		Recipient: "9WzDXwBbmkg8ZTbNMqUxvQRAyrZzDsGYdLVL9zYtAWWM",
	}, fromChain, toChain, fromToken, toToken)
	if err != nil {
		t.Fatalf("GetQuotes: %v", err)
	}
	if len(quotes) != 1 {
		t.Fatalf("quotes len=%d", len(quotes))
	}
	if quotes[0].Executable {
		t.Fatal("quote without transactionRequest must not be executable")
	}
	if quotes[0].Risk.Level != "medium" {
		t.Fatalf("risk level = %q want medium", quotes[0].Risk.Level)
	}
}

func TestGetQuotesErrors(t *testing.T) {
	fromChain, toChain, fromToken, toToken := testChainsAndTokens(t)
	validReq := models.QuoteRequest{
		Amount:    "0.1",
		Sender:    "0x552008c0f6870c2f77e5cC1d2eb9bdff03e30Ea0",
		Recipient: "9WzDXwBbmkg8ZTbNMqUxvQRAyrZzDsGYdLVL9zYtAWWM",
	}

	cases := []struct {
		name    string
		status  int
		body    string
		wantErr string
	}{
		{"bad request", http.StatusBadRequest, `{"message":"No available quotes for the requested transfer","code":1001}`, "No available quotes"},
		{"rate limited", http.StatusTooManyRequests, `{"message":"Too many requests","code":429}`, "rate limited"},
		{"server error", http.StatusInternalServerError, `oops`, "status=500"},
		{"invalid json", http.StatusOK, `{`, "invalid JSON"},
		{"missing toAmount", http.StatusOK, `{"estimate":{"toAmount":""}}`, "missing estimate.toAmount"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.WriteHeader(tc.status)
				_, _ = w.Write([]byte(tc.body))
			}))
			defer srv.Close()
			p := New(Config{BaseURL: srv.URL})
			_, _, err := p.GetQuotes(context.Background(), validReq, fromChain, toChain, fromToken, toToken)
			if err == nil {
				t.Fatalf("expected error containing %q", tc.wantErr)
			}
			if !strings.Contains(err.Error(), tc.wantErr) {
				t.Fatalf("error = %v, want substring %q", err, tc.wantErr)
			}
		})
	}
}

func TestGetQuotesMarksRouteGapsAsNoRoute(t *testing.T) {
	fromChain, toChain, fromToken, toToken := testChainsAndTokens(t)
	validReq := models.QuoteRequest{
		Amount:    "0.1",
		Sender:    "0x552008c0f6870c2f77e5cC1d2eb9bdff03e30Ea0",
		Recipient: "9WzDXwBbmkg8ZTbNMqUxvQRAyrZzDsGYdLVL9zYtAWWM",
	}

	cases := []struct {
		name        string
		status      int
		body        string
		wantNoRoute bool
	}{
		{"no route", http.StatusUnprocessableEntity, `{"message":"None of the available routes could successfully generate a tx","code":1001}`, true},
		{"quote failed", http.StatusFailedDependency, `{"message":"Failed to get quote","code":1008}`, true},
		{"upstream down", http.StatusInternalServerError, `oops`, false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.WriteHeader(tc.status)
				_, _ = w.Write([]byte(tc.body))
			}))
			defer srv.Close()
			p := New(Config{BaseURL: srv.URL})
			_, _, err := p.GetQuotes(context.Background(), validReq, fromChain, toChain, fromToken, toToken)
			if err == nil {
				t.Fatal("expected error")
			}
			if got := errors.Is(err, models.ErrNoRoute); got != tc.wantNoRoute {
				t.Fatalf("errors.Is(ErrNoRoute) = %v, want %v (err=%v)", got, tc.wantNoRoute, err)
			}
		})
	}

	tonChain, ok := chains.Resolve("ton")
	if !ok {
		t.Fatal("resolve ton")
	}
	tonToken, ok := tokens.Find(tonChain.ID, "TON")
	if !ok {
		t.Fatal("find TON")
	}
	p := New(Config{BaseURL: "http://127.0.0.1:1"})
	_, _, err := p.GetQuotes(context.Background(), validReq, tonChain, toChain, tonToken, toToken)
	if !errors.Is(err, models.ErrNoRoute) {
		t.Fatalf("unsupported chain err = %v, want ErrNoRoute", err)
	}
}

func TestGetQuotesInvalidInputs(t *testing.T) {
	fromChain, toChain, fromToken, toToken := testChainsAndTokens(t)
	p := New(Config{BaseURL: "http://127.0.0.1:1"})
	base := models.QuoteRequest{
		Amount:    "0.1",
		Sender:    "0x552008c0f6870c2f77e5cC1d2eb9bdff03e30Ea0",
		Recipient: "9WzDXwBbmkg8ZTbNMqUxvQRAyrZzDsGYdLVL9zYtAWWM",
	}

	badAmount := base
	badAmount.Amount = "abc"
	if _, _, err := p.GetQuotes(context.Background(), badAmount, fromChain, toChain, fromToken, toToken); err == nil {
		t.Error("expected error for invalid amount")
	}
	zeroAmount := base
	zeroAmount.Amount = "0"
	if _, _, err := p.GetQuotes(context.Background(), zeroAmount, fromChain, toChain, fromToken, toToken); err == nil {
		t.Error("expected error for zero amount")
	}
	badSlippage := base
	badSlippage.Slippage = 99
	if _, _, err := p.GetQuotes(context.Background(), badSlippage, fromChain, toChain, fromToken, toToken); err == nil {
		t.Error("expected error for slippage")
	}
	unknown := chains.Chain{ID: "unknown:1", Name: "Unknown", Family: chains.FamilyEVM}
	if _, _, err := p.GetQuotes(context.Background(), base, unknown, toChain, fromToken, toToken); err == nil {
		t.Error("expected error for unsupported chain")
	}
	emptyToken := tokens.Token{ChainID: fromChain.ID, Address: "", Symbol: "X", Decimals: 18}
	if _, _, err := p.GetQuotes(context.Background(), base, fromChain, toChain, emptyToken, toToken); err == nil {
		t.Error("expected error for token without address")
	}
}

func TestNativeTokenAddresses(t *testing.T) {
	ethChain, _ := chains.Resolve("ethereum")
	solChain, _ := chains.Resolve("solana")
	btcChain, _ := chains.Resolve("bitcoin")
	tronChain, _ := chains.Resolve("tron")

	eth, _ := tokens.Find(ethChain.ID, "ETH")
	sol, _ := tokens.Find(solChain.ID, "SOL")
	btc, _ := tokens.Find(btcChain.ID, "BTC")
	trx, _ := tokens.Find(tronChain.ID, "TRX")

	if got, err := lifiTokenAddress(ethChain, eth); err != nil || got != evmNativeAddress {
		t.Fatalf("EVM native = (%q, %v)", got, err)
	}
	if got, err := lifiTokenAddress(solChain, sol); err != nil || got != solNativeAddress {
		t.Fatalf("Solana native = (%q, %v)", got, err)
	}
	if got, err := lifiTokenAddress(btcChain, btc); err != nil || got != btcNativeAddress {
		t.Fatalf("Bitcoin native = (%q, %v)", got, err)
	}
	if got, err := lifiTokenAddress(tronChain, trx); err != nil || got != tronNativeAddress {
		t.Fatalf("Tron native = (%q, %v)", got, err)
	}
	if got := placeholderAddress(ethChain); got != evmPlaceholder {
		t.Errorf("EVM placeholder = %q", got)
	}
	if got := placeholderAddress(solChain); got != solPlaceholder {
		t.Errorf("Solana placeholder = %q", got)
	}
	if got := placeholderAddress(btcChain); got != btcPlaceholder {
		t.Errorf("Bitcoin placeholder = %q", got)
	}
	if got := placeholderAddress(tronChain); got != tronPlaceholder {
		t.Errorf("Tron placeholder = %q", got)
	}
}

func TestChainIDMappings(t *testing.T) {
	cases := map[string]string{
		"ethereum":  "1",
		"arbitrum":  "42161",
		"base":      "8453",
		"bsc":       "56",
		"polygon":   "137",
		"optimism":  "10",
		"avalanche": "43114",
		"solana":    "1151111081099710",
		"bitcoin":   "20000000000001",
		"tron":      "728126428",
	}
	for alias, want := range cases {
		c, ok := chains.Resolve(alias)
		if !ok {
			t.Fatalf("resolve %s", alias)
		}
		got, err := lifiChainID(c)
		if err != nil || got != want {
			t.Errorf("lifiChainID(%s) = (%q, %v), want %q", alias, got, err, want)
		}
	}
	if got := chainIDFromLifi(42161); got != "eip155:42161" {
		t.Errorf("chainIDFromLifi(42161) = %q", got)
	}
	if got := chainIDFromLifi(1151111081099710); got != "solana:5eykt4UsFv8P8NJdTREpY1vzqKqZKvdp" {
		t.Errorf("chainIDFromLifi(solana) = %q", got)
	}
	if got := chainIDFromLifi(728126428); got != "tron:728126428" {
		t.Errorf("chainIDFromLifi(tron) = %q", got)
	}
}

func TestGetQuotesTronSource(t *testing.T) {
	var gotQuery map[string]string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotQuery = map[string]string{}
		for key := range r.URL.Query() {
			gotQuery[key] = r.URL.Query().Get(key)
		}
		_, _ = w.Write([]byte(sampleQuoteJSON))
	}))
	defer srv.Close()

	fromChain, ok := chains.Resolve("tron")
	if !ok {
		t.Fatal("resolve tron")
	}
	toChain, ok := chains.Resolve("ethereum")
	if !ok {
		t.Fatal("resolve ethereum")
	}
	usdt, ok := tokens.Find(fromChain.ID, "USDT")
	if !ok {
		t.Fatal("find USDT on tron")
	}
	eth, ok := tokens.Find(toChain.ID, "ETH")
	if !ok {
		t.Fatal("find ETH on ethereum")
	}

	p := New(Config{BaseURL: srv.URL})
	quotes, warnings, err := p.GetQuotes(context.Background(), models.QuoteRequest{Amount: "100"}, fromChain, toChain, usdt, eth)
	if err != nil {
		t.Fatalf("GetQuotes: %v", err)
	}
	if gotQuery["fromChain"] != "728126428" || gotQuery["toChain"] != "1" {
		t.Errorf("chains = %q -> %q, want 728126428 -> 1", gotQuery["fromChain"], gotQuery["toChain"])
	}
	if gotQuery["fromToken"] != "TR7NHqjeKQxGTCi8q8ZY4pL8otSzgjLj6t" {
		t.Errorf("fromToken = %q", gotQuery["fromToken"])
	}
	if gotQuery["fromAddress"] != tronPlaceholder {
		t.Errorf("fromAddress = %q, want %q", gotQuery["fromAddress"], tronPlaceholder)
	}
	if gotQuery["toAddress"] != evmPlaceholder {
		t.Errorf("toAddress = %q, want %q", gotQuery["toAddress"], evmPlaceholder)
	}
	if len(warnings) != 2 {
		t.Fatalf("warnings = %v, want 2 placeholder warnings", warnings)
	}
	if len(quotes) != 1 || quotes[0].FromChainID != "tron:728126428" || quotes[0].ToChainID != "eip155:1" {
		t.Fatalf("quotes = %+v", quotes)
	}
}

func TestConfigFromEnv(t *testing.T) {
	t.Setenv("SWAP_LIFI_BASE_URL", "https://example.test")
	t.Setenv("SWAP_LIFI_API_KEY", "k")
	t.Setenv("SWAP_LIFI_INTEGRATOR", "swap")
	t.Setenv("SWAP_LIFI_FEE_PERCENT", "0.25")
	t.Setenv("SWAP_LIFI_ORDER", "fastest")
	t.Setenv("SWAP_LIFI_TIMEOUT_MS", "5000")
	cfg := ConfigFromEnv()
	if cfg.BaseURL != "https://example.test" || cfg.APIKey != "k" || cfg.Integrator != "swap" {
		t.Fatalf("cfg = %+v", cfg)
	}
	if cfg.FeePercent != 0.25 || cfg.Order != "FASTEST" || cfg.Timeout != 5*time.Second {
		t.Fatalf("cfg = %+v", cfg)
	}

	t.Setenv("SWAP_LIFI_FEE_PERCENT", "not-a-number")
	t.Setenv("SWAP_LIFI_TIMEOUT_MS", "-1")
	cfg = ConfigFromEnv()
	if cfg.FeePercent != 0 || cfg.Timeout != 0 {
		t.Fatalf("invalid env should be ignored: %+v", cfg)
	}
}

func TestSumDecimals(t *testing.T) {
	cases := []struct {
		values []string
		want   string
	}{
		{[]string{"0.3677", "0.0139"}, "0.3816"},
		{[]string{"1", "2.5"}, "3.5"},
		{[]string{"", "abc"}, ""},
		{[]string{"0.00"}, "0"},
	}
	for _, tc := range cases {
		if got := sumDecimals(tc.values...); got != tc.want {
			t.Errorf("sumDecimals(%v) = %q want %q", tc.values, got, tc.want)
		}
	}
}

func TestRawResponseIsValidJSON(t *testing.T) {
	var out quoteResponse
	if err := json.Unmarshal([]byte(sampleQuoteJSON), &out); err != nil {
		t.Fatalf("sample fixture invalid: %v", err)
	}
}

func TestBuildSwapNative(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(sampleQuoteJSON))
	}))
	defer srv.Close()

	fromChain, toChain, fromToken, toToken := testChainsAndTokens(t)
	sender := "0x552008c0f6870c2f77e5cC1d2eb9bdff03e30Ea0"
	recipient := "9WzDXwBbmkg8ZTbNMqUxvQRAyrZzDsGYdLVL9zYtAWWM"
	p := New(Config{BaseURL: srv.URL})
	req := models.SwapBuildRequest{
		QuoteRequest: models.QuoteRequest{Amount: "0.1", Sender: sender, Recipient: recipient},
		Provider:     "lifi",
	}
	resp, warnings, err := p.BuildSwap(context.Background(), req, fromChain, toChain, fromToken, toToken)
	if err != nil {
		t.Fatalf("BuildSwap: %v", err)
	}
	if len(warnings) != 0 {
		t.Fatalf("warnings = %v", warnings)
	}
	if resp.Provider != "lifi" || resp.ProviderType != "crosschain" {
		t.Fatalf("provider = %+v", resp)
	}
	if resp.Bridge != "mayan" {
		t.Fatalf("Bridge = %q want mayan", resp.Bridge)
	}
	if resp.AmountOut != "146.397573" || resp.AmountOutMin != "145.665585" {
		t.Fatalf("amounts = %+v", resp)
	}
	if resp.Approval != nil {
		t.Fatalf("native ETH should not need approval: %+v", resp.Approval)
	}
	tx := resp.Transaction
	if tx.Type != "evm" || tx.ChainID != "42161" || tx.From != sender {
		t.Fatalf("tx identity = %+v", tx)
	}
	if tx.To != "0x1231DEB6f5749EF6cE6943a275A1D3E7486F4EaE" || tx.Data != "0xdeadbeef" {
		t.Fatalf("tx target/data = %+v", tx)
	}
	if tx.Value != "0x16345785d8a0000" || tx.GasLimit != "0x3d090" {
		t.Fatalf("tx quantities = %+v", tx)
	}
	if len(tx.Raw) == 0 || len(resp.Raw) == 0 {
		t.Fatal("expected raw transaction/response to be preserved")
	}
}

func TestBuildSwapERC20Approval(t *testing.T) {
	body := strings.ReplaceAll(sampleQuoteJSON, "100000000000000000", "1000000")
	body = strings.ReplaceAll(body, `"symbol": "ETH"`, `"symbol": "USDC"`)
	body = strings.ReplaceAll(body, `"decimals": 18`, `"decimals": 6`)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(body))
	}))
	defer srv.Close()

	fromChain, _ := chains.Resolve("arbitrum")
	toChain, _ := chains.Resolve("solana")
	fromToken, _ := tokens.Find(fromChain.ID, "USDC")
	toToken, _ := tokens.Find(toChain.ID, "USDC")
	sender := "0x552008c0f6870c2f77e5cC1d2eb9bdff03e30Ea0"
	recipient := "9WzDXwBbmkg8ZTbNMqUxvQRAyrZzDsGYdLVL9zYtAWWM"
	p := New(Config{BaseURL: srv.URL})
	resp, _, err := p.BuildSwap(context.Background(), models.SwapBuildRequest{
		QuoteRequest: models.QuoteRequest{Amount: "1", Sender: sender, Recipient: recipient},
		Provider:     "lifi",
	}, fromChain, toChain, fromToken, toToken)
	if err != nil {
		t.Fatalf("BuildSwap: %v", err)
	}
	if resp.Approval == nil {
		t.Fatal("expected ERC20 approval payload")
	}
	if resp.Approval.Token != fromToken.Address || resp.Approval.Spender == "" {
		t.Fatalf("approval metadata = %+v", resp.Approval)
	}
	atx := resp.Approval.Transaction
	if atx.Type != "evm" || atx.To != fromToken.Address || !strings.HasPrefix(atx.Data, "0x095ea7b3") {
		t.Fatalf("approval tx = %+v", atx)
	}
}

func TestBuildSwapValidation(t *testing.T) {
	fromChain, toChain, fromToken, toToken := testChainsAndTokens(t)
	p := New(Config{BaseURL: "http://127.0.0.1:1"})
	sender := "0x552008c0f6870c2f77e5cC1d2eb9bdff03e30Ea0"
	recipient := "9WzDXwBbmkg8ZTbNMqUxvQRAyrZzDsGYdLVL9zYtAWWM"

	_, _, err := p.BuildSwap(context.Background(), models.SwapBuildRequest{
		QuoteRequest: models.QuoteRequest{Amount: "0.1", Sender: sender},
	}, fromChain, toChain, fromToken, toToken)
	if err == nil || !strings.Contains(err.Error(), "sender and recipient") {
		t.Fatalf("missing recipient error = %v", err)
	}

	bitcoin, ok := chains.Resolve("bitcoin")
	if !ok {
		t.Fatal("resolve bitcoin")
	}
	btcToken, ok := tokens.Find(bitcoin.ID, "BTC")
	if !ok {
		t.Fatal("find BTC on bitcoin")
	}
	_, _, err = p.BuildSwap(context.Background(), models.SwapBuildRequest{
		QuoteRequest: models.QuoteRequest{Amount: "1", Sender: sender, Recipient: recipient},
	}, bitcoin, fromChain, btcToken, fromToken)
	if err == nil || !strings.Contains(err.Error(), "EVM and Solana source") {
		t.Fatalf("unsupported source error = %v", err)
	}
}

func TestBuildSwapSolanaSource(t *testing.T) {
	txBytes := make([]byte, 120)
	txBytes[0] = 1
	encodedTx := base64.StdEncoding.EncodeToString(txBytes)
	const (
		prefix = `{
			"id":"sol-src-1",
			"type":"lifi",
			"tool":"near",
			"toolDetails":{"key":"near","name":"NEAR Intents"},
			"action":{"fromChainId":1151111081099710,"toChainId":42161,"fromToken":{"address":"11111111111111111111111111111111","symbol":"SOL","decimals":9},"toToken":{"address":"0x0000000000000000000000000000000000000000","symbol":"ETH","decimals":18},"fromAmount":"100000000"},
			"estimate":{"fromAmount":"100000000","toAmount":"3889686071480835","toAmountMin":"3870237641123430","executionDuration":19,"approvalAddress":"0x1231DEB6f5749EF6cE6943a275A1D3E7486F4EaE"},
			"transactionRequest":{"data":"`
		suffix = `","svmTransactionVersion":0},
			"transactionId":"sol-abc"
		}`
	)
	var gotQuery map[string]string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/v1/quote" {
			t.Fatalf("path = %q", r.URL.Path)
		}
		gotQuery = map[string]string{}
		for key := range r.URL.Query() {
			gotQuery[key] = r.URL.Query().Get(key)
		}
		_, _ = w.Write([]byte(prefix + encodedTx + suffix))
	}))
	defer srv.Close()

	fromChain, ok := chains.Resolve("solana")
	if !ok {
		t.Fatal("resolve solana")
	}
	toChain, ok := chains.Resolve("arbitrum")
	if !ok {
		t.Fatal("resolve arbitrum")
	}
	fromToken, ok := tokens.Find(fromChain.ID, "SOL")
	if !ok {
		t.Fatal("find SOL")
	}
	toToken, ok := tokens.Find(toChain.ID, "ETH")
	if !ok {
		t.Fatal("find ETH on arbitrum")
	}
	sender := "9WzDXwBbmkg8ZTbNMqUxvQRAyrZzDsGYdLVL9zYtAWWM"
	recipient := "0x552008c0f6870c2f77e5cC1d2eb9bdff03e30Ea0"
	p := New(Config{BaseURL: srv.URL})
	resp, warnings, err := p.BuildSwap(context.Background(), models.SwapBuildRequest{
		QuoteRequest: models.QuoteRequest{Amount: "0.1", Slippage: 0.5, Sender: sender, Recipient: recipient},
		Provider:     "lifi",
	}, fromChain, toChain, fromToken, toToken)
	if err != nil {
		t.Fatalf("BuildSwap: %v", err)
	}
	if len(warnings) != 0 {
		t.Fatalf("warnings = %v", warnings)
	}
	if gotQuery["fromChain"] != "1151111081099710" || gotQuery["toChain"] != "42161" || gotQuery["fromToken"] != solNativeAddress {
		t.Fatalf("query = %v", gotQuery)
	}
	if gotQuery["fromAddress"] != sender || gotQuery["toAddress"] != recipient || gotQuery["fromAmount"] != "100000000" {
		t.Fatalf("address/amount query = %v", gotQuery)
	}
	if resp.Provider != "lifi" || resp.ProviderType != "crosschain" || resp.Bridge != "near" {
		t.Fatalf("resp = %+v", resp)
	}
	if resp.AmountIn != "0.1" || resp.AmountOut != "0.003889686071480835" || resp.AmountOutMin != "0.00387023764112343" {
		t.Fatalf("amounts = %+v", resp)
	}
	if resp.Approval != nil {
		t.Fatalf("unexpected approval: %+v", resp.Approval)
	}
	tx := resp.Transaction
	if tx.Type != "solana" || tx.ChainID != fromChain.ID || tx.From != sender || tx.To != "" {
		t.Fatalf("tx identity = %+v", tx)
	}
	if tx.Encoding != "base64" || tx.Data != encodedTx || len(tx.Raw) == 0 {
		t.Fatalf("tx payload = %+v", tx)
	}
}

func TestBuildSwapChainMismatch(t *testing.T) {
	body := strings.Replace(sampleQuoteJSON, `"chainId":42161,"gasLimit":"250000"`, `"chainId":1,"gasLimit":"250000"`, 1)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(body))
	}))
	defer srv.Close()
	fromChain, toChain, fromToken, toToken := testChainsAndTokens(t)
	p := New(Config{BaseURL: srv.URL})
	_, _, err := p.BuildSwap(context.Background(), models.SwapBuildRequest{
		QuoteRequest: models.QuoteRequest{
			Amount:    "0.1",
			Sender:    "0x552008c0f6870c2f77e5cC1d2eb9bdff03e30Ea0",
			Recipient: "9WzDXwBbmkg8ZTbNMqUxvQRAyrZzDsGYdLVL9zYtAWWM",
		},
	}, fromChain, toChain, fromToken, toToken)
	if err == nil || !strings.Contains(err.Error(), "does not match source chain") {
		t.Fatalf("chain mismatch error = %v", err)
	}
}

func TestGetStatusDone(t *testing.T) {
	const statusBody = `{
	  "sending": {
	    "txHash": "0xsrc",
	    "txLink": "https://arbiscan.io/tx/0xsrc",
	    "amount": "100000000000000000",
	    "token": {"address":"0x0000000000000000000000000000000000000000","symbol":"ETH","decimals":18,"chainId":42161},
	    "chainId": 42161,
	    "timestamp": 1720545119
	  },
	  "receiving": {
	    "txHash": "0xdst",
	    "txLink": "https://solscan.io/tx/0xdst",
	    "amount": "146397573",
	    "token": {"address":"EPjFWdd5AufqSSqeM2qN1xzybapC8G4wEGGkZwyTDt1v","symbol":"USDC","decimals":6,"chainId":1151111081099710},
	    "chainId": 1151111081099710,
	    "timestamp": 1720545999
	  },
	  "tool": "mayan",
	  "status": "DONE",
	  "substatus": "COMPLETED",
	  "substatusMessage": "The transfer is complete.",
	  "lifiExplorerLink": "https://scan.li.fi/tx/0xsrc"
	}`
	var gotQuery map[string]string
	var gotKey string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/v1/status" {
			t.Errorf("path = %q want /v1/status", r.URL.Path)
		}
		gotQuery = map[string]string{}
		for k := range r.URL.Query() {
			gotQuery[k] = r.URL.Query().Get(k)
		}
		gotKey = r.Header.Get("x-lifi-api-key")
		_, _ = w.Write([]byte(statusBody))
	}))
	defer srv.Close()

	p := New(Config{BaseURL: srv.URL, APIKey: "lifi-key"})
	resp, err := p.GetStatus(context.Background(), models.SwapStatusRequest{
		Provider:    "lifi",
		TxHash:      "0xsrc",
		Bridge:      "mayan",
		FromChainID: "eip155:42161",
		ToChainID:   "solana",
	})
	if err != nil {
		t.Fatalf("GetStatus: %v", err)
	}
	if gotQuery["txHash"] != "0xsrc" || gotQuery["bridge"] != "mayan" {
		t.Fatalf("query = %v", gotQuery)
	}
	if gotQuery["fromChain"] != "42161" || gotQuery["toChain"] != "1151111081099710" {
		t.Fatalf("chain query = %v", gotQuery)
	}
	if gotKey != "lifi-key" {
		t.Fatalf("api key header = %q", gotKey)
	}
	if resp.Status != models.SwapStatusDone || resp.Substatus != "COMPLETED" || resp.Tool != "mayan" {
		t.Fatalf("status = %+v", resp)
	}
	if resp.Sending == nil || resp.Sending.Amount != "0.1" || resp.Sending.ChainID != "eip155:42161" || resp.Sending.TxHash != "0xsrc" {
		t.Fatalf("sending = %+v", resp.Sending)
	}
	if resp.Receiving == nil || resp.Receiving.Amount != "146.397573" || resp.Receiving.ChainID != "solana:5eykt4UsFv8P8NJdTREpY1vzqKqZKvdp" || resp.Receiving.TxHash != "0xdst" {
		t.Fatalf("receiving = %+v", resp.Receiving)
	}
	if resp.Output == nil || resp.Output.Amount != "146.397573" || resp.Output.TokenSymbol != "USDC" {
		t.Fatalf("output = %+v", resp.Output)
	}
	if len(resp.ExplorerURLs) != 1 || resp.ExplorerURLs[0].URL != "https://scan.li.fi/tx/0xsrc" {
		t.Fatalf("explorer_urls = %+v", resp.ExplorerURLs)
	}
}

func TestGetStatusPendingAndNotFound(t *testing.T) {
	t.Run("pending", func(t *testing.T) {
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			_, _ = w.Write([]byte(`{"status":"PENDING","substatus":"WAIT_DESTINATION_TRANSACTION","substatusMessage":"Waiting for bridge","tool":"mayan"}`))
		}))
		defer srv.Close()
		p := New(Config{BaseURL: srv.URL})
		resp, err := p.GetStatus(context.Background(), models.SwapStatusRequest{TxHash: "0xsrc"})
		if err != nil {
			t.Fatalf("GetStatus: %v", err)
		}
		if resp.Status != models.SwapStatusPending || resp.Substatus != "WAIT_DESTINATION_TRANSACTION" || resp.SubstatusMessage != "Waiting for bridge" {
			t.Fatalf("resp = %+v", resp)
		}
	})

	t.Run("404 not found", func(t *testing.T) {
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusNotFound)
			_, _ = w.Write([]byte(`{"message":"transaction not found","code":1003}`))
		}))
		defer srv.Close()
		p := New(Config{BaseURL: srv.URL})
		resp, err := p.GetStatus(context.Background(), models.SwapStatusRequest{TxHash: "0xunknown"})
		if err != nil {
			t.Fatalf("GetStatus: %v", err)
		}
		if resp.Status != models.SwapStatusNotFound || resp.Substatus != "NOT_FOUND" {
			t.Fatalf("resp = %+v", resp)
		}
	})

	t.Run("error status", func(t *testing.T) {
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusBadRequest)
			_, _ = w.Write([]byte(`{"message":"malformed tx hash","code":1011}`))
		}))
		defer srv.Close()
		p := New(Config{BaseURL: srv.URL})
		_, err := p.GetStatus(context.Background(), models.SwapStatusRequest{TxHash: "bad"})
		if err == nil || !strings.Contains(err.Error(), "malformed tx hash") {
			t.Fatalf("error = %v", err)
		}
	})

	t.Run("missing tx hash", func(t *testing.T) {
		p := New(Config{BaseURL: "http://127.0.0.1:1"})
		_, err := p.GetStatus(context.Background(), models.SwapStatusRequest{})
		if err == nil || !strings.Contains(err.Error(), "tx_hash is required") {
			t.Fatalf("error = %v", err)
		}
	})
}
