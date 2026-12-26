package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/lfaoro/swap/internal/benchmark"
)

func withBenchmarkStore(t *testing.T) *benchmark.Store {
	t.Helper()
	store, err := benchmark.NewStore(benchmark.Options{})
	if err != nil {
		t.Fatalf("new benchmark store: %v", err)
	}
	previous := benchmarkStore
	benchmarkStore = store
	t.Cleanup(func() { benchmarkStore = previous })
	return store
}

func TestBenchmarkSampleCreateFetchesSwapMeshQuotesAndSummary(t *testing.T) {
	withBenchmarkStore(t)
	t.Setenv("SWAP_ADMIN_TOKEN", "e2e-admin-token")
	withStubProvider(t, &apiStubProvider{})
	withSameChainLifiStub(t, staticSameChainLifiQuote("2000", "", 60))
	withDirectRegistry(t, newDirectQuoteProvider("acme", "1990", 600))

	body := `{
		"wallet":" OKX ",
		"from_chain_id":"eip155:1",
		"from_token":"ETH",
		"to_chain_id":"eip155:1",
		"to_token":"USDC",
		"amount":"1",
		"wallet_amount_out":"1950",
		"method":"manual"
	}`
	req := httptest.NewRequest(http.MethodPost, "/v1/admin/benchmark/samples", strings.NewReader(body))
	req.Header.Set("X-Admin-Token", "e2e-admin-token")
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	benchmarkSampleHandler(w, req)
	if w.Code != http.StatusCreated {
		t.Fatalf("status=%d body=%s", w.Code, w.Body.String())
	}
	var resp benchmarkSampleResponse
	if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if !strings.HasPrefix(resp.Sample.ID, "bm-") || resp.Sample.Wallet != "okx" {
		t.Fatalf("sample = %+v", resp.Sample)
	}
	if resp.Sample.SwapMeshWalletAmountOut != "2000" || resp.Sample.SwapMeshWalletProvider != "lifi" {
		t.Fatalf("wallet comparison = %+v", resp.Sample)
	}
	if resp.Sample.SwapMeshDirectAmountOut != "1990" || resp.Sample.SwapMeshDirectProvider != "acme" {
		t.Fatalf("direct comparison = %+v", resp.Sample)
	}
	if resp.Sample.FromToken != "ETH" || resp.Sample.ToToken != "USDC" || resp.Sample.Method != "manual" {
		t.Fatalf("sample context = %+v", resp.Sample)
	}

	w = httptest.NewRecorder()
	benchmarkSummaryHandler(w, httptest.NewRequest(http.MethodGet, "/v1/benchmark/summary", nil))
	if w.Code != http.StatusOK {
		t.Fatalf("summary status=%d body=%s", w.Code, w.Body.String())
	}
	var summary benchmark.Summary
	if err := json.Unmarshal(w.Body.Bytes(), &summary); err != nil {
		t.Fatalf("decode summary: %v", err)
	}
	if summary.Totals.Samples != 1 || summary.Totals.SwapMeshBetter != 1 || len(summary.Wallets) != 1 || len(summary.Pairs) != 1 || len(summary.Recent) != 1 {
		t.Fatalf("summary = %+v", summary)
	}
	recent := summary.Recent[0]
	if recent.SwapMeshBestAmountOut != "2000" || recent.SwapMeshBestProvider != "lifi" || recent.BestDiffPercent != "2.56" || !recent.SwapMeshBetter {
		t.Fatalf("recent = %+v", recent)
	}
}

func TestBenchmarkSampleAcceptsPrecomputedScriptQuotes(t *testing.T) {
	store := withBenchmarkStore(t)
	t.Setenv("SWAP_ADMIN_TOKEN", "e2e-admin-token")
	body := `{
		"wallet":"metamask",
		"from_chain_id":"bip122:000000000019d6689c085ae165831e93",
		"from_token":"BTC",
		"to_chain_id":"tron:728126428",
		"to_token":"USDT",
		"amount":"0.1",
		"wallet_amount_out":"9800",
		"swapmesh_wallet_amount_out":"9840",
		"swapmesh_wallet_provider":"lifi",
		"swapmesh_direct_amount_out":"9842.16",
		"swapmesh_direct_provider":"changenow",
		"method":"script"
	}`
	req := httptest.NewRequest(http.MethodPost, "/v1/admin/benchmark/samples", strings.NewReader(body))
	req.Header.Set("X-Admin-Token", "e2e-admin-token")
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	benchmarkSampleHandler(w, req)
	if w.Code != http.StatusCreated {
		t.Fatalf("status=%d body=%s", w.Code, w.Body.String())
	}
	samples := store.Samples()
	if len(samples) != 1 || samples[0].Method != "script" || samples[0].SwapMeshWalletProvider != "lifi" || samples[0].SwapMeshDirectProvider != "changenow" {
		t.Fatalf("stored samples = %+v", samples)
	}
}

func TestBenchmarkSampleValidationAndAdminAuth(t *testing.T) {
	withBenchmarkStore(t)
	t.Setenv("SWAP_ADMIN_TOKEN", "e2e-admin-token")
	cases := []string{
		`{`,
		`{"wallet":"","from_chain_id":"eip155:1","from_token":"ETH","to_token":"USDC","amount":"1","wallet_amount_out":"1900"}`,
		`{"wallet":"okx","from_chain_id":"unknown","from_token":"ETH","to_token":"USDC","amount":"1","wallet_amount_out":"1900"}`,
		`{"wallet":"okx","from_chain_id":"eip155:1","from_token":"NOPE","to_token":"USDC","amount":"1","wallet_amount_out":"1900"}`,
		`{"wallet":"okx","from_chain_id":"eip155:1","from_token":"ETH","to_token":"ETH","amount":"1","wallet_amount_out":"1900"}`,
		`{"wallet":"okx","from_chain_id":"eip155:1","from_token":"ETH","to_token":"USDC","amount":"0","wallet_amount_out":"1900"}`,
		`{"wallet":"okx","from_chain_id":"eip155:1","from_token":"ETH","to_token":"USDC","amount":"1","wallet_amount_out":"0"}`,
		`{"wallet":"okx","from_chain_id":"eip155:1","from_token":"ETH","to_token":"USDC","amount":"1","wallet_amount_out":"1900","swapmesh_wallet_amount_out":"bad"}`,
		`{"wallet":"okx","from_chain_id":"eip155:1","from_token":"ETH","to_token":"USDC","amount":"1","wallet_amount_out":"1900","swapmesh_wallet_amount_out":"2000","swapmesh_direct_amount_out":"2000","method":"auto"}`,
		`{"wallet":"bad wallet","from_chain_id":"eip155:1","from_token":"ETH","to_token":"USDC","amount":"1","wallet_amount_out":"1900"}`,
	}
	for _, body := range cases {
		req := httptest.NewRequest(http.MethodPost, "/v1/admin/benchmark/samples", strings.NewReader(body))
		req.Header.Set("X-Admin-Token", "e2e-admin-token")
		w := httptest.NewRecorder()
		benchmarkSampleHandler(w, req)
		if w.Code != http.StatusBadRequest {
			t.Fatalf("body=%s status=%d want 400 body=%s", body, w.Code, w.Body.String())
		}
	}

	validBody := `{"wallet":"okx","from_chain_id":"eip155:1","from_token":"ETH","to_token":"USDC","amount":"1","wallet_amount_out":"1900","swapmesh_wallet_amount_out":"2000","swapmesh_direct_amount_out":"2000"}`
	req := httptest.NewRequest(http.MethodPost, "/v1/admin/benchmark/samples", strings.NewReader(validBody))
	w := httptest.NewRecorder()
	benchmarkSampleHandler(w, req)
	if w.Code != http.StatusUnauthorized {
		t.Fatalf("missing admin token status=%d want 401", w.Code)
	}
	req = httptest.NewRequest(http.MethodPost, "/v1/admin/benchmark/samples", strings.NewReader(validBody))
	req.Header.Set("X-Admin-Token", "wrong-token")
	w = httptest.NewRecorder()
	benchmarkSampleHandler(w, req)
	if w.Code != http.StatusUnauthorized {
		t.Fatalf("wrong admin token status=%d want 401", w.Code)
	}
	req = httptest.NewRequest(http.MethodGet, "/v1/admin/benchmark/samples", nil)
	req.Header.Set("X-Admin-Token", "e2e-admin-token")
	w = httptest.NewRecorder()
	benchmarkSampleHandler(w, req)
	if w.Code != http.StatusMethodNotAllowed {
		t.Fatalf("GET status=%d want 405", w.Code)
	}

	walletAPIBody := `{"wallet":"metamask","from_chain_id":"eip155:1","from_token":"ETH","to_token":"USDC","amount":"1","wallet_amount_out":"1900","swapmesh_wallet_amount_out":"2000","swapmesh_direct_amount_out":"2000","method":"wallet_api"}`
	req = httptest.NewRequest(http.MethodPost, "/v1/admin/benchmark/samples", strings.NewReader(walletAPIBody))
	req.Header.Set("X-Admin-Token", "e2e-admin-token")
	w = httptest.NewRecorder()
	benchmarkSampleHandler(w, req)
	if w.Code != http.StatusCreated {
		t.Fatalf("wallet_api sample status=%d body=%s", w.Code, w.Body.String())
	}

	w = httptest.NewRecorder()
	benchmarkSummaryHandler(w, httptest.NewRequest(http.MethodGet, "/v1/benchmark/summary?limit=0", nil))
	if w.Code != http.StatusBadRequest {
		t.Fatalf("limit=0 status=%d want 400", w.Code)
	}
	w = httptest.NewRecorder()
	benchmarkSummaryHandler(w, httptest.NewRequest(http.MethodPost, "/v1/benchmark/summary", nil))
	if w.Code != http.StatusMethodNotAllowed {
		t.Fatalf("POST summary status=%d want 405", w.Code)
	}
}

func TestBenchmarkSampleReturnsBadGatewayWhenNoComparisonQuotes(t *testing.T) {
	withBenchmarkStore(t)
	t.Setenv("SWAP_ADMIN_TOKEN", "e2e-admin-token")
	withStubProvider(t, &apiStubProvider{})
	withDirectRegistry(t)

	body := `{"wallet":"phantom","from_chain_id":"eip155:1","from_token":"ETH","to_chain_id":"eip155:1","to_token":"USDC","amount":"1","wallet_amount_out":"1900"}`
	req := httptest.NewRequest(http.MethodPost, "/v1/admin/benchmark/samples", strings.NewReader(body))
	req.Header.Set("X-Admin-Token", "e2e-admin-token")
	w := httptest.NewRecorder()
	benchmarkSampleHandler(w, req)
	if w.Code != http.StatusBadGateway || !strings.Contains(w.Body.String(), "unable to obtain SwapMesh comparison quotes") {
		t.Fatalf("status=%d body=%s", w.Code, w.Body.String())
	}
}

func TestBenchmarkCompareHandlerReturnsLiveQuotesAndIgnoresClientValues(t *testing.T) {
	store := withBenchmarkStore(t)
	withStubProvider(t, &apiStubProvider{})
	withSameChainLifiStub(t, staticSameChainLifiQuote("2000", "", 60))
	withDirectRegistry(t, newDirectQuoteProvider("acme", "1990", 600))

	body := `{
		"wallet":" OKX ",
		"from_chain_id":"eip155:1",
		"from_token":"ETH",
		"to_chain_id":"eip155:1",
		"to_token":"USDC",
		"amount":"1",
		"wallet_amount_out":"1950",
		"swapmesh_wallet_amount_out":"999999",
		"swapmesh_wallet_provider":"spoof",
		"swapmesh_direct_amount_out":"999999",
		"swapmesh_direct_provider":"spoof",
		"method":"script"
	}`
	req := httptest.NewRequest(http.MethodPost, "/v1/benchmark/compare", strings.NewReader(body))
	w := httptest.NewRecorder()
	benchmarkCompareHandler(w, req)
	if w.Code != http.StatusOK {
		t.Fatalf("status=%d body=%s", w.Code, w.Body.String())
	}
	var resp benchmarkCompareResponse
	if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
		t.Fatalf("decode: %v", err)
	}
	result := resp.Result
	if result.Wallet != "okx" || result.Method != "community" {
		t.Fatalf("result identity = %+v", result)
	}
	if result.SwapMeshWalletAmountOut != "2000" || result.SwapMeshWalletProvider != "lifi" {
		t.Fatalf("wallet comparison = %+v", result)
	}
	if result.SwapMeshDirectAmountOut != "1990" || result.SwapMeshDirectProvider != "acme" {
		t.Fatalf("direct comparison = %+v", result)
	}
	if result.SwapMeshBestAmountOut != "2000" || result.SwapMeshBestProvider != "lifi" || result.BestDiffPercent != "2.56" || !result.SwapMeshBetter {
		t.Fatalf("best comparison = %+v", result)
	}
	if len(store.Samples()) != 0 {
		t.Fatalf("compare must not store samples, got %d", len(store.Samples()))
	}
}

func TestBenchmarkPublicSampleHandlerStoresCommunitySamplesAndRejectsOutliers(t *testing.T) {
	store := withBenchmarkStore(t)
	withStubProvider(t, &apiStubProvider{})
	withSameChainLifiStub(t, staticSameChainLifiQuote("2000", "", 60))
	withDirectRegistry(t, newDirectQuoteProvider("acme", "1990", 600))

	body := `{
		"wallet":"metamask",
		"from_chain_id":"eip155:1",
		"from_token":"ETH",
		"to_chain_id":"eip155:1",
		"to_token":"USDC",
		"amount":"1",
		"wallet_amount_out":"1950",
		"swapmesh_wallet_amount_out":"1",
		"swapmesh_direct_amount_out":"1",
		"method":"script"
	}`
	req := httptest.NewRequest(http.MethodPost, "/v1/benchmark/samples", strings.NewReader(body))
	w := httptest.NewRecorder()
	benchmarkPublicSampleHandler(w, req)
	if w.Code != http.StatusCreated {
		t.Fatalf("status=%d body=%s", w.Code, w.Body.String())
	}
	var resp benchmarkSampleResponse
	if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if !strings.HasPrefix(resp.Sample.ID, "bm-") || resp.Sample.Method != "community" || resp.Sample.SwapMeshWalletAmountOut != "2000" {
		t.Fatalf("sample = %+v", resp.Sample)
	}
	if resp.Sample.BestDiffPercent != "2.56" || !resp.Sample.SwapMeshBetter {
		t.Fatalf("derived sample = %+v", resp.Sample)
	}
	stored := store.Samples()
	if len(stored) != 1 || stored[0].Method != "community" || stored[0].SwapMeshWalletAmountOut != "2000" || stored[0].SwapMeshWalletProvider != "lifi" {
		t.Fatalf("stored samples = %+v", stored)
	}

	outlier := strings.Replace(body, `"wallet_amount_out":"1950"`, `"wallet_amount_out":"1"`, 1)
	req = httptest.NewRequest(http.MethodPost, "/v1/benchmark/samples", strings.NewReader(outlier))
	w = httptest.NewRecorder()
	benchmarkPublicSampleHandler(w, req)
	if w.Code != http.StatusBadRequest || !strings.Contains(w.Body.String(), "80%") {
		t.Fatalf("outlier status=%d body=%s", w.Code, w.Body.String())
	}
	if len(store.Samples()) != 1 {
		t.Fatalf("outlier must not be stored, got %d samples", len(store.Samples()))
	}
}
