package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/lfaoro/swap/internal/aggregator"
	"github.com/lfaoro/swap/internal/models"
	"github.com/lfaoro/swap/internal/providers/crosschain/lifi"
	"github.com/lfaoro/swap/internal/tokens"
)

func TestQuotesMultiHopHandlerValidation(t *testing.T) {
	withStubProvider(t, &apiStubProvider{})
	resetQuoteCache(t)

	viaThree := `[{"chain_id":"ethereum","token":"USDC"},{"chain_id":"ethereum","token":"USDT"},{"chain_id":"ethereum","token":"DAI"}]`
	cases := []struct {
		name   string
		method string
		body   string
		want   int
	}{
		{name: "method", method: http.MethodGet, body: "", want: http.StatusMethodNotAllowed},
		{name: "invalid json", method: http.MethodPost, body: "{", want: http.StatusBadRequest},
		{name: "missing chain", method: http.MethodPost, body: `{"from_token":"ETH","to_token":"UNI","amount":"1"}`, want: http.StatusBadRequest},
		{name: "unknown chain", method: http.MethodPost, body: `{"from_chain_id":"unknown","from_token":"ETH","to_token":"UNI","amount":"1"}`, want: http.StatusBadRequest},
		{name: "unknown token", method: http.MethodPost, body: `{"from_chain_id":"eip155:1","from_token":"NOPE","to_token":"UNI","amount":"1"}`, want: http.StatusBadRequest},
		{name: "same token", method: http.MethodPost, body: `{"from_chain_id":"eip155:1","from_token":"ETH","to_token":"ETH","amount":"1"}`, want: http.StatusBadRequest},
		{name: "bad side", method: http.MethodPost, body: `{"from_chain_id":"eip155:1","from_token":"ETH","to_token":"UNI","amount":"1","side":"exact_out"}`, want: http.StatusBadRequest},
		{name: "bad slippage", method: http.MethodPost, body: `{"from_chain_id":"eip155:1","from_token":"ETH","to_token":"UNI","amount":"1","slippage":99}`, want: http.StatusBadRequest},
		{name: "bad strategy", method: http.MethodPost, body: `{"from_chain_id":"eip155:1","from_token":"ETH","to_token":"UNI","amount":"1","strategy":"warp"}`, want: http.StatusBadRequest},
		{name: "bad amount", method: http.MethodPost, body: `{"from_chain_id":"eip155:1","from_token":"ETH","to_token":"UNI","amount":"abc"}`, want: http.StatusBadRequest},
		{name: "invalid sender", method: http.MethodPost, body: `{"from_chain_id":"eip155:1","from_token":"ETH","to_token":"UNI","amount":"1","sender":"nope"}`, want: http.StatusBadRequest},
		{name: "via too many", method: http.MethodPost, body: `{"from_chain_id":"eip155:1","from_token":"ETH","to_token":"UNI","amount":"1","via":` + viaThree + `}`, want: http.StatusBadRequest},
		{name: "via missing fields", method: http.MethodPost, body: `{"from_chain_id":"eip155:1","from_token":"ETH","to_token":"UNI","amount":"1","via":[{"chain_id":"ethereum"}]}`, want: http.StatusBadRequest},
		{name: "via unknown chain", method: http.MethodPost, body: `{"from_chain_id":"eip155:1","from_token":"ETH","to_token":"UNI","amount":"1","via":[{"chain_id":"mars","token":"USDC"}]}`, want: http.StatusBadRequest},
		{name: "via unknown token", method: http.MethodPost, body: `{"from_chain_id":"eip155:1","from_token":"ETH","to_token":"UNI","amount":"1","via":[{"chain_id":"ethereum","token":"NOPE"}]}`, want: http.StatusBadRequest},
		{name: "via from token", method: http.MethodPost, body: `{"from_chain_id":"eip155:1","from_token":"ETH","to_token":"UNI","amount":"1","via":[{"chain_id":"ethereum","token":"ETH"}]}`, want: http.StatusBadRequest},
		{name: "via to token", method: http.MethodPost, body: `{"from_chain_id":"eip155:1","from_token":"ETH","to_token":"UNI","amount":"1","via":[{"chain_id":"ethereum","token":"UNI"}]}`, want: http.StatusBadRequest},
		{name: "via duplicate", method: http.MethodPost, body: `{"from_chain_id":"eip155:1","from_token":"ETH","to_token":"UNI","amount":"1","via":[{"chain_id":"ethereum","token":"USDC"},{"chain_id":"eip155:1","token":"USDC"}]}`, want: http.StatusBadRequest},
		{name: "max candidates too high", method: http.MethodPost, body: `{"from_chain_id":"eip155:1","from_token":"ETH","to_token":"UNI","amount":"1","max_candidates":9}`, want: http.StatusBadRequest},
		{name: "max candidates negative", method: http.MethodPost, body: `{"from_chain_id":"eip155:1","from_token":"ETH","to_token":"UNI","amount":"1","max_candidates":-1}`, want: http.StatusBadRequest},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			req := httptest.NewRequest(tc.method, "/v1/quotes/multihop", strings.NewReader(tc.body))
			req.Header.Set("Content-Type", "application/json")
			w := httptest.NewRecorder()
			quotesMultiHopHandler(w, req)
			if w.Code != tc.want {
				t.Fatalf("status=%d want %d body=%s", w.Code, tc.want, w.Body.String())
			}
		})
	}
}

func TestQuotesMultiHopHandlerPlansAndCachesHops(t *testing.T) {
	resetQuoteCache(t)
	withStubProvider(t, &apiStubProvider{})
	withSameChainLifiStub(t, func(req models.QuoteRequest, fromToken, toToken tokens.Token) ([]models.Quote, []string, error) {
		var out string
		switch fromToken.Symbol + "->" + toToken.Symbol {
		case "ETH->WBTC":
			out = "1"
		case "ETH->USDC":
			out = "2000"
		case "USDC->WBTC":
			out = "1.2"
		default:
			return nil, nil, nil
		}
		return []models.Quote{{
			ID:         "q-lifi-" + fromToken.Symbol + "-" + toToken.Symbol,
			Provider:   "lifi",
			Executable: true,
			AmountIn:   req.Amount,
			AmountOut:  out,
			FromToken:  tokenRef(fromToken),
			ToToken:    tokenRef(toToken),
			ETA:        60,
			Risk:       models.RiskAssessment{Level: "low"},
		}}, nil, nil
	})

	body := `{"from_chain_id":"eip155:1","from_token":"ETH","to_token":"WBTC","amount":"1"}`
	req := httptest.NewRequest(http.MethodPost, "/v1/quotes/multihop", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	quotesMultiHopHandler(w, req)
	if w.Code != http.StatusOK {
		t.Fatalf("status=%d body=%s", w.Code, w.Body.String())
	}
	if id := w.Header().Get("X-Request-Id"); !strings.HasPrefix(id, "RQ-") {
		t.Fatalf("X-Request-Id = %q", id)
	}
	var resp multiHopQuoteResponse
	if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if resp.FromChainID != "eip155:1" || resp.ToChainID != "eip155:1" || resp.Side != "exact_in" {
		t.Fatalf("response context = %+v", resp)
	}
	if resp.FromToken.Symbol != "ETH" || resp.ToToken.Symbol != "WBTC" {
		t.Fatalf("response tokens = %+v / %+v", resp.FromToken, resp.ToToken)
	}
	plan := resp.Plan
	if plan.Atomic || plan.MaxHops != 2 || plan.Recommended != "multihop" {
		t.Fatalf("plan meta = %+v", plan)
	}
	if plan.Direct == nil || plan.Direct.AmountOut != "1" || plan.Direct.Provider != "lifi" {
		t.Fatalf("direct = %+v", plan.Direct)
	}
	if len(plan.Paths) != 3 {
		t.Fatalf("paths = %d want 3 auto candidates: %+v", len(plan.Paths), plan.Paths)
	}
	if plan.BestPathIndex == nil || *plan.BestPathIndex != 0 {
		t.Fatalf("best path index = %v", plan.BestPathIndex)
	}
	best := plan.Paths[0]
	if !best.Feasible || best.AmountOut != "1.2" || best.TotalETASeconds != 120 {
		t.Fatalf("best path = %+v", best)
	}
	if len(best.Hops) != 2 || len(best.IntermediateTokens) != 1 || best.IntermediateTokens[0].Symbol != "USDC" {
		t.Fatalf("best hops = %+v", best.Hops)
	}
	if best.Hops[0].QuoteID == "" || best.Hops[1].QuoteID == "" || best.Hops[0].QuoteID == best.Hops[1].QuoteID {
		t.Fatalf("hop quote ids = %q / %q", best.Hops[0].QuoteID, best.Hops[1].QuoteID)
	}
	if plan.ImprovementAmountOut != "0.2" || plan.ImprovementPercent != "20" {
		t.Fatalf("improvement = %q / %q", plan.ImprovementAmountOut, plan.ImprovementPercent)
	}
	// Every hop of a feasible path plus the direct quote must be cached so each
	// hop can be bound with /v1/swap/build using its quote_id.
	for _, id := range []string{plan.Direct.QuoteID, best.Hops[0].QuoteID, best.Hops[1].QuoteID} {
		if _, ok := quoteCacheStore.Get(id); !ok {
			t.Errorf("quote %q should be cached for build binding", id)
		}
	}
	cachedHop, ok := quoteCacheStore.Get(best.Hops[1].QuoteID)
	if !ok {
		t.Fatal("second hop should be cached")
	}
	if cachedHop.FromToken.Symbol != "USDC" || cachedHop.ToToken.Symbol != "WBTC" {
		t.Fatalf("cached hop tokens = %+v → %+v", cachedHop.FromToken, cachedHop.ToToken)
	}
	var sawNonAtomic bool
	for _, warning := range plan.Warnings {
		if strings.Contains(warning, "non-atomic") {
			sawNonAtomic = true
		}
	}
	if !sawNonAtomic {
		t.Fatalf("warnings = %v", plan.Warnings)
	}
}

func TestQuotesMultiHopHandlerExplicitVia(t *testing.T) {
	resetQuoteCache(t)
	withStubProvider(t, &apiStubProvider{})
	withSameChainLifiStub(t, func(req models.QuoteRequest, fromToken, toToken tokens.Token) ([]models.Quote, []string, error) {
		var out string
		switch fromToken.Symbol + "->" + toToken.Symbol {
		case "ETH->UNI":
			out = "1"
		case "ETH->USDC":
			out = "2000"
		case "USDC->WBTC":
			out = "0.02"
		case "WBTC->UNI":
			out = "1.5"
		default:
			return nil, nil, nil
		}
		return []models.Quote{{
			ID:         "q-lifi-" + fromToken.Symbol + "-" + toToken.Symbol,
			Provider:   "lifi",
			Executable: true,
			AmountIn:   req.Amount,
			AmountOut:  out,
			FromToken:  tokenRef(fromToken),
			ToToken:    tokenRef(toToken),
			ETA:        60,
			Risk:       models.RiskAssessment{Level: "low"},
		}}, nil, nil
	})

	body := `{"from_chain_id":"eip155:1","from_token":"ETH","to_token":"UNI","amount":"1","via":[{"chain_id":"ethereum","token":"USDC"},{"chain_id":"ethereum","token":"WBTC"}]}`
	req := httptest.NewRequest(http.MethodPost, "/v1/quotes/multihop", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	quotesMultiHopHandler(w, req)
	if w.Code != http.StatusOK {
		t.Fatalf("status=%d body=%s", w.Code, w.Body.String())
	}
	var resp multiHopQuoteResponse
	if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
		t.Fatalf("decode: %v", err)
	}
	plan := resp.Plan
	if plan.MaxHops != 3 || len(plan.Paths) != 1 {
		t.Fatalf("plan = %+v", plan)
	}
	path := plan.Paths[0]
	if !path.Feasible || len(path.Hops) != 3 {
		t.Fatalf("path = %+v", path)
	}
	if path.AmountOut != "1.5" {
		t.Fatalf("amount out = %q want 1.5", path.AmountOut)
	}
	if plan.Recommended != "multihop" {
		t.Fatalf("recommended = %q (%q)", plan.Recommended, plan.Reason)
	}
	for _, hop := range path.Hops {
		if hop.QuoteID == "" {
			t.Fatalf("hop missing quote id: %+v", hop)
		}
		if _, ok := quoteCacheStore.Get(hop.QuoteID); !ok {
			t.Errorf("hop quote %q should be cached", hop.QuoteID)
		}
	}
}

func TestQuotesMultiHopHandlerCrossChainExplicitVia(t *testing.T) {
	resetQuoteCache(t)
	withStubProvider(t, &apiStubProvider{})

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Query().Get("fromChain") == "8453" && r.URL.Query().Get("toChain") == "8453" {
			_, _ = w.Write([]byte(`{
			  "id":"lifi-same-chain-hop",
			  "tool":"uniswap",
			  "toolDetails":{"key":"uniswap","name":"Uniswap"},
			  "action":{"fromChainId":8453,"toChainId":8453,"fromAmount":"2000000000"},
			  "estimate":{"fromAmount":"2000000000","toAmount":"100000000000000000000","toAmountMin":"99000000000000000000","toAmountUSD":"100","executionDuration":15},
			  "transactionRequest":{"to":"0x1231DEB6f5749EF6cE6943a275A1D3E7486F4EaE","data":"0xdeadbeef","chainId":8453}
			}`))
			return
		}
		_, _ = w.Write([]byte(`{
		  "id":"lifi-hop",
		  "tool":"across",
		  "toolDetails":{"key":"across","name":"Across"},
		  "action":{"fromChainId":1,"toChainId":8453,"fromAmount":"1000000000000000000"},
		  "estimate":{"fromAmount":"1000000000000000000","toAmount":"2000000000","toAmountMin":"1990000000","toAmountUSD":"2000","executionDuration":30},
		  "transactionRequest":{"to":"0x1231DEB6f5749EF6cE6943a275A1D3E7486F4EaE","data":"0xdeadbeef","chainId":1}
		}`))
	}))
	defer srv.Close()

	old := crossChainAggregator
	crossChainAggregator = aggregator.NewCrossChainAggregator(aggregator.NamedProvider{
		Name:     "lifi",
		Provider: lifi.New(lifi.Config{BaseURL: srv.URL}),
	})
	t.Cleanup(func() { crossChainAggregator = old })

	body := `{"from_chain_id":"eip155:1","from_token":"ETH","to_chain_id":"eip155:8453","to_token":"LINK","amount":"1","via":[{"chain_id":"base","token":"USDC"}]}`
	req := httptest.NewRequest(http.MethodPost, "/v1/quotes/multihop", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	quotesMultiHopHandler(w, req)
	if w.Code != http.StatusOK {
		t.Fatalf("status=%d body=%s", w.Code, w.Body.String())
	}
	var resp multiHopQuoteResponse
	if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
		t.Fatalf("decode: %v", err)
	}
	plan := resp.Plan
	if len(plan.Paths) != 1 || !plan.Paths[0].Feasible {
		t.Fatalf("paths = %+v (warnings %v)", plan.Paths, plan.Warnings)
	}
	path := plan.Paths[0]
	if len(path.Hops) != 2 {
		t.Fatalf("hops = %+v", path.Hops)
	}
	if path.Hops[0].FromToken.ChainID != "eip155:1" || path.Hops[0].ToToken.ChainID != "eip155:8453" {
		t.Fatalf("first hop chains = %+v → %+v", path.Hops[0].FromToken, path.Hops[0].ToToken)
	}
	if path.Hops[1].FromToken.Symbol != "USDC" || path.Hops[1].ToToken.Symbol != "LINK" {
		t.Fatalf("second hop tokens = %+v → %+v", path.Hops[1].FromToken, path.Hops[1].ToToken)
	}
	if path.AmountOut != "100" {
		t.Fatalf("amount out = %q want 100", path.AmountOut)
	}
	for _, hop := range path.Hops {
		if hop.QuoteID == "" {
			t.Fatalf("hop quote id missing: %+v", hop)
		}
		if _, ok := quoteCacheStore.Get(hop.QuoteID); !ok {
			t.Errorf("hop quote %q should be cached", hop.QuoteID)
		}
	}
}
