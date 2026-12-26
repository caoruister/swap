package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"math"
	"net/http"
	"os"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/lfaoro/swap/internal/benchmark"
	"github.com/lfaoro/swap/internal/chains"
	"github.com/lfaoro/swap/internal/directswap"
	"github.com/lfaoro/swap/internal/models"
	"github.com/lfaoro/swap/internal/pricing"
	"github.com/lfaoro/swap/internal/routing"
	"github.com/lfaoro/swap/internal/tokens"
)

const (
	benchmarkQuoteLookupTimeout = 15 * time.Second
	// publicBenchmarkMaxDiffPercent rejects obvious typos or spam submissions
	// that are nowhere near the live SwapMesh quote for the same route.
	publicBenchmarkMaxDiffPercent = 80.0
)

var benchmarkStore *benchmark.Store

func newBenchmarkStoreFromEnv() *benchmark.Store {
	opts := benchmark.Options{
		Path: strings.TrimSpace(os.Getenv("SWAP_BENCHMARK_FILE")),
		Max:  benchmark.DefaultMaxSamples,
	}
	if raw := strings.TrimSpace(os.Getenv("SWAP_BENCHMARK_MAX")); raw != "" {
		if value, err := strconv.Atoi(raw); err == nil && value > 0 {
			opts.Max = value
		}
	}
	store, err := benchmark.NewStore(opts)
	if err != nil {
		log.Printf("benchmark store %q unavailable (%v); using in-memory store", opts.Path, err)
		opts.Path = ""
		store, _ = benchmark.NewStore(opts)
	}
	if opts.Path != "" {
		log.Printf("benchmark store: %s (max=%d)", opts.Path, opts.Max)
	} else {
		log.Printf("benchmark store: in-memory (max=%d)", opts.Max)
	}
	return store
}

type benchmarkSampleRequest struct {
	Wallet                  string `json:"wallet"`
	FromChainID             string `json:"from_chain_id"`
	ToChainID               string `json:"to_chain_id"`
	FromToken               string `json:"from_token"`
	ToToken                 string `json:"to_token"`
	Amount                  string `json:"amount"`
	WalletAmountOut         string `json:"wallet_amount_out"`
	SwapMeshWalletAmountOut string `json:"swapmesh_wallet_amount_out,omitempty"`
	SwapMeshWalletProvider  string `json:"swapmesh_wallet_provider,omitempty"`
	SwapMeshDirectAmountOut string `json:"swapmesh_direct_amount_out,omitempty"`
	SwapMeshDirectProvider  string `json:"swapmesh_direct_provider,omitempty"`
	Method                  string `json:"method,omitempty"`
}

type benchmarkSampleResponse struct {
	Sample   benchmark.SampleResult `json:"sample"`
	Warnings []string               `json:"warnings,omitempty"`
}

type benchmarkCompareResponse struct {
	Result   benchmark.SampleResult `json:"result"`
	Warnings []string               `json:"warnings,omitempty"`
}

func benchmarkSummaryHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeJSONError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}
	limit := benchmark.DefaultRecentLimit
	if raw := strings.TrimSpace(r.URL.Query().Get("limit")); raw != "" {
		parsed, err := strconv.Atoi(raw)
		if err != nil || parsed <= 0 || parsed > benchmark.MaxRecentLimit {
			writeJSONError(w, http.StatusBadRequest, fmt.Sprintf("limit must be between 1 and %d", benchmark.MaxRecentLimit))
			return
		}
		limit = parsed
	}
	writeJSON(w, http.StatusOK, benchmarkStore.Summary(limit))
}

func benchmarkSampleHandler(w http.ResponseWriter, r *http.Request) {
	if !adminAuthConfigured() {
		writeJSONError(w, http.StatusForbidden, "admin API is disabled; set SWAP_ADMIN_TOKEN")
		return
	}
	if !isAdminRequest(r) {
		writeJSONError(w, http.StatusUnauthorized, "valid X-Admin-Token required")
		return
	}
	if r.Method != http.MethodPost {
		writeJSONError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}
	if benchmarkStore == nil {
		writeJSONError(w, http.StatusServiceUnavailable, "benchmark store is not configured")
		return
	}
	r.Body = http.MaxBytesReader(w, r.Body, 16<<10)
	var req benchmarkSampleRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSONError(w, http.StatusBadRequest, "invalid request body")
		return
	}
	sample, warnings, err := buildBenchmarkSample(r.Context(), req)
	if err != nil {
		writeBenchmarkBuildError(w, err, warnings)
		return
	}
	stored, err := benchmarkStore.Record(sample)
	if err != nil {
		writeJSONError(w, http.StatusInternalServerError, "failed to store benchmark sample")
		return
	}
	writeJSON(w, http.StatusCreated, benchmarkSampleResponse{
		Sample:   benchmark.Evaluate(stored),
		Warnings: warnings,
	})
}

func benchmarkCompareHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeJSONError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}
	r.Body = http.MaxBytesReader(w, r.Body, 16<<10)
	var req benchmarkSampleRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSONError(w, http.StatusBadRequest, "invalid request body")
		return
	}
	sample, warnings, err := buildBenchmarkSample(r.Context(), publicBenchmarkRequest(req))
	if err != nil {
		writeBenchmarkBuildError(w, err, warnings)
		return
	}
	writeJSON(w, http.StatusOK, benchmarkCompareResponse{
		Result:   benchmark.Evaluate(sample),
		Warnings: warnings,
	})
}

func benchmarkPublicSampleHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeJSONError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}
	if benchmarkStore == nil {
		writeJSONError(w, http.StatusServiceUnavailable, "benchmark store is not configured")
		return
	}
	r.Body = http.MaxBytesReader(w, r.Body, 16<<10)
	var req benchmarkSampleRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSONError(w, http.StatusBadRequest, "invalid request body")
		return
	}
	sample, warnings, err := buildBenchmarkSample(r.Context(), publicBenchmarkRequest(req))
	if err != nil {
		writeBenchmarkBuildError(w, err, warnings)
		return
	}
	result := benchmark.Evaluate(sample)
	if err := validatePublicBenchmarkResult(result); err != nil {
		writeJSONError(w, http.StatusBadRequest, err.Error())
		return
	}
	stored, err := benchmarkStore.Record(sample)
	if err != nil {
		writeJSONError(w, http.StatusInternalServerError, "failed to store benchmark sample")
		return
	}
	writeJSON(w, http.StatusCreated, benchmarkSampleResponse{
		Sample:   benchmark.Evaluate(stored),
		Warnings: warnings,
	})
}

func writeBenchmarkBuildError(w http.ResponseWriter, err error, warnings []string) {
	if len(warnings) > 0 {
		writeJSON(w, http.StatusBadGateway, map[string]any{
			"error":    err.Error(),
			"warnings": warnings,
		})
		return
	}
	writeJSONError(w, http.StatusBadRequest, err.Error())
}

// publicBenchmarkRequest forces server-side SwapMesh quotes and marks the
// sample as community-contributed, so public callers cannot spoof comparison
// values or capture methods.
func publicBenchmarkRequest(req benchmarkSampleRequest) benchmarkSampleRequest {
	req.SwapMeshWalletAmountOut = ""
	req.SwapMeshWalletProvider = ""
	req.SwapMeshDirectAmountOut = ""
	req.SwapMeshDirectProvider = ""
	req.Method = "community"
	return req
}

func validatePublicBenchmarkResult(result benchmark.SampleResult) error {
	if strings.TrimSpace(result.BestDiffPercent) == "" {
		return nil
	}
	diff, err := strconv.ParseFloat(result.BestDiffPercent, 64)
	if err != nil {
		return nil
	}
	if math.Abs(diff) > publicBenchmarkMaxDiffPercent {
		return fmt.Errorf("wallet_amount_out is more than %.0f%% away from SwapMesh's current best quote; verify the route, amount and token decimals", publicBenchmarkMaxDiffPercent)
	}
	return nil
}

func buildBenchmarkSample(ctx context.Context, req benchmarkSampleRequest) (benchmark.Sample, []string, error) {
	wallet, err := benchmark.NormalizeWalletLabel(req.Wallet)
	if err != nil {
		return benchmark.Sample{}, nil, err
	}
	fromChain, ok := resolveRequestChain(req.FromChainID, "", "")
	if !ok {
		return benchmark.Sample{}, nil, fmt.Errorf("missing or unsupported from_chain_id")
	}
	toChain := fromChain
	if raw := strings.TrimSpace(req.ToChainID); raw != "" {
		resolved, ok := resolveRequestChain(raw, "", "")
		if !ok {
			return benchmark.Sample{}, nil, fmt.Errorf("unsupported to_chain_id %q", raw)
		}
		toChain = resolved
	}
	fromTokenID := strings.TrimSpace(req.FromToken)
	toTokenID := strings.TrimSpace(req.ToToken)
	if fromTokenID == "" || toTokenID == "" {
		return benchmark.Sample{}, nil, fmt.Errorf("from_token and to_token are required")
	}
	fromToken, ok := tokens.Find(fromChain.ID, fromTokenID)
	if !ok {
		return benchmark.Sample{}, nil, fmt.Errorf("unsupported from_token %q on chain %s", fromTokenID, fromChain.ID)
	}
	toToken, ok := tokens.Find(toChain.ID, toTokenID)
	if !ok {
		return benchmark.Sample{}, nil, fmt.Errorf("unsupported to_token %q on chain %s", toTokenID, toChain.ID)
	}
	if fromChain.ID == toChain.ID && strings.EqualFold(fromToken.Address, toToken.Address) {
		return benchmark.Sample{}, nil, fmt.Errorf("from_token and to_token must differ")
	}
	amount, err := pricing.ValidatePositive(req.Amount)
	if err != nil {
		return benchmark.Sample{}, nil, fmt.Errorf("amount must be a positive decimal number")
	}
	walletOut, err := pricing.ValidatePositive(req.WalletAmountOut)
	if err != nil {
		return benchmark.Sample{}, nil, fmt.Errorf("wallet_amount_out must be a positive decimal number")
	}
	smWalletOut := ""
	if raw := strings.TrimSpace(req.SwapMeshWalletAmountOut); raw != "" {
		smWalletOut, err = pricing.ValidatePositive(raw)
		if err != nil {
			return benchmark.Sample{}, nil, fmt.Errorf("swapmesh_wallet_amount_out must be a positive decimal number")
		}
	}
	smDirectOut := ""
	if raw := strings.TrimSpace(req.SwapMeshDirectAmountOut); raw != "" {
		smDirectOut, err = pricing.ValidatePositive(raw)
		if err != nil {
			return benchmark.Sample{}, nil, fmt.Errorf("swapmesh_direct_amount_out must be a positive decimal number")
		}
	}
	walletProvider, err := normalizeBenchmarkProvider(req.SwapMeshWalletProvider)
	if err != nil {
		return benchmark.Sample{}, nil, err
	}
	directProvider, err := normalizeBenchmarkProvider(req.SwapMeshDirectProvider)
	if err != nil {
		return benchmark.Sample{}, nil, err
	}
	method := strings.ToLower(strings.TrimSpace(req.Method))
	if method == "" {
		method = "manual"
	}
	if method != "manual" && method != "script" && method != "community" && method != "wallet_api" {
		return benchmark.Sample{}, nil, fmt.Errorf("method must be manual, script, community or wallet_api")
	}

	warnings := make([]string, 0, 2)
	if smWalletOut == "" || smDirectOut == "" {
		lookupCtx, cancel := context.WithTimeout(ctx, benchmarkQuoteLookupTimeout)
		defer cancel()
		type lookupOutcome struct {
			amount   string
			provider string
			warnings []string
			err      error
		}
		var walletOutcome, directOutcome lookupOutcome
		var wg sync.WaitGroup
		if smWalletOut == "" {
			wg.Add(1)
			go func() {
				defer wg.Done()
				walletOutcome.amount, walletOutcome.provider, walletOutcome.warnings, walletOutcome.err = benchmarkBestWalletQuote(lookupCtx, fromChain, toChain, fromToken, toToken, amount)
			}()
		}
		if smDirectOut == "" {
			wg.Add(1)
			go func() {
				defer wg.Done()
				directOutcome.amount, directOutcome.provider, directOutcome.warnings, directOutcome.err = benchmarkBestDirectQuote(lookupCtx, fromChain, toChain, fromToken, toToken, amount)
			}()
		}
		wg.Wait()
		if smWalletOut == "" {
			warnings = append(warnings, walletOutcome.warnings...)
			if walletOutcome.err != nil {
				warnings = append(warnings, fmt.Sprintf("wallet quote lookup: %v", walletOutcome.err))
			} else {
				smWalletOut = walletOutcome.amount
				walletProvider = walletOutcome.provider
			}
		}
		if smDirectOut == "" {
			warnings = append(warnings, directOutcome.warnings...)
			if directOutcome.err != nil {
				warnings = append(warnings, fmt.Sprintf("direct quote lookup: %v", directOutcome.err))
			} else {
				smDirectOut = directOutcome.amount
				directProvider = directOutcome.provider
			}
		}
	}
	if smWalletOut == "" && smDirectOut == "" {
		return benchmark.Sample{}, warnings, fmt.Errorf("unable to obtain SwapMesh comparison quotes for this pair")
	}
	return benchmark.Sample{
		RecordedAt:              time.Now().UTC(),
		Wallet:                  wallet,
		FromChainID:             fromChain.ID,
		ToChainID:               toChain.ID,
		FromChainName:           fromChain.Name,
		ToChainName:             toChain.Name,
		FromToken:               fromToken.Symbol,
		ToToken:                 toToken.Symbol,
		Amount:                  amount,
		WalletAmountOut:         walletOut,
		SwapMeshWalletAmountOut: smWalletOut,
		SwapMeshWalletProvider:  walletProvider,
		SwapMeshDirectAmountOut: smDirectOut,
		SwapMeshDirectProvider:  directProvider,
		Method:                  method,
	}, warnings, nil
}

func normalizeBenchmarkProvider(raw string) (string, error) {
	provider := strings.ToLower(strings.TrimSpace(raw))
	if provider == "" {
		return "", nil
	}
	if len(provider) > 64 {
		return "", fmt.Errorf("provider name must be at most 64 characters")
	}
	for _, r := range provider {
		if (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9') || r == '-' || r == '_' || r == '.' {
			continue
		}
		return "", fmt.Errorf("provider name %q contains unsupported characters", raw)
	}
	return provider, nil
}

func benchmarkBestWalletQuote(ctx context.Context, fromChain, toChain chains.Chain, fromToken, toToken tokens.Token, amount string) (string, string, []string, error) {
	req := models.QuoteRequest{
		FromChainID: fromChain.ID,
		ToChainID:   toChain.ID,
		FromToken:   fromToken.Address,
		ToToken:     toToken.Address,
		Amount:      amount,
		Side:        models.SideExactIn,
		Slippage:    alertDefaultSlippage,
		Strategy:    routing.BestOutput.String(),
	}
	quotes, warnings, err := fetchQuotesForRequest(ctx, req, fromChain, toChain, fromToken, toToken)
	if err != nil {
		return "", "", warnings, err
	}
	routing.Sort(quotes, routing.BestOutput, nil)
	for _, quote := range quotes {
		if quote.Executable {
			return quote.AmountOut, quote.Provider, warnings, nil
		}
	}
	return "", "", warnings, fmt.Errorf("no executable wallet quote available")
}

func benchmarkBestDirectQuote(ctx context.Context, fromChain, toChain chains.Chain, fromToken, toToken tokens.Token, amount string) (string, string, []string, error) {
	providers, warnings := directAllowedProviders()
	if len(providers) == 0 {
		return "", "", warnings, fmt.Errorf("no direct transfer providers are configured")
	}
	quotes, quoteWarnings := directswap.FetchQuotes(ctx, observedDirectProviders(providers), directswap.ResolvedRequest{
		FromChain: fromChain,
		ToChain:   toChain,
		FromToken: fromToken,
		ToToken:   toToken,
		Amount:    amount,
	})
	warnings = append(warnings, quoteWarnings...)
	best := directswap.BestQuote(quotes)
	if best == nil {
		return "", "", warnings, fmt.Errorf("no executable direct transfer quote available")
	}
	return best.AmountOut, best.Provider, warnings, nil
}
