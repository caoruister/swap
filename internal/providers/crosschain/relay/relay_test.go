package relay

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/lfaoro/swap/internal/chains"
	"github.com/lfaoro/swap/internal/models"
	"github.com/lfaoro/swap/internal/tokens"
)

const (
	testSender     = "0x552008c0f6870c2f77e5cC1d2eb9bdff03e30Ea0"
	testRecipient  = "0x552008c0f6870c2f77e5cC1d2eb9bdff03e30Ea0"
	baseUSDC       = "0x833589fCD6eDb6E08f4c7C32D4f71b54bdA02913"
	arbUSDC        = "0xaf88d065e77c8cC2239327C5EDb3A432268e5831"
	approveSpender = "0xb92fe925dc43a0ecde6c8b1a2709c170ec4fff4f"
)

const sampleRelayQuote = `{
  "requestId": "0xrelayreq",
  "steps": [
    {
      "id": "approve",
      "action": "Approve USDC",
      "description": "Approve the Relay router to spend USDC",
      "kind": "transaction",
      "status": "incomplete",
      "data": {
        "from": "0x552008c0f6870c2f77e5cC1d2eb9bdff03e30Ea0",
        "to": "0x833589fCD6eDb6E08f4c7C32D4f71b54bdA02913",
        "data": "0x095ea7b3000000000000000000000000b92fe925dc43a0ecde6c8b1a2709c170ec4fff4f00000000000000000000000000000000000000000000000000000000000f4240",
        "value": "0",
        "chainId": 8453,
        "gas": "60000"
      }
    },
    {
      "id": "deposit",
      "action": "Confirm transaction in your wallet",
      "description": "Depositing funds to the depository contract",
      "kind": "transaction",
      "status": "incomplete",
      "data": {
        "from": "0x552008c0f6870c2f77e5cC1d2eb9bdff03e30Ea0",
        "to": "0xb92fe925dc43a0ecde6c8b1a2709c170ec4fff4f",
        "data": "0x00fad611",
        "value": "0",
        "chainId": 8453,
        "gas": "150000",
        "maxFeePerGas": "100000000",
        "maxPriorityFeePerGas": "100000000"
      },
      "check": {"endpoint": "/intents/status/v3?requestId=0xrelayreq", "method": "GET"}
    }
  ],
  "fees": {
    "execution": {"usd": "-0.01", "amount": "3000000000000", "amountFormatted": "0.000003"},
    "swap": {"usd": "-0.02", "amount": "0", "amountFormatted": "0"},
    "platform": {"usd": "-0.01", "amount": "2000000000000", "amountFormatted": "0.000002"},
    "app": {"usd": "0", "amount": "0", "amountFormatted": "0"},
    "sponsored": {"usd": "0", "amount": "0", "amountFormatted": "0"}
  },
  "originGas": {"amount": "3000000000000", "amountUsd": "0.012"},
  "details": {
    "operation": "bridge",
    "sender": "0x552008c0f6870c2f77e5cC1d2eb9bdff03e30Ea0",
    "recipient": "0x552008c0f6870c2f77e5cC1d2eb9bdff03e30Ea0",
    "timeEstimate": 15,
    "currencyIn": {
      "currency": {"chainId":8453,"address":"0x833589fCD6eDb6E08f4c7C32D4f71b54bdA02913","symbol":"USDC","name":"USD Coin","decimals":6},
      "amount": "1000000",
      "amountUsd": "1"
    },
    "currencyOut": {
      "currency": {"chainId":42161,"address":"0xaf88d065e77c8cC2239327C5EDb3A432268e5831","symbol":"USDC","name":"USD Coin","decimals":6},
      "amount": "995000",
      "amountUsd": "0.995",
      "minimumAmount": "990000"
    }
  }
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

func TestGetQuotesMapsRelayQuote(t *testing.T) {
	var gotBody map[string]any
	var gotAPIKey, gotMethod string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotMethod = r.Method
		if r.URL.Path != "/quote/v3" {
			t.Fatalf("path = %s", r.URL.Path)
		}
		gotAPIKey = r.Header.Get("x-api-key")
		raw, _ := io.ReadAll(r.Body)
		if err := json.Unmarshal(raw, &gotBody); err != nil {
			t.Fatalf("decode request: %v", err)
		}
		_, _ = w.Write([]byte(sampleRelayQuote))
	}))
	defer srv.Close()

	fromChain, toChain, fromToken, toToken := testChainsAndTokens(t)
	p := New(Config{BaseURL: srv.URL, APIKey: "relay-key"})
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
	if q.Provider != "relay" || q.ProviderType != "crosschain" || !q.Executable {
		t.Fatalf("quote = %+v", q)
	}
	if q.ID != "relay-0xrelayreq" || q.AmountIn != "1" || q.AmountInBaseUnits != "1000000" {
		t.Fatalf("id/in = %+v", q)
	}
	if q.AmountOut != "0.995" || q.AmountOutBaseUnits != "995000" || q.AmountOutMin != "0.99" {
		t.Fatalf("out = %+v", q)
	}
	if q.AmountInUSD != "1" || q.AmountOutUSD != "0.995" {
		t.Fatalf("usd = %+v", q)
	}
	if q.Fees.GasUSD != "0.012" || q.Fees.ProtocolFeeUSD != "0.03" || q.Fees.TotalUSD != "0.042" {
		t.Fatalf("fees = %+v", q.Fees)
	}
	if q.ETA != 15 || len(q.Route) != 1 || q.Route[0].Provider != "Relay" {
		t.Fatalf("eta/route = %+v %+v", q.ETA, q.Route)
	}
	if len(q.TX) == 0 || len(q.Raw) == 0 {
		t.Fatalf("tx/raw = %d %d", len(q.TX), len(q.Raw))
	}
	if gotMethod != http.MethodPost || gotAPIKey != "relay-key" {
		t.Fatalf("request = %s %q", gotMethod, gotAPIKey)
	}
	if gotBody["user"] != testSender || gotBody["recipient"] != testRecipient {
		t.Fatalf("body addresses = %v", gotBody)
	}
	if gotBody["originChainId"] != float64(8453) || gotBody["destinationChainId"] != float64(42161) {
		t.Fatalf("body chains = %v", gotBody)
	}
	if !strings.EqualFold(gotBody["originCurrency"].(string), baseUSDC) || !strings.EqualFold(gotBody["destinationCurrency"].(string), arbUSDC) {
		t.Fatalf("body currencies = %v", gotBody)
	}
	if gotBody["amount"] != "1000000" || gotBody["tradeType"] != "EXACT_INPUT" || gotBody["slippageTolerance"] != "50" {
		t.Fatalf("body amount = %v", gotBody)
	}
}

func TestGetQuotesRequiresAPIKey(t *testing.T) {
	fromChain, toChain, fromToken, toToken := testChainsAndTokens(t)
	p := New(Config{BaseURL: "http://127.0.0.1:1"})
	_, _, err := p.GetQuotes(context.Background(), models.QuoteRequest{Amount: "1", Sender: testSender, Recipient: testRecipient}, fromChain, toChain, fromToken, toToken)
	if err == nil || !strings.Contains(err.Error(), "SWAP_RELAY_API_KEY") {
		t.Fatalf("error = %v", err)
	}
}

func TestBuildSwapWithApproval(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(sampleRelayQuote))
	}))
	defer srv.Close()
	fromChain, toChain, fromToken, toToken := testChainsAndTokens(t)
	p := New(Config{BaseURL: srv.URL, APIKey: "relay-key"})
	resp, warnings, err := p.BuildSwap(context.Background(), models.SwapBuildRequest{
		QuoteRequest: models.QuoteRequest{Amount: "1", Slippage: 0.5, Sender: testSender, Recipient: testRecipient},
		Provider:     "relay",
	}, fromChain, toChain, fromToken, toToken)
	if err != nil {
		t.Fatalf("BuildSwap: %v", err)
	}
	if len(warnings) != 0 {
		t.Fatalf("warnings = %v", warnings)
	}
	if resp.Provider != "relay" || resp.ProviderType != "crosschain" || resp.ProviderRequestID != "0xrelayreq" || resp.Bridge != "Relay" {
		t.Fatalf("resp = %+v", resp)
	}
	if resp.AmountOut != "0.995" || resp.AmountOutMin != "0.99" {
		t.Fatalf("amounts = %+v", resp)
	}
	tx := resp.Transaction
	if tx.Type != "evm" || tx.ChainID != "8453" || tx.From != testSender || tx.To != approveSpender || tx.Data != "0x00fad611" {
		t.Fatalf("tx = %+v", tx)
	}
	if tx.Value != "0x0" || tx.GasLimit != "0x249f0" || tx.MaxFeePerGas != "0x5f5e100" || tx.MaxPriorityFeePerGas != "0x5f5e100" {
		t.Fatalf("tx quantities = %+v", tx)
	}
	if resp.Approval == nil || !strings.EqualFold(resp.Approval.Token, baseUSDC) || !strings.EqualFold(resp.Approval.Spender, approveSpender) {
		t.Fatalf("approval = %+v", resp.Approval)
	}
	if atx := resp.Approval.Transaction; atx.Type != "evm" || !strings.EqualFold(atx.To, baseUSDC) || !strings.HasPrefix(atx.Data, "0x095ea7b3") {
		t.Fatalf("approval tx = %+v", atx)
	}
	if len(resp.Raw) == 0 {
		t.Fatal("expected raw response")
	}
}

func TestSignatureStepIsNotExecutable(t *testing.T) {
	body := `{
		"requestId":"0xsig",
		"steps":[{"id":"authorize","action":"Sign","description":"Sign permit","kind":"signature","status":"incomplete","data":{"signatureKind":"eip712","message":"hello"}}],
		"fees":{},
		"details":{
			"sender":"` + testSender + `",
			"recipient":"` + testRecipient + `",
			"timeEstimate":10,
			"currencyIn":{"currency":{"chainId":8453,"address":"` + baseUSDC + `","symbol":"USDC","decimals":6},"amount":"1000000"},
			"currencyOut":{"currency":{"chainId":42161,"address":"` + arbUSDC + `","symbol":"USDC","decimals":6},"amount":"995000","minimumAmount":"990000"}
		}
	}`
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(body))
	}))
	defer srv.Close()
	fromChain, toChain, fromToken, toToken := testChainsAndTokens(t)
	p := New(Config{BaseURL: srv.URL, APIKey: "relay-key"})
	quotes, _, err := p.GetQuotes(context.Background(), models.QuoteRequest{Amount: "1", Sender: testSender, Recipient: testRecipient}, fromChain, toChain, fromToken, toToken)
	if err != nil {
		t.Fatalf("GetQuotes: %v", err)
	}
	if len(quotes) != 1 {
		t.Fatalf("quotes = %v", quotes)
	}
	if quotes[0].Executable {
		t.Fatal("signature quote must not be executable")
	}
	found := false
	for _, w := range quotes[0].Warnings {
		if strings.Contains(w, "signature steps") {
			found = true
		}
	}
	if !found {
		t.Fatalf("warnings = %v", quotes[0].Warnings)
	}
	_, _, err = p.BuildSwap(context.Background(), models.SwapBuildRequest{
		QuoteRequest: models.QuoteRequest{Amount: "1", Sender: testSender, Recipient: testRecipient},
	}, fromChain, toChain, fromToken, toToken)
	if err == nil || !strings.Contains(err.Error(), "signature steps") {
		t.Fatalf("BuildSwap error = %v", err)
	}
}

func TestGetStatusMapping(t *testing.T) {
	cases := []struct {
		name          string
		body          string
		wantStatus    string
		wantSubstatus string
		wantSending   bool
		wantReceiving bool
	}{
		{
			name:          "waiting",
			body:          `{"status":"waiting","inTxHashes":[],"txHashes":[]}`,
			wantStatus:    models.SwapStatusPending,
			wantSubstatus: "waiting",
		},
		{
			name:          "submitted",
			body:          `{"status":"submitted","inTxHashes":["0xsrc"],"txHashes":[],"originChainId":8453,"destinationChainId":42161,"updatedAt":1713290386145}`,
			wantStatus:    models.SwapStatusPending,
			wantSubstatus: "submitted",
			wantSending:   true,
		},
		{
			name:          "success",
			body:          `{"status":"success","inTxHashes":["0xsrc"],"txHashes":["0xdst"],"originChainId":8453,"destinationChainId":42161,"updatedAt":1713290386145}`,
			wantStatus:    models.SwapStatusDone,
			wantSubstatus: "success",
			wantSending:   true,
			wantReceiving: true,
		},
		{
			name:          "failure pending retry",
			body:          `{"status":"failure","failReason":"SLIPPAGE"}`,
			wantStatus:    models.SwapStatusPending,
			wantSubstatus: "failure",
		},
		{
			name:          "failure final",
			body:          `{"status":"failure","failReason":"TRANSACTION_REVERTED","refundFailReason":"MANUAL_ACTION_REQUIRED"}`,
			wantStatus:    models.SwapStatusFailed,
			wantSubstatus: "failure",
		},
		{
			name:          "refund",
			body:          `{"status":"refund","inTxHashes":["0xsrc"]}`,
			wantStatus:    models.SwapStatusFailed,
			wantSubstatus: "refund",
			wantSending:   true,
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			var gotRequestID string
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if r.URL.Path != "/intents/status/v3" {
					t.Fatalf("path = %s", r.URL.Path)
				}
				gotRequestID = r.URL.Query().Get("requestId")
				_, _ = w.Write([]byte(tc.body))
			}))
			defer srv.Close()
			p := New(Config{BaseURL: srv.URL, APIKey: "relay-key"})
			status, err := p.GetStatus(context.Background(), models.SwapStatusRequest{
				Provider:          "relay",
				ProviderRequestID: "0xrelayreq",
				FromChainID:       "eip155:8453",
				ToChainID:         "eip155:42161",
			})
			if err != nil {
				t.Fatalf("GetStatus: %v", err)
			}
			if gotRequestID != "0xrelayreq" {
				t.Fatalf("requestId = %q", gotRequestID)
			}
			if status.Status != tc.wantStatus || status.Substatus != tc.wantSubstatus {
				t.Fatalf("status = %+v", status)
			}
			if tc.wantSending {
				if status.Sending == nil || status.Sending.TxHash != "0xsrc" || status.Sending.TxLink != "https://basescan.org/tx/0xsrc" {
					t.Fatalf("sending = %+v", status.Sending)
				}
			}
			if tc.wantReceiving {
				if status.Receiving == nil || status.Receiving.TxHash != "0xdst" || status.Receiving.TxLink != "https://arbiscan.io/tx/0xdst" {
					t.Fatalf("receiving = %+v", status.Receiving)
				}
			}
		})
	}
}

func TestGetStatusRequiresProviderRequestID(t *testing.T) {
	p := New(Config{BaseURL: "http://127.0.0.1:1", APIKey: "relay-key"})
	_, err := p.GetStatus(context.Background(), models.SwapStatusRequest{Provider: "relay", TxHash: "0xabc"})
	if err == nil || !strings.Contains(err.Error(), "provider_request_id") {
		t.Fatalf("error = %v", err)
	}
}

func TestRelayErrorResponses(t *testing.T) {
	fromChain, toChain, fromToken, toToken := testChainsAndTokens(t)
	cases := []struct {
		name    string
		status  int
		body    string
		wantErr string
	}{
		{"unauthorized", http.StatusUnauthorized, `{"errorCode":"UNAUTHORIZED_QUOTE","message":"Missing API key"}`, "Missing API key"},
		{"rate limited", http.StatusTooManyRequests, `{"errorCode":"RATE_LIMITED","message":"Slow down"}`, "rate limited"},
		{"invalid json", http.StatusOK, `{`, "invalid quote response"},
		{"missing amount", http.StatusOK, `{"requestId":"0x1","steps":[],"fees":{},"details":{}}`, "currencyOut.amount"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.WriteHeader(tc.status)
				_, _ = w.Write([]byte(tc.body))
			}))
			defer srv.Close()
			p := New(Config{BaseURL: srv.URL, APIKey: "relay-key"})
			_, _, err := p.GetQuotes(context.Background(), models.QuoteRequest{Amount: "1", Sender: testSender, Recipient: testRecipient}, fromChain, toChain, fromToken, toToken)
			if err == nil || !strings.Contains(err.Error(), tc.wantErr) {
				t.Fatalf("error = %v want %q", err, tc.wantErr)
			}
		})
	}
}
