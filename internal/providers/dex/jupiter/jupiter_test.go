package jupiter

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"

	"github.com/lfaoro/swap/internal/chains"
	"github.com/lfaoro/swap/internal/models"
	"github.com/lfaoro/swap/internal/tokens"
)

const testSolanaAddress = "9WzDXwBbmkg8ZTbNMqUxvQRAyrZzDsGYdLVL9zYtAWWM"

func solanaContext(t *testing.T) (chains.Chain, tokens.Token, tokens.Token) {
	t.Helper()
	chain, ok := chains.Resolve("solana")
	if !ok {
		t.Fatal("solana chain not registered")
	}
	fromToken, ok := tokens.Find(chain.ID, "SOL")
	if !ok {
		t.Fatal("SOL token not registered")
	}
	toToken, ok := tokens.Find(chain.ID, "USDC")
	if !ok {
		t.Fatal("USDC token not registered")
	}
	return chain, fromToken, toToken
}

func TestGetQuotesMapsSolanaQuote(t *testing.T) {
	var gotQuery map[string]string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/swap/v1/quote" {
			t.Fatalf("path = %s", r.URL.Path)
		}
		gotQuery = map[string]string{}
		for key := range r.URL.Query() {
			gotQuery[key] = r.URL.Query().Get(key)
		}
		_, _ = w.Write([]byte(`{
			"inputMint":"So11111111111111111111111111111111111111112",
			"inAmount":"100000000",
			"outputMint":"EPjFWdd5AufqSSqeM2qN1xzybapC8G4wEGGkZwyTDt1v",
			"outAmount":"14639757",
			"otherAmountThreshold":"14566558",
			"priceImpactPct":"0.000018",
			"swapUsdValue":"14.64",
			"routePlan":[
				{"swapInfo":{"label":"Raydium","inputMint":"So11111111111111111111111111111111111111112","outputMint":"EPjFWdd5AufqSSqeM2qN1xzybapC8G4wEGGkZwyTDt1v","inAmount":"100000000","outAmount":"14639757"},"percent":100},
				{"swapInfo":{"label":"Orca","inputMint":"So11111111111111111111111111111111111111112","outputMint":"EPjFWdd5AufqSSqeM2qN1xzybapC8G4wEGGkZwyTDt1v","inAmount":"100000000","outAmount":"14639757"},"percent":100}
			]
		}`))
	}))
	defer srv.Close()

	chain, fromToken, toToken := solanaContext(t)
	provider := New(Config{BaseURL: srv.URL})
	quotes, warnings, err := provider.GetQuotes(context.Background(), models.QuoteRequest{
		Amount:   "0.1",
		Slippage: 0.5,
	}, chain, chain, fromToken, toToken)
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
	if q.Provider != "jupiter" || q.ProviderType != "dex" || !q.Executable {
		t.Fatalf("quote = %+v", q)
	}
	if q.AmountIn != "0.1" || q.AmountInBaseUnits != "100000000" {
		t.Fatalf("in amounts = %+v", q)
	}
	if q.AmountOut != "14.639757" || q.AmountOutBaseUnits != "14639757" || q.AmountOutMin != "14.566558" {
		t.Fatalf("out amounts = %+v", q)
	}
	if q.PriceImpact != "0.0018" || q.AmountOutUSD != "14.64" {
		t.Fatalf("impact/usd = %+v", q)
	}
	if len(q.Route) != 2 || q.Route[0].Provider != "Raydium" || q.Route[1].Provider != "Orca" {
		t.Fatalf("route = %+v", q.Route)
	}
	if len(q.Raw) == 0 || !strings.HasPrefix(q.ID, "jupiter-") {
		t.Fatalf("id/raw = %q %d", q.ID, len(q.Raw))
	}
	if gotQuery["inputMint"] != nativeSolMint || gotQuery["outputMint"] != toToken.Address || gotQuery["amount"] != "100000000" || gotQuery["slippageBps"] != "50" {
		t.Fatalf("query = %v", gotQuery)
	}
}

func TestBuildSwapRequestsJupiterSwap(t *testing.T) {
	txBytes := make([]byte, 120)
	txBytes[0] = 1
	encodedTx := base64.StdEncoding.EncodeToString(txBytes)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/swap/v1/quote":
			_, _ = w.Write([]byte(`{
				"inputMint":"So11111111111111111111111111111111111111112",
				"inAmount":"100000000",
				"outputMint":"EPjFWdd5AufqSSqeM2qN1xzybapC8G4wEGGkZwyTDt1v",
				"outAmount":"14639757",
				"otherAmountThreshold":"14566558",
				"priceImpactPct":"0.000018",
				"swapUsdValue":"14.64"
			}`))
		case "/swap/v1/swap":
			if r.Method != http.MethodPost {
				t.Fatalf("method = %s", r.Method)
			}
			var body struct {
				QuoteResponse     map[string]any `json:"quoteResponse"`
				UserPublicKey     string         `json:"userPublicKey"`
				WrapAndUnwrapSol  bool           `json:"wrapAndUnwrapSol"`
				PrioritizationFee any            `json:"prioritizationFeeLamports"`
			}
			if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
				t.Fatalf("decode swap request: %v", err)
			}
			if body.UserPublicKey != testSolanaAddress || !body.WrapAndUnwrapSol || body.PrioritizationFee != "auto" {
				t.Fatalf("swap request = %+v", body)
			}
			if body.QuoteResponse["outAmount"] != "14639757" {
				t.Fatalf("quoteResponse = %+v", body.QuoteResponse)
			}
			_ = json.NewEncoder(w).Encode(map[string]any{
				"swapTransaction":      encodedTx,
				"lastValidBlockHeight": 12345,
				"simulationError":      nil,
				"transactionVersion":   "0",
			})
		default:
			t.Fatalf("unexpected path %s", r.URL.Path)
		}
	}))
	defer srv.Close()

	chain, fromToken, toToken := solanaContext(t)
	provider := New(Config{BaseURL: srv.URL})
	resp, warnings, err := provider.BuildSwap(context.Background(), models.SwapBuildRequest{
		QuoteRequest: models.QuoteRequest{
			Amount:    "0.1",
			Slippage:  0.5,
			Sender:    testSolanaAddress,
			Recipient: testSolanaAddress,
		},
		Provider: "jupiter",
	}, chain, chain, fromToken, toToken)
	if err != nil {
		t.Fatalf("BuildSwap: %v", err)
	}
	if len(warnings) != 0 {
		t.Fatalf("warnings = %v", warnings)
	}
	if resp.Provider != "jupiter" || resp.ProviderType != "dex" || resp.Bridge != "Jupiter" {
		t.Fatalf("resp = %+v", resp)
	}
	if resp.Transaction.Type != "solana" || resp.Transaction.ChainID != chain.ID || resp.Transaction.Encoding != "base64" {
		t.Fatalf("tx = %+v", resp.Transaction)
	}
	if resp.Transaction.From != testSolanaAddress || resp.Transaction.To != testSolanaAddress {
		t.Fatalf("tx addresses = %+v", resp.Transaction)
	}
	if resp.Transaction.Data != encodedTx || resp.Transaction.LastValidBlockHeight != "12345" {
		t.Fatalf("tx data/height = %q %q", resp.Transaction.Data, resp.Transaction.LastValidBlockHeight)
	}
	if resp.AmountOut != "14.639757" || resp.AmountOutMin != "14.566558" {
		t.Fatalf("amounts = %+v", resp)
	}
}

func TestBuildSwapRejectsDifferentRecipient(t *testing.T) {
	chain, fromToken, toToken := solanaContext(t)
	provider := New(Config{BaseURL: "http://127.0.0.1:1"})
	_, _, err := provider.BuildSwap(context.Background(), models.SwapBuildRequest{
		QuoteRequest: models.QuoteRequest{
			Amount:    "0.1",
			Sender:    testSolanaAddress,
			Recipient: "4k3Dyjzvzp8eMZWUXbBCjEvwSkkk59S5iCNLY3QrkX6R",
		},
		Provider: "jupiter",
	}, chain, chain, fromToken, toToken)
	if err == nil || !strings.Contains(err.Error(), "recipient") {
		t.Fatalf("expected recipient error, got %v", err)
	}
}

func TestGetStatusMapsSignatureStatuses(t *testing.T) {
	const signature = "5VERv8NMvzbJMEkV8xnrLkEaWRtSz9CosKDYjCJjBRnbJLgp8uirBgmQpjKhoR4tjF3ZpRzrFmBV6UjKdiSZkQUW"
	cases := []struct {
		name       string
		result     string
		wantStatus string
		wantErr    string
	}{
		{
			name:       "not found",
			result:     `{"value":[null]}`,
			wantStatus: models.SwapStatusNotFound,
		},
		{
			name:       "processed pending",
			result:     `{"value":[{"slot":11,"confirmations":0,"err":null,"confirmationStatus":"processed"}]}`,
			wantStatus: models.SwapStatusPending,
		},
		{
			name:       "confirmed done",
			result:     `{"value":[{"slot":42,"confirmations":null,"err":null,"confirmationStatus":"confirmed"}]}`,
			wantStatus: models.SwapStatusDone,
		},
		{
			name:       "instruction error failed",
			result:     `{"value":[{"slot":42,"confirmations":null,"err":{"InstructionError":[0,"Custom"]},"confirmationStatus":"processed"}]}`,
			wantStatus: models.SwapStatusFailed,
			wantErr:    "InstructionError",
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				var req struct {
					Method string            `json:"method"`
					Params []json.RawMessage `json:"params"`
				}
				if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
					t.Fatalf("decode rpc: %v", err)
				}
				if req.Method != "getSignatureStatuses" || len(req.Params) == 0 || !strings.Contains(string(req.Params[0]), signature) {
					t.Fatalf("rpc request = %+v", req)
				}
				_, _ = w.Write([]byte(`{"jsonrpc":"2.0","id":1,"result":` + tc.result + `}`))
			}))
			defer srv.Close()

			provider := New(Config{RPCURL: srv.URL})
			status, err := provider.GetStatus(context.Background(), models.SwapStatusRequest{
				Provider:    "jupiter",
				TxHash:      signature,
				FromChainID: "solana:5eykt4UsFv8P8NJdTREpY1vzqKqZKvdp",
				ToChainID:   "solana:5eykt4UsFv8P8NJdTREpY1vzqKqZKvdp",
			})
			if err != nil {
				t.Fatalf("GetStatus: %v", err)
			}
			if status.Provider != "jupiter" || status.Status != tc.wantStatus {
				t.Fatalf("status = %+v", status)
			}
			if tc.wantErr != "" && !strings.Contains(status.Error, tc.wantErr) {
				t.Fatalf("error = %q", status.Error)
			}
			if tc.wantStatus == models.SwapStatusNotFound && status.Sending != nil {
				t.Fatalf("unexpected sending status: %+v", status.Sending)
			}
			if tc.wantStatus != models.SwapStatusNotFound {
				if status.Sending == nil || status.Sending.TxHash != signature || !strings.Contains(status.Sending.TxLink, "solscan.io/tx/") {
					t.Fatalf("sending = %+v", status.Sending)
				}
			}
		})
	}
}

func TestGetStatusSendsConfiguredRPCOrigin(t *testing.T) {
	const signature = "5VERv8NMvzbJMEkV8xnrLkEaWRtSz9CosKDYjCJjBRnbJLgp8uirBgmQpjKhoR4tjF3ZpRzrFmBV6UjKdiSZkQUW"
	var gotOrigin string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotOrigin = r.Header.Get("Origin")
		_, _ = w.Write([]byte(`{"jsonrpc":"2.0","id":1,"result":{"value":[{"slot":42,"confirmations":null,"err":null,"confirmationStatus":"confirmed"}]}}`))
	}))
	defer srv.Close()

	provider := New(Config{RPCURL: srv.URL, RPCOrigin: "https://swapmesh.best"})
	status, err := provider.GetStatus(context.Background(), models.SwapStatusRequest{
		Provider:    "jupiter",
		TxHash:      signature,
		FromChainID: "solana:5eykt4UsFv8P8NJdTREpY1vzqKqZKvdp",
		ToChainID:   "solana:5eykt4UsFv8P8NJdTREpY1vzqKqZKvdp",
	})
	if err != nil {
		t.Fatalf("GetStatus: %v", err)
	}
	if gotOrigin != "https://swapmesh.best" {
		t.Fatalf("Origin header = %q", gotOrigin)
	}
	if status.Status != models.SwapStatusDone {
		t.Fatalf("status = %+v", status)
	}
}

func feeQuoteJSON(outAmount, swapUsd, feeAmount string, feeBps int) string {
	return `{
		"inputMint":"So11111111111111111111111111111111111111112",
		"inAmount":"100000000",
		"outputMint":"EPjFWdd5AufqSSqeM2qN1xzybapC8G4wEGGkZwyTDt1v",
		"outAmount":"` + outAmount + `",
		"otherAmountThreshold":"4950000",
		"priceImpactPct":"0",
		"platformFee":{"amount":"` + feeAmount + `","feeBps":` + strconv.Itoa(feeBps) + `},
		"swapUsdValue":"` + swapUsd + `",
		"routePlan":[{"swapInfo":{"label":"Raydium","inputMint":"So11111111111111111111111111111111111111112","outputMint":"EPjFWdd5AufqSSqeM2qN1xzybapC8G4wEGGkZwyTDt1v"},"percent":100}]
	}`
}

func TestGetQuotesPlatformFee(t *testing.T) {
	var gotFee string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotFee = r.URL.Query().Get("platformFeeBps")
		_, _ = w.Write([]byte(feeQuoteJSON("5000000", "5", "10000", 20)))
	}))
	defer srv.Close()
	chain, fromToken, toToken := solanaContext(t)
	p := New(Config{BaseURL: srv.URL, FeeBps: 20, FeeAccount: testSolanaAddress})
	quotes, warnings, err := p.GetQuotes(context.Background(), models.QuoteRequest{Amount: "0.1", Slippage: 0.5}, chain, chain, fromToken, toToken)
	if err != nil {
		t.Fatalf("GetQuotes: %v", err)
	}
	if len(warnings) != 0 {
		t.Fatalf("warnings = %v", warnings)
	}
	if len(quotes) != 1 {
		t.Fatalf("quotes = %v", quotes)
	}
	q := quotes[0]
	if gotFee != "20" {
		t.Fatalf("platformFeeBps = %q want 20", gotFee)
	}
	if q.Fees.IntegratorFeeUSD != "0.01" || q.Fees.TotalUSD != "0.01" {
		t.Fatalf("fees = %+v", q.Fees)
	}
}

func TestGetQuotesPlatformFeeOverride(t *testing.T) {
	var gotFee string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotFee = r.URL.Query().Get("platformFeeBps")
		_, _ = w.Write([]byte(feeQuoteJSON("5000000", "5", "25000", 50)))
	}))
	defer srv.Close()
	chain, fromToken, toToken := solanaContext(t)
	p := New(Config{BaseURL: srv.URL, FeeAccount: testSolanaAddress})
	quotes, warnings, err := p.GetQuotes(context.Background(), models.QuoteRequest{Amount: "0.1", Slippage: 0.5, IntegratorFee: 0.5}, chain, chain, fromToken, toToken)
	if err != nil {
		t.Fatalf("GetQuotes: %v", err)
	}
	if len(warnings) != 0 {
		t.Fatalf("warnings = %v", warnings)
	}
	if len(quotes) != 1 {
		t.Fatalf("quotes = %v", quotes)
	}
	q := quotes[0]
	if gotFee != "50" {
		t.Fatalf("platformFeeBps = %q want 50", gotFee)
	}
	if q.Fees.IntegratorFeeUSD != "0.025" {
		t.Fatalf("fees = %+v", q.Fees)
	}
}

func TestGetQuotesFeeWithoutAccountWarns(t *testing.T) {
	var gotFee string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotFee = r.URL.Query().Get("platformFeeBps")
		_, _ = w.Write([]byte(feeQuoteJSON("5000000", "5", "0", 0)))
	}))
	defer srv.Close()
	chain, fromToken, toToken := solanaContext(t)
	p := New(Config{BaseURL: srv.URL})
	quotes, warnings, err := p.GetQuotes(context.Background(), models.QuoteRequest{Amount: "0.1", Slippage: 0.5, IntegratorFee: 0.2}, chain, chain, fromToken, toToken)
	if err != nil {
		t.Fatalf("GetQuotes: %v", err)
	}
	if len(quotes) != 1 {
		t.Fatalf("quotes = %v", quotes)
	}
	q := quotes[0]
	if gotFee != "" {
		t.Fatalf("platformFeeBps = %q want empty", gotFee)
	}
	found := false
	for _, warning := range warnings {
		if strings.Contains(warning, "SWAP_JUPITER_FEE_ACCOUNT") {
			found = true
		}
	}
	if !found {
		t.Fatalf("warnings = %v", warnings)
	}
	if q.Fees.TotalUSD != "" {
		t.Fatalf("fees = %+v", q.Fees)
	}
}

func TestBuildSwapIncludesFeeAccount(t *testing.T) {
	txBytes := make([]byte, 120)
	txBytes[0] = 1
	encodedTx := base64.StdEncoding.EncodeToString(txBytes)
	var gotFeeAccount string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/swap/v1/quote":
			_, _ = w.Write([]byte(feeQuoteJSON("5000000", "5", "10000", 20)))
		case "/swap/v1/swap":
			var body map[string]json.RawMessage
			if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
				t.Fatalf("decode swap: %v", err)
			}
			_ = json.Unmarshal(body["feeAccount"], &gotFeeAccount)
			_ = json.NewEncoder(w).Encode(map[string]any{
				"swapTransaction":      encodedTx,
				"lastValidBlockHeight": 12345,
				"simulationError":      nil,
			})
		}
	}))
	defer srv.Close()
	chain, fromToken, toToken := solanaContext(t)
	p := New(Config{BaseURL: srv.URL, FeeBps: 20, FeeAccount: testSolanaAddress})
	_, warnings, err := p.BuildSwap(context.Background(), models.SwapBuildRequest{
		QuoteRequest: models.QuoteRequest{
			Amount:    "0.1",
			Slippage:  0.5,
			Sender:    testSolanaAddress,
			Recipient: testSolanaAddress,
		},
		Provider: "jupiter",
	}, chain, chain, fromToken, toToken)
	if err != nil {
		t.Fatalf("BuildSwap: %v", err)
	}
	if len(warnings) != 0 {
		t.Fatalf("warnings = %v", warnings)
	}
	if gotFeeAccount != testSolanaAddress {
		t.Fatalf("feeAccount = %q want %q", gotFeeAccount, testSolanaAddress)
	}
}
