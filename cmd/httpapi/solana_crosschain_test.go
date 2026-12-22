package main

import (
	"encoding/base64"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/lfaoro/swap/internal/aggregator"
	"github.com/lfaoro/swap/internal/models"
	"github.com/lfaoro/swap/internal/providers/crosschain/lifi"
)

func TestSwapBuildHandlerSolanaCrossChainLifi(t *testing.T) {
	txBytes := make([]byte, 120)
	txBytes[0] = 1
	encodedTx := base64.StdEncoding.EncodeToString(txBytes)
	quoteBody := `{
		"id":"sol-src-1",
		"type":"lifi",
		"tool":"near",
		"toolDetails":{"key":"near","name":"NEAR Intents"},
		"action":{"fromChainId":1151111081099710,"toChainId":42161,"fromToken":{"address":"11111111111111111111111111111111","symbol":"SOL","decimals":9},"toToken":{"address":"0x0000000000000000000000000000000000000000","symbol":"ETH","decimals":18},"fromAmount":"100000000"},
		"estimate":{"fromAmount":"100000000","toAmount":"3889686071480835","toAmountMin":"3870237641123430","executionDuration":19},
		"transactionRequest":{"data":"` + encodedTx + `","svmTransactionVersion":0},
		"transactionId":"sol-abc"
	}`
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/v1/quote" {
			t.Fatalf("path = %q", r.URL.Path)
		}
		_, _ = w.Write([]byte(quoteBody))
	}))
	defer srv.Close()
	withCrossChainAggregator(t, aggregator.NamedProvider{
		Name:     "lifi",
		Provider: lifi.New(lifi.Config{BaseURL: srv.URL}),
	})

	body := `{
		"from_chain_id":"solana",
		"to_chain_id":"arbitrum",
		"from_token":"SOL",
		"to_token":"ETH",
		"amount":"0.1",
		"provider":"lifi",
		"sender":"` + validSolanaRecipient + `",
		"recipient":"` + validEvmSender + `"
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
	if resp.Provider != "lifi" || resp.ProviderType != "crosschain" || resp.Bridge != "near" {
		t.Fatalf("resp = %+v", resp)
	}
	if resp.Sender != validSolanaRecipient || resp.Recipient != validEvmSender {
		t.Fatalf("addresses = %+v", resp)
	}
	tx := resp.Transaction
	if tx.Type != "solana" || tx.ChainID != "solana:5eykt4UsFv8P8NJdTREpY1vzqKqZKvdp" || tx.From != validSolanaRecipient {
		t.Fatalf("tx = %+v", tx)
	}
	if tx.Encoding != "base64" || tx.Data != encodedTx {
		t.Fatalf("tx payload = %+v", tx)
	}
	if resp.AmountOut != "0.003889686071480835" || resp.AmountOutMin != "0.00387023764112343" {
		t.Fatalf("amounts = %+v", resp)
	}
	if resp.Risk.Level != "low" {
		t.Fatalf("risk = %+v", resp.Risk)
	}
}
