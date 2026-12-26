package main

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/lfaoro/swap/internal/aggregator"
	"github.com/lfaoro/swap/internal/chains"
	"github.com/lfaoro/swap/internal/directswap"
	"github.com/lfaoro/swap/internal/feerecord"
	"github.com/lfaoro/swap/internal/models"
	"github.com/lfaoro/swap/internal/tokens"
)

func TestBuildRevenueResponseAggregatesFeesAndVolume(t *testing.T) {
	orders := withDirectOrderStore(t)
	now := time.Now().UTC()

	withTrackingRecords(t,
		models.SwapRecord{
			SwapStatusResponse: models.SwapStatusResponse{ID: "tr-okx-done", Provider: "okx", TxHash: "0x1", Status: models.SwapStatusDone},
			AmountInUSD:        "1557.39",
			PlatformFeeUSD:     "1.56",
			CreatedAt:          now.Add(-time.Hour),
		},
		models.SwapRecord{
			SwapStatusResponse: models.SwapStatusResponse{ID: "tr-okx-pending", Provider: "okx", TxHash: "0x2", Status: models.SwapStatusPending},
			AmountInUSD:        "500",
			PlatformFeeUSD:     "0.5",
			CreatedAt:          now.Add(-2 * time.Hour),
		},
		models.SwapRecord{
			SwapStatusResponse: models.SwapStatusResponse{ID: "tr-lifi-failed", Provider: "lifi", TxHash: "0x3", Status: models.SwapStatusFailed},
			AmountInUSD:        "200",
			PlatformFeeUSD:     "0.4",
			CreatedAt:          now.Add(-3 * time.Hour),
		},
		models.SwapRecord{
			SwapStatusResponse: models.SwapStatusResponse{ID: "tr-lifi-legacy", Provider: "lifi", TxHash: "0x4", Status: models.SwapStatusDone},
			CreatedAt:          now.Add(-4 * time.Hour),
		},
		models.SwapRecord{
			SwapStatusResponse: models.SwapStatusResponse{ID: "tr-okx-old", Provider: "okx", TxHash: "0x5", Status: models.SwapStatusDone},
			AmountInUSD:        "1000",
			PlatformFeeUSD:     "1",
			CreatedAt:          now.Add(-48 * time.Hour),
		},
	)

	for _, order := range []directswap.Order{
		{ID: "dso-1", Provider: "changenow", Status: directswap.StatusCompleted, AmountOutUSD: "150.5", CreatedAt: now.Add(-time.Hour)},
		{ID: "dso-2", Provider: "changenow", Status: directswap.StatusExpired, CreatedAt: now.Add(-time.Hour)},
		{ID: "dso-3", Provider: "sideshift", Status: directswap.StatusProcessing, CreatedAt: now.Add(-time.Hour)},
		{ID: "dso-old", Provider: "changenow", Status: directswap.StatusCompleted, AmountOutUSD: "900", CreatedAt: now.Add(-48 * time.Hour)},
	} {
		if _, err := orders.Create(order); err != nil {
			t.Fatalf("create order %s: %v", order.ID, err)
		}
	}

	resp := buildRevenueResponse(now, "24h", now.Add(-24*time.Hour))

	if len(resp.Wallet) != 2 || resp.Wallet[0].Provider != "lifi" || resp.Wallet[1].Provider != "okx" {
		t.Fatalf("wallet rows = %+v", resp.Wallet)
	}
	okx := resp.Wallet[1]
	if okx.Tracked != 2 || okx.Completed != 1 || okx.Pending != 1 || okx.Failed != 0 {
		t.Fatalf("okx counts = %+v", okx)
	}
	if okx.TrackedVolumeUSD != "2057.39" || okx.CompletedVolumeUSD != "1557.39" {
		t.Fatalf("okx volume = %+v", okx)
	}
	if okx.CompletedFeeUSD != "1.56" || okx.PendingFeeUSD != "0.50" || okx.Unpriced != 0 {
		t.Fatalf("okx fees = %+v", okx)
	}
	lifi := resp.Wallet[0]
	if lifi.Tracked != 2 || lifi.Completed != 1 || lifi.Failed != 1 || lifi.Unpriced != 1 {
		t.Fatalf("lifi counts = %+v", lifi)
	}
	if lifi.TrackedVolumeUSD != "200.00" || lifi.CompletedFeeUSD != "0.00" || lifi.PendingFeeUSD != "0.00" {
		t.Fatalf("failed swaps must not earn fees: %+v", lifi)
	}

	if len(resp.Direct) != 2 || resp.Direct[0].Provider != "changenow" || resp.Direct[1].Provider != "sideshift" {
		t.Fatalf("direct rows = %+v", resp.Direct)
	}
	changenow := resp.Direct[0]
	if changenow.Orders != 2 || changenow.Completed != 1 || changenow.ExpiredUnpaid != 1 || changenow.CompletedVolumeUSD != "150.50" {
		t.Fatalf("changenow row = %+v", changenow)
	}
	if resp.Direct[1].Orders != 1 || resp.Direct[1].PaidInProgress != 1 {
		t.Fatalf("sideshift row = %+v", resp.Direct[1])
	}

	totals := resp.Totals
	if totals.TrackedSwaps != 4 || totals.CompletedSwaps != 2 || totals.UnpricedSwaps != 1 {
		t.Fatalf("totals = %+v", totals)
	}
	if totals.CompletedVolumeUSD != "1557.39" || totals.CompletedFeeUSD != "1.56" || totals.PendingFeeUSD != "0.50" {
		t.Fatalf("totals amounts = %+v", totals)
	}
	if totals.DirectCompletedOrders != 1 || totals.DirectCompletedVolumeUSD != "150.50" {
		t.Fatalf("direct totals = %+v", totals)
	}
	if len(resp.Warnings) != 1 || !strings.Contains(resp.Warnings[0], "1 tracked swaps have no recorded fee") {
		t.Fatalf("warnings = %v", resp.Warnings)
	}
	if len(resp.FeeConfig) == 0 {
		t.Fatal("fee config should always be reported")
	}
}

func TestBuildRevenueResponseAllWindowIncludesOldSwaps(t *testing.T) {
	withDirectOrderStore(t)
	withTrackingRecords(t,
		models.SwapRecord{
			SwapStatusResponse: models.SwapStatusResponse{ID: "tr-old", Provider: "okx", Status: models.SwapStatusDone},
			AmountInUSD:        "1000",
			PlatformFeeUSD:     "1",
			CreatedAt:          time.Now().UTC().Add(-30 * 24 * time.Hour),
		},
	)
	resp := buildRevenueResponse(time.Now().UTC(), "all", time.Time{})
	if resp.Since != nil {
		t.Fatalf("all window should not set since: %v", resp.Since)
	}
	if resp.Totals.CompletedSwaps != 1 || resp.Totals.CompletedFeeUSD != "1.00" {
		t.Fatalf("all-window totals = %+v", resp.Totals)
	}
}

func TestPlatformFeeConfigReflectsConfiguredReferrers(t *testing.T) {
	t.Setenv("SWAP_LIFI_FEE_PERCENT", "0.2")
	t.Setenv("SWAP_LIFI_INTEGRATOR", "swapmesh")
	t.Setenv("SWAP_OKX_FEE_PERCENT", "0.1")
	t.Setenv("SWAP_OKX_REFERRER_ADDRESS", "")
	t.Setenv("SWAP_OKX_FEE_SIDE", "")
	t.Setenv("SWAP_PARASWAP_PARTNER_FEE_BPS", "10")
	t.Setenv("SWAP_PARASWAP_PARTNER_ADDRESS", "0xpartner")
	t.Setenv("SWAP_JUPITER_FEE_BPS", "25")
	t.Setenv("SWAP_JUPITER_FEE_ACCOUNT", "")
	t.Setenv("SWAP_BUNGEE_FEE_BPS", "0")
	t.Setenv("SWAP_BUNGEE_FEE_TAKER_ADDRESS", "")

	rows := map[string]revenueFeeConfig{}
	for _, row := range platformFeeConfig() {
		rows[row.Provider] = row
	}
	if rows["lifi"].FeePercent != 0.2 || !rows["lifi"].ReferrerConfigured {
		t.Fatalf("lifi config = %+v", rows["lifi"])
	}
	if rows["okx"].FeePercent != 0 || rows["okx"].ReferrerConfigured || rows["okx"].FeeSide != "from" {
		t.Fatalf("okx without referrer must disable the fee: %+v", rows["okx"])
	}
	if rows["paraswap"].FeePercent != 0.1 || !rows["paraswap"].ReferrerConfigured {
		t.Fatalf("paraswap config = %+v", rows["paraswap"])
	}
	if rows["jupiter"].FeePercent != 0 || rows["jupiter"].ReferrerConfigured {
		t.Fatalf("jupiter without fee account must disable the fee: %+v", rows["jupiter"])
	}
}

type feeFlowProvider struct {
	name string
}

func (p *feeFlowProvider) Name() string { return p.name }

func (p *feeFlowProvider) GetQuotes(context.Context, models.QuoteRequest, chains.Chain, chains.Chain, tokens.Token, tokens.Token) ([]models.Quote, []string, error) {
	return nil, nil, nil
}

func (p *feeFlowProvider) BuildSwap(_ context.Context, req models.SwapBuildRequest, fromChain, toChain chains.Chain, fromToken, toToken tokens.Token) (models.SwapBuildResponse, []string, error) {
	return models.SwapBuildResponse{
		Provider:     p.name,
		ProviderType: "crosschain",
		FromChainID:  fromChain.ID,
		ToChainID:    toChain.ID,
		FromToken:    tokenRef(fromToken),
		ToToken:      tokenRef(toToken),
		Sender:       req.Sender,
		Recipient:    req.Recipient,
		AmountIn:     "0.1",
		AmountOut:    "146.5",
		AmountOutMin: "145.5",
		Transaction: models.TransactionPayload{
			Type:    "evm",
			ChainID: fromChain.EVMChainID,
			From:    req.Sender,
			To:      "0x1231DEB6f5749EF6cE6943a275A1D3E7486F4EaE",
			Data:    "0xdeadbeef",
			Value:   "0x16345785d8a0000",
		},
	}, nil, nil
}

func (p *feeFlowProvider) GetStatus(context.Context, models.SwapStatusRequest) (models.SwapStatusResponse, error) {
	return models.SwapStatusResponse{Status: models.SwapStatusPending}, nil
}

func TestSwapBuildAndTrackCarryPlatformFee(t *testing.T) {
	resetQuoteCache(t)
	oldLedger := feeLedger
	feeLedger = feerecord.NewLedger(feerecord.Options{})
	t.Cleanup(func() { feeLedger = oldLedger })

	withTrackingService(t, aggregator.NamedProvider{Name: "lifi", Provider: &feeFlowProvider{name: "lifi"}})

	fromChain, ok := chains.Resolve("ethereum")
	if !ok {
		t.Fatal("resolve ethereum")
	}
	toChain, ok := chains.Resolve("arbitrum")
	if !ok {
		t.Fatal("resolve arbitrum")
	}
	fromToken, ok := tokens.Find(fromChain.ID, "ETH")
	if !ok {
		t.Fatal("find ETH")
	}
	toToken, ok := tokens.Find(toChain.ID, "USDC")
	if !ok {
		t.Fatal("find USDC")
	}
	quoteCacheStore.Store([]models.Quote{{
		ID:           "Q-FEE",
		Provider:     "lifi",
		ProviderType: "crosschain",
		Executable:   true,
		FromChainID:  fromChain.ID,
		ToChainID:    toChain.ID,
		FromToken:    tokenRef(fromToken),
		ToToken:      tokenRef(toToken),
		AmountIn:     "0.1",
		AmountOut:    "146",
		AmountOutMin: "145",
		AmountInUSD:  "155.72",
		Fees:         models.FeeBreakdown{IntegratorFeeUSD: "0.3114", TotalUSD: "0.3114"},
	}})

	buildBody := `{
		"from_chain_id":"eip155:1",
		"to_chain_id":"eip155:42161",
		"from_token":"ETH",
		"to_token":"USDC",
		"amount":"0.1",
		"provider":"lifi",
		"quote_id":"Q-FEE",
		"sender":"` + validEvmSender + `",
		"recipient":"` + validEvmSender + `"
	}`
	w := httptest.NewRecorder()
	swapBuildHandler(w, httptest.NewRequest(http.MethodPost, "/v1/swap/build", strings.NewReader(buildBody)))
	if w.Code != http.StatusOK {
		t.Fatalf("build status=%d body=%s", w.Code, w.Body.String())
	}

	trackBody := `{
	  "provider":"lifi",
	  "tx_hash":"0xfeefeed",
	  "sender":"` + validEvmSender + `",
	  "recipient":"` + validEvmSender + `",
	  "from_chain_id":"eip155:1",
	  "to_chain_id":"eip155:42161",
	  "from_token":{"chain_id":"eip155:1","address":"` + fromToken.Address + `","symbol":"ETH","decimals":18},
	  "to_token":{"chain_id":"eip155:42161","address":"` + toToken.Address + `","symbol":"USDC","decimals":6},
	  "amount_in":"0.1",
	  "amount_out":"146.5",
	  "amount_out_min":"145.5"
	}`
	w = httptest.NewRecorder()
	swapTrackHandler(w, httptest.NewRequest(http.MethodPost, "/v1/swap/track", strings.NewReader(trackBody)))
	if w.Code != http.StatusCreated {
		t.Fatalf("track status=%d body=%s", w.Code, w.Body.String())
	}
	var rec models.SwapRecord
	if err := json.Unmarshal(w.Body.Bytes(), &rec); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if rec.AmountInUSD != "155.72" || rec.PlatformFeeUSD != "0.3114" {
		t.Fatalf("tracked swap missing fee metadata: %+v", rec)
	}
}

func TestSwapTrackWithoutBuildLeavesFeeEmpty(t *testing.T) {
	oldLedger := feeLedger
	feeLedger = feerecord.NewLedger(feerecord.Options{})
	t.Cleanup(func() { feeLedger = oldLedger })

	withTrackingService(t, aggregator.NamedProvider{Name: "lifi", Provider: &feeFlowProvider{name: "lifi"}})

	trackBody := `{
	  "provider":"lifi",
	  "tx_hash":"0xnofee",
	  "sender":"` + validEvmSender + `",
	  "recipient":"` + validEvmSender + `",
	  "from_chain_id":"eip155:1",
	  "to_chain_id":"eip155:42161",
	  "from_token":{"chain_id":"eip155:1","address":"0x1111","symbol":"ETH","decimals":18},
	  "to_token":{"chain_id":"eip155:42161","address":"0x2222","symbol":"USDC","decimals":6},
	  "amount_in":"0.1",
	  "amount_out":"146.5"
	}`
	w := httptest.NewRecorder()
	swapTrackHandler(w, httptest.NewRequest(http.MethodPost, "/v1/swap/track", strings.NewReader(trackBody)))
	if w.Code != http.StatusCreated {
		t.Fatalf("track status=%d body=%s", w.Code, w.Body.String())
	}
	var rec models.SwapRecord
	if err := json.Unmarshal(w.Body.Bytes(), &rec); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if rec.AmountInUSD != "" || rec.PlatformFeeUSD != "" {
		t.Fatalf("tracking without a build should not invent fees: %+v", rec)
	}
}

func TestRevenueHandlerAuthAndWindowValidation(t *testing.T) {
	withDirectOrderStore(t)
	withTrackingRecords(t)

	w := httptest.NewRecorder()
	revenueHandler(w, httptest.NewRequest(http.MethodPost, "/v1/admin/revenue", nil))
	if w.Code != http.StatusMethodNotAllowed {
		t.Fatalf("POST status=%d want 405", w.Code)
	}

	w = httptest.NewRecorder()
	revenueHandler(w, httptest.NewRequest(http.MethodGet, "/v1/admin/revenue", nil))
	if w.Code != http.StatusForbidden {
		t.Fatalf("disabled admin status=%d want 403", w.Code)
	}

	t.Setenv("SWAP_ADMIN_TOKEN", "revenue-admin-token")
	w = httptest.NewRecorder()
	revenueHandler(w, httptest.NewRequest(http.MethodGet, "/v1/admin/revenue", nil))
	if w.Code != http.StatusUnauthorized {
		t.Fatalf("missing token status=%d want 401", w.Code)
	}

	req := httptest.NewRequest(http.MethodGet, "/v1/admin/revenue?window=5m", nil)
	req.Header.Set("X-Admin-Token", "revenue-admin-token")
	w = httptest.NewRecorder()
	revenueHandler(w, req)
	if w.Code != http.StatusBadRequest {
		t.Fatalf("bad window status=%d want 400 body=%s", w.Code, w.Body.String())
	}

	req = httptest.NewRequest(http.MethodGet, "/v1/admin/revenue", nil)
	req.Header.Set("X-Admin-Token", "revenue-admin-token")
	w = httptest.NewRecorder()
	revenueHandler(w, req)
	if w.Code != http.StatusOK {
		t.Fatalf("status=%d want 200 body=%s", w.Code, w.Body.String())
	}
	var resp revenueResponse
	if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if resp.Window != revenueDefaultWindow {
		t.Fatalf("default window = %q, want %q", resp.Window, revenueDefaultWindow)
	}
	if resp.Since == nil {
		t.Fatal("since should be set for the default window")
	}
}
