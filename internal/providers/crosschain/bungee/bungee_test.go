package bungee

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/lfaoro/swap/internal/chains"
	"github.com/lfaoro/swap/internal/models"
	"github.com/lfaoro/swap/internal/tokens"
)

const (
	testSender    = "0x552008c0f6870c2f77e5cC1d2eb9bdff03e30Ea0"
	testRecipient = "9WzDXwBbmkg8ZTbNMqUxvQRAyrZzDsGYdLVL9zYtAWWM"
)

const sampleQuote = `{
  "success": true,
  "statusCode": 200,
  "result": {
    "originChainId": 8453,
    "destinationChainId": 42161,
    "quoteType": "EXACT_INPUT",
    "input": {
      "token": {"chainId":8453,"address":"0x833589fcd6edb6e08f4c7c32d4f71b54bda02913","name":"USDC","symbol":"USDC","decimals":6},
      "amount": "1000000",
      "priceInUsd": 1,
      "valueInUsd": 1
    },
    "routes": [
      {
        "userOp": "tx",
        "quoteId": "0xlower",
        "expiresAt": 1893456000,
        "output": {
          "token": {"chainId":42161,"address":"0xaf88d065e77c8cc2239327c5edb3a432268e5831","name":"USDC","symbol":"USDC","decimals":6},
          "amount": "980000",
          "minAmountOut": "975000",
          "priceInUsd": 1,
          "valueInUsd": 0.98
        },
        "estimatedTime": 12,
        "routeTags": ["SUGGESTED"],
        "routeDetails": {
          "bridgeDetails": {"protocol":{"name":"across","displayName":"Across"}},
          "feeDetails": {"feeAmount":"1000","feeBps":10,"isFeeInInputToken":true,"feeToken":{"chainId":8453,"address":"0x833589fcd6edb6e08f4c7c32d4f71b54bda02913","symbol":"USDC","decimals":6}},
          "dexDetails": null
        },
        "txData": {"kind":"evm_tx","object":{"chainId":8453,"to":"0x1111111111111111111111111111111111111111","data":"0x11111111","value":"0"}},
        "gasFee": {"gasLimit":"500000","gasPrice":"1000000","estimatedFee":"500000000000","feeInUsd":0.001}
      },
      {
        "userOp": "tx",
        "quoteId": "0xbest",
        "expiresAt": 1893456000,
        "output": {
          "token": {"chainId":42161,"address":"0xaf88d065e77c8cc2239327c5edb3a432268e5831","name":"USDC","symbol":"USDC","decimals":6},
          "amount": "995505",
          "minAmountOut": "990527",
          "priceInUsd": 1,
          "valueInUsd": 0.995505
        },
        "estimatedTime": 3,
        "routeTags": ["FASTEST", "MAX_OUTPUT", "SUGGESTED"],
        "routeDetails": {
          "bridgeDetails": {"protocol":{"name":"rfq-vault-executor","displayName":"Socket Intents"}},
          "feeDetails": {"feeAmount":"2000","feeBps":20,"isFeeInInputToken":true,"feeToken":{"chainId":8453,"address":"0x833589fcd6edb6e08f4c7c32d4f71b54bda02913","symbol":"USDC","decimals":6}},
          "dexDetails": null
        },
        "approval": {
          "spenderAddress": "0x50c4E75a512F2A14A7b304787Adf79C4531A5909",
          "amount": "1000000",
          "tokenAddress": "0x833589fcd6edb6e08f4c7c32d4f71b54bda02913",
          "userAddress": "0x552008c0f6870c2f77e5cc1d2eb9bdff03e30ea0"
        },
        "txData": {"kind":"evm_tx","object":{"chainId":8453,"to":"0x50c4E75a512F2A14A7b304787Adf79C4531A5909","data":"0x2213bc0b","value":"0"}},
        "gasFee": {"gasLimit":"500000","gasPrice":"6000000","estimatedFee":"3000000000000","feeInUsd":0.0013},
        "statusCheck": {"endpoint":"https://public-backend.socket.tech/v3/swap/status?quoteId=0xbest","method":"GET","intervalSec":5,"maxDurationSec":600}
      }
    ]
  },
  "message": null
}`

func testChainsAndTokens(t *testing.T) (chains.Chain, chains.Chain, tokens.Token, tokens.Token) {
	t.Helper()
	fromChain, ok := chains.Resolve("base")
	if !ok {
		t.Fatal("resolve base")
	}
	toChain, ok := chains.Resolve("arbitrum")
	if !ok {
		t.Fatal("resolve arbitrum")
	}
	fromToken, ok := tokens.Find(fromChain.ID, "USDC")
	if !ok {
		t.Fatal("find USDC on base")
	}
	toToken, ok := tokens.Find(toChain.ID, "USDC")
	if !ok {
		t.Fatal("find USDC on arbitrum")
	}
	return fromChain, toChain, fromToken, toToken
}

func TestGetQuotesSelectsBestRouteAndMapsFields(t *testing.T) {
	var gotQuery map[string]string
	var gotAPIKey, gotAffiliate string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/v3/swap/quote" {
			t.Fatalf("path = %s", r.URL.Path)
		}
		gotQuery = map[string]string{}
		for key := range r.URL.Query() {
			gotQuery[key] = r.URL.Query().Get(key)
		}
		gotAPIKey = r.Header.Get("x-api-key")
		gotAffiliate = r.Header.Get("affiliate")
		_, _ = w.Write([]byte(sampleQuote))
	}))
	defer srv.Close()

	fromChain, toChain, fromToken, toToken := testChainsAndTokens(t)
	p := New(Config{
		BaseURL:         srv.URL,
		APIKey:          "test-key",
		Affiliate:       "swap-test",
		FeeTakerAddress: "0x000000000000000000000000000000000000dEaD",
		FeeBps:          20,
	})
	quotes, warnings, err := p.GetQuotes(context.Background(), models.QuoteRequest{
		Amount:    "1",
		Slippage:  0.5,
		Sender:    testSender,
		Recipient: testRecipient,
	}, fromChain, toChain, fromToken, toToken)
	if err != nil {
		t.Fatalf("GetQuotes: %v", err)
	}
	if len(warnings) != 0 {
		t.Fatalf("warnings = %v", warnings)
	}
	if len(quotes) != 1 {
		t.Fatalf("quotes = %d", len(quotes))
	}
	q := quotes[0]
	if q.Provider != "bungee" || q.ProviderType != "crosschain" || !q.Executable {
		t.Fatalf("quote = %+v", q)
	}
	if q.ID != "bungee-0xbest" || q.AmountIn != "1" || q.AmountInBaseUnits != "1000000" {
		t.Fatalf("quote id/in = %+v", q)
	}
	if q.AmountOut != "0.995505" || q.AmountOutBaseUnits != "995505" || q.AmountOutMin != "0.990527" {
		t.Fatalf("out amounts = %+v", q)
	}
	if q.AmountInUSD != "1" || q.AmountOutUSD != "0.995505" {
		t.Fatalf("usd = %+v", q)
	}
	if q.Fees.GasUSD != "0.0013" || q.Fees.ProtocolFeeUSD != "0.002" || q.Fees.TotalUSD != "0.0033" {
		t.Fatalf("fees = %+v", q.Fees)
	}
	if q.ETA != 3 || len(q.Route) != 1 || q.Route[0].Provider != "Socket Intents" {
		t.Fatalf("eta/route = %+v %+v", q.ETA, q.Route)
	}
	if q.ApprovalAddress != "0x50c4E75a512F2A14A7b304787Adf79C4531A5909" || len(q.TX) == 0 || len(q.Raw) == 0 {
		t.Fatalf("approval/tx = %+v", q)
	}
	if gotQuery["userOps"] != "tx" || gotQuery["originChainId"] != "8453" || gotQuery["destinationChainId"] != "42161" {
		t.Fatalf("query chains = %v", gotQuery)
	}
	if gotQuery["inputToken"] != fromToken.Address || gotQuery["outputToken"] != toToken.Address || gotQuery["inputAmount"] != "1000000" {
		t.Fatalf("query tokens = %v", gotQuery)
	}
	if gotQuery["userAddress"] != testSender || gotQuery["receiverAddress"] != testRecipient || gotQuery["slippage"] != "0.5" {
		t.Fatalf("query addresses = %v", gotQuery)
	}
	if gotQuery["feeBps"] != "20" || gotQuery["feeTakerAddress"] == "" {
		t.Fatalf("query fee = %v", gotQuery)
	}
	if gotAPIKey != "test-key" || gotAffiliate != "swap-test" {
		t.Fatalf("headers = %q %q", gotAPIKey, gotAffiliate)
	}
}

func TestGetQuotesFractionalEstimatedTime(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body := strings.Replace(sampleQuote, `"estimatedTime": 3,`, `"estimatedTime": 8.5,`, 1)
		_, _ = w.Write([]byte(body))
	}))
	defer srv.Close()

	fromChain, toChain, fromToken, toToken := testChainsAndTokens(t)
	p := New(Config{BaseURL: srv.URL})
	quotes, _, err := p.GetQuotes(context.Background(), models.QuoteRequest{
		Amount:    "1",
		Slippage:  0.5,
		Sender:    testSender,
		Recipient: testRecipient,
	}, fromChain, toChain, fromToken, toToken)
	if err != nil {
		t.Fatalf("GetQuotes: %v", err)
	}
	if len(quotes) != 1 {
		t.Fatalf("quotes = %d", len(quotes))
	}
	if quotes[0].ETA != 9 {
		t.Fatalf("ETA = %d want 9", quotes[0].ETA)
	}
}

func TestGetQuotesNativeTokenMapping(t *testing.T) {
	var gotQuery map[string]string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotQuery = map[string]string{}
		for key := range r.URL.Query() {
			gotQuery[key] = r.URL.Query().Get(key)
		}
		body := strings.ReplaceAll(sampleQuote, "0x833589fcd6edb6e08f4c7c32d4f71b54bda02913", socketNativeAddress)
		_, _ = w.Write([]byte(body))
	}))
	defer srv.Close()
	fromChain, toChain, _, toToken := testChainsAndTokens(t)
	fromToken, ok := tokens.Find(fromChain.ID, "ETH")
	if !ok {
		t.Fatal("find ETH on base")
	}
	toToken, _ = tokens.Find(toChain.ID, "ETH")
	p := New(Config{BaseURL: srv.URL})
	quotes, _, err := p.GetQuotes(context.Background(), models.QuoteRequest{Amount: "0.1", Sender: testSender, Recipient: testSender}, fromChain, toChain, fromToken, toToken)
	if err != nil {
		t.Fatalf("GetQuotes: %v", err)
	}
	if len(quotes) != 1 {
		t.Fatalf("quotes = %v", quotes)
	}
	if gotQuery["inputToken"] != socketNativeAddress || gotQuery["outputToken"] != socketNativeAddress {
		t.Fatalf("native query = %v", gotQuery)
	}
	if quotes[0].ApprovalAddress != "" {
		t.Fatalf("native quote should not need approval: %q", quotes[0].ApprovalAddress)
	}
}

func TestBuildSwapWithApproval(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(sampleQuote))
	}))
	defer srv.Close()
	fromChain, toChain, fromToken, toToken := testChainsAndTokens(t)
	p := New(Config{BaseURL: srv.URL})
	resp, warnings, err := p.BuildSwap(context.Background(), models.SwapBuildRequest{
		QuoteRequest: models.QuoteRequest{Amount: "1", Slippage: 0.5, Sender: testSender, Recipient: testRecipient},
		Provider:     "bungee",
	}, fromChain, toChain, fromToken, toToken)
	if err != nil {
		t.Fatalf("BuildSwap: %v", err)
	}
	if len(warnings) != 0 {
		t.Fatalf("warnings = %v", warnings)
	}
	if resp.Provider != "bungee" || resp.ProviderType != "crosschain" || resp.ProviderRequestID != "0xbest" || resp.Bridge != "Socket Intents" {
		t.Fatalf("resp = %+v", resp)
	}
	if resp.AmountOut != "0.995505" || resp.AmountOutMin != "0.990527" {
		t.Fatalf("amounts = %+v", resp)
	}
	tx := resp.Transaction
	if tx.Type != "evm" || tx.ChainID != "8453" || tx.From != testSender {
		t.Fatalf("tx = %+v", tx)
	}
	if tx.To != "0x50c4E75a512F2A14A7b304787Adf79C4531A5909" || tx.Data != "0x2213bc0b" || tx.Value != "0x0" {
		t.Fatalf("tx payload = %+v", tx)
	}
	if resp.Approval == nil || !strings.EqualFold(resp.Approval.Token, fromToken.Address) || resp.Approval.Spender != "0x50c4E75a512F2A14A7b304787Adf79C4531A5909" {
		t.Fatalf("approval = %+v", resp.Approval)
	}
	if atx := resp.Approval.Transaction; atx.Type != "evm" || !strings.EqualFold(atx.To, fromToken.Address) || !strings.HasPrefix(atx.Data, "0x095ea7b3") {
		t.Fatalf("approval tx = %+v", atx)
	}
	if len(resp.Raw) == 0 {
		t.Fatal("expected raw response to be preserved")
	}
}

func TestSocketErrorMessageCloudflare(t *testing.T) {
	body := []byte(`{"type":"https://developers.cloudflare.com/support/troubleshooting/http-status-codes/cloudflare-1xxx-errors/error-1015/","title":"Error 1015: You are being rate limited","status":429,"detail":"You are being rate-limited by the website owner's configuration."}`)
	if got := socketErrorMessage(body); got != "Error 1015: You are being rate limited" {
		t.Fatalf("message = %q", got)
	}
	detailOnly := []byte(`{"detail":"upstream unavailable"}`)
	if got := socketErrorMessage(detailOnly); got != "upstream unavailable" {
		t.Fatalf("detail message = %q", got)
	}
}

func TestGetQuotesErrors(t *testing.T) {
	fromChain, toChain, fromToken, toToken := testChainsAndTokens(t)
	cases := []struct {
		name    string
		status  int
		body    string
		wantErr string
	}{
		{"bad request", http.StatusBadRequest, `{"success":false,"statusCode":400,"message":"Validation Error: bad token"}`, "bad token"},
		{"rate limited", http.StatusTooManyRequests, `{"message":"slow down"}`, "rate limited"},
		{"invalid json", http.StatusOK, `{`, "invalid quote response"},
		{"no routes", http.StatusOK, `{"success":true,"statusCode":200,"result":{"routes":[]}}`, "no routes available"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.WriteHeader(tc.status)
				_, _ = w.Write([]byte(tc.body))
			}))
			defer srv.Close()
			p := New(Config{BaseURL: srv.URL})
			_, _, err := p.GetQuotes(context.Background(), models.QuoteRequest{Amount: "1", Sender: testSender, Recipient: testRecipient}, fromChain, toChain, fromToken, toToken)
			if err == nil || !strings.Contains(err.Error(), tc.wantErr) {
				t.Fatalf("error = %v want %q", err, tc.wantErr)
			}
		})
	}
}

func TestGetStatusMapping(t *testing.T) {
	statusBody := func(status, originHash, destHash, outputAmount string) string {
		originTx := "null"
		if originHash != "" {
			originTx = `"` + originHash + `"`
		}
		destTx := "null"
		if destHash != "" {
			destTx = `"` + destHash + `"`
		}
		return `{
			"success": true,
			"statusCode": 200,
			"result": {
				"quoteId": "0xbest",
				"userOp": "tx",
				"status": "` + status + `",
				"origin": {
					"chainId": 8453,
					"status": "COMPLETED",
					"txHash": ` + originTx + `,
					"input": [{"token":{"chainId":8453,"address":"0x833589fcd6edb6e08f4c7c32d4f71b54bda02913","symbol":"USDC","decimals":6},"amount":"1000000"}]
				},
				"destination": {
					"chainId": 42161,
					"status": "` + status + `",
					"txHash": ` + destTx + `,
					"output": [{"token":{"chainId":42161,"address":"0xaf88d065e77c8cc2239327c5edb3a432268e5831","symbol":"USDC","decimals":6},"amount":"` + outputAmount + `"}]
				},
				"routeDetails": {"name":"Socket Intents"}
			}
		}`
	}
	cases := []struct {
		name       string
		body       string
		wantStatus string
		wantSub    string
	}{
		{"pending", statusBody("PENDING", "", "", "0"), models.SwapStatusPending, "pending"},
		{"completed", statusBody("COMPLETED", "0xsrc", "0xdst", "995505"), models.SwapStatusDone, "completed"},
		{"failed", statusBody("FAILED", "0xsrc", "", "0"), models.SwapStatusFailed, "failed"},
		{"refunded", statusBody("REFUNDED", "0xsrc", "", "0"), models.SwapStatusFailed, "refunded"},
		{"refunding", statusBody("REFUNDING", "0xsrc", "", "0"), models.SwapStatusPending, "refunding"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			var gotQuoteID string
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if r.URL.Path != "/v3/swap/status" {
					t.Fatalf("path = %s", r.URL.Path)
				}
				gotQuoteID = r.URL.Query().Get("quoteId")
				_, _ = w.Write([]byte(tc.body))
			}))
			defer srv.Close()
			p := New(Config{BaseURL: srv.URL})
			status, err := p.GetStatus(context.Background(), models.SwapStatusRequest{
				Provider:          "bungee",
				ProviderRequestID: "0xbest",
				FromChainID:       "eip155:8453",
				ToChainID:         "eip155:42161",
			})
			if err != nil {
				t.Fatalf("GetStatus: %v", err)
			}
			if gotQuoteID != "0xbest" {
				t.Fatalf("quoteId = %q", gotQuoteID)
			}
			if status.Status != tc.wantStatus || status.Substatus != tc.wantSub {
				t.Fatalf("status = %+v", status)
			}
			if tc.wantStatus == models.SwapStatusDone {
				if status.Sending == nil || status.Sending.TxHash != "0xsrc" || status.Sending.TxLink != "https://basescan.org/tx/0xsrc" {
					t.Fatalf("sending = %+v", status.Sending)
				}
				if status.Receiving == nil || status.Receiving.TxHash != "0xdst" || status.Receiving.TxLink != "https://arbiscan.io/tx/0xdst" {
					t.Fatalf("receiving = %+v", status.Receiving)
				}
				if status.Output == nil || status.Output.Amount != "0.995505" || status.Output.AmountBaseUnits != "995505" || status.Output.TokenSymbol != "USDC" {
					t.Fatalf("output = %+v", status.Output)
				}
			}
		})
	}
}

func TestGetStatusRequiresProviderRequestID(t *testing.T) {
	p := New(Config{BaseURL: "http://127.0.0.1:1"})
	_, err := p.GetStatus(context.Background(), models.SwapStatusRequest{Provider: "bungee", TxHash: "0xabc"})
	if err == nil || !strings.Contains(err.Error(), "provider_request_id") {
		t.Fatalf("error = %v", err)
	}
}

func TestSumDecimals(t *testing.T) {
	if got := sumDecimals("0.0013", "0.002"); got != "0.0033" {
		t.Fatalf("sumDecimals = %q", got)
	}
	if got := sumDecimals("", ""); got != "" {
		t.Fatalf("empty sumDecimals = %q", got)
	}
}

const sampleSolanaQuote = `{
  "success": true,
  "statusCode": 200,
  "result": {
    "originChainId": 89999,
    "destinationChainId": 42161,
    "quoteType": "EXACT_INPUT",
    "input": {
      "token": {"chainId":89999,"address":"So11111111111111111111111111111111111111112","name":"Wrapped SOL","symbol":"SOL","decimals":9},
      "amount": "1000000000",
      "priceInUsd": 150,
      "valueInUsd": 150
    },
    "routes": [
      {
        "userOp": "tx",
        "quoteId": "sol-best",
        "expiresAt": 1893456000,
        "output": {
          "token": {"chainId":42161,"address":"0xaf88d065e77c8cc2239327c5edb3a432268e5831","name":"USDC","symbol":"USDC","decimals":6},
          "amount": "145000000",
          "minAmountOut": "144000000",
          "priceInUsd": 1,
          "valueInUsd": 145
        },
        "estimatedTime": 30,
        "routeDetails": {
          "bridgeDetails": {"protocol":{"name":"mayan","displayName":"Mayan Swift"}},
          "feeDetails": null
        },
        "txData": {
          "kind": "svm_instructions",
          "object": {
            "chainId": 89999,
            "data": {
              "instructions": [
                {
                  "programId": "TokenkegQfeZyiNwAJbNbGKPFXCWuBvf9Ss623VQ5DA",
                  "keys": [
                    {"pubkey":"9WzDXwBbmkg8ZTbNMqUxvQRAyrZzDsGYdLVL9zYtAWWM","isSigner":true,"isWritable":true},
                    {"pubkey":"EPjFWdd5AufqSSqeM2qN1xzybapC8G4wEGGkZwyTDt1v","isSigner":false,"isWritable":false}
                  ],
                  "data": [1,2,3,4]
                },
                {
                  "programId": "ComputeBudget111111111111111111111111111111",
                  "keys": [],
                  "data": "AQIDBA=="
                }
              ],
              "lookupTables": ["11111111111111111111111111111111"],
              "signers": []
            }
          }
        },
        "gasFee": {"limit":"0","feeInUsd":0.001}
      }
    ]
  },
  "message": null
}`

func testSolanaChainsAndTokens(t *testing.T) (chains.Chain, chains.Chain, tokens.Token, tokens.Token) {
	t.Helper()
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
		t.Fatal("find SOL on solana")
	}
	toToken, ok := tokens.Find(toChain.ID, "USDC")
	if !ok {
		t.Fatal("find USDC on arbitrum")
	}
	return fromChain, toChain, fromToken, toToken
}

func TestGetQuotesSolanaSourceInstructions(t *testing.T) {
	var gotQuery map[string]string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotQuery = map[string]string{}
		for key := range r.URL.Query() {
			gotQuery[key] = r.URL.Query().Get(key)
		}
		_, _ = w.Write([]byte(sampleSolanaQuote))
	}))
	defer srv.Close()

	fromChain, toChain, fromToken, toToken := testSolanaChainsAndTokens(t)
	p := New(Config{BaseURL: srv.URL})
	quotes, warnings, err := p.GetQuotes(context.Background(), models.QuoteRequest{
		Amount:    "1",
		Slippage:  0.5,
		Sender:    testRecipient,
		Recipient: testSender,
	}, fromChain, toChain, fromToken, toToken)
	if err != nil {
		t.Fatalf("GetQuotes: %v", err)
	}
	if len(warnings) != 0 {
		t.Fatalf("warnings = %v", warnings)
	}
	if len(quotes) != 1 {
		t.Fatalf("quotes = %d", len(quotes))
	}
	q := quotes[0]
	if !q.Executable || q.Provider != "bungee" || q.ID != "bungee-sol-best" {
		t.Fatalf("quote = %+v", q)
	}
	if q.AmountOut != "145" || q.AmountOutMin != "144" || len(q.TX) == 0 {
		t.Fatalf("quote amounts/tx = %+v", q)
	}
	if gotQuery["originChainId"] != "89999" || gotQuery["destinationChainId"] != "42161" {
		t.Fatalf("query chains = %v", gotQuery)
	}
	if gotQuery["inputToken"] != "So11111111111111111111111111111111111111112" || gotQuery["outputToken"] != toToken.Address {
		t.Fatalf("query tokens = %v", gotQuery)
	}
	if gotQuery["userAddress"] != testRecipient || gotQuery["receiverAddress"] != testSender {
		t.Fatalf("query addresses = %v", gotQuery)
	}
	if gotQuery["solanaTxVersion"] != "v0" {
		t.Fatalf("solanaTxVersion = %q", gotQuery["solanaTxVersion"])
	}
}

func TestBuildSwapSolanaSourceInstructions(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(sampleSolanaQuote))
	}))
	defer srv.Close()

	fromChain, toChain, fromToken, toToken := testSolanaChainsAndTokens(t)
	p := New(Config{BaseURL: srv.URL})
	resp, warnings, err := p.BuildSwap(context.Background(), models.SwapBuildRequest{
		QuoteRequest: models.QuoteRequest{Amount: "1", Slippage: 0.5, Sender: testRecipient, Recipient: testSender},
		Provider:     "bungee",
	}, fromChain, toChain, fromToken, toToken)
	if err != nil {
		t.Fatalf("BuildSwap: %v", err)
	}
	if len(warnings) != 0 {
		t.Fatalf("warnings = %v", warnings)
	}
	if resp.Provider != "bungee" || resp.ProviderRequestID != "sol-best" || resp.Approval != nil {
		t.Fatalf("resp = %+v", resp)
	}
	tx := resp.Transaction
	if tx.Type != "solana" || tx.ChainID != fromChain.ID || tx.From != testRecipient {
		t.Fatalf("tx = %+v", tx)
	}
	if len(tx.SolanaInstructions) != 2 || tx.SolanaInstructions[0].ProgramID != "TokenkegQfeZyiNwAJbNbGKPFXCWuBvf9Ss623VQ5DA" {
		t.Fatalf("instructions = %+v", tx.SolanaInstructions)
	}
	if tx.SolanaInstructions[0].Data != "AQIDBA==" || tx.SolanaInstructions[1].Data != "AQIDBA==" {
		t.Fatalf("instruction data = %+v", tx.SolanaInstructions)
	}
	if len(tx.SolanaLookupTables) != 1 || tx.SolanaLookupTables[0] != "11111111111111111111111111111111" {
		t.Fatalf("lookup tables = %+v", tx.SolanaLookupTables)
	}
	if tx.To != "" || tx.Data != "" {
		t.Fatalf("unexpected data/to: %+v", tx)
	}
}

func TestGetQuotesSolanaVersionedTransaction(t *testing.T) {
	payload := strings.Repeat("A", 160)
	body := strings.ReplaceAll(sampleSolanaQuote, `"kind": "svm_instructions",`, `"kind": "svm_versioned_tx",`)
	body = strings.ReplaceAll(body, `"object": {
            "chainId": 89999,
            "data": {`, `"object": {
            "chainId": 89999,
            "data": "`+payload+`",
            "ignored": {`)
	if body == sampleSolanaQuote {
		t.Fatal("fixture replacement failed")
	}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(body))
	}))
	defer srv.Close()

	fromChain, toChain, fromToken, toToken := testSolanaChainsAndTokens(t)
	p := New(Config{BaseURL: srv.URL})
	quotes, _, err := p.GetQuotes(context.Background(), models.QuoteRequest{Amount: "1", Sender: testRecipient, Recipient: testSender}, fromChain, toChain, fromToken, toToken)
	if err != nil {
		t.Fatalf("GetQuotes: %v", err)
	}
	if len(quotes) != 1 || !quotes[0].Executable {
		t.Fatalf("quotes = %+v", quotes)
	}
}

func TestGetQuotesSolanaRejectsEVMTransactionKind(t *testing.T) {
	body := strings.ReplaceAll(sampleSolanaQuote, `"kind": "svm_instructions",`, `"kind": "evm_tx",`)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(body))
	}))
	defer srv.Close()
	fromChain, toChain, fromToken, toToken := testSolanaChainsAndTokens(t)
	p := New(Config{BaseURL: srv.URL})
	quotes, _, err := p.GetQuotes(context.Background(), models.QuoteRequest{Amount: "1", Sender: testRecipient, Recipient: testSender}, fromChain, toChain, fromToken, toToken)
	if err != nil {
		t.Fatalf("GetQuotes: %v", err)
	}
	if len(quotes) != 1 || quotes[0].Executable {
		t.Fatalf("quotes = %+v", quotes)
	}
	if len(quotes[0].Risk.Flags) == 0 || quotes[0].Risk.Flags[0] != "unsupported_transaction_kind" {
		t.Fatalf("risk = %+v", quotes[0].Risk)
	}
}
