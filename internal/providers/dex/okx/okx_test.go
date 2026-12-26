package okx

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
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
	"github.com/lfaoro/swap/internal/transaction"
)

const (
	testAPIKey     = "test-key"
	testSecretKey  = "test-secret"
	testPassphrase = "test-pass"
	testSender     = "0x1111111111111111111111111111111111111111"
	testRouter     = "0x8feab81d36e7576107d5de0758c1b839be31b4f6"
	testUSDC       = "0xa0b86991c6218b36c1d19d4a2e9eb0ce3606eb48"
)

var testNow = time.Date(2026, 12, 26, 5, 0, 0, 0, time.UTC)

func newTestProvider(t *testing.T, handler http.HandlerFunc) *Provider {
	t.Helper()
	srv := httptest.NewServer(handler)
	t.Cleanup(srv.Close)
	p := New(Config{
		BaseURL:    srv.URL,
		APIKey:     testAPIKey,
		SecretKey:  testSecretKey,
		Passphrase: testPassphrase,
		Timeout:    5 * time.Second,
	})
	p.now = func() time.Time { return testNow }
	return p
}

func expectedSignature(timestamp, requestPath string) string {
	mac := hmac.New(sha256.New, []byte(testSecretKey))
	mac.Write([]byte(timestamp + "GET" + requestPath))
	return base64.StdEncoding.EncodeToString(mac.Sum(nil))
}

func requireSignedRequest(t *testing.T, r *http.Request) {
	t.Helper()
	timestamp := testNow.Format("2006-01-02T15:04:05.000Z")
	if got := r.Header.Get("OK-ACCESS-KEY"); got != testAPIKey {
		t.Fatalf("OK-ACCESS-KEY = %q", got)
	}
	if got := r.Header.Get("OK-ACCESS-PASSPHRASE"); got != testPassphrase {
		t.Fatalf("OK-ACCESS-PASSPHRASE = %q", got)
	}
	if got := r.Header.Get("OK-ACCESS-TIMESTAMP"); got != timestamp {
		t.Fatalf("OK-ACCESS-TIMESTAMP = %q, want %q", got, timestamp)
	}
	if got, want := r.Header.Get("OK-ACCESS-SIGN"), expectedSignature(timestamp, r.URL.RequestURI()); got != want {
		t.Fatalf("OK-ACCESS-SIGN = %q, want %q", got, want)
	}
}

func TestGetQuotesSameChain(t *testing.T) {
	p := newTestProvider(t, func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet || r.URL.Path != quotePath {
			t.Fatalf("request = %s %s", r.Method, r.URL.Path)
		}
		requireSignedRequest(t, r)
		q := r.URL.Query()
		if q.Get("chainIndex") != "1" || q.Get("amount") != "1000000000000000000" ||
			q.Get("fromTokenAddress") != nativeAddress || q.Get("toTokenAddress") != testUSDC ||
			q.Get("swapMode") != "exactIn" {
			t.Fatalf("query = %v", q)
		}
		_, _ = w.Write([]byte(`{
			"code":"0","msg":"","data":[{
				"chainIndex":"1","quoteId":"3140782614474260004",
				"fromTokenAmount":"1000000000000000000","toTokenAmount":"1560181868",
				"tradeFee":"0.04","estimateGasFee":"338400","priceImpactPercent":"-0.01",
				"fromToken":{"tokenSymbol":"ETH","decimal":"18","tokenUnitPrice":"1560.4"},
				"toToken":{"tokenSymbol":"USDC","decimal":"6","tokenUnitPrice":"1"},
				"dexRouterList":[
					{"dexProtocol":{"dexName":"AerodromeSlipstream","percent":"86.51"}},
					{"dexProtocol":{"dexName":"Uniswap V4","percent":"13.49"}}
				]
			}]
		}`))
	})
	eth, ok := tokens.Find("eip155:1", "ETH")
	if !ok {
		t.Fatal("ETH token missing")
	}
	usdc, ok := tokens.Find("eip155:1", "USDC")
	if !ok {
		t.Fatal("USDC token missing")
	}
	chain, ok := chains.Resolve("eip155:1")
	if !ok {
		t.Fatal("ethereum chain missing")
	}
	quotes, warnings, err := p.GetQuotes(context.Background(), models.QuoteRequest{Amount: "1", Slippage: 0.5}, chain, chain, eth, usdc)
	if err != nil {
		t.Fatalf("GetQuotes error: %v", err)
	}
	if len(warnings) != 0 || len(quotes) != 1 {
		t.Fatalf("quotes=%+v warnings=%v", quotes, warnings)
	}
	q := quotes[0]
	if q.ID != "okx-3140782614474260004" || q.Provider != "okx" || q.ProviderType != "dex" || !q.Executable {
		t.Fatalf("quote identity/execution = %+v", q)
	}
	if q.AmountIn != "1" || q.AmountInBaseUnits != "1000000000000000000" ||
		q.AmountOut != "1560.181868" || q.AmountOutBaseUnits != "1560181868" {
		t.Fatalf("quote amounts = %+v", q)
	}
	if q.AmountOutMin != "1552.380958" {
		t.Fatalf("AmountOutMin = %q, want 1552.380958", q.AmountOutMin)
	}
	if q.AmountInUSD != "1560.4" || q.AmountOutUSD != "1560.181868" {
		t.Fatalf("quote USD = %q / %q", q.AmountInUSD, q.AmountOutUSD)
	}
	if q.Fees.GasUSD != "0.04" || q.Fees.TotalUSD != "0.04" || q.Fees.GasRaw != "338400" {
		t.Fatalf("fees = %+v", q.Fees)
	}
	if q.ETA != 10 || q.PriceImpact != "-0.01" || len(q.Route) != 2 {
		t.Fatalf("eta/impact/route = %+v", q)
	}
	if q.Route[0].Provider != "AerodromeSlipstream" || q.Route[1].Provider != "Uniswap V4" {
		t.Fatalf("route providers = %+v", q.Route)
	}
	if q.ExpiresAt == nil || !q.ExpiresAt.Equal(testNow.Add(60*time.Second)) {
		t.Fatalf("ExpiresAt = %v", q.ExpiresAt)
	}
}

func TestGetQuotesCrossChainNoRoute(t *testing.T) {
	p := newTestProvider(t, func(w http.ResponseWriter, r *http.Request) {
		t.Fatalf("unexpected request %s", r.URL.Path)
	})
	ethChain, _ := chains.Resolve("eip155:1")
	arbChain, _ := chains.Resolve("eip155:42161")
	eth, _ := tokens.Find("eip155:1", "ETH")
	usdc, _ := tokens.Find("eip155:42161", "USDC")
	_, _, err := p.GetQuotes(context.Background(), models.QuoteRequest{Amount: "1"}, ethChain, arbChain, eth, usdc)
	if !errors.Is(err, models.ErrNoRoute) {
		t.Fatalf("err = %v, want ErrNoRoute", err)
	}
}

func TestGetQuotesRateLimited(t *testing.T) {
	p := newTestProvider(t, func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusTooManyRequests)
		_, _ = w.Write([]byte(`{"code":"50011","msg":"Too Many Requests"}`))
	})
	chain, _ := chains.Resolve("eip155:1")
	eth, _ := tokens.Find("eip155:1", "ETH")
	usdc, _ := tokens.Find("eip155:1", "USDC")
	_, _, err := p.GetQuotes(context.Background(), models.QuoteRequest{Amount: "1"}, chain, chain, eth, usdc)
	if !errors.Is(err, models.ErrRateLimited) {
		t.Fatalf("err = %v, want ErrRateLimited", err)
	}
}

func TestBuildSwapNative(t *testing.T) {
	p := newTestProvider(t, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != swapPath {
			t.Fatalf("unexpected path %s", r.URL.Path)
		}
		requireSignedRequest(t, r)
		q := r.URL.Query()
		if q.Get("chainIndex") != "1" || q.Get("amount") != "1000000000000000000" ||
			q.Get("fromTokenAddress") != nativeAddress || q.Get("toTokenAddress") != testUSDC ||
			q.Get("slippagePercent") != "0.5" || q.Get("userWalletAddress") != testSender ||
			q.Get("swapMode") != "exactIn" {
			t.Fatalf("query = %v", q)
		}
		_, _ = w.Write([]byte(`{
			"code":"0","msg":"","data":[{
				"routerResult":{"quoteId":"q1","toTokenAmount":"1560181919"},
				"tx":{
					"data":"0xdeadbeef00","to":"` + testRouter + `","value":"1000000000000000000",
					"gas":"402249","gasPrice":"116191143","maxPriorityFeePerGas":"26560818",
					"minReceiveAmount":"1552381009"
				}
			}]
		}`))
	})
	chain, _ := chains.Resolve("eip155:1")
	eth, _ := tokens.Find("eip155:1", "ETH")
	usdc, _ := tokens.Find("eip155:1", "USDC")
	req := models.SwapBuildRequest{
		QuoteRequest: models.QuoteRequest{Amount: "1", Slippage: 0.5, Sender: testSender, Recipient: testSender},
		Provider:     "okx",
	}
	resp, warnings, err := p.BuildSwap(context.Background(), req, chain, chain, eth, usdc)
	if err != nil {
		t.Fatalf("BuildSwap error: %v", err)
	}
	if len(warnings) != 0 {
		t.Fatalf("warnings = %v", warnings)
	}
	if resp.Provider != "okx" || resp.ProviderType != "dex" || resp.QuoteID != "okx-q1" || resp.ProviderRequestID != "q1" {
		t.Fatalf("resp identity = %+v", resp)
	}
	if resp.AmountIn != "1" || resp.AmountOut != "1560.181919" || resp.AmountOutMin != "1552.381009" {
		t.Fatalf("resp amounts = %+v", resp)
	}
	if resp.Approval != nil {
		t.Fatalf("native swap should not require approval: %+v", resp.Approval)
	}
	if err := transaction.ValidateBuildResponse(resp, "1"); err != nil {
		t.Fatalf("invalid build response: %v", err)
	}
	if resp.Transaction.To != testRouter || resp.Transaction.Data != "0xdeadbeef00" ||
		resp.Transaction.Value != "0xde0b6b3a7640000" {
		t.Fatalf("tx = %+v", resp.Transaction)
	}
}

func TestBuildSwapERC20Approval(t *testing.T) {
	p := newTestProvider(t, func(w http.ResponseWriter, r *http.Request) {
		requireSignedRequest(t, r)
		q := r.URL.Query()
		switch r.URL.Path {
		case swapPath:
			if q.Get("fromTokenAddress") != testUSDC || q.Get("toTokenAddress") != nativeAddress ||
				q.Get("amount") != "100000000" || q.Get("userWalletAddress") != testSender {
				t.Fatalf("swap query = %v", q)
			}
			_, _ = w.Write([]byte(`{
				"code":"0","msg":"","data":[{
					"routerResult":{"quoteId":"q2","toTokenAmount":"63736708437314294"},
					"tx":{
						"data":"0xabcdef01","to":"` + testRouter + `","value":"0",
						"gas":"417825","gasPrice":"107140430","maxPriorityFeePerGas":"25000000",
						"minReceiveAmount":"63736708437314294"
					}
				}]
			}`))
		case approvePath:
			if q.Get("chainIndex") != "1" || q.Get("tokenContractAddress") != testUSDC ||
				q.Get("approveAmount") != "100000000" {
				t.Fatalf("approve query = %v", q)
			}
			_, _ = w.Write([]byte(`{
				"code":"0","msg":"","data":[{
					"data":"0x095ea7b3","dexContractAddress":"0x40aA958dd87FC8305b97f2BA922CDdCa374bcD7f",
					"gasLimit":"70000","gasPrice":"105930898"
				}]
			}`))
		default:
			t.Fatalf("unexpected path %s", r.URL.Path)
		}
	})
	chain, _ := chains.Resolve("eip155:1")
	usdc, _ := tokens.Find("eip155:1", "USDC")
	eth, _ := tokens.Find("eip155:1", "ETH")
	req := models.SwapBuildRequest{
		QuoteRequest: models.QuoteRequest{Amount: "100", Slippage: 0.5, Sender: testSender, Recipient: testSender},
		Provider:     "okx",
	}
	resp, _, err := p.BuildSwap(context.Background(), req, chain, chain, usdc, eth)
	if err != nil {
		t.Fatalf("BuildSwap error: %v", err)
	}
	if err := transaction.ValidateBuildResponse(resp, "1"); err != nil {
		t.Fatalf("invalid build response: %v", err)
	}
	if resp.Approval == nil {
		t.Fatal("ERC20 swap should include an approval")
	}
	if resp.Approval.Spender != "0x40aA958dd87FC8305b97f2BA922CDdCa374bcD7f" ||
		resp.Approval.Token != usdc.Address ||
		resp.Approval.Transaction.To != usdc.Address {
		t.Fatalf("approval = %+v", resp.Approval)
	}
	if !strings.HasPrefix(resp.Approval.Transaction.Data, "0x095ea7b3") ||
		!strings.HasSuffix(resp.Approval.Transaction.Data, "0000000000000000000000000000000000000000000000000000000005f5e100") {
		t.Fatalf("approval calldata = %q", resp.Approval.Transaction.Data)
	}
	if resp.AmountOut != "0.063736708437314294" || resp.AmountOutMin != "0.063736708437314294" {
		t.Fatalf("resp amounts = %+v", resp)
	}
}

func TestBuildSwapRejectsDifferentRecipient(t *testing.T) {
	p := newTestProvider(t, func(w http.ResponseWriter, r *http.Request) {
		t.Fatalf("unexpected request %s", r.URL.Path)
	})
	chain, _ := chains.Resolve("eip155:1")
	eth, _ := tokens.Find("eip155:1", "ETH")
	usdc, _ := tokens.Find("eip155:1", "USDC")
	req := models.SwapBuildRequest{
		QuoteRequest: models.QuoteRequest{
			Amount:    "1",
			Sender:    testSender,
			Recipient: "0x2222222222222222222222222222222222222222",
		},
		Provider: "okx",
	}
	_, _, err := p.BuildSwap(context.Background(), req, chain, chain, eth, usdc)
	if err == nil || !strings.Contains(err.Error(), "recipient") {
		t.Fatalf("err = %v, want recipient mismatch error", err)
	}
}

func TestGetStatus(t *testing.T) {
	statuses := map[string]string{
		"success":   models.SwapStatusDone,
		"fail":      models.SwapStatusFailed,
		"pending":   models.SwapStatusPending,
		"not-found": models.SwapStatusPending,
	}
	for name, want := range statuses {
		t.Run(name, func(t *testing.T) {
			p := newTestProvider(t, func(w http.ResponseWriter, r *http.Request) {
				if r.URL.Path != historyPath {
					t.Fatalf("unexpected path %s", r.URL.Path)
				}
				requireSignedRequest(t, r)
				if r.URL.Query().Get("chainIndex") != "1" || r.URL.Query().Get("txHash") != "0xabc" {
					t.Fatalf("query = %v", r.URL.Query())
				}
				if name == "not-found" {
					_, _ = w.Write([]byte(`{"code":"0","msg":"","data":{}}`))
					return
				}
				payload := map[string]any{
					"chainIndex": "1", "txHash": "0xabc", "status": name, "errorMsg": "",
					"toTokenDetails": map[string]any{"symbol": "USDC", "amount": "1560181868", "tokenAddress": testUSDC},
				}
				if name == "fail" {
					payload["errorMsg"] = "execution reverted"
				}
				body, _ := json.Marshal(map[string]any{"code": "0", "msg": "", "data": payload})
				_, _ = w.Write(body)
			})
			resp, err := p.GetStatus(context.Background(), models.SwapStatusRequest{
				Provider:    "okx",
				TxHash:      "0xabc",
				FromChainID: "eip155:1",
				ToChainID:   "eip155:1",
			})
			if err != nil {
				t.Fatalf("GetStatus error: %v", err)
			}
			if resp.Status != want {
				t.Fatalf("status = %q, want %q", resp.Status, want)
			}
			if len(resp.ExplorerURLs) != 1 || resp.ExplorerURLs[0].URL != "https://etherscan.io/tx/0xabc" {
				t.Fatalf("explorer urls = %+v", resp.ExplorerURLs)
			}
			if name == "fail" && resp.Error != "execution reverted" {
				t.Fatalf("error = %q", resp.Error)
			}
			if name == "success" {
				if resp.Output == nil || resp.Output.TokenSymbol != "USDC" || resp.Output.AmountBaseUnits != "1560181868" {
					t.Fatalf("output = %+v", resp.Output)
				}
			}
		})
	}
}

const testReferrer = "0x2222222222222222222222222222222222222222"

func TestGetQuotesWithFromTokenPartnerFee(t *testing.T) {
	p := newTestProvider(t, func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query()
		if q.Get("feePercent") != "0.2" || q.Get("fromTokenReferrerWalletAddress") != testReferrer {
			t.Fatalf("fee query = %v", q)
		}
		if q.Has("toTokenReferrerWalletAddress") {
			t.Fatalf("unexpected toToken referrer: %v", q)
		}
		_, _ = w.Write([]byte(`{
			"code":"0","msg":"","data":[{
				"chainIndex":"1","quoteId":"fee-1",
				"fromTokenAmount":"1000000000000000000","toTokenAmount":"1556500000",
				"tradeFee":"0.04","estimateGasFee":"230400",
				"fromToken":{"tokenSymbol":"ETH","decimal":"18","tokenUnitPrice":"1560.4"},
				"toToken":{"tokenSymbol":"USDC","decimal":"6","tokenUnitPrice":"1"}
			}]
		}`))
	})
	p.feePercent = 0.2
	p.referrerAddress = testReferrer
	p.feeSide = "from"
	chain, _ := chains.Resolve("eip155:1")
	eth, _ := tokens.Find("eip155:1", "ETH")
	usdc, _ := tokens.Find("eip155:1", "USDC")
	quotes, _, err := p.GetQuotes(context.Background(), models.QuoteRequest{Amount: "1", Slippage: 0.5}, chain, chain, eth, usdc)
	if err != nil {
		t.Fatalf("GetQuotes error: %v", err)
	}
	if len(quotes) != 1 {
		t.Fatalf("quotes = %+v", quotes)
	}
	fees := quotes[0].Fees
	if fees.GasUSD != "0.04" || fees.IntegratorFeeUSD != "3.1208" || fees.TotalUSD != "3.1608" {
		t.Fatalf("fees = %+v", fees)
	}
	if quotes[0].AmountOut != "1556.5" {
		t.Fatalf("AmountOut = %q", quotes[0].AmountOut)
	}
}

func TestGetQuotesWithToTokenPartnerFee(t *testing.T) {
	p := newTestProvider(t, func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query()
		if q.Get("feePercent") != "0.2" || q.Get("toTokenReferrerWalletAddress") != testReferrer {
			t.Fatalf("fee query = %v", q)
		}
		if q.Has("fromTokenReferrerWalletAddress") {
			t.Fatalf("unexpected fromToken referrer: %v", q)
		}
		_, _ = w.Write([]byte(`{
			"code":"0","msg":"","data":[{
				"chainIndex":"1","quoteId":"fee-2",
				"fromTokenAmount":"1000000000000000000","toTokenAmount":"1560181868",
				"tradeFee":"0.04",
				"fromToken":{"tokenSymbol":"ETH","decimal":"18","tokenUnitPrice":"1560.4"},
				"toToken":{"tokenSymbol":"USDC","decimal":"6","tokenUnitPrice":"1"}
			}]
		}`))
	})
	p.feePercent = 0.2
	p.referrerAddress = testReferrer
	p.feeSide = "to"
	chain, _ := chains.Resolve("eip155:1")
	eth, _ := tokens.Find("eip155:1", "ETH")
	usdc, _ := tokens.Find("eip155:1", "USDC")
	quotes, _, err := p.GetQuotes(context.Background(), models.QuoteRequest{Amount: "1", Slippage: 0.5}, chain, chain, eth, usdc)
	if err != nil {
		t.Fatalf("GetQuotes error: %v", err)
	}
	fees := quotes[0].Fees
	if fees.IntegratorFeeUSD != "3.12661697" || fees.GasUSD != "0.04" || fees.TotalUSD != "3.16661697" {
		t.Fatalf("fees = %+v", fees)
	}
}

func TestBuildSwapWithPartnerFee(t *testing.T) {
	p := newTestProvider(t, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != swapPath {
			t.Fatalf("unexpected path %s", r.URL.Path)
		}
		q := r.URL.Query()
		if q.Get("feePercent") != "0.2" || q.Get("fromTokenReferrerWalletAddress") != testReferrer {
			t.Fatalf("fee query = %v", q)
		}
		_, _ = w.Write([]byte(`{
			"code":"0","msg":"","data":[{
				"routerResult":{"quoteId":"fee-swap","toTokenAmount":"1556500000"},
				"tx":{
					"data":"0xdeadbeef00","to":"` + testRouter + `","value":"1000000000000000000",
					"gas":"402249","gasPrice":"116191143","minReceiveAmount":"1548717500"
				}
			}]
		}`))
	})
	p.feePercent = 0.2
	p.referrerAddress = testReferrer
	p.feeSide = "from"
	chain, _ := chains.Resolve("eip155:1")
	eth, _ := tokens.Find("eip155:1", "ETH")
	usdc, _ := tokens.Find("eip155:1", "USDC")
	req := models.SwapBuildRequest{
		QuoteRequest: models.QuoteRequest{Amount: "1", Slippage: 0.5, Sender: testSender, Recipient: testSender},
		Provider:     "okx",
	}
	resp, _, err := p.BuildSwap(context.Background(), req, chain, chain, eth, usdc)
	if err != nil {
		t.Fatalf("BuildSwap error: %v", err)
	}
	if resp.AmountOut != "1556.5" || resp.AmountOutMin != "1548.7175" {
		t.Fatalf("amounts = %+v", resp)
	}
	if err := transaction.ValidateBuildResponse(resp, "1"); err != nil {
		t.Fatalf("invalid build response: %v", err)
	}
}

func TestPartnerFeeConfiguration(t *testing.T) {
	t.Setenv("SWAP_OKX_FEE_PERCENT", "0.1")
	t.Setenv("SWAP_OKX_REFERRER_ADDRESS", testReferrer)
	t.Setenv("SWAP_OKX_FEE_SIDE", "to")
	cfg := ConfigFromEnv()
	if cfg.FeePercent != 0.1 || cfg.ReferrerAddress != testReferrer || cfg.FeeSide != "to" {
		t.Fatalf("ConfigFromEnv fee = %+v", cfg)
	}
	p := New(cfg)
	if p.feePercent != 0.1 || p.referrerAddress != testReferrer || p.feeSide != "to" {
		t.Fatalf("provider fee = %+v", p)
	}

	disabled := New(Config{APIKey: "k", SecretKey: "s", Passphrase: "p", FeePercent: 0.2})
	if disabled.feePercent != 0 {
		t.Fatalf("fee without referrer should be disabled, got %v", disabled.feePercent)
	}
	capped := New(Config{APIKey: "k", SecretKey: "s", Passphrase: "p", FeePercent: 5, ReferrerAddress: testReferrer})
	if capped.feePercent != 3 {
		t.Fatalf("fee cap = %v, want 3", capped.feePercent)
	}
}
