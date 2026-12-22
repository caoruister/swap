package main

import (
	"encoding/base64"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/lfaoro/swap/internal/models"
	"github.com/lfaoro/swap/internal/providers/dex/jupiter"
	"github.com/lfaoro/swap/internal/tracking"
)

const jupiterTestSignature = "5VERv8NMvzbJMEkV8xnrLkEaWRtSz9CosKDYjCJjBRnbJLgp8uirBgmQpjKhoR4tjF3ZpRzrFmBV6UjKdiSZkQUW"

const jupiterTestQuote = `{
	"inputMint":"So11111111111111111111111111111111111111112",
	"inAmount":"100000000",
	"outputMint":"EPjFWdd5AufqSSqeM2qN1xzybapC8G4wEGGkZwyTDt1v",
	"outAmount":"14639757",
	"otherAmountThreshold":"14566558",
	"priceImpactPct":"0.000018",
	"swapUsdValue":"14.64",
	"routePlan":[{"swapInfo":{"label":"Raydium","inputMint":"So11111111111111111111111111111111111111112","outputMint":"EPjFWdd5AufqSSqeM2qN1xzybapC8G4wEGGkZwyTDt1v"},"percent":100}]
}`

func withJupiterProvider(t *testing.T, provider *jupiter.Provider) {
	t.Helper()
	old := jupiterProvider
	jupiterProvider = provider
	t.Cleanup(func() { jupiterProvider = old })
}

func TestNewJupiterProviderFromEnv(t *testing.T) {
	t.Setenv("SWAP_DEX_PROVIDERS", "none")
	if got := newJupiterProviderFromEnv(); got != nil {
		t.Fatalf("SWAP_DEX_PROVIDERS=none returned %v", got)
	}
	t.Setenv("SWAP_DEX_PROVIDERS", "jupiter")
	if got := newJupiterProviderFromEnv(); got == nil {
		t.Fatal("SWAP_DEX_PROVIDERS=jupiter returned nil")
	}
	t.Setenv("SWAP_DEX_PROVIDERS", "unknown")
	if got := newJupiterProviderFromEnv(); got != nil {
		t.Fatalf("SWAP_DEX_PROVIDERS=unknown returned %v", got)
	}
}

func TestQuotesV2HandlerSolanaSameChain(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/swap/v1/quote" {
			t.Fatalf("path = %s", r.URL.Path)
		}
		_, _ = w.Write([]byte(jupiterTestQuote))
	}))
	defer srv.Close()
	withJupiterProvider(t, jupiter.New(jupiter.Config{BaseURL: srv.URL}))

	body := `{
		"from_chain_id":"solana",
		"to_chain_id":"solana",
		"from_token":"SOL",
		"to_token":"USDC",
		"amount":"0.1",
		"slippage":0.5,
		"sender":"` + validSolanaRecipient + `",
		"recipient":"` + validSolanaRecipient + `"
	}`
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
	if len(resp.Quotes) != 1 || resp.BestQuoteID == "" {
		t.Fatalf("resp = %+v", resp)
	}
	q := resp.Quotes[0]
	if q.Provider != "jupiter" || q.ProviderType != "dex" || !q.Executable {
		t.Fatalf("quote = %+v", q)
	}
	if q.AmountOut != "14.639757" || q.AmountOutMin != "14.566558" || q.PriceImpact != "0.0018" {
		t.Fatalf("quote amounts = %+v", q)
	}
	if q.Risk.Level != "low" {
		t.Fatalf("risk = %+v", q.Risk)
	}
}

func TestSwapBuildHandlerSolanaJupiter(t *testing.T) {
	txBytes := make([]byte, 120)
	txBytes[0] = 1
	encodedTx := base64.StdEncoding.EncodeToString(txBytes)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/swap/v1/quote":
			_, _ = w.Write([]byte(jupiterTestQuote))
		case "/swap/v1/swap":
			_, _ = w.Write([]byte(`{
				"swapTransaction":"` + encodedTx + `",
				"lastValidBlockHeight":12345,
				"simulationError":null,
				"transactionVersion":"0"
			}`))
		default:
			t.Fatalf("unexpected path %s", r.URL.Path)
		}
	}))
	defer srv.Close()
	withJupiterProvider(t, jupiter.New(jupiter.Config{BaseURL: srv.URL}))

	body := `{
		"from_chain_id":"solana",
		"to_chain_id":"solana",
		"from_token":"SOL",
		"to_token":"USDC",
		"amount":"0.1",
		"provider":"jupiter",
		"sender":"` + validSolanaRecipient + `"
	}`
	req := httptest.NewRequest(http.MethodPost, "/v1/swap/build", strings.NewReader(body))
	w := httptest.NewRecorder()
	swapBuildHandler(w, req)
	if w.Code != http.StatusOK {
		t.Fatalf("status=%d body=%s", w.Code, w.Body.String())
	}
	var resp models.SwapBuildResponse
	if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if resp.Provider != "jupiter" || resp.ProviderType != "dex" || resp.Bridge != "Jupiter" {
		t.Fatalf("resp = %+v", resp)
	}
	if resp.Sender != validSolanaRecipient || resp.Recipient != validSolanaRecipient {
		t.Fatalf("addresses = %+v", resp)
	}
	tx := resp.Transaction
	if tx.Type != "solana" || tx.From != validSolanaRecipient || tx.To != validSolanaRecipient || tx.Encoding != "base64" {
		t.Fatalf("tx = %+v", tx)
	}
	if tx.ChainID != "solana:5eykt4UsFv8P8NJdTREpY1vzqKqZKvdp" || tx.Data != encodedTx || tx.LastValidBlockHeight != "12345" {
		t.Fatalf("tx fields = %+v", tx)
	}
	if resp.AmountOut != "14.639757" || resp.AmountOutMin != "14.566558" {
		t.Fatalf("amounts = %+v", resp)
	}
	if resp.Risk.Level != "low" {
		t.Fatalf("risk = %+v", resp.Risk)
	}
}

func TestSwapBuildHandlerSolanaRejectsOtherProviders(t *testing.T) {
	withJupiterProvider(t, jupiter.New(jupiter.Config{BaseURL: "http://127.0.0.1:1"}))
	body := `{
		"from_chain_id":"solana",
		"to_chain_id":"solana",
		"from_token":"SOL",
		"to_token":"USDC",
		"amount":"0.1",
		"provider":"lifi",
		"sender":"` + validSolanaRecipient + `",
		"recipient":"` + validSolanaRecipient + `"
	}`
	req := httptest.NewRequest(http.MethodPost, "/v1/swap/build", strings.NewReader(body))
	w := httptest.NewRecorder()
	swapBuildHandler(w, req)
	if w.Code != http.StatusBadRequest {
		t.Fatalf("status=%d body=%s", w.Code, w.Body.String())
	}
}

func TestJupiterSwapTrackAndStatus(t *testing.T) {
	rpc := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`{"jsonrpc":"2.0","id":1,"result":{"value":[{"slot":42,"confirmations":null,"err":null,"confirmationStatus":"confirmed"}]}}`))
	}))
	defer rpc.Close()
	withJupiterProvider(t, jupiter.New(jupiter.Config{RPCURL: rpc.URL}))

	oldTracking := trackingService
	store, err := tracking.NewStore("")
	if err != nil {
		t.Fatalf("NewStore: %v", err)
	}
	trackingService = tracking.NewService(newCombinedStatusFetcher(), store)
	t.Cleanup(func() { trackingService = oldTracking })

	body := `{
		"provider":"jupiter",
		"tx_hash":"` + jupiterTestSignature + `",
		"sender":"` + validSolanaRecipient + `",
		"recipient":"` + validSolanaRecipient + `",
		"from_chain_id":"solana",
		"to_chain_id":"solana",
		"from_token":{"chain_id":"solana:5eykt4UsFv8P8NJdTREpY1vzqKqZKvdp","address":"native","symbol":"SOL","decimals":9},
		"to_token":{"chain_id":"solana:5eykt4UsFv8P8NJdTREpY1vzqKqZKvdp","address":"EPjFWdd5AufqSSqeM2qN1xzybapC8G4wEGGkZwyTDt1v","symbol":"USDC","decimals":6},
		"amount_in":"0.1",
		"amount_out":"14.639757"
	}`
	req := httptest.NewRequest(http.MethodPost, "/v1/swap/track", strings.NewReader(body))
	w := httptest.NewRecorder()
	swapTrackHandler(w, req)
	if w.Code != http.StatusCreated {
		t.Fatalf("track status=%d body=%s", w.Code, w.Body.String())
	}
	var rec models.SwapRecord
	if err := json.Unmarshal(w.Body.Bytes(), &rec); err != nil {
		t.Fatalf("decode track: %v", err)
	}
	if rec.Provider != "jupiter" || rec.Status != models.SwapStatusPending {
		t.Fatalf("tracked = %+v", rec)
	}

	req = httptest.NewRequest(http.MethodGet, "/v1/swap/status?id="+rec.ID, nil)
	w = httptest.NewRecorder()
	swapStatusHandler(w, req)
	if w.Code != http.StatusOK {
		t.Fatalf("status=%d body=%s", w.Code, w.Body.String())
	}
	var updated models.SwapRecord
	if err := json.Unmarshal(w.Body.Bytes(), &updated); err != nil {
		t.Fatalf("decode status: %v", err)
	}
	if updated.Status != models.SwapStatusDone || updated.Sending == nil || updated.Sending.TxHash != jupiterTestSignature {
		t.Fatalf("updated = %+v", updated)
	}
	if !strings.Contains(updated.Sending.TxLink, "solscan.io/tx/") {
		t.Fatalf("tx link = %q", updated.Sending.TxLink)
	}
}

func TestConfigHandlerJupiterFee(t *testing.T) {
	t.Setenv("SWAP_JUPITER_FEE_BPS", "20")
	t.Setenv("SWAP_JUPITER_FEE_ACCOUNT", validSolanaRecipient)
	w := httptest.NewRecorder()
	configHandler(w, httptest.NewRequest(http.MethodGet, "/v1/config", nil))
	if w.Code != http.StatusOK {
		t.Fatalf("status=%d body=%s", w.Code, w.Body.String())
	}
	var cfg publicConfigResponse
	if err := json.Unmarshal(w.Body.Bytes(), &cfg); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if cfg.JupiterFeeBps != 20 || !cfg.JupiterFeeAccountConfigured {
		t.Fatalf("jupiter config = %+v", cfg)
	}
}
