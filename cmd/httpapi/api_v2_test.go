package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/lfaoro/swap/internal/aggregator"
	"github.com/lfaoro/swap/internal/chains"
	"github.com/lfaoro/swap/internal/models"
	"github.com/lfaoro/swap/internal/providers/crosschain/lifi"
	"github.com/lfaoro/swap/internal/providers/crosschain/rango"
	"github.com/lfaoro/swap/internal/tokens"
)

type apiStubProvider struct {
	quotes   []Quote
	warnings []string
	err      error
	gotReq   *SwapRateRequest
}

func (s *apiStubProvider) GetQuotes(ctx context.Context, req SwapRateRequest) ([]Quote, []string, error) {
	if s.gotReq != nil {
		*s.gotReq = req
	}
	return s.quotes, s.warnings, s.err
}

func withStubProvider(t *testing.T, p QuoteProvider) {
	t.Helper()
	old := quoteProvider
	quoteProvider = p
	t.Cleanup(func() { quoteProvider = old })
}

func TestChainsV2Handler(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, "/v1/chains", nil)
	w := httptest.NewRecorder()
	chainsV2Handler(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("status=%d want 200", w.Code)
	}
	var body struct {
		Chains []chains.Chain `json:"chains"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &body); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if len(body.Chains) != len(chains.All()) {
		t.Fatalf("chains len=%d want %d", len(body.Chains), len(chains.All()))
	}

	w = httptest.NewRecorder()
	chainsV2Handler(w, httptest.NewRequest(http.MethodPost, "/v1/chains", nil))
	if w.Code != http.StatusMethodNotAllowed {
		t.Fatalf("POST status=%d want 405", w.Code)
	}
}

func TestTokensV2Handler(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, "/v1/tokens?chain_id=eip155:42161&q=usdc", nil)
	w := httptest.NewRecorder()
	tokensV2Handler(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("status=%d want 200", w.Code)
	}
	var body struct {
		Tokens []tokens.Token `json:"tokens"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &body); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if len(body.Tokens) != 2 {
		t.Fatalf("tokens len=%d want 2", len(body.Tokens))
	}

	w = httptest.NewRecorder()
	tokensV2Handler(w, httptest.NewRequest(http.MethodGet, "/v1/tokens?chain_id=unknown", nil))
	if w.Code != http.StatusBadRequest {
		t.Fatalf("unknown chain status=%d want 400", w.Code)
	}

	w = httptest.NewRecorder()
	tokensV2Handler(w, httptest.NewRequest(http.MethodGet, "/v1/tokens?chain_id=base&symbol=usdc", nil))
	if w.Code != http.StatusOK {
		t.Fatalf("symbol lookup status=%d want 200", w.Code)
	}
	if err := json.Unmarshal(w.Body.Bytes(), &body); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if len(body.Tokens) != 1 || body.Tokens[0].Symbol != "USDC" {
		t.Fatalf("symbol lookup tokens=%+v", body.Tokens)
	}
}

func TestQuotesV2HandlerValidation(t *testing.T) {
	withStubProvider(t, &apiStubProvider{})

	cases := []struct {
		name string
		body string
	}{
		{"invalid json", `{`},
		{"missing chain", `{"from_token":"ETH","to_token":"USDC","amount":"1"}`},
		{"unsupported token", `{"from_chain_id":"eip155:1","to_chain_id":"eip155:1","from_token":"NOPE","to_token":"USDC","amount":"1"}`},
		{"same token", `{"from_chain_id":"eip155:1","to_chain_id":"eip155:1","from_token":"ETH","to_token":"ETH","amount":"1"}`},
		{"zero amount", `{"from_chain_id":"eip155:1","to_chain_id":"eip155:1","from_token":"ETH","to_token":"USDC","amount":"0"}`},
		{"bad amount", `{"from_chain_id":"eip155:1","to_chain_id":"eip155:1","from_token":"ETH","to_token":"USDC","amount":"abc"}`},
		{"unsupported side", `{"from_chain_id":"eip155:1","to_chain_id":"eip155:1","from_token":"ETH","to_token":"USDC","amount":"1","side":"exact_out"}`},
		{"bad slippage", `{"from_chain_id":"eip155:1","to_chain_id":"eip155:1","from_token":"ETH","to_token":"USDC","amount":"1","slippage":99}`},
		{"invalid sender", `{"from_chain_id":"eip155:1","to_chain_id":"eip155:1","from_token":"ETH","to_token":"USDC","amount":"1","sender":"not-an-address"}`},
		{"invalid recipient", `{"from_chain_id":"eip155:1","to_chain_id":"solana","from_token":"ETH","to_token":"USDC","amount":"1","recipient":"0x552008c0f6870c2f77e5cC1d2eb9bdff03e30Ea0"}`},
		{"invalid tron sender", `{"from_chain_id":"tron:728126428","to_chain_id":"eip155:1","from_token":"USDT","to_token":"USDT","amount":"10","sender":"0x552008c0f6870c2f77e5cC1d2eb9bdff03e30Ea0"}`},
		{"invalid tron recipient", `{"from_chain_id":"eip155:1","to_chain_id":"tron","from_token":"ETH","to_token":"USDT","amount":"1","recipient":"0x552008c0f6870c2f77e5cC1d2eb9bdff03e30Ea0"}`},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodPost, "/v1/quotes", strings.NewReader(tc.body))
			w := httptest.NewRecorder()
			quotesV2Handler(w, req)
			if w.Code != http.StatusBadRequest {
				t.Fatalf("status=%d want 400 body=%s", w.Code, w.Body.String())
			}
		})
	}
}

func TestQuotesV2HandlerSameChainNormalizesAndSorts(t *testing.T) {
	var captured SwapRateRequest
	withSameChainLifiStub(t, staticSameChainLifiQuote("195", "", 45))
	withStubProvider(t, &apiStubProvider{
		gotReq: &captured,
		quotes: []Quote{
			{
				Provider:      "0x",
				AmountFrom:    "100000000000000000",
				AmountTo:      "200000000",
				AmountFromUSD: "300.00",
				AmountToUSD:   "200.00",
				Fixed:         "False",
				Kycrating:     "A",
				Eta:           1,
				Waste:         "gas=21000",
			},
			{
				Provider:      "paraswap",
				AmountFrom:    "100000000000000000",
				AmountTo:      "190000000",
				AmountFromUSD: "300.00",
				AmountToUSD:   "190.00",
				Fixed:         "False",
				Kycrating:     "A",
				Eta:           1,
				Waste:         "0.13",
			},
			{
				Provider:      "MockHTTP",
				AmountFrom:    "0.10000000",
				AmountTo:      "50000.000000",
				AmountFromUSD: "2000.00",
				AmountToUSD:   "1000000000.00",
				Fixed:         "True",
				Kycrating:     "A",
				Eta:           5,
				Waste:         "0.5",
			},
		},
		warnings: []string{"usd prices: using cached market data"},
	})

	body := `{"from_chain_id":"eip155:1","to_chain_id":"eip155:1","from_token":"ETH","to_token":"USDC","amount":"0.1"}`
	req := httptest.NewRequest(http.MethodPost, "/v1/quotes", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	quotesV2Handler(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("status=%d want 200 body=%s", w.Code, w.Body.String())
	}
	if got := w.Header().Get("X-Request-Id"); !strings.HasPrefix(got, "RQ-") {
		t.Fatalf("X-Request-Id = %q, want RQ- prefix", got)
	}
	if captured.ChainID != "1" || captured.NetworkFrom != "Mainnet" || captured.AmountFrom != "0.1" {
		t.Fatalf("captured legacy request = %+v", captured)
	}

	var resp models.QuoteResponse
	if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if len(resp.Quotes) != 4 {
		t.Fatalf("quotes len=%d want 4", len(resp.Quotes))
	}
	if resp.Quotes[0].Provider != "lifi" || resp.Quotes[1].Provider != "0x" || resp.Quotes[2].Provider != "paraswap" || resp.Quotes[3].Provider != "MockHTTP" {
		t.Fatalf("quote order = %s, %s, %s, %s", resp.Quotes[0].Provider, resp.Quotes[1].Provider, resp.Quotes[2].Provider, resp.Quotes[3].Provider)
	}
	best := resp.Quotes[0]
	if !best.Executable || best.ExecutionMode != models.ExecutionModeWallet || best.AmountOut != "195" {
		t.Fatalf("best quote = %+v", best)
	}
	if resp.BestQuoteID != best.ID {
		t.Fatalf("BestQuoteID=%q want %q", resp.BestQuoteID, best.ID)
	}
	legacy := resp.Quotes[1]
	if legacy.Executable || legacy.ExecutionMode != models.ExecutionModeIndicative {
		t.Fatalf("legacy same-chain quote should be indicative: %+v", legacy)
	}
	if legacy.AmountIn != "0.1" || legacy.AmountOut != "200" || legacy.AmountOutBaseUnits != "200000000" {
		t.Fatalf("legacy quote normalization = %+v", legacy)
	}
	if legacy.ETA != 60 {
		t.Fatalf("legacy ETA=%d want 60", legacy.ETA)
	}
	if legacy.FromToken.Symbol != "ETH" || legacy.ToToken.Decimals != 6 {
		t.Fatalf("token refs = %+v / %+v", legacy.FromToken, legacy.ToToken)
	}
	mock := resp.Quotes[3]
	if mock.Executable || mock.ProviderType != "mock" || mock.AmountOut != "50000" {
		t.Fatalf("mock quote should be non-executable normalized: %+v", mock)
	}
	if len(mock.Warnings) == 0 || mock.Risk.Level != "high" {
		t.Fatalf("mock quote should carry risk/warning: %+v", mock)
	}
	joined := strings.Join(resp.Warnings, " | ")
	for _, want := range []string{"usd prices: using cached market data", "0x: indicative quote only", "paraswap: indicative quote only"} {
		if !strings.Contains(joined, want) {
			t.Fatalf("warnings = %q want %q", joined, want)
		}
	}
}

func TestQuotesV2HandlerBSCTokenDecimals(t *testing.T) {
	var captured SwapRateRequest
	withStubProvider(t, &apiStubProvider{
		gotReq: &captured,
		quotes: []Quote{{
			Provider:   "0x",
			AmountFrom: "1000000000000000000",
			AmountTo:   "998000000000000000",
			Fixed:      "False",
			Eta:        1,
		}},
	})

	body := `{"from_chain_id":"eip155:56","to_chain_id":"eip155:56","from_token":"USDC","to_token":"USDT","amount":"1"}`
	req := httptest.NewRequest(http.MethodPost, "/v1/quotes", strings.NewReader(body))
	w := httptest.NewRecorder()
	quotesV2Handler(w, req)
	if w.Code != http.StatusOK {
		t.Fatalf("status=%d body=%s", w.Code, w.Body.String())
	}
	if captured.ChainID != "56" || captured.TickerFrom != "USDC" || captured.TickerTo != "USDT" {
		t.Fatalf("captured = %+v", captured)
	}
	var resp models.QuoteResponse
	if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if len(resp.Quotes) != 1 {
		t.Fatalf("quotes len=%d want 1; warnings=%v", len(resp.Quotes), resp.Warnings)
	}
	if resp.Quotes[0].AmountIn != "1" || resp.Quotes[0].AmountOut != "0.998" {
		t.Fatalf("normalized BSC quote = %+v", resp.Quotes[0])
	}
	if got := tokenDecimalsForChain("56", "USDC"); got != 18 {
		t.Fatalf("tokenDecimalsForChain(56,USDC)=%d want 18", got)
	}
	if got := tokenDecimalsForChain("1", "USDC"); got != 6 {
		t.Fatalf("tokenDecimalsForChain(1,USDC)=%d want 6", got)
	}
}

func TestQuotesV2HandlerCrossChainNoProviders(t *testing.T) {
	withStubProvider(t, &apiStubProvider{})

	body := `{"from_chain_id":"eip155:42161","to_chain_id":"solana","from_token":"ETH","to_token":"USDC","amount":"0.1"}`
	req := httptest.NewRequest(http.MethodPost, "/v1/quotes", strings.NewReader(body))
	w := httptest.NewRecorder()
	quotesV2Handler(w, req)
	if w.Code != http.StatusOK {
		t.Fatalf("status=%d want 200 body=%s", w.Code, w.Body.String())
	}
	var resp models.QuoteResponse
	if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if resp.Quotes == nil || len(resp.Quotes) != 0 {
		t.Fatalf("expected empty non-nil quotes, got %+v", resp.Quotes)
	}
	if len(resp.Warnings) == 0 || !strings.Contains(resp.Warnings[0], "no cross-chain providers configured") {
		t.Fatalf("warnings = %v", resp.Warnings)
	}
	if resp.FromChainID != "eip155:42161" || resp.ToChainID != "solana:5eykt4UsFv8P8NJdTREpY1vzqKqZKvdp" {
		t.Fatalf("chain ids = %s -> %s", resp.FromChainID, resp.ToChainID)
	}
}

func TestQuotesV2HandlerCrossChainLifi(t *testing.T) {
	const lifiResponse = `{
	  "id": "0xabc123",
	  "type": "lifi",
	  "tool": "mayan",
	  "toolDetails": {"key": "mayan", "name": "Mayan (Swift)"},
	  "action": {
	    "fromChainId": 42161,
	    "toChainId": 1151111081099710,
	    "fromAmount": "100000000000000000"
	  },
	  "estimate": {
	    "fromAmount": "100000000000000000",
	    "fromAmountUSD": "147.0950",
	    "toAmount": "146397573",
	    "toAmountMin": "145665585",
	    "toAmountUSD": "146.3594",
	    "executionDuration": 6,
	    "feeCosts": [{"name":"LIFI Fixed Fee","amountUSD":"0.3677","included":true}],
	    "gasCosts": [{"type":"SEND","estimate":"140000","amountUSD":"0.0139"}]
	  },
	  "includedSteps": [
	    {"id":"s2","type":"cross","tool":"mayan","toolDetails":{"key":"mayan","name":"Mayan (Swift)"},"action":{"fromChainId":42161,"toChainId":1151111081099710,"fromToken":{"symbol":"ETH","decimals":18},"toToken":{"symbol":"USDC","decimals":6}},"estimate":{"fromAmount":"100000000000000000","toAmount":"146397573","executionDuration":6}}
	  ],
	  "transactionRequest": {"to":"0x1231DEB6f5749EF6cE6943a275A1D3E7486F4EaE","data":"0xdeadbeef","chainId":42161}
	}`

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/v1/quote" {
			t.Errorf("unexpected LI.FI path %q", r.URL.Path)
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(lifiResponse))
	}))
	defer srv.Close()

	old := crossChainAggregator
	crossChainAggregator = aggregator.NewCrossChainAggregator(aggregator.NamedProvider{
		Name:     "lifi",
		Provider: lifi.New(lifi.Config{BaseURL: srv.URL}),
	})
	t.Cleanup(func() { crossChainAggregator = old })

	body := `{"from_chain_id":"eip155:42161","to_chain_id":"solana","from_token":"ETH","to_token":"USDC","amount":"0.1"}`
	req := httptest.NewRequest(http.MethodPost, "/v1/quotes", strings.NewReader(body))
	w := httptest.NewRecorder()
	quotesV2Handler(w, req)
	if w.Code != http.StatusOK {
		t.Fatalf("status=%d body=%s", w.Code, w.Body.String())
	}

	var resp models.QuoteResponse
	if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if len(resp.Quotes) != 1 {
		t.Fatalf("quotes len=%d want 1; warnings=%v", len(resp.Quotes), resp.Warnings)
	}
	q := resp.Quotes[0]
	if q.Provider != "lifi" || q.ProviderType != "crosschain" || !q.Executable {
		t.Fatalf("unexpected cross-chain quote: %+v", q)
	}
	if q.AmountIn != "0.1" || q.AmountOut != "146.397573" || q.ETA != 6 {
		t.Fatalf("amounts/eta = %+v", q)
	}
	if q.Fees.GasUSD != "0.0139" || q.Fees.ProtocolFeeUSD != "0.3677" || q.Fees.TotalUSD != "0.3816" {
		t.Fatalf("fees = %+v", q.Fees)
	}
	if len(q.Route) != 1 || q.Route[0].Type != "bridge" || q.Route[0].Provider != "Mayan (Swift)" {
		t.Fatalf("route = %+v", q.Route)
	}
	if len(q.TX) == 0 {
		t.Fatal("expected tx payload")
	}
	if resp.BestQuoteID != q.ID {
		t.Fatalf("BestQuoteID=%q want %q", resp.BestQuoteID, q.ID)
	}
	if len(resp.Warnings) == 0 {
		t.Fatal("expected placeholder-address warnings")
	}
}

func TestQuotesV2HandlerCrossChainLifiAndRango(t *testing.T) {
	lifiSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`{
		  "id":"lifi-route",
		  "tool":"mayan",
		  "toolDetails":{"key":"mayan","name":"Mayan (Swift)"},
		  "action":{"fromChainId":42161,"toChainId":1151111081099710,"fromAmount":"100000000000000000"},
		  "estimate":{"fromAmount":"100000000000000000","toAmount":"146000000","toAmountMin":"145000000","toAmountUSD":"146.00","executionDuration":6},
		  "transactionRequest":{"to":"0x1231DEB6f5749EF6cE6943a275A1D3E7486F4EaE","data":"0xdeadbeef","chainId":42161}
		}`))
	}))
	defer lifiSrv.Close()

	rangoSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`{
		  "requestId":"rango-route",
		  "resultType":"OK",
		  "route":{
		    "estimatedTimeInSeconds":30,
		    "feeUsd":0.2,
		    "fee":[{"amount":"1000","name":"Network Fee","token":{"symbol":"ETH","decimals":18}}],
		    "from":{"blockchain":"ARBITRUM","symbol":"ETH","decimals":18,"usdPrice":1500},
		    "to":{"blockchain":"SOLANA","symbol":"USDC","decimals":6},
		    "outputAmount":"146500000",
		    "outputAmountMin":"145800000",
		    "outputAmountUsd":146.5,
		    "path":[{"estimatedTimeInSeconds":30,"expectedOutput":"146500000","inputAmount":"100000000000000000","swapperType":"BRIDGE","swapper":{"id":"mayan","title":"Mayan"},"from":{"blockchain":"ARBITRUM","symbol":"ETH","decimals":18},"to":{"blockchain":"SOLANA","symbol":"USDC","decimals":6}}]
		  }
		}`))
	}))
	defer rangoSrv.Close()

	old := crossChainAggregator
	crossChainAggregator = aggregator.NewCrossChainAggregator(
		aggregator.NamedProvider{Name: "lifi", Provider: lifi.New(lifi.Config{BaseURL: lifiSrv.URL})},
		aggregator.NamedProvider{Name: "rango", Provider: rango.New(rango.Config{BaseURL: rangoSrv.URL, APIKey: "test-key"})},
	)
	t.Cleanup(func() { crossChainAggregator = old })

	body := `{"from_chain_id":"eip155:42161","to_chain_id":"solana","from_token":"ETH","to_token":"USDC","amount":"0.1"}`
	req := httptest.NewRequest(http.MethodPost, "/v1/quotes", strings.NewReader(body))
	w := httptest.NewRecorder()
	quotesV2Handler(w, req)
	if w.Code != http.StatusOK {
		t.Fatalf("status=%d body=%s", w.Code, w.Body.String())
	}
	var resp models.QuoteResponse
	if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if len(resp.Quotes) != 2 {
		t.Fatalf("quotes len=%d want 2; body=%s", len(resp.Quotes), w.Body.String())
	}
	// Rango outputs 146.5 USDC vs LI.FI 146 USDC, so Rango should rank first.
	if resp.Quotes[0].Provider != "rango" || resp.Quotes[1].Provider != "lifi" {
		t.Fatalf("order = %s, %s", resp.Quotes[0].Provider, resp.Quotes[1].Provider)
	}
	if resp.BestQuoteID != resp.Quotes[0].ID {
		t.Fatalf("BestQuoteID=%q want %q", resp.BestQuoteID, resp.Quotes[0].ID)
	}
	if resp.Quotes[0].AmountOut != "146.5" || resp.Quotes[1].AmountOut != "146" {
		t.Fatalf("amounts = %q / %q", resp.Quotes[0].AmountOut, resp.Quotes[1].AmountOut)
	}
}

type stubCrossChainProvider struct {
	name string
	fn   func() ([]models.Quote, []string, error)
}

func (s stubCrossChainProvider) Name() string { return s.name }

func (s stubCrossChainProvider) GetQuotes(context.Context, models.QuoteRequest, chains.Chain, chains.Chain, tokens.Token, tokens.Token) ([]models.Quote, []string, error) {
	return s.fn()
}

func TestQuotesV2HandlerCrossChainNoRouteReturnsEmptyQuotes(t *testing.T) {
	old := crossChainAggregator
	crossChainAggregator = aggregator.NewCrossChainAggregator(aggregator.NamedProvider{
		Name: "lifi",
		Provider: stubCrossChainProvider{name: "lifi", fn: func() ([]models.Quote, []string, error) {
			return nil, nil, models.NoRoute(fmt.Errorf("lifi: chain TON (ton:-239) is not supported"))
		}},
	})
	t.Cleanup(func() { crossChainAggregator = old })

	body := `{"from_chain_id":"ton:-239","to_chain_id":"tron:728126428","from_token":"TON","to_token":"USDT","amount":"5"}`
	req := httptest.NewRequest(http.MethodPost, "/v1/quotes", strings.NewReader(body))
	w := httptest.NewRecorder()
	quotesV2Handler(w, req)
	if w.Code != http.StatusOK {
		t.Fatalf("status=%d want 200 body=%s", w.Code, w.Body.String())
	}
	var resp models.QuoteResponse
	if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if resp.Quotes == nil || len(resp.Quotes) != 0 {
		t.Fatalf("quotes = %+v, want empty non-nil slice", resp.Quotes)
	}
	if joined := strings.Join(resp.Warnings, " "); !strings.Contains(joined, "chain TON") {
		t.Fatalf("warnings = %v, want provider routing detail", resp.Warnings)
	}
}

func TestQuotesV2HandlerCrossChainFailureReturnsBadGateway(t *testing.T) {
	old := crossChainAggregator
	crossChainAggregator = aggregator.NewCrossChainAggregator(aggregator.NamedProvider{
		Name: "lifi",
		Provider: stubCrossChainProvider{name: "lifi", fn: func() ([]models.Quote, []string, error) {
			return nil, nil, errors.New("lifi quote error status=500 code=0 message=upstream down")
		}},
	})
	t.Cleanup(func() { crossChainAggregator = old })

	body := `{"from_chain_id":"ton:-239","to_chain_id":"tron:728126428","from_token":"TON","to_token":"USDT","amount":"5"}`
	req := httptest.NewRequest(http.MethodPost, "/v1/quotes", strings.NewReader(body))
	w := httptest.NewRecorder()
	quotesV2Handler(w, req)
	if w.Code != http.StatusBadGateway {
		t.Fatalf("status=%d want 502 body=%s", w.Code, w.Body.String())
	}
}

func TestQuotesV2HandlerNonEVMChain(t *testing.T) {
	withStubProvider(t, &apiStubProvider{quotes: []Quote{{Provider: "0x"}}})

	body := `{"from_chain_id":"solana","to_chain_id":"solana","from_token":"SOL","to_token":"USDC","amount":"1"}`
	req := httptest.NewRequest(http.MethodPost, "/v1/quotes", strings.NewReader(body))
	w := httptest.NewRecorder()
	quotesV2Handler(w, req)
	if w.Code != http.StatusOK {
		t.Fatalf("status=%d body=%s", w.Code, w.Body.String())
	}
	var resp models.QuoteResponse
	if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if len(resp.Quotes) != 0 {
		t.Fatalf("expected no quotes for Solana, got %+v", resp.Quotes)
	}
	if len(resp.Warnings) == 0 {
		t.Fatal("expected warning for non-EVM chain")
	}
}

func TestQuotesV2HandlerProviderError(t *testing.T) {
	withStubProvider(t, &apiStubProvider{err: context.DeadlineExceeded})

	body := `{"from_chain_id":"eip155:1","to_chain_id":"eip155:1","from_token":"ETH","to_token":"USDC","amount":"1"}`
	req := httptest.NewRequest(http.MethodPost, "/v1/quotes", strings.NewReader(body))
	w := httptest.NewRecorder()
	quotesV2Handler(w, req)
	// Cancellation/timeouts are intentionally suppressed like the legacy handler.
	if w.Code != http.StatusOK || w.Body.Len() != 0 {
		t.Fatalf("status=%d body=%q want suppressed", w.Code, w.Body.String())
	}
}

func TestWithCORS(t *testing.T) {
	t.Setenv("SWAP_CORS_ORIGINS", "http://localhost:3000, https://app.example.com")
	called := false
	h := withCORS(func(w http.ResponseWriter, r *http.Request) {
		called = true
		w.WriteHeader(http.StatusOK)
	})

	req := httptest.NewRequest(http.MethodOptions, "/v1/quotes", nil)
	req.Header.Set("Origin", "http://localhost:3000")
	w := httptest.NewRecorder()
	h(w, req)
	if w.Code != http.StatusNoContent {
		t.Fatalf("preflight status=%d want 204", w.Code)
	}
	if got := w.Header().Get("Access-Control-Allow-Origin"); got != "http://localhost:3000" {
		t.Fatalf("ACAO=%q", got)
	}
	if called {
		t.Fatal("handler should not be called for preflight")
	}

	w = httptest.NewRecorder()
	req = httptest.NewRequest(http.MethodGet, "/v1/chains", nil)
	req.Header.Set("Origin", "https://evil.example.com")
	h(w, req)
	if w.Code != http.StatusOK || !called {
		t.Fatalf("GET status=%d called=%v", w.Code, called)
	}
	if got := w.Header().Get("Access-Control-Allow-Origin"); got != "" {
		t.Fatalf("unexpected ACAO for disallowed origin: %q", got)
	}
}
