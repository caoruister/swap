package rango

import (
	"context"
	"encoding/json"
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
  "requestId": "req-123",
  "resultType": "OK",
  "route": {
    "estimatedTimeInSeconds": 45,
    "feeUsd": 0.25,
    "fee": [
      {"amount":"1000000000000000","expenseType":"FROM_SOURCE_WALLET","name":"Network Fee","token":{"blockchain":"ARBITRUM","symbol":"ETH","decimals":18}},
      {"amount":"1000000","expenseType":"DECREASE_FROM_OUTPUT","name":"Swapper Fee","token":{"blockchain":"SOLANA","symbol":"USDC","decimals":6}}
    ],
    "from": {"blockchain":"ARBITRUM","symbol":"ETH","address":null,"decimals":18,"usdPrice":1500.0},
    "to": {"blockchain":"SOLANA","symbol":"USDC","address":"EPjFWdd5AufqSSqeM2qN1xzybapC8G4wEGGkZwyTDt1v","decimals":6,"usdPrice":1.0},
    "outputAmount": "146397573",
    "outputAmountMin": "145665585",
    "outputAmountUsd": 146.3594,
    "priceImpactUsd": 0.12,
    "priceImpactUsdPercent": 0.0011,
    "swapper": {"id":"mayan","title":"Mayan","enabled":true,"logo":"","swapperGroup":"bridge","types":["BRIDGE"]},
    "path": [
      {
        "estimatedTimeInSeconds": 6,
        "expectedOutput": "146397573",
        "from": {"blockchain":"ARBITRUM","symbol":"ETH","decimals":18},
        "inputAmount": "99850000000000000",
        "swapperType": "BRIDGE",
        "swapper": {"id":"mayan","title":"Mayan","enabled":true,"logo":"","swapperGroup":"bridge","types":["BRIDGE"]},
        "to": {"blockchain":"SOLANA","symbol":"USDC","decimals":6}
      }
    ]
  }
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
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/basic/quote" {
			t.Errorf("path = %q, want /basic/quote", r.URL.Path)
		}
		gotQuery = map[string]string{}
		for key := range r.URL.Query() {
			gotQuery[key] = r.URL.Query().Get(key)
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(sampleQuoteJSON))
	}))
	defer srv.Close()

	fromChain, toChain, fromToken, toToken := testChainsAndTokens(t)
	p := New(Config{BaseURL: srv.URL, APIKey: "test-key"})
	quotes, warnings, err := p.GetQuotes(context.Background(), models.QuoteRequest{Amount: "0.1"}, fromChain, toChain, fromToken, toToken)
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
		"from":     "ARBITRUM",
		"to":       "SOLANA--EPjFWdd5AufqSSqeM2qN1xzybapC8G4wEGGkZwyTDt1v",
		"amount":   "100000000000000000",
		"slippage": "0.5",
		"apiKey":   "test-key",
	}
	for k, want := range wantQuery {
		if got := gotQuery[k]; got != want {
			t.Errorf("query %s = %q, want %q", k, got, want)
		}
	}
	if _, ok := gotQuery["referrerFee"]; ok {
		t.Errorf("unexpected referrerFee param %q", gotQuery["referrerFee"])
	}
	if _, ok := gotQuery["referrerCode"]; ok {
		t.Errorf("unexpected referrerCode param %q", gotQuery["referrerCode"])
	}

	q := quotes[0]
	if q.ID != "rango-req-123" || q.Provider != "rango" || q.ProviderType != "crosschain" {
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
	if q.AmountInUSD != "150.00" || q.AmountOutUSD != "146.3594" {
		t.Fatalf("usd amounts = %q / %q", q.AmountInUSD, q.AmountOutUSD)
	}
	if q.ETA != 45 {
		t.Fatalf("ETA=%d want 45", q.ETA)
	}
	if q.Fees.ProtocolFeeUSD != "0.25" || q.Fees.TotalUSD != "0.25" || q.Fees.GasRaw != "1000000000000000" {
		t.Fatalf("fees = %+v", q.Fees)
	}
	if q.PriceImpact != "0.0011%" {
		t.Fatalf("price impact = %q", q.PriceImpact)
	}
	if len(q.Route) != 1 {
		t.Fatalf("route = %+v", q.Route)
	}
	step := q.Route[0]
	if step.Type != "bridge" || step.Provider != "Mayan" {
		t.Fatalf("route step = %+v", step)
	}
	if step.FromChainID != fromChain.ID || step.ToChainID != toChain.ID {
		t.Fatalf("route chains = %s -> %s", step.FromChainID, step.ToChainID)
	}
	if step.AmountIn != "0.09985" || step.AmountOut != "146.397573" || step.ETA != 6 {
		t.Fatalf("route amounts = %+v", step)
	}
	if q.Risk.Level != "low" || q.ExpiresAt == nil {
		t.Fatalf("risk/expiry = %+v / %v", q.Risk, q.ExpiresAt)
	}
	if !q.ExpiresAt.After(time.Now().Add(4 * time.Minute)) {
		t.Fatalf("expiresAt too early: %v", q.ExpiresAt)
	}
	if len(q.TX) != 0 {
		t.Fatalf("Rango quote should not include tx, got %s", string(q.TX))
	}
	if len(q.Raw) == 0 {
		t.Fatal("expected raw response")
	}
}

func TestGetQuotesRequiresAPIKey(t *testing.T) {
	called := false
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		called = true
		_, _ = w.Write([]byte(sampleQuoteJSON))
	}))
	defer srv.Close()
	fromChain, toChain, fromToken, toToken := testChainsAndTokens(t)
	p := New(Config{BaseURL: srv.URL})
	_, _, err := p.GetQuotes(context.Background(), models.QuoteRequest{Amount: "0.1"}, fromChain, toChain, fromToken, toToken)
	if err == nil || !strings.Contains(err.Error(), "API key required") {
		t.Fatalf("error = %v, want API key required", err)
	}
	if called {
		t.Fatal("provider should not call Rango without an API key")
	}
}

func TestGetQuotesResultTypes(t *testing.T) {
	fromChain, toChain, fromToken, toToken := testChainsAndTokens(t)

	t.Run("no route", func(t *testing.T) {
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			_, _ = w.Write([]byte(`{"requestId":"x","resultType":"NO_ROUTE"}`))
		}))
		defer srv.Close()
		p := New(Config{BaseURL: srv.URL, APIKey: "k"})
		_, _, err := p.GetQuotes(context.Background(), models.QuoteRequest{Amount: "0.1"}, fromChain, toChain, fromToken, toToken)
		if err == nil || !strings.Contains(err.Error(), "no route found") {
			t.Fatalf("error = %v, want no route", err)
		}
	})

	t.Run("input limit issue", func(t *testing.T) {
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			_, _ = w.Write([]byte(`{"requestId":"x","resultType":"INPUT_LIMIT_ISSUE","route":{"amountRestriction":{"type":"INCLUSIVE","min":"100","max":"1000"}}}`))
		}))
		defer srv.Close()
		p := New(Config{BaseURL: srv.URL, APIKey: "k"})
		_, _, err := p.GetQuotes(context.Background(), models.QuoteRequest{Amount: "0.1"}, fromChain, toChain, fromToken, toToken)
		if err == nil || !strings.Contains(err.Error(), "outside route limits") || !strings.Contains(err.Error(), "min=100") {
			t.Fatalf("error = %v, want input limit details", err)
		}
	})

	t.Run("high impact", func(t *testing.T) {
		body := strings.Replace(sampleQuoteJSON, `"resultType": "OK"`, `"resultType": "HIGH_IMPACT"`, 1)
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			_, _ = w.Write([]byte(body))
		}))
		defer srv.Close()
		p := New(Config{BaseURL: srv.URL, APIKey: "k"})
		quotes, warnings, err := p.GetQuotes(context.Background(), models.QuoteRequest{Amount: "0.1"}, fromChain, toChain, fromToken, toToken)
		if err != nil {
			t.Fatalf("GetQuotes: %v", err)
		}
		if len(quotes) != 1 {
			t.Fatalf("quotes len=%d", len(quotes))
		}
		if quotes[0].Risk.Level != "medium" {
			t.Fatalf("risk = %+v", quotes[0].Risk)
		}
		found := false
		for _, w := range warnings {
			if strings.Contains(w, "HIGH_IMPACT") {
				found = true
			}
		}
		if !found {
			t.Fatalf("warnings = %v, want HIGH_IMPACT warning", warnings)
		}
	})
}

func TestGetQuotesErrors(t *testing.T) {
	fromChain, toChain, fromToken, toToken := testChainsAndTokens(t)
	validReq := models.QuoteRequest{Amount: "0.1"}

	cases := []struct {
		name    string
		status  int
		body    string
		wantErr string
	}{
		{"bad request", http.StatusBadRequest, `{"error":"Invalid api key","errorCode":1401,"traceId":1}`, "Invalid api key"},
		{"rate limited", http.StatusTooManyRequests, `{"error":"Too many requests","errorCode":1429}`, "rate limited"},
		{"server error", http.StatusInternalServerError, `oops`, "status=500"},
		{"invalid json", http.StatusOK, `{`, "invalid JSON"},
		{"error field", http.StatusOK, `{"error":"Route expired","errorCode":1304}`, "Route expired"},
		{"missing route", http.StatusOK, `{"requestId":"x","resultType":"OK"}`, "missing route"},
		{"missing output", http.StatusOK, `{"requestId":"x","resultType":"OK","route":{}}`, "missing route.outputAmount"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.WriteHeader(tc.status)
				_, _ = w.Write([]byte(tc.body))
			}))
			defer srv.Close()
			p := New(Config{BaseURL: srv.URL, APIKey: "k"})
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

func TestGetQuotesInvalidInputs(t *testing.T) {
	fromChain, toChain, fromToken, toToken := testChainsAndTokens(t)
	p := New(Config{BaseURL: "http://127.0.0.1:1", APIKey: "k"})

	for _, amount := range []string{"abc", "0"} {
		req := models.QuoteRequest{Amount: amount}
		if _, _, err := p.GetQuotes(context.Background(), req, fromChain, toChain, fromToken, toToken); err == nil {
			t.Errorf("expected error for amount %q", amount)
		}
	}
	unknown := chains.Chain{ID: "unknown:1", Name: "Unknown", Family: chains.FamilyEVM}
	if _, _, err := p.GetQuotes(context.Background(), models.QuoteRequest{Amount: "0.1"}, unknown, toChain, fromToken, toToken); err == nil {
		t.Error("expected error for unsupported chain")
	}
	emptyToken := tokens.Token{ChainID: fromChain.ID, Address: "", Symbol: "X", Decimals: 18}
	if _, _, err := p.GetQuotes(context.Background(), models.QuoteRequest{Amount: "0.1"}, fromChain, toChain, emptyToken, toToken); err == nil {
		t.Error("expected error for token without address")
	}
}

func TestGetQuotesSlippageAndFeeParams(t *testing.T) {
	fromChain, toChain, fromToken, toToken := testChainsAndTokens(t)
	var gotQuery map[string]string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotQuery = map[string]string{}
		for key := range r.URL.Query() {
			gotQuery[key] = r.URL.Query().Get(key)
		}
		_, _ = w.Write([]byte(sampleQuoteJSON))
	}))
	defer srv.Close()

	p := New(Config{BaseURL: srv.URL, APIKey: "k", ReferrerCode: "swap-ref", ReferrerFeePercent: 0.2})
	_, warnings, err := p.GetQuotes(context.Background(), models.QuoteRequest{Amount: "0.1"}, fromChain, toChain, fromToken, toToken)
	if err != nil {
		t.Fatalf("GetQuotes: %v", err)
	}
	if gotQuery["slippage"] != "0.5" {
		t.Errorf("default slippage = %q want 0.5", gotQuery["slippage"])
	}
	if gotQuery["referrerFee"] != "0.2" || gotQuery["referrerCode"] != "swap-ref" {
		t.Errorf("referrer = %q/%q", gotQuery["referrerFee"], gotQuery["referrerCode"])
	}
	if len(warnings) != 0 {
		t.Fatalf("warnings = %v", warnings)
	}

	req := models.QuoteRequest{Amount: "0.1", Slippage: 50, IntegratorFee: 5}
	_, warnings, err = p.GetQuotes(context.Background(), req, fromChain, toChain, fromToken, toToken)
	if err != nil {
		t.Fatalf("GetQuotes clamped: %v", err)
	}
	if gotQuery["slippage"] != "30" {
		t.Errorf("clamped slippage = %q want 30", gotQuery["slippage"])
	}
	if gotQuery["referrerFee"] != "3" {
		t.Errorf("clamped referrerFee = %q want 3", gotQuery["referrerFee"])
	}
	if len(warnings) < 2 {
		t.Fatalf("warnings = %v, want clamp warnings", warnings)
	}

	req = models.QuoteRequest{Amount: "0.1", Slippage: 0.001}
	if _, _, err := p.GetQuotes(context.Background(), req, fromChain, toChain, fromToken, toToken); err != nil {
		t.Fatalf("GetQuotes min slippage: %v", err)
	}
	if gotQuery["slippage"] != "0.01" {
		t.Errorf("min slippage = %q want 0.01", gotQuery["slippage"])
	}
}

func TestAssetIdentifiersAndChainMappings(t *testing.T) {
	arb, _ := chains.Resolve("arbitrum")
	sol, _ := chains.Resolve("solana")
	bsc, _ := chains.Resolve("bsc")
	btc, _ := chains.Resolve("bitcoin")
	tron, ok := chains.Resolve("tron")
	if !ok {
		t.Fatal("resolve tron")
	}

	eth, _ := tokens.Find(arb.ID, "ETH")
	usdcArb, _ := tokens.Find(arb.ID, "USDC")
	usdcSol, _ := tokens.Find(sol.ID, "USDC")
	bnb, _ := tokens.Find(bsc.ID, "BNB")
	btcToken, _ := tokens.Find(btc.ID, "BTC")
	trx, _ := tokens.Find(tron.ID, "TRX")
	usdtTron, _ := tokens.Find(tron.ID, "USDT")

	if got, err := rangoAsset(arb, eth); err != nil || got != "ARBITRUM" {
		t.Fatalf("native EVM asset = (%q, %v)", got, err)
	}
	if got, err := rangoAsset(arb, usdcArb); err != nil || got != "ARBITRUM--0xaf88d065e77c8cc2239327c5edb3a432268e5831" {
		t.Fatalf("EVM token asset = (%q, %v)", got, err)
	}
	if got, err := rangoAsset(sol, usdcSol); err != nil || got != "SOLANA--EPjFWdd5AufqSSqeM2qN1xzybapC8G4wEGGkZwyTDt1v" {
		t.Fatalf("Solana token asset = (%q, %v)", got, err)
	}
	if got, err := rangoAsset(bsc, bnb); err != nil || got != "BSC" {
		t.Fatalf("BSC native asset = (%q, %v)", got, err)
	}
	if got, err := rangoAsset(btc, btcToken); err != nil || got != "BTC" {
		t.Fatalf("BTC asset = (%q, %v)", got, err)
	}
	if got, err := rangoAsset(tron, trx); err != nil || got != "TRON" {
		t.Fatalf("TRON native asset = (%q, %v)", got, err)
	}
	if got, err := rangoAsset(tron, usdtTron); err != nil || got != "TRON--TR7NHqjeKQxGTCi8q8ZY4pL8otSzgjLj6t" {
		t.Fatalf("TRON USDT asset = (%q, %v)", got, err)
	}
	if got := chainIDFromRango("TRON"); got != "tron:728126428" {
		t.Errorf("chainIDFromRango(TRON) = %q", got)
	}
	if got := chainIDFromRango("ARBITRUM"); got != "eip155:42161" {
		t.Errorf("chainIDFromRango(ARBITRUM) = %q", got)
	}
	if got := chainIDFromRango("SOLANA"); got != "solana:5eykt4UsFv8P8NJdTREpY1vzqKqZKvdp" {
		t.Errorf("chainIDFromRango(SOLANA) = %q", got)
	}
	if got := chainIDFromRango("UNKNOWN"); got != "rango:unknown" {
		t.Errorf("chainIDFromRango(UNKNOWN) = %q", got)
	}
}

func TestPriceImpactRisk(t *testing.T) {
	body := strings.Replace(sampleQuoteJSON, `"priceImpactUsdPercent": 0.0011`, `"priceImpactUsdPercent": 6.5`, 1)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(body))
	}))
	defer srv.Close()
	fromChain, toChain, fromToken, toToken := testChainsAndTokens(t)
	p := New(Config{BaseURL: srv.URL, APIKey: "k"})
	quotes, _, err := p.GetQuotes(context.Background(), models.QuoteRequest{Amount: "0.1"}, fromChain, toChain, fromToken, toToken)
	if err != nil {
		t.Fatalf("GetQuotes: %v", err)
	}
	if quotes[0].Risk.Level != "medium" || len(quotes[0].Risk.Flags) == 0 {
		t.Fatalf("risk = %+v, want medium with high_price_impact flag", quotes[0].Risk)
	}
	if quotes[0].PriceImpact != "6.5%" {
		t.Fatalf("price impact = %q", quotes[0].PriceImpact)
	}
}

func TestFlexibleNumericFields(t *testing.T) {
	body := `{"requestId":"strnums","resultType":"OK","route":{"estimatedTimeInSeconds":"30","feeUsd":"0.2","from":{"blockchain":"ARBITRUM","symbol":"ETH","decimals":18,"usdPrice":"1500.0"},"to":{"blockchain":"SOLANA","symbol":"USDC","decimals":6},"outputAmount":"146397573","outputAmountMin":"145665585","outputAmountUsd":"146.3594","priceImpactUsd":"-1.14","priceImpactUsdPercent":"-0.0077","path":[]}}`
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(body))
	}))
	defer srv.Close()
	fromChain, toChain, fromToken, toToken := testChainsAndTokens(t)
	p := New(Config{BaseURL: srv.URL, APIKey: "k"})
	quotes, _, err := p.GetQuotes(context.Background(), models.QuoteRequest{Amount: "0.1"}, fromChain, toChain, fromToken, toToken)
	if err != nil {
		t.Fatalf("GetQuotes: %v", err)
	}
	q := quotes[0]
	if q.ETA != 30 || q.AmountOut != "146.397573" || q.AmountOutUSD != "146.3594" {
		t.Fatalf("quote = %+v", q)
	}
	if q.AmountInUSD != "150.00" || q.PriceImpact != "-0.0077%" || q.Fees.ProtocolFeeUSD != "0.2" {
		t.Fatalf("converted fields = %+v", q)
	}
}

func TestConfigFromEnv(t *testing.T) {
	t.Setenv("SWAP_RANGO_BASE_URL", "https://example.test")
	t.Setenv("SWAP_RANGO_API_KEY", "key")
	t.Setenv("SWAP_RANGO_REFERRER_CODE", "ref")
	t.Setenv("SWAP_RANGO_REFERRER_FEE_PERCENT", "0.2")
	t.Setenv("SWAP_RANGO_TIMEOUT_MS", "5000")
	cfg := ConfigFromEnv()
	if cfg.BaseURL != "https://example.test" || cfg.APIKey != "key" || cfg.ReferrerCode != "ref" {
		t.Fatalf("cfg = %+v", cfg)
	}
	if cfg.ReferrerFeePercent != 0.2 || cfg.Timeout != 5*time.Second {
		t.Fatalf("cfg = %+v", cfg)
	}

	t.Setenv("SWAP_RANGO_REFERRER_FEE_PERCENT", "9")
	t.Setenv("SWAP_RANGO_TIMEOUT_MS", "bad")
	cfg = ConfigFromEnv()
	if cfg.ReferrerFeePercent != 0 || cfg.Timeout != 0 {
		t.Fatalf("invalid env should be ignored: %+v", cfg)
	}
}

func TestFormatAndMultiplyHelpers(t *testing.T) {
	if got := formatFloat(146.3594); got != "146.3594" {
		t.Errorf("formatFloat = %q", got)
	}
	if got := formatFloat(mathNaN()); got != "" {
		t.Errorf("formatFloat(NaN) = %q", got)
	}
	if got := multiplyByPrice("0.1", 1500); got != "150.00" {
		t.Errorf("multiplyByPrice = %q", got)
	}
	if got := multiplyByPrice("0.1", 0); got != "" {
		t.Errorf("multiplyByPrice zero price = %q", got)
	}
}

func mathNaN() float64 {
	var f float64
	return f / f
}

func TestSampleFixtureParses(t *testing.T) {
	var out rangoQuoteResponse
	if err := json.Unmarshal([]byte(sampleQuoteJSON), &out); err != nil {
		t.Fatalf("sample fixture invalid: %v", err)
	}
}

const sampleSwapJSON = `{
  "requestId": "swap-123",
  "resultType": "OK",
  "route": {
    "estimatedTimeInSeconds": 45,
    "feeUsd": 0.25,
    "from": {"blockchain":"ARBITRUM","symbol":"ETH","decimals":18,"usdPrice":1500},
    "to": {"blockchain":"SOLANA","symbol":"USDC","decimals":6},
    "outputAmount": "146397573",
    "outputAmountMin": "145665585",
    "outputAmountUsd": 146.3594,
    "path": []
  },
  "tx": {
    "type": "EVM",
    "blockChain": {"chainId": "42161"},
    "from": "0x552008c0f6870c2f77e5cC1d2eb9bdff03e30Ea0",
    "txTo": "0x69460570c93f9DE5E2edbC3052bf10125f0Ca22d",
    "approveTo": "0xaf88d065e77c8cC2239327C5EDb3A432268e5831",
    "approveData": "0x095ea7b300000000000000000000000069460570c93f9de5e2edbc3052bf10125f0ca22d",
    "txData": "0xdeadbeef",
    "value": "0x16345785d8a0000",
    "gasLimit": "0x5208",
    "gasPrice": null,
    "maxFeePerGas": 1000000000,
    "maxPriorityFeePerGas": 500000000
  }
}`

func TestBuildSwapSuccess(t *testing.T) {
	var gotPath string
	var gotQuery map[string]string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotPath = r.URL.Path
		gotQuery = map[string]string{}
		for key := range r.URL.Query() {
			gotQuery[key] = r.URL.Query().Get(key)
		}
		_, _ = w.Write([]byte(sampleSwapJSON))
	}))
	defer srv.Close()

	fromChain, toChain, fromToken, toToken := testChainsAndTokens(t)
	sender := "0x552008c0f6870c2f77e5cC1d2eb9bdff03e30Ea0"
	recipient := "9WzDXwBbmkg8ZTbNMqUxvQRAyrZzDsGYdLVL9zYtAWWM"
	p := New(Config{BaseURL: srv.URL, APIKey: "k"})
	resp, warnings, err := p.BuildSwap(context.Background(), models.SwapBuildRequest{
		QuoteRequest: models.QuoteRequest{Amount: "0.1", Sender: sender, Recipient: recipient},
		Provider:     "rango",
	}, fromChain, toChain, fromToken, toToken)
	if err != nil {
		t.Fatalf("BuildSwap: %v", err)
	}
	if len(warnings) != 0 {
		t.Fatalf("warnings = %v", warnings)
	}
	if gotPath != "/basic/swap" {
		t.Errorf("path = %q want /basic/swap", gotPath)
	}
	if gotQuery["fromAddress"] != sender || gotQuery["toAddress"] != recipient || gotQuery["disableEstimate"] != "true" {
		t.Errorf("query = %+v", gotQuery)
	}
	if resp.Provider != "rango" || resp.ProviderType != "crosschain" || resp.QuoteID != "rango-swap-123" {
		t.Fatalf("resp identity = %+v", resp)
	}
	if resp.ProviderRequestID != "swap-123" {
		t.Fatalf("ProviderRequestID = %q want swap-123", resp.ProviderRequestID)
	}
	if resp.AmountOut != "146.397573" || resp.AmountOutMin != "145.665585" {
		t.Fatalf("amounts = %+v", resp)
	}
	if resp.Approval == nil {
		t.Fatal("expected approval payload")
	}
	if resp.Approval.Transaction.To != "0xaf88d065e77c8cC2239327C5EDb3A432268e5831" || !strings.HasPrefix(resp.Approval.Transaction.Data, "0x095ea7b3") {
		t.Fatalf("approval tx = %+v", resp.Approval.Transaction)
	}
	tx := resp.Transaction
	if tx.Type != "evm" || tx.ChainID != "42161" || tx.From != sender {
		t.Fatalf("tx identity = %+v", tx)
	}
	if tx.To != "0x69460570c93f9DE5E2edbC3052bf10125f0Ca22d" || tx.Data != "0xdeadbeef" {
		t.Fatalf("tx target/data = %+v", tx)
	}
	if tx.Value != "0x16345785d8a0000" || tx.GasLimit != "0x5208" {
		t.Fatalf("tx quantities = %+v", tx)
	}
	if tx.MaxFeePerGas != "0x3b9aca00" || tx.MaxPriorityFeePerGas != "0x1dcd6500" {
		t.Fatalf("tx fee fields = %+v", tx)
	}
	if len(tx.Raw) == 0 || len(resp.Raw) == 0 {
		t.Fatal("expected raw tx/response")
	}
}

func TestBuildSwapNativeNoApproval(t *testing.T) {
	body := strings.Replace(sampleSwapJSON, `"approveTo": "0xaf88d065e77c8cC2239327C5EDb3A432268e5831"`, `"approveTo": null`, 1)
	body = strings.Replace(body, `"approveData": "0x095ea7b300000000000000000000000069460570c93f9de5e2edbc3052bf10125f0ca22d"`, `"approveData": null`, 1)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(body))
	}))
	defer srv.Close()
	fromChain, toChain, fromToken, toToken := testChainsAndTokens(t)
	p := New(Config{BaseURL: srv.URL, APIKey: "k"})
	resp, _, err := p.BuildSwap(context.Background(), models.SwapBuildRequest{
		QuoteRequest: models.QuoteRequest{
			Amount:    "0.1",
			Sender:    "0x552008c0f6870c2f77e5cC1d2eb9bdff03e30Ea0",
			Recipient: "9WzDXwBbmkg8ZTbNMqUxvQRAyrZzDsGYdLVL9zYtAWWM",
		},
	}, fromChain, toChain, fromToken, toToken)
	if err != nil {
		t.Fatalf("BuildSwap: %v", err)
	}
	if resp.Approval != nil {
		t.Fatalf("expected no approval, got %+v", resp.Approval)
	}
}

func TestBuildSwapErrors(t *testing.T) {
	fromChain, toChain, fromToken, toToken := testChainsAndTokens(t)
	req := models.SwapBuildRequest{
		QuoteRequest: models.QuoteRequest{
			Amount:    "0.1",
			Sender:    "0x552008c0f6870c2f77e5cC1d2eb9bdff03e30Ea0",
			Recipient: "9WzDXwBbmkg8ZTbNMqUxvQRAyrZzDsGYdLVL9zYtAWWM",
		},
	}

	t.Run("api key required", func(t *testing.T) {
		p := New(Config{BaseURL: "http://127.0.0.1:1"})
		_, _, err := p.BuildSwap(context.Background(), req, fromChain, toChain, fromToken, toToken)
		if err == nil || !strings.Contains(err.Error(), "API key required") {
			t.Fatalf("error = %v", err)
		}
	})

	t.Run("missing tx", func(t *testing.T) {
		body := strings.Replace(sampleSwapJSON, `"tx": {`, `"tx_removed": {`, 1)
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			_, _ = w.Write([]byte(`{"requestId":"x","resultType":"OK","route":{"outputAmount":"1"}}`))
			_ = body
		}))
		defer srv.Close()
		p := New(Config{BaseURL: srv.URL, APIKey: "k"})
		_, _, err := p.BuildSwap(context.Background(), req, fromChain, toChain, fromToken, toToken)
		if err == nil || !strings.Contains(err.Error(), "missing tx") {
			t.Fatalf("error = %v", err)
		}
	})

	t.Run("non-EVM tx", func(t *testing.T) {
		body := strings.Replace(sampleSwapJSON, `"type": "EVM"`, `"type": "SVM"`, 1)
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			_, _ = w.Write([]byte(body))
		}))
		defer srv.Close()
		p := New(Config{BaseURL: srv.URL, APIKey: "k"})
		_, _, err := p.BuildSwap(context.Background(), req, fromChain, toChain, fromToken, toToken)
		if err == nil || !strings.Contains(err.Error(), "not supported") {
			t.Fatalf("error = %v", err)
		}
	})

	t.Run("chain mismatch", func(t *testing.T) {
		body := strings.Replace(sampleSwapJSON, `"chainId": "42161"`, `"chainId": "1"`, 1)
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			_, _ = w.Write([]byte(body))
		}))
		defer srv.Close()
		p := New(Config{BaseURL: srv.URL, APIKey: "k"})
		_, _, err := p.BuildSwap(context.Background(), req, fromChain, toChain, fromToken, toToken)
		if err == nil || !strings.Contains(err.Error(), "does not match source chain") {
			t.Fatalf("error = %v", err)
		}
	})

	t.Run("http error", func(t *testing.T) {
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusBadRequest)
			_, _ = w.Write([]byte(`{"error":"Bad swap","errorCode":1200}`))
		}))
		defer srv.Close()
		p := New(Config{BaseURL: srv.URL, APIKey: "k"})
		_, _, err := p.BuildSwap(context.Background(), req, fromChain, toChain, fromToken, toToken)
		if err == nil || !strings.Contains(err.Error(), "Bad swap") {
			t.Fatalf("error = %v", err)
		}
	})

	t.Run("non-EVM source", func(t *testing.T) {
		p := New(Config{BaseURL: "http://127.0.0.1:1", APIKey: "k"})
		_, _, err := p.BuildSwap(context.Background(), req, toChain, fromChain, toToken, fromToken)
		if err == nil || !strings.Contains(err.Error(), "EVM source") {
			t.Fatalf("error = %v", err)
		}
	})
}

func TestGetStatusSuccess(t *testing.T) {
	const statusBody = `{
	  "status": "success",
	  "explorerUrl": [
	    {"url":"https://arbiscan.io/tx/0xsrc","description":"Inbound"},
	    {"url":"https://basescan.org/tx/0xdst","description":"Outbound"}
	  ],
	  "output": {
	    "amount": "13550000000000000",
	    "receivedToken": {"blockchain":"BASE","symbol":"ETH","address":null,"decimals":18},
	    "type": "DESIRED_OUTPUT"
	  },
	  "bridgeData": {
	    "srcChainId": 42161,
	    "destChainId": 8453,
	    "srcToken": "0xaf88d065e77c8cC2239327C5EDb3A432268e5831",
	    "destToken": "",
	    "srcTokenAmt": "20000000",
	    "destTokenAmt": "13550000000000000",
	    "srcTokenDecimals": 6,
	    "destTokenDecimals": 18,
	    "srcTxHash": "0xsrc",
	    "destTxHash": "0xdst"
	  }
	}`
	var gotQuery map[string]string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/basic/status" {
			t.Errorf("path = %q want /basic/status", r.URL.Path)
		}
		gotQuery = map[string]string{}
		for k := range r.URL.Query() {
			gotQuery[k] = r.URL.Query().Get(k)
		}
		_, _ = w.Write([]byte(statusBody))
	}))
	defer srv.Close()

	p := New(Config{BaseURL: srv.URL, APIKey: "rango-key"})
	resp, err := p.GetStatus(context.Background(), models.SwapStatusRequest{
		Provider:          "rango",
		TxHash:            "0xsrc",
		ProviderRequestID: "req-123",
		FromChainID:       "eip155:42161",
		ToChainID:         "eip155:8453",
	})
	if err != nil {
		t.Fatalf("GetStatus: %v", err)
	}
	if gotQuery["requestId"] != "req-123" || gotQuery["txId"] != "0xsrc" || gotQuery["apiKey"] != "rango-key" {
		t.Fatalf("query = %v", gotQuery)
	}
	if resp.Status != models.SwapStatusDone || resp.Error != "" || resp.ProviderRequestID != "req-123" {
		t.Fatalf("resp = %+v", resp)
	}
	if resp.Output == nil || resp.Output.Amount != "0.01355" || resp.Output.TokenSymbol != "ETH" || resp.Output.ChainID != "eip155:8453" {
		t.Fatalf("output = %+v", resp.Output)
	}
	if resp.Sending == nil || resp.Sending.Amount != "20" || resp.Sending.TxHash != "0xsrc" || resp.Sending.ChainID != "eip155:42161" || resp.Sending.TokenSymbol != "" {
		t.Fatalf("sending = %+v", resp.Sending)
	}
	if resp.Receiving == nil || resp.Receiving.Amount != "0.01355" || resp.Receiving.TxHash != "0xdst" || resp.Receiving.TokenSymbol != "ETH" {
		t.Fatalf("receiving = %+v", resp.Receiving)
	}
	if len(resp.ExplorerURLs) != 2 || resp.ExplorerURLs[0].Description != "Inbound" {
		t.Fatalf("explorer_urls = %+v", resp.ExplorerURLs)
	}
}

func TestGetStatusRunningAndFailed(t *testing.T) {
	t.Run("running", func(t *testing.T) {
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			_, _ = w.Write([]byte(`{"status":"running"}`))
		}))
		defer srv.Close()
		p := New(Config{BaseURL: srv.URL, APIKey: "k"})
		resp, err := p.GetStatus(context.Background(), models.SwapStatusRequest{TxHash: "0xtx", ProviderRequestID: "req"})
		if err != nil {
			t.Fatalf("GetStatus: %v", err)
		}
		if resp.Status != models.SwapStatusPending || resp.Substatus != "running" {
			t.Fatalf("resp = %+v", resp)
		}
		if resp.Sending == nil || resp.Sending.TxHash != "0xtx" {
			t.Fatalf("sending = %+v", resp.Sending)
		}
	})

	t.Run("failed with diagnosis", func(t *testing.T) {
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			_, _ = w.Write([]byte(`{"status":"failed","error":"bridge failed","diagnosisUrl":"https://example.com/diagnose"}`))
		}))
		defer srv.Close()
		p := New(Config{BaseURL: srv.URL, APIKey: "k"})
		resp, err := p.GetStatus(context.Background(), models.SwapStatusRequest{TxHash: "0xtx", ProviderRequestID: "req"})
		if err != nil {
			t.Fatalf("GetStatus: %v", err)
		}
		if resp.Status != models.SwapStatusFailed || resp.Error != "bridge failed" || resp.DiagnosisURL != "https://example.com/diagnose" {
			t.Fatalf("resp = %+v", resp)
		}
	})

	t.Run("validation errors", func(t *testing.T) {
		p := New(Config{BaseURL: "http://127.0.0.1:1", APIKey: "k"})
		if _, err := p.GetStatus(context.Background(), models.SwapStatusRequest{TxHash: "0xtx"}); err == nil || !strings.Contains(err.Error(), "provider_request_id") {
			t.Fatalf("missing request id error = %v", err)
		}
		if _, err := p.GetStatus(context.Background(), models.SwapStatusRequest{ProviderRequestID: "req"}); err == nil || !strings.Contains(err.Error(), "tx_hash") {
			t.Fatalf("missing tx hash error = %v", err)
		}
		noKey := New(Config{BaseURL: "http://127.0.0.1:1"})
		if _, err := noKey.GetStatus(context.Background(), models.SwapStatusRequest{TxHash: "0xtx", ProviderRequestID: "req"}); err == nil || !strings.Contains(err.Error(), "API key required") {
			t.Fatalf("missing api key error = %v", err)
		}
	})

	t.Run("http error", func(t *testing.T) {
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusBadRequest)
			_, _ = w.Write([]byte(`{"error":"bad request","errorCode":1200}`))
		}))
		defer srv.Close()
		p := New(Config{BaseURL: srv.URL, APIKey: "k"})
		_, err := p.GetStatus(context.Background(), models.SwapStatusRequest{TxHash: "0xtx", ProviderRequestID: "req"})
		if err == nil || !strings.Contains(err.Error(), "bad request") {
			t.Fatalf("error = %v", err)
		}
	})
}
