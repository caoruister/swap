package paraswap

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/lfaoro/swap/internal/chains"
	"github.com/lfaoro/swap/internal/models"
	"github.com/lfaoro/swap/internal/tokens"
)

const (
	testPartner        = "swapmesh"
	testPartnerAddress = "0x9b8a89909c9c4e2856a6f3ea35962aa50b21f897"
	testSender         = "0x1111111111111111111111111111111111111111"
	testRecipient      = "0x2222222222222222222222222222222222222222"
	testRouter         = "0x6a000f20005980200259b80c5102003040001068"
	testUSDC           = "0xa0b86991c6218b36c1d19d4a2e9eb0ce3606eb48"
	testUSDT           = "0xdac17f958d2ee523a2206206994597c13d831ec7"
	testTxHash         = "0xabc123"
)

var testNow = time.Date(2026, 12, 26, 5, 0, 0, 0, time.UTC)

func newTestProvider(t *testing.T, handler http.HandlerFunc) *Provider {
	t.Helper()
	srv := httptest.NewServer(handler)
	t.Cleanup(srv.Close)
	p := New(Config{
		BaseURL: srv.URL,
		Partner: testPartner,
		Timeout: 5 * time.Second,
	})
	p.now = func() time.Time { return testNow }
	return p
}

func ethAndUSDC(t *testing.T) (chains.Chain, tokens.Token, tokens.Token) {
	t.Helper()
	chain, ok := chains.Resolve("eip155:1")
	if !ok {
		t.Fatal("ethereum chain missing")
	}
	eth, ok := tokens.Find("eip155:1", "ETH")
	if !ok {
		t.Fatal("ETH token missing")
	}
	usdc, ok := tokens.Find("eip155:1", "USDC")
	if !ok {
		t.Fatal("USDC token missing")
	}
	return chain, eth, usdc
}

const samplePriceRoute = `{
	"blockNumber": 26712567,
	"network": 1,
	"srcToken": "0xeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeee",
	"srcDecimals": 18,
	"srcAmount": "1000000000000000000",
	"destToken": "0xa0b86991c6218b36c1d19d4a2e9eb0ce3606eb48",
	"destDecimals": 6,
	"destAmount": "1559643733",
	"srcUSD": "1559.59",
	"destUSD": "1559.64",
	"gasCostUSD": "0.116925",
	"gasCost": "303900",
	"tokenTransferProxy": "0x6a000f20005980200259b80c5102003040001068",
	"contractAddress": "0x6a000f20005980200259b80c5102003040001068",
	"contractMethod": "swapExactAmountIn",
	"partnerFee": 0,
	"version": "6.2",
	"hmac": "2e4a5cfc73e3674c9fb43188b76a3fe5f73a0e6d",
	"bestRoute": [{
		"percent": 100,
		"swaps": [
			{
				"srcToken": "0xeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeee",
				"srcDecimals": 18,
				"destToken": "0xdac17f958d2ee523a2206206994597c13d831ec7",
				"destDecimals": 6,
				"swapExchanges": [{"exchange": "titan", "srcAmount": "1000000000000000000", "destAmount": "1560661558", "percent": 100}]
			},
			{
				"srcToken": "0xdac17f958d2ee523a2206206994597c13d831ec7",
				"srcDecimals": 6,
				"destToken": "0xa0b86991c6218b36c1d19d4a2e9eb0ce3606eb48",
				"destDecimals": 6,
				"swapExchanges": [{"exchange": "curve", "srcAmount": "1560661558", "destAmount": "1559643733", "percent": 100}]
			}
		]
	}]
}`

func TestGetQuotesSameChain(t *testing.T) {
	var gotQuery map[string]string
	p := newTestProvider(t, func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet || r.URL.Path != pricesPath {
			t.Fatalf("request = %s %s", r.Method, r.URL.Path)
		}
		gotQuery = map[string]string{}
		for key := range r.URL.Query() {
			gotQuery[key] = r.URL.Query().Get(key)
		}
		_, _ = io.WriteString(w, `{"priceRoute":`+samplePriceRoute+`}`)
	})
	chain, eth, usdc := ethAndUSDC(t)
	quotes, warnings, err := p.GetQuotes(context.Background(), models.QuoteRequest{Amount: "1", Slippage: 0.5, Sender: testSender}, chain, chain, eth, usdc)
	if err != nil {
		t.Fatalf("GetQuotes error: %v", err)
	}
	if len(warnings) != 0 || len(quotes) != 1 {
		t.Fatalf("quotes=%+v warnings=%v", quotes, warnings)
	}
	q := quotes[0]
	if gotQuery["srcToken"] != nativeAddress || gotQuery["destToken"] != testUSDC ||
		gotQuery["amount"] != "1000000000000000000" || gotQuery["side"] != "SELL" ||
		gotQuery["network"] != "1" || gotQuery["srcDecimals"] != "18" || gotQuery["destDecimals"] != "6" {
		t.Fatalf("query = %v", gotQuery)
	}
	if gotQuery["partner"] != testPartner || gotQuery["userAddress"] != testSender {
		t.Fatalf("partner/userAddress query = %v", gotQuery)
	}
	if _, ok := gotQuery["partnerFeeBps"]; ok {
		t.Fatalf("partnerFeeBps unexpectedly sent: %v", gotQuery)
	}
	if q.ID != "paraswap-2e4a5cfc73e3674c9fb43188b76a3fe5f73a0e6d" || q.Provider != "paraswap" || q.ProviderType != "dex" || !q.Executable {
		t.Fatalf("quote identity/execution = %+v", q)
	}
	if q.AmountIn != "1" || q.AmountInBaseUnits != "1000000000000000000" ||
		q.AmountOut != "1559.643733" || q.AmountOutBaseUnits != "1559643733" {
		t.Fatalf("quote amounts = %+v", q)
	}
	if q.AmountOutMin != "1551.845514" {
		t.Fatalf("AmountOutMin = %q, want 1551.845514", q.AmountOutMin)
	}
	if q.AmountInUSD != "1559.59" || q.AmountOutUSD != "1559.64" || q.NetAmountOutUSD != "1559.64" {
		t.Fatalf("quote USD = %q / %q / %q", q.AmountInUSD, q.AmountOutUSD, q.NetAmountOutUSD)
	}
	if q.Fees.GasUSD != "0.116925" || q.Fees.GasRaw != "303900" || q.Fees.TotalUSD != "0.116925" || q.Fees.IntegratorFeeUSD != "" {
		t.Fatalf("fees = %+v", q.Fees)
	}
	if q.ETA != 10 || len(q.Route) != 2 || q.ApprovalAddress != testRouter {
		t.Fatalf("eta/route/approval = %+v", q)
	}
	if q.Route[0].Provider != "titan" || q.Route[0].FromToken != "ETH" || q.Route[0].ToToken != "0xdac1…1ec7" ||
		q.Route[0].AmountIn != "1" || q.Route[0].AmountOut != "1560.661558" {
		t.Fatalf("route[0] = %+v", q.Route[0])
	}
	if q.Route[1].Provider != "curve" || q.Route[1].FromToken != "0xdac1…1ec7" || q.Route[1].ToToken != "USDC" ||
		q.Route[1].AmountIn != "1560.661558" || q.Route[1].AmountOut != "1559.643733" {
		t.Fatalf("route[1] = %+v", q.Route[1])
	}
	if q.ExpiresAt == nil || !q.ExpiresAt.Equal(testNow.Add(30*time.Second)) {
		t.Fatalf("ExpiresAt = %v", q.ExpiresAt)
	}
	if len(q.Raw) == 0 || !strings.Contains(string(q.Raw), "priceRoute") {
		t.Fatalf("raw response missing: %s", q.Raw)
	}
}

func TestGetQuotesAppliesPartnerFee(t *testing.T) {
	route := `{
		"network": 1,
		"srcToken": "0xeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeee",
		"srcAmount": "1000000000000000000",
		"destToken": "0xa0b86991c6218b36c1d19d4a2e9eb0ce3606eb48",
		"destAmount": "1000000000",
		"destAmountAfterFee": "999000000",
		"srcUSD": "1000",
		"destUSD": "1000",
		"gasCostUSD": "0.2",
		"gasCost": "21000",
		"tokenTransferProxy": "0x6a000f20005980200259b80c5102003040001068",
		"partnerFee": 0.1,
		"hmac": "feehmac",
		"bestRoute": [{
			"percent": 100,
			"swaps": [{"srcToken": "0xeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeee", "destToken": "0xa0b86991c6218b36c1d19d4a2e9eb0ce3606eb48", "srcDecimals": 18, "destDecimals": 6,
				"swapExchanges": [{"exchange": "uniswapv3", "srcAmount": "1000000000000000000", "destAmount": "1000000000", "percent": 100}]}]
		}]
	}`
	var gotQuery map[string]string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotQuery = map[string]string{}
		for key := range r.URL.Query() {
			gotQuery[key] = r.URL.Query().Get(key)
		}
		_, _ = io.WriteString(w, `{"priceRoute":`+route+`}`)
	}))
	t.Cleanup(srv.Close)
	p := New(Config{
		BaseURL:        srv.URL,
		Partner:        testPartner,
		PartnerAddress: testPartnerAddress,
		FeeBps:         10,
	})
	p.now = func() time.Time { return testNow }

	chain, eth, usdc := ethAndUSDC(t)
	quotes, _, err := p.GetQuotes(context.Background(), models.QuoteRequest{Amount: "1"}, chain, chain, eth, usdc)
	if err != nil {
		t.Fatalf("GetQuotes error: %v", err)
	}
	if gotQuery["partnerAddress"] != testPartnerAddress || gotQuery["partnerFeeBps"] != "10" {
		t.Fatalf("fee query = %v", gotQuery)
	}
	q := quotes[0]
	if q.AmountOut != "999" || q.AmountOutBaseUnits != "999000000" {
		t.Fatalf("net amount out = %q / %q", q.AmountOut, q.AmountOutBaseUnits)
	}
	if q.AmountOutMin != "994.005" {
		t.Fatalf("AmountOutMin = %q, want 994.005", q.AmountOutMin)
	}
	if q.AmountOutUSD != "999" || q.NetAmountOutUSD != "999" {
		t.Fatalf("net USD = %q / %q", q.AmountOutUSD, q.NetAmountOutUSD)
	}
	if q.Fees.IntegratorFeeUSD != "1" || q.Fees.GasUSD != "0.2" || q.Fees.TotalUSD != "1.2" {
		t.Fatalf("fees = %+v", q.Fees)
	}
}

func TestGetQuotesDisablesFeeWithoutPartnerAddress(t *testing.T) {
	var gotQuery map[string]string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotQuery = map[string]string{}
		for key := range r.URL.Query() {
			gotQuery[key] = r.URL.Query().Get(key)
		}
		_, _ = io.WriteString(w, `{"priceRoute":`+samplePriceRoute+`}`)
	}))
	t.Cleanup(srv.Close)
	p := New(Config{BaseURL: srv.URL, PartnerAddress: "not-an-address", FeeBps: 10})
	chain, eth, usdc := ethAndUSDC(t)
	if _, _, err := p.GetQuotes(context.Background(), models.QuoteRequest{Amount: "1"}, chain, chain, eth, usdc); err != nil {
		t.Fatalf("GetQuotes error: %v", err)
	}
	if _, ok := gotQuery["partnerFeeBps"]; ok {
		t.Fatalf("partnerFeeBps sent without a valid partner address: %v", gotQuery)
	}
}

func TestGetQuotesRejectsUnsupportedRoutes(t *testing.T) {
	p := New(Config{BaseURL: "http://127.0.0.1:1"})
	chain, eth, usdc := ethAndUSDC(t)
	arbitrum, _ := chains.Resolve("eip155:42161")
	if _, _, err := p.GetQuotes(context.Background(), models.QuoteRequest{Amount: "1"}, chain, arbitrum, eth, usdc); !errors.Is(err, models.ErrNoRoute) {
		t.Fatalf("cross-chain error = %v, want ErrNoRoute", err)
	}
	solana, _ := chains.Resolve("solana")
	sol, _ := tokens.Find("solana", "SOL")
	if _, _, err := p.GetQuotes(context.Background(), models.QuoteRequest{Amount: "1"}, solana, solana, sol, sol); !errors.Is(err, models.ErrNoRoute) {
		t.Fatalf("solana error = %v, want ErrNoRoute", err)
	}
	if _, _, err := p.GetQuotes(context.Background(), models.QuoteRequest{Amount: "0"}, chain, chain, eth, usdc); err == nil {
		t.Fatal("expected error for zero amount")
	}
	if _, _, err := p.GetQuotes(context.Background(), models.QuoteRequest{Amount: "1", Slippage: 80}, chain, chain, eth, usdc); err == nil {
		t.Fatal("expected error for out-of-range slippage")
	}
}

func TestGetQuotesRateLimited(t *testing.T) {
	p := newTestProvider(t, func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusTooManyRequests)
		_, _ = io.WriteString(w, `{"error":"Too Many Requests"}`)
	})
	chain, eth, usdc := ethAndUSDC(t)
	_, _, err := p.GetQuotes(context.Background(), models.QuoteRequest{Amount: "1"}, chain, chain, eth, usdc)
	if !errors.Is(err, models.ErrRateLimited) {
		t.Fatalf("error = %v, want ErrRateLimited", err)
	}
}

func TestGetQuotesInvalidTokenIsNoRoute(t *testing.T) {
	p := newTestProvider(t, func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusBadRequest)
		_, _ = io.WriteString(w, `{"error":"Invalid tokens"}`)
	})
	chain, eth, usdc := ethAndUSDC(t)
	_, _, err := p.GetQuotes(context.Background(), models.QuoteRequest{Amount: "1"}, chain, chain, eth, usdc)
	if !errors.Is(err, models.ErrNoRoute) {
		t.Fatalf("error = %v, want ErrNoRoute", err)
	}
}

func TestBuildSwapSameChain(t *testing.T) {
	var buildBody map[string]json.RawMessage
	p := newTestProvider(t, func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.Method == http.MethodGet && r.URL.Path == pricesPath:
			if got := r.URL.Query().Get("userAddress"); got != testSender {
				t.Fatalf("userAddress = %q want %q", got, testSender)
			}
			_, _ = io.WriteString(w, `{"priceRoute":`+samplePriceRoute+`}`)
		case r.Method == http.MethodPost && r.URL.Path == transactionsPrefix+"1":
			if got := r.URL.Query().Get("ignoreChecks"); got != "" {
				t.Fatalf("native swap build must not set ignoreChecks, got %q", got)
			}
			body, _ := io.ReadAll(r.Body)
			if err := json.Unmarshal(body, &buildBody); err != nil {
				t.Fatalf("decode build body: %v", err)
			}
			_, _ = io.WriteString(w, `{
				"from":"`+testSender+`",
				"to":"`+testRouter+`",
				"value":"1000000000000000000",
				"data":"0xe3ead59e0000000000000000000000000000000000000000000000000000000000000001",
				"chainId":1,
				"gasPrice":"181202066",
				"gas":"774652"
			}`)
		default:
			t.Fatalf("unexpected request %s %s", r.Method, r.URL.Path)
		}
	})
	chain, eth, usdc := ethAndUSDC(t)
	req := models.SwapBuildRequest{
		QuoteRequest: models.QuoteRequest{Amount: "1", Slippage: 0.5, Sender: testSender, Recipient: testSender},
		Provider:     "paraswap",
	}
	resp, warnings, err := p.BuildSwap(context.Background(), req, chain, chain, eth, usdc)
	if err != nil {
		t.Fatalf("BuildSwap error: %v", err)
	}
	if len(warnings) != 0 {
		t.Fatalf("warnings = %v", warnings)
	}
	if string(buildBody["srcToken"]) != `"`+nativeAddress+`"` || string(buildBody["destToken"]) != `"`+testUSDC+`"` ||
		string(buildBody["srcAmount"]) != `"1000000000000000000"` || string(buildBody["slippage"]) != "50" ||
		string(buildBody["userAddress"]) != `"`+testSender+`"` || string(buildBody["partner"]) != `"`+testPartner+`"` {
		t.Fatalf("build body = %v", buildBody)
	}
	var sentRoute, wantRoute any
	if err := json.Unmarshal(buildBody["priceRoute"], &sentRoute); err != nil {
		t.Fatalf("decode sent priceRoute: %v", err)
	}
	if err := json.Unmarshal([]byte(samplePriceRoute), &wantRoute); err != nil {
		t.Fatalf("decode sample priceRoute: %v", err)
	}
	if !reflect.DeepEqual(sentRoute, wantRoute) {
		t.Fatalf("priceRoute was not forwarded verbatim")
	}
	if resp.Provider != "paraswap" || resp.ProviderType != "dex" || resp.QuoteID != "paraswap-2e4a5cfc73e3674c9fb43188b76a3fe5f73a0e6d" {
		t.Fatalf("resp identity = %+v", resp)
	}
	if resp.Transaction.Type != "evm" || resp.Transaction.ChainID != "1" || resp.Transaction.To != testRouter ||
		resp.Transaction.Value != "0xde0b6b3a7640000" || resp.Transaction.GasLimit != "0xbd1fc" || resp.Transaction.GasPrice != "0xaccec92" {
		t.Fatalf("transaction = %+v", resp.Transaction)
	}
	if resp.AmountOut != "1559.643733" || resp.AmountOutMin != "1551.845514" {
		t.Fatalf("amounts = %q / %q", resp.AmountOut, resp.AmountOutMin)
	}
	if resp.Approval != nil {
		t.Fatalf("native input should not need approval: %+v", resp.Approval)
	}
}

func TestBuildSwapBuildsApprovalForERC20Input(t *testing.T) {
	p := newTestProvider(t, func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.Method == http.MethodGet && r.URL.Path == pricesPath:
			if got := r.URL.Query().Get("srcToken"); got != testUSDC {
				t.Fatalf("srcToken = %q", got)
			}
			_, _ = io.WriteString(w, `{"priceRoute":{
				"network":1,"srcToken":"`+testUSDC+`","srcAmount":"100000000","destToken":"`+testUSDT+`",
				"destAmount":"99900000","srcUSD":"100","destUSD":"99.9","gasCostUSD":"0.05","gasCost":"150000",
				"tokenTransferProxy":"`+testRouter+`","hmac":"erc20hmac",
				"bestRoute":[{"percent":100,"swaps":[{"srcToken":"`+testUSDC+`","destToken":"`+testUSDT+`","srcDecimals":6,"destDecimals":6,
					"swapExchanges":[{"exchange":"uniswapv3","srcAmount":"100000000","destAmount":"99900000","percent":100}]}]}]
			}}`)
		case r.Method == http.MethodPost && r.URL.Path == transactionsPrefix+"1":
			if got := r.URL.Query().Get("ignoreChecks"); got != "true" {
				t.Fatalf("ERC20 swap build must pass ignoreChecks=true, got %q", got)
			}
			_, _ = io.WriteString(w, `{"from":"`+testSender+`","to":"`+testRouter+`","value":"0","data":"0x12345678","chainId":1,"gasPrice":"1","gas":"100"}`)
		default:
			t.Fatalf("unexpected request %s %s", r.Method, r.URL.Path)
		}
	})
	chain, _ := chains.Resolve("eip155:1")
	usdc, _ := tokens.Find("eip155:1", "USDC")
	usdt, _ := tokens.Find("eip155:1", "USDT")
	resp, _, err := p.BuildSwap(context.Background(), models.SwapBuildRequest{
		QuoteRequest: models.QuoteRequest{Amount: "100", Slippage: 1, Sender: testSender, Recipient: testSender},
		Provider:     "paraswap",
	}, chain, chain, usdc, usdt)
	if err != nil {
		t.Fatalf("BuildSwap error: %v", err)
	}
	if resp.Approval == nil {
		t.Fatal("ERC20 input requires an approval payload")
	}
	if !strings.EqualFold(resp.Approval.Token, testUSDC) || resp.Approval.Spender != testRouter {
		t.Fatalf("approval = %+v", resp.Approval)
	}
	if !strings.EqualFold(resp.Approval.Transaction.To, testUSDC) || resp.Approval.Transaction.Value != "0x0" || resp.Approval.Transaction.ChainID != "1" {
		t.Fatalf("approval transaction = %+v", resp.Approval.Transaction)
	}
	amountHex := "5f5e100"
	wantData := "0x095ea7b3" + strings.Repeat("0", 24) + strings.TrimPrefix(testRouter, "0x") + strings.Repeat("0", 64-len(amountHex)) + amountHex
	if resp.Approval.Transaction.Data != wantData {
		t.Fatalf("approval calldata = %q want %q", resp.Approval.Transaction.Data, wantData)
	}
	if resp.AmountOut != "99.9" || resp.AmountOutMin != "98.901" {
		t.Fatalf("amounts = %q / %q", resp.AmountOut, resp.AmountOutMin)
	}
}

func TestBuildSwapValidation(t *testing.T) {
	p := New(Config{BaseURL: "http://127.0.0.1:1"})
	chain, eth, usdc := ethAndUSDC(t)
	arbitrum, _ := chains.Resolve("eip155:42161")
	if _, _, err := p.BuildSwap(context.Background(), models.SwapBuildRequest{
		QuoteRequest: models.QuoteRequest{Amount: "1", Sender: testSender, Recipient: testSender},
	}, chain, arbitrum, eth, usdc); err == nil {
		t.Fatal("expected error for cross-chain build")
	}
	if _, _, err := p.BuildSwap(context.Background(), models.SwapBuildRequest{
		QuoteRequest: models.QuoteRequest{Amount: "1", Sender: testSender, Recipient: testRecipient},
	}, chain, chain, eth, usdc); err == nil || !strings.Contains(err.Error(), "recipient must match sender") {
		t.Fatalf("mismatched recipient error = %v", err)
	}
	if _, _, err := p.BuildSwap(context.Background(), models.SwapBuildRequest{
		QuoteRequest: models.QuoteRequest{Amount: "1", Sender: "", Recipient: testSender},
	}, chain, chain, eth, usdc); err == nil {
		t.Fatal("expected error for missing sender")
	}
}

func TestGetStatus(t *testing.T) {
	cases := []struct {
		name          string
		receipt       string
		latestBlock   string
		wantStatus    string
		wantSubstatus string
	}{
		{name: "pending when receipt missing", receipt: "null", wantStatus: models.SwapStatusPending, wantSubstatus: "pending"},
		{name: "done when confirmed", receipt: `{"status":"0x1","blockNumber":"0x64"}`, latestBlock: "0xff", wantStatus: models.SwapStatusDone, wantSubstatus: "success"},
		{name: "confirming when shallow", receipt: `{"status":"0x1","blockNumber":"0x64"}`, latestBlock: "0x64", wantStatus: models.SwapStatusPending, wantSubstatus: "confirming"},
		{name: "failed when reverted", receipt: `{"status":"0x0","blockNumber":"0x64"}`, wantStatus: models.SwapStatusFailed, wantSubstatus: "failed"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				body, _ := io.ReadAll(r.Body)
				var req struct {
					Method string            `json:"method"`
					Params []json.RawMessage `json:"params"`
				}
				if err := json.Unmarshal(body, &req); err != nil {
					t.Fatalf("decode rpc request: %v", err)
				}
				switch req.Method {
				case "eth_getTransactionReceipt":
					if len(req.Params) != 1 || string(req.Params[0]) != `"`+testTxHash+`"` {
						t.Fatalf("receipt params = %s", req.Params)
					}
					_, _ = io.WriteString(w, `{"jsonrpc":"2.0","id":1,"result":`+tc.receipt+`}`)
				case "eth_blockNumber":
					_, _ = io.WriteString(w, `{"jsonrpc":"2.0","id":1,"result":"`+tc.latestBlock+`"}`)
				default:
					t.Fatalf("unexpected rpc method %q", req.Method)
				}
			}))
			t.Cleanup(srv.Close)
			p := New(Config{BaseURL: "http://127.0.0.1:1", RPCURLs: map[string]string{"1": srv.URL}})
			p.now = func() time.Time { return testNow }

			status, err := p.GetStatus(context.Background(), models.SwapStatusRequest{
				Provider:    "paraswap",
				TxHash:      testTxHash,
				FromChainID: "eip155:1",
				ToChainID:   "eip155:1",
			})
			if err != nil {
				t.Fatalf("GetStatus error: %v", err)
			}
			if status.Status != tc.wantStatus || status.Substatus != tc.wantSubstatus {
				t.Fatalf("status = %q/%q want %q/%q", status.Status, status.Substatus, tc.wantStatus, tc.wantSubstatus)
			}
			if status.Provider != "paraswap" || status.TxHash != testTxHash {
				t.Fatalf("status identity = %+v", status)
			}
			if len(status.ExplorerURLs) != 1 || status.ExplorerURLs[0].URL != "https://etherscan.io/tx/"+testTxHash {
				t.Fatalf("explorer links = %+v", status.ExplorerURLs)
			}
		})
	}
}

func TestGetStatusRequiresTxHashAndChain(t *testing.T) {
	p := New(Config{BaseURL: "http://127.0.0.1:1"})
	if _, err := p.GetStatus(context.Background(), models.SwapStatusRequest{FromChainID: "eip155:1"}); err == nil {
		t.Fatal("expected error without tx hash")
	}
	if _, err := p.GetStatus(context.Background(), models.SwapStatusRequest{TxHash: testTxHash}); err == nil {
		t.Fatal("expected error without from_chain_id")
	}
	p.rpcURLs = map[string]string{}
	if _, err := p.GetStatus(context.Background(), models.SwapStatusRequest{TxHash: testTxHash, FromChainID: "eip155:1"}); err == nil {
		t.Fatal("expected error without RPC endpoint")
	}
}

func TestConfigFromEnv(t *testing.T) {
	t.Setenv("SWAP_PARASWAP_BASE_URL", "https://api.example.test")
	t.Setenv("SWAP_PARASWAP_PARTNER", "custom-app")
	t.Setenv("SWAP_PARASWAP_PARTNER_ADDRESS", testPartnerAddress)
	t.Setenv("SWAP_PARASWAP_PARTNER_FEE_BPS", "25")
	t.Setenv("SWAP_PARASWAP_TIMEOUT_MS", "1500")
	t.Setenv("SWAP_PARASWAP_RPC_URLS", "1=https://rpc.example.test, 42161=https://arb.example.test")
	cfg := ConfigFromEnv()
	if cfg.BaseURL != "https://api.example.test" || cfg.Partner != "custom-app" || cfg.PartnerAddress != testPartnerAddress || cfg.FeeBps != 25 || cfg.Timeout != 1500*time.Millisecond {
		t.Fatalf("config = %+v", cfg)
	}
	if cfg.RPCURLs["1"] != "https://rpc.example.test" || cfg.RPCURLs["42161"] != "https://arb.example.test" {
		t.Fatalf("rpc urls = %v", cfg.RPCURLs)
	}
	p := New(cfg)
	if got := p.rpcURLs["1"]; got != "https://rpc.example.test" {
		t.Fatalf("provider rpc override = %q", got)
	}
	if got := p.rpcURLs["10"]; got == "" {
		t.Fatalf("default rpc endpoint missing for chain 10")
	}
}

func TestGetQuotesMaxImpactIsNoRoute(t *testing.T) {
	p := newTestProvider(t, func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusBadRequest)
		_, _ = io.WriteString(w, `{"error":"ESTIMATED_LOSS_GREATER_THAN_MAX_IMPACT","value":"94.77%"}`)
	})
	chain, eth, usdc := ethAndUSDC(t)
	_, _, err := p.GetQuotes(context.Background(), models.QuoteRequest{Amount: "1"}, chain, chain, eth, usdc)
	if !errors.Is(err, models.ErrNoRoute) {
		t.Fatalf("error = %v, want ErrNoRoute", err)
	}
	if !strings.Contains(err.Error(), "ESTIMATED_LOSS_GREATER_THAN_MAX_IMPACT") {
		t.Fatalf("error message = %q, want provider reason preserved", err.Error())
	}
}
