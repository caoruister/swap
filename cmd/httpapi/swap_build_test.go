package main

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/lfaoro/swap/internal/aggregator"
	"github.com/lfaoro/swap/internal/chains"
	"github.com/lfaoro/swap/internal/models"
	"github.com/lfaoro/swap/internal/tokens"
)

type stubSwapProvider struct {
	name     string
	response models.SwapBuildResponse
	warnings []string
	err      error
	gotReq   *models.SwapBuildRequest
}

func (s *stubSwapProvider) Name() string { return s.name }

func (s *stubSwapProvider) GetQuotes(context.Context, models.QuoteRequest, chains.Chain, chains.Chain, tokens.Token, tokens.Token) ([]models.Quote, []string, error) {
	return nil, nil, nil
}

func (s *stubSwapProvider) BuildSwap(ctx context.Context, req models.SwapBuildRequest, fromChain, toChain chains.Chain, fromToken, toToken tokens.Token) (models.SwapBuildResponse, []string, error) {
	if s.gotReq != nil {
		*s.gotReq = req
	}
	if s.err != nil {
		return models.SwapBuildResponse{}, s.warnings, s.err
	}
	resp := s.response
	if resp.Provider == "" {
		resp.Provider = s.name
		resp.ProviderType = "crosschain"
	}
	if resp.FromChainID == "" {
		resp.FromChainID = fromChain.ID
	}
	if resp.ToChainID == "" {
		resp.ToChainID = toChain.ID
	}
	if resp.Transaction.Type == "" {
		resp.Transaction = models.TransactionPayload{
			Type:    "evm",
			ChainID: fromChain.EVMChainID,
			From:    req.Sender,
			To:      "0x1231DEB6f5749EF6cE6943a275A1D3E7486F4EaE",
			Data:    "0xdeadbeef",
			Value:   "0x16345785d8a0000",
		}
	}
	resp.Sender = req.Sender
	resp.Recipient = req.Recipient
	return resp, s.warnings, nil
}

func withCrossChainAggregator(t *testing.T, providers ...aggregator.NamedProvider) {
	t.Helper()
	old := crossChainAggregator
	crossChainAggregator = aggregator.NewCrossChainAggregator(providers...)
	t.Cleanup(func() { crossChainAggregator = old })
}

const validEvmSender = "0x552008c0f6870c2f77e5cC1d2eb9bdff03e30Ea0"
const validSolanaRecipient = "9WzDXwBbmkg8ZTbNMqUxvQRAyrZzDsGYdLVL9zYtAWWM"

func TestSwapBuildHandlerSuccess(t *testing.T) {
	var captured models.SwapBuildRequest
	withCrossChainAggregator(t, aggregator.NamedProvider{
		Name: "lifi",
		Provider: &stubSwapProvider{
			name:     "lifi",
			gotReq:   &captured,
			warnings: []string{"placeholder warning"},
			response: models.SwapBuildResponse{
				AmountIn:     "0.1",
				AmountOut:    "146.397573",
				AmountOutMin: "145.665585",
			},
		},
	})

	body := `{
	  "from_chain_id":"eip155:1",
	  "to_chain_id":"solana",
	  "from_token":"ETH",
	  "to_token":"USDC",
	  "amount":"0.1",
	  "provider":"lifi",
	  "sender":"` + validEvmSender + `",
	  "recipient":"` + validSolanaRecipient + `"
	}`
	req := httptest.NewRequest(http.MethodPost, "/v1/swap/build", strings.NewReader(body))
	w := httptest.NewRecorder()
	swapBuildHandler(w, req)
	if w.Code != http.StatusOK {
		t.Fatalf("status=%d body=%s", w.Code, w.Body.String())
	}
	if got := w.Header().Get("X-Request-Id"); !strings.HasPrefix(got, "RQ-") {
		t.Fatalf("X-Request-Id = %q", got)
	}
	var resp models.SwapBuildResponse
	if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if resp.RequestID == "" || resp.Provider != "lifi" || resp.ProviderType != "crosschain" {
		t.Fatalf("resp = %+v", resp)
	}
	if resp.Transaction.Type != "evm" || resp.Transaction.ChainID != "1" || resp.Transaction.From != validEvmSender {
		t.Fatalf("tx = %+v", resp.Transaction)
	}
	if resp.AmountOut != "146.397573" || resp.AmountOutMin != "145.665585" {
		t.Fatalf("amounts = %+v", resp)
	}
	if len(resp.Warnings) == 0 {
		t.Fatal("expected warnings to propagate")
	}
	if captured.Sender != validEvmSender || captured.Recipient != validSolanaRecipient || captured.Provider != "lifi" {
		t.Fatalf("captured request = %+v", captured)
	}
}

func TestSwapBuildHandlerValidation(t *testing.T) {
	withCrossChainAggregator(t, aggregator.NamedProvider{
		Name:     "lifi",
		Provider: &stubSwapProvider{name: "lifi"},
	})

	base := func(overrides string) string {
		return `{"from_chain_id":"eip155:1","to_chain_id":"solana","from_token":"ETH","to_token":"USDC","amount":"0.1","provider":"lifi","sender":"` + validEvmSender + `","recipient":"` + validSolanaRecipient + `"` + overrides + `}`
	}
	cases := []struct {
		name string
		body string
	}{
		{"invalid json", `{`},
		{"missing provider", `{"from_chain_id":"eip155:1","to_chain_id":"solana","from_token":"ETH","to_token":"USDC","amount":"0.1","sender":"` + validEvmSender + `","recipient":"` + validSolanaRecipient + `"}`},
		{"missing sender", `{"from_chain_id":"eip155:1","to_chain_id":"solana","from_token":"ETH","to_token":"USDC","amount":"0.1","provider":"lifi","recipient":"` + validSolanaRecipient + `"}`},
		{"invalid sender", `{"from_chain_id":"eip155:1","to_chain_id":"solana","from_token":"ETH","to_token":"USDC","amount":"0.1","provider":"lifi","sender":"not-an-address","recipient":"` + validSolanaRecipient + `"}`},
		{"invalid solana recipient", `{"from_chain_id":"eip155:1","to_chain_id":"solana","from_token":"ETH","to_token":"USDC","amount":"0.1","provider":"lifi","sender":"` + validEvmSender + `","recipient":"0x552008c0f6870c2f77e5cC1d2eb9bdff03e30Ea0"}`},
		{"non-EVM source", `{"from_chain_id":"solana","to_chain_id":"eip155:1","from_token":"SOL","to_token":"ETH","amount":"1","provider":"lifi","sender":"` + validEvmSender + `","recipient":"` + validEvmSender + `"}`},
		{"unsupported from token", `{"from_chain_id":"eip155:1","to_chain_id":"solana","from_token":"NOPE","to_token":"USDC","amount":"0.1","provider":"lifi","sender":"` + validEvmSender + `","recipient":"` + validSolanaRecipient + `"}`},
		{"same token", `{"from_chain_id":"eip155:1","to_chain_id":"eip155:1","from_token":"ETH","to_token":"ETH","amount":"0.1","provider":"lifi","sender":"` + validEvmSender + `","recipient":"` + validEvmSender + `"}`},
		{"zero amount", strings.Replace(base(""), `"amount":"0.1"`, `"amount":"0"`, 1)},
		{"bad side", base(`,"side":"exact_out"`)},
		{"bad slippage", base(`,"slippage":99`)},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			body := tc.body
			req := httptest.NewRequest(http.MethodPost, "/v1/swap/build", strings.NewReader(body))
			w := httptest.NewRecorder()
			swapBuildHandler(w, req)
			if w.Code != http.StatusBadRequest {
				t.Fatalf("status=%d want 400 body=%s", w.Code, w.Body.String())
			}
		})
	}

	// invalid EVM recipient
	evmDestination := `{"from_chain_id":"eip155:1","to_chain_id":"eip155:42161","from_token":"ETH","to_token":"USDC","amount":"0.1","provider":"lifi","sender":"` + validEvmSender + `","recipient":"not-evm"}`
	req := httptest.NewRequest(http.MethodPost, "/v1/swap/build", strings.NewReader(evmDestination))
	w := httptest.NewRecorder()
	swapBuildHandler(w, req)
	if w.Code != http.StatusBadRequest {
		t.Fatalf("invalid EVM recipient status=%d want 400", w.Code)
	}

	req = httptest.NewRequest(http.MethodGet, "/v1/swap/build", nil)
	w = httptest.NewRecorder()
	swapBuildHandler(w, req)
	if w.Code != http.StatusMethodNotAllowed {
		t.Fatalf("GET status=%d want 405", w.Code)
	}
}

func TestSwapBuildHandlerProviderErrors(t *testing.T) {
	t.Run("unknown provider", func(t *testing.T) {
		withCrossChainAggregator(t, aggregator.NamedProvider{
			Name:     "lifi",
			Provider: &stubSwapProvider{name: "lifi"},
		})
		body := `{"from_chain_id":"eip155:1","to_chain_id":"solana","from_token":"ETH","to_token":"USDC","amount":"0.1","provider":"rango","sender":"` + validEvmSender + `","recipient":"` + validSolanaRecipient + `"}`
		req := httptest.NewRequest(http.MethodPost, "/v1/swap/build", strings.NewReader(body))
		w := httptest.NewRecorder()
		swapBuildHandler(w, req)
		if w.Code != http.StatusBadGateway {
			t.Fatalf("status=%d want 502 body=%s", w.Code, w.Body.String())
		}
		if !strings.Contains(w.Body.String(), "unknown cross-chain provider") {
			t.Fatalf("body = %s", w.Body.String())
		}
	})

	t.Run("provider rate limit maps to 429", func(t *testing.T) {
		withCrossChainAggregator(t, aggregator.NamedProvider{
			Name: "bungee",
			Provider: &stubSwapProvider{
				name: "bungee",
				err:  errors.New("bungee: rate limited (status 429): Error 1015: You are being rate limited"),
			},
		})
		body := `{"from_chain_id":"eip155:1","to_chain_id":"solana","from_token":"ETH","to_token":"USDC","amount":"0.1","provider":"bungee","sender":"` + validEvmSender + `","recipient":"` + validSolanaRecipient + `"}`
		req := httptest.NewRequest(http.MethodPost, "/v1/swap/build", strings.NewReader(body))
		w := httptest.NewRecorder()
		swapBuildHandler(w, req)
		if w.Code != http.StatusTooManyRequests {
			t.Fatalf("status=%d want 429 body=%s", w.Code, w.Body.String())
		}
		if !strings.Contains(w.Body.String(), "rate limited the build request") {
			t.Fatalf("body = %s", w.Body.String())
		}
	})

	t.Run("provider insufficient balance maps to 400", func(t *testing.T) {
		withCrossChainAggregator(t, aggregator.NamedProvider{
			Name: "paraswap",
			Provider: &stubSwapProvider{
				name: "paraswap",
				err:  errors.New("paraswap: HTTP 400: Not enough 0xeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeee balance"),
			},
		})
		body := `{"from_chain_id":"eip155:1","to_chain_id":"eip155:1","from_token":"ETH","to_token":"USDC","amount":"0.1","provider":"paraswap","sender":"` + validEvmSender + `","recipient":"` + validEvmSender + `"}`
		req := httptest.NewRequest(http.MethodPost, "/v1/swap/build", strings.NewReader(body))
		w := httptest.NewRecorder()
		swapBuildHandler(w, req)
		if w.Code != http.StatusBadRequest {
			t.Fatalf("status=%d want 400 body=%s", w.Code, w.Body.String())
		}
		if !strings.Contains(w.Body.String(), "does not have enough balance") {
			t.Fatalf("body = %s", w.Body.String())
		}
	})

	t.Run("provider build error", func(t *testing.T) {
		withCrossChainAggregator(t, aggregator.NamedProvider{
			Name: "lifi",
			Provider: &stubSwapProvider{
				name:     "lifi",
				err:      errors.New("boom"),
				warnings: []string{"partial warning"},
			},
		})
		body := `{"from_chain_id":"eip155:1","to_chain_id":"solana","from_token":"ETH","to_token":"USDC","amount":"0.1","provider":"lifi","sender":"` + validEvmSender + `","recipient":"` + validSolanaRecipient + `"}`
		req := httptest.NewRequest(http.MethodPost, "/v1/swap/build", strings.NewReader(body))
		w := httptest.NewRecorder()
		swapBuildHandler(w, req)
		if w.Code != http.StatusBadGateway {
			t.Fatalf("status=%d want 502", w.Code)
		}
	})

	t.Run("no providers configured", func(t *testing.T) {
		withCrossChainAggregator(t)
		body := `{"from_chain_id":"eip155:1","to_chain_id":"solana","from_token":"ETH","to_token":"USDC","amount":"0.1","provider":"lifi","sender":"` + validEvmSender + `","recipient":"` + validSolanaRecipient + `"}`
		req := httptest.NewRequest(http.MethodPost, "/v1/swap/build", strings.NewReader(body))
		w := httptest.NewRecorder()
		swapBuildHandler(w, req)
		if w.Code != http.StatusBadGateway {
			t.Fatalf("status=%d want 502", w.Code)
		}
	})
}

func TestSwapBuildHandlerRejectsNonExecutionProviders(t *testing.T) {
	withCrossChainAggregator(t, aggregator.NamedProvider{
		Name:     "lifi",
		Provider: &stubSwapProvider{name: "lifi"},
	})
	body := `{"from_chain_id":"eip155:1","to_chain_id":"eip155:1","from_token":"ETH","to_token":"USDC","amount":"0.1","provider":"1inch","sender":"` + validEvmSender + `","recipient":"` + validEvmSender + `"}`
	req := httptest.NewRequest(http.MethodPost, "/v1/swap/build", strings.NewReader(body))
	w := httptest.NewRecorder()
	swapBuildHandler(w, req)
	if w.Code != http.StatusBadRequest {
		t.Fatalf("status=%d want 400 body=%s", w.Code, w.Body.String())
	}
	if body := w.Body.String(); !strings.Contains(body, "wallet execution is not available for provider") || !strings.Contains(body, "1inch") {
		t.Fatalf("body = %s", body)
	}
}

func TestRecipientAddressValidation(t *testing.T) {
	if !validAddressForFamily(chains.FamilyEVM, validEvmSender) {
		t.Error("valid EVM address rejected")
	}
	if !validAddressForFamily(chains.FamilySolana, validSolanaRecipient) {
		t.Error("valid Solana address rejected")
	}
	if validAddressForFamily(chains.FamilySolana, "0x552008c0f6870c2f77e5cC1d2eb9bdff03e30Ea0") {
		t.Error("EVM address accepted as Solana")
	}
	if validAddressForFamily(chains.FamilyEVM, "0x123") {
		t.Error("short EVM address accepted")
	}
	if validAddressForFamily(chains.FamilyEVM, "") {
		t.Error("empty address accepted")
	}
	if !validAddressForFamily(chains.FamilyBitcoin, "bc1qxy2kgdygjrsqtzq2n0yrf2493p83kkfjhx0wlh") {
		t.Error("valid Bitcoin address rejected")
	}
	if !validAddressForFamily(chains.FamilyTron, "TR7NHqjeKQxGTCi8q8ZY4pL8otSzgjLj6t") {
		t.Error("valid Tron address rejected")
	}
	if validAddressForFamily(chains.FamilyTron, "TR7NHqjeKQxGTCi8q8ZY4pL8otSzgjLj6u") {
		t.Error("Tron address with invalid checksum accepted")
	}
	if validAddressForFamily(chains.FamilyTron, "0x552008c0f6870c2f77e5cC1d2eb9bdff03e30Ea0") {
		t.Error("EVM address accepted as Tron")
	}
	if !validAddressForFamily(chains.FamilyLitecoin, "ltc1qxy2kgdygjrsqtzq2n0yrf2493p83kkfjhx0wlh") {
		t.Error("valid Litecoin bech32 address rejected")
	}
	if !validAddressForFamily(chains.FamilyLitecoin, "LKKHMBjCU89fyFNgSRprDoD8Jb25N8uWvd") {
		t.Error("valid Litecoin base58 address rejected")
	}
	if validAddressForFamily(chains.FamilyLitecoin, "bc1qxy2kgdygjrsqtzq2n0yrf2493p83kkfjhx0wlh") {
		t.Error("Bitcoin address accepted as Litecoin")
	}
	if !validAddressForFamily(chains.FamilyTon, "EQCxE6mUtQJKFnGfaROTKOt1lZbDiiX1kCixRv7Nw2Id_sDs") {
		t.Error("valid TON address rejected")
	}
	if !validAddressForFamily(chains.FamilyTon, "0:0000000000000000000000000000000000000000000000000000000000000000") {
		t.Error("valid TON raw address rejected")
	}
	if validAddressForFamily(chains.FamilyTon, "not-a-ton-address") {
		t.Error("invalid TON address accepted")
	}
}

func TestSwapBuildHandlerRejectsInvalidTransaction(t *testing.T) {
	withCrossChainAggregator(t, aggregator.NamedProvider{
		Name: "lifi",
		Provider: &stubSwapProvider{
			name: "lifi",
			response: models.SwapBuildResponse{
				Transaction: models.TransactionPayload{
					Type:    "evm",
					ChainID: "1",
					To:      "0x0000000000000000000000000000000000000000",
					Data:    "0xdeadbeef",
				},
			},
		},
	})
	body := `{
	  "from_chain_id":"eip155:1",
	  "to_chain_id":"solana",
	  "from_token":"ETH",
	  "to_token":"USDC",
	  "amount":"0.1",
	  "provider":"lifi",
	  "sender":"` + validEvmSender + `",
	  "recipient":"` + validSolanaRecipient + `"
	}`
	req := httptest.NewRequest(http.MethodPost, "/v1/swap/build", strings.NewReader(body))
	w := httptest.NewRecorder()
	swapBuildHandler(w, req)
	if w.Code != http.StatusBadGateway {
		t.Fatalf("status=%d want 502 body=%s", w.Code, w.Body.String())
	}
	if !strings.Contains(w.Body.String(), "provider returned an invalid transaction") {
		t.Fatalf("body = %s", w.Body.String())
	}
}

func TestSwapBuildHandlerBungeeSolanaInstructions(t *testing.T) {
	const solanaID = "solana:5eykt4UsFv8P8NJdTREpY1vzqKqZKvdp"
	withCrossChainAggregator(t, aggregator.NamedProvider{
		Name: "bungee",
		Provider: &stubSwapProvider{
			name: "bungee",
			response: models.SwapBuildResponse{
				ProviderType: "crosschain",
				AmountIn:     "1",
				AmountOut:    "145",
				AmountOutMin: "144",
				Transaction: models.TransactionPayload{
					Type:    "solana",
					ChainID: solanaID,
					From:    validSolanaRecipient,
					SolanaInstructions: []models.SolanaInstruction{
						{
							ProgramID: "TokenkegQfeZyiNwAJbNbGKPFXCWuBvf9Ss623VQ5DA",
							Keys: []models.SolanaInstructionKey{
								{Pubkey: validSolanaRecipient, IsSigner: true, IsWritable: true},
							},
							Data: "AQIDBA==",
						},
					},
				},
			},
		},
	})
	body := `{
	  "from_chain_id":"` + solanaID + `",
	  "to_chain_id":"eip155:42161",
	  "from_token":"SOL",
	  "to_token":"USDC",
	  "amount":"1",
	  "provider":"bungee",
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
	if resp.Provider != "bungee" || resp.Transaction.Type != "solana" || len(resp.Transaction.SolanaInstructions) != 1 {
		t.Fatalf("resp = %+v", resp)
	}
}

func TestSwapBuildHandlerOKXValidation(t *testing.T) {
	withCrossChainAggregator(t, aggregator.NamedProvider{
		Name:     "lifi",
		Provider: &stubSwapProvider{name: "lifi"},
	})
	crossChain := `{"from_chain_id":"eip155:1","to_chain_id":"eip155:42161","from_token":"ETH","to_token":"USDC","amount":"0.1","provider":"okx","sender":"` + validEvmSender + `","recipient":"` + validEvmSender + `"}`
	req := httptest.NewRequest(http.MethodPost, "/v1/swap/build", strings.NewReader(crossChain))
	w := httptest.NewRecorder()
	swapBuildHandler(w, req)
	if w.Code != http.StatusBadRequest || !strings.Contains(w.Body.String(), "OKX swaps support EVM same-chain routes only") {
		t.Fatalf("cross-chain status=%d body=%s", w.Code, w.Body.String())
	}

	sameChain := `{"from_chain_id":"eip155:1","to_chain_id":"eip155:1","from_token":"ETH","to_token":"USDC","amount":"1","provider":"okx","sender":"` + validEvmSender + `","recipient":"` + validEvmSender + `"}`
	req = httptest.NewRequest(http.MethodPost, "/v1/swap/build", strings.NewReader(sameChain))
	w = httptest.NewRecorder()
	swapBuildHandler(w, req)
	if w.Code != http.StatusBadRequest || !strings.Contains(w.Body.String(), "is not configured") || !strings.Contains(w.Body.String(), "okx") {
		t.Fatalf("unconfigured status=%d body=%s", w.Code, w.Body.String())
	}

	withCrossChainAggregator(t,
		aggregator.NamedProvider{Name: "lifi", Provider: &stubSwapProvider{name: "lifi"}},
		aggregator.NamedProvider{Name: "okx", Provider: &stubSwapProvider{name: "okx"}},
	)
	req = httptest.NewRequest(http.MethodPost, "/v1/swap/build", strings.NewReader(sameChain))
	w = httptest.NewRecorder()
	swapBuildHandler(w, req)
	if w.Code != http.StatusOK {
		t.Fatalf("configured status=%d body=%s", w.Code, w.Body.String())
	}
	var resp models.SwapBuildResponse
	if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if resp.Provider != "okx" || resp.Transaction.Type != "evm" {
		t.Fatalf("resp = %+v", resp)
	}
}

func TestSwapBuildHandlerParaswapValidation(t *testing.T) {
	withCrossChainAggregator(t, aggregator.NamedProvider{
		Name:     "lifi",
		Provider: &stubSwapProvider{name: "lifi"},
	})
	crossChain := `{"from_chain_id":"eip155:1","to_chain_id":"eip155:42161","from_token":"ETH","to_token":"USDC","amount":"0.1","provider":"paraswap","sender":"` + validEvmSender + `","recipient":"` + validEvmSender + `"}`
	req := httptest.NewRequest(http.MethodPost, "/v1/swap/build", strings.NewReader(crossChain))
	w := httptest.NewRecorder()
	swapBuildHandler(w, req)
	if w.Code != http.StatusBadRequest || !strings.Contains(w.Body.String(), "ParaSwap swaps support EVM same-chain routes only") {
		t.Fatalf("cross-chain status=%d body=%s", w.Code, w.Body.String())
	}

	sameChain := `{"from_chain_id":"eip155:1","to_chain_id":"eip155:1","from_token":"ETH","to_token":"USDC","amount":"1","provider":"paraswap","sender":"` + validEvmSender + `","recipient":"` + validEvmSender + `"}`
	req = httptest.NewRequest(http.MethodPost, "/v1/swap/build", strings.NewReader(sameChain))
	w = httptest.NewRecorder()
	swapBuildHandler(w, req)
	if w.Code != http.StatusBadRequest || !strings.Contains(w.Body.String(), "is not configured") || !strings.Contains(w.Body.String(), "paraswap") {
		t.Fatalf("unconfigured status=%d body=%s", w.Code, w.Body.String())
	}

	withCrossChainAggregator(t,
		aggregator.NamedProvider{Name: "lifi", Provider: &stubSwapProvider{name: "lifi"}},
		aggregator.NamedProvider{Name: "paraswap", Provider: &stubSwapProvider{name: "paraswap"}},
	)
	req = httptest.NewRequest(http.MethodPost, "/v1/swap/build", strings.NewReader(sameChain))
	w = httptest.NewRecorder()
	swapBuildHandler(w, req)
	if w.Code != http.StatusOK {
		t.Fatalf("configured status=%d body=%s", w.Code, w.Body.String())
	}
	var resp models.SwapBuildResponse
	if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if resp.Provider != "paraswap" || resp.Transaction.Type != "evm" {
		t.Fatalf("resp = %+v", resp)
	}
}
