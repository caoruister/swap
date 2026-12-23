// Package jupiter implements same-chain Solana quotes and swap building
// through Jupiter's aggregation API.
package jupiter

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"math"
	"net/http"
	"net/url"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/lfaoro/swap/internal/chains"
	"github.com/lfaoro/swap/internal/models"
	"github.com/lfaoro/swap/internal/pricing"
	"github.com/lfaoro/swap/internal/tokens"
	"github.com/lfaoro/swap/internal/transaction"
)

const (
	defaultBaseURL = "https://lite-api.jup.ag"
	defaultRPCURL  = "https://api.mainnet-beta.solana.com"
	defaultTimeout = 20 * time.Second
	userAgent      = "swap-backend/1.0"

	nativeSolMint = "So11111111111111111111111111111111111111112"
)

// Config configures the Jupiter provider.
type Config struct {
	BaseURL    string
	APIKey     string
	RPCURL     string
	RPCOrigin  string
	FeeBps     int
	FeeAccount string
	Timeout    time.Duration
}

// ConfigFromEnv loads Jupiter configuration from SWAP_JUPITER_* variables.
func ConfigFromEnv() Config {
	cfg := Config{
		BaseURL:    strings.TrimSpace(os.Getenv("SWAP_JUPITER_BASE_URL")),
		APIKey:     strings.TrimSpace(os.Getenv("SWAP_JUPITER_API_KEY")),
		RPCURL:     strings.TrimSpace(os.Getenv("SWAP_JUPITER_RPC_URL")),
		RPCOrigin:  strings.TrimSpace(os.Getenv("SWAP_JUPITER_RPC_ORIGIN")),
		FeeAccount: strings.TrimSpace(os.Getenv("SWAP_JUPITER_FEE_ACCOUNT")),
	}
	if raw := strings.TrimSpace(os.Getenv("SWAP_JUPITER_FEE_BPS")); raw != "" {
		if bps, err := strconv.Atoi(raw); err == nil && bps >= 0 && bps <= 10000 {
			cfg.FeeBps = bps
		}
	}
	if raw := strings.TrimSpace(os.Getenv("SWAP_JUPITER_TIMEOUT_MS")); raw != "" {
		if ms, err := strconv.Atoi(raw); err == nil && ms > 0 {
			cfg.Timeout = time.Duration(ms) * time.Millisecond
		}
	}
	return cfg
}

// Provider implements same-chain Solana quotes, swap building and status for
// the Jupiter API.
type Provider struct {
	baseURL    string
	apiKey     string
	rpcURL     string
	rpcOrigin  string
	feeBps     int
	feeAccount string
	client     *http.Client
}

// New returns a configured Jupiter provider.
func New(cfg Config) *Provider {
	baseURL := strings.TrimRight(strings.TrimSpace(cfg.BaseURL), "/")
	if baseURL == "" {
		baseURL = defaultBaseURL
	}
	rpcURL := strings.TrimSpace(cfg.RPCURL)
	if rpcURL == "" {
		rpcURL = defaultRPCURL
	}
	feeAccount := strings.TrimSpace(cfg.FeeAccount)
	if feeAccount != "" && !isSolanaAddress(feeAccount) {
		log.Printf("SWAP_JUPITER_FEE_ACCOUNT is not a valid Solana address; ignoring")
		feeAccount = ""
	}
	feeBps := cfg.FeeBps
	if feeBps < 0 || feeBps > 10000 {
		feeBps = 0
	}
	if feeBps > 0 && feeAccount == "" {
		log.Printf("SWAP_JUPITER_FEE_BPS is set without SWAP_JUPITER_FEE_ACCOUNT; Jupiter platform fee disabled")
		feeBps = 0
	}
	timeout := cfg.Timeout
	if timeout <= 0 {
		timeout = defaultTimeout
	}
	return &Provider{
		baseURL:    baseURL,
		apiKey:     strings.TrimSpace(cfg.APIKey),
		rpcURL:     rpcURL,
		rpcOrigin:  strings.TrimSpace(cfg.RPCOrigin),
		feeBps:     feeBps,
		feeAccount: feeAccount,
		client:     &http.Client{Timeout: timeout},
	}
}

// Name returns the provider identifier.
func (p *Provider) Name() string { return "jupiter" }

func (p *Provider) swapBase() string {
	base := strings.TrimRight(p.baseURL, "/")
	if strings.HasSuffix(base, "/swap/v1") {
		return base
	}
	return base + "/swap/v1"
}

type quoteRoutePlan struct {
	SwapInfo struct {
		AmmKey     string `json:"ammKey"`
		Label      string `json:"label"`
		InputMint  string `json:"inputMint"`
		OutputMint string `json:"outputMint"`
		InAmount   string `json:"inAmount"`
		OutAmount  string `json:"outAmount"`
		FeeAmount  string `json:"feeAmount"`
		FeeMint    string `json:"feeMint"`
	} `json:"swapInfo"`
	Percent float64 `json:"percent"`
}

type jupiterPlatformFee struct {
	Amount string `json:"amount"`
	FeeBps int    `json:"feeBps"`
}

type quoteResponse struct {
	InputMint            string              `json:"inputMint"`
	InAmount             string              `json:"inAmount"`
	OutputMint           string              `json:"outputMint"`
	OutAmount            string              `json:"outAmount"`
	OtherAmountThreshold string              `json:"otherAmountThreshold"`
	SwapMode             string              `json:"swapMode"`
	SlippageBps          int                 `json:"slippageBps"`
	PriceImpactPct       string              `json:"priceImpactPct"`
	PlatformFee          *jupiterPlatformFee `json:"platformFee"`
	RoutePlan            []quoteRoutePlan    `json:"routePlan"`
	SwapUsdValue         string              `json:"swapUsdValue"`
	TimeTaken            float64             `json:"timeTaken"`
	Error                string              `json:"error"`
	ErrorCode            string              `json:"errorCode"`
}

// GetQuotes requests a same-chain Solana quote from Jupiter.
func (p *Provider) GetQuotes(ctx context.Context, req models.QuoteRequest, fromChain chains.Chain, toChain chains.Chain, fromToken tokens.Token, toToken tokens.Token) ([]models.Quote, []string, error) {
	if fromChain.Family != chains.FamilySolana || toChain.Family != chains.FamilySolana {
		return nil, nil, fmt.Errorf("jupiter: only Solana same-chain quotes are supported")
	}
	if fromChain.ID != toChain.ID {
		return nil, nil, fmt.Errorf("jupiter: cross-chain quotes are not supported")
	}
	inputMint, err := jupiterMint(fromToken)
	if err != nil {
		return nil, nil, err
	}
	outputMint, err := jupiterMint(toToken)
	if err != nil {
		return nil, nil, err
	}
	if strings.EqualFold(inputMint, outputMint) {
		return nil, nil, fmt.Errorf("jupiter: input and output mints must differ")
	}
	amountBase, err := pricing.DecimalToBaseUnits(req.Amount, fromToken.Decimals)
	if err != nil {
		return nil, nil, fmt.Errorf("jupiter: invalid amount: %w", err)
	}
	if amountBase == "0" {
		return nil, nil, fmt.Errorf("jupiter: amount must be positive")
	}

	params := url.Values{}
	params.Set("inputMint", inputMint)
	params.Set("outputMint", outputMint)
	params.Set("amount", amountBase)
	params.Set("slippageBps", strconv.Itoa(slippageBps(req.Slippage)))
	params.Set("swapMode", "ExactIn")
	var warnings []string
	feeBps, feeWarning := p.effectiveFeeBps(req.IntegratorFee)
	if feeWarning != "" {
		warnings = append(warnings, feeWarning)
	}
	if feeBps > 0 {
		params.Set("platformFeeBps", strconv.Itoa(feeBps))
	}

	endpoint := p.swapBase() + "/quote?" + params.Encode()
	body, requestWarnings, err := p.getJSON(ctx, endpoint)
	if err != nil {
		return nil, append(warnings, requestWarnings...), err
	}
	warnings = append(warnings, requestWarnings...)

	var out quoteResponse
	if err := json.Unmarshal(body, &out); err != nil {
		return nil, warnings, fmt.Errorf("jupiter: invalid quote response: %w", err)
	}
	if strings.TrimSpace(out.Error) != "" {
		if code := strings.TrimSpace(out.ErrorCode); code != "" {
			return nil, warnings, fmt.Errorf("jupiter: quote error %s: %s", code, out.Error)
		}
		return nil, warnings, fmt.Errorf("jupiter: quote error: %s", out.Error)
	}
	if strings.TrimSpace(out.OutAmount) == "" {
		return nil, warnings, fmt.Errorf("jupiter: quote response missing outAmount")
	}
	if !pricing.IsBaseUnits(out.OutAmount) {
		return nil, warnings, fmt.Errorf("jupiter: quote response has invalid outAmount %q", out.OutAmount)
	}

	amountIn, err := pricing.NormalizeDecimalString(req.Amount)
	if err != nil {
		return nil, warnings, err
	}
	amountOut, err := pricing.BaseUnitsToDecimal(out.OutAmount, toToken.Decimals)
	if err != nil {
		return nil, warnings, fmt.Errorf("jupiter: invalid outAmount: %w", err)
	}
	minRaw := strings.TrimSpace(out.OtherAmountThreshold)
	if minRaw == "" {
		minRaw = out.OutAmount
	}
	amountOutMin, err := pricing.BaseUnitsToDecimal(minRaw, toToken.Decimals)
	if err != nil {
		minRaw = ""
		amountOutMin = ""
		if fallback, fallbackErr := pricing.BaseUnitsToDecimal(out.OutAmount, toToken.Decimals); fallbackErr == nil {
			amountOutMin = fallback
		}
	}

	route := buildRoute(out, fromChain, toChain, fromToken, toToken)
	now := time.Now().UTC()
	expires := now.Add(60 * time.Second)
	quoteWarnings := append([]string(nil), warnings...)
	priceImpact := normalizePriceImpact(out.PriceImpactPct)
	fees := models.FeeBreakdown{}
	if feeUSD := platformFeeUSD(out.PlatformFee, out, toToken); feeUSD != "" {
		fees.IntegratorFeeUSD = feeUSD
		fees.TotalUSD = feeUSD
	}

	idSuffix := strings.TrimSpace(out.InputMint) + "-" + strings.TrimSpace(out.OutputMint)
	q := models.Quote{
		ID:                 fmt.Sprintf("jupiter-%s-%d", shortKey(idSuffix), now.UnixNano()),
		Provider:           "jupiter",
		ProviderType:       "dex",
		Executable:         true,
		FromChainID:        fromChain.ID,
		ToChainID:          toChain.ID,
		FromToken:          tokenRef(fromToken),
		ToToken:            tokenRef(toToken),
		AmountIn:           amountIn,
		AmountInBaseUnits:  amountBase,
		AmountOut:          amountOut,
		AmountOutBaseUnits: strings.TrimSpace(out.OutAmount),
		AmountOutMin:       amountOutMin,
		AmountOutUSD:       strings.TrimSpace(out.SwapUsdValue),
		NetAmountOutUSD:    strings.TrimSpace(out.SwapUsdValue),
		Fees:               fees,
		ETA:                10,
		PriceImpact:        priceImpact,
		Route:              route,
		Risk:               models.RiskAssessment{Level: "low"},
		Warnings:           quoteWarnings,
		ExpiresAt:          &expires,
		Raw:                append(json.RawMessage(nil), body...),
	}
	return []models.Quote{q}, quoteWarnings, nil
}

func buildRoute(out quoteResponse, fromChain, toChain chains.Chain, fromToken, toToken tokens.Token) []models.RouteStep {
	if len(out.RoutePlan) == 0 {
		return []models.RouteStep{{
			Type:        "swap",
			Provider:    "Jupiter",
			FromChainID: fromChain.ID,
			ToChainID:   toChain.ID,
			FromToken:   fromToken.Symbol,
			ToToken:     toToken.Symbol,
		}}
	}
	steps := make([]models.RouteStep, 0, len(out.RoutePlan))
	for _, plan := range out.RoutePlan {
		provider := strings.TrimSpace(plan.SwapInfo.Label)
		if provider == "" {
			provider = "Jupiter"
		}
		steps = append(steps, models.RouteStep{
			Type:        "swap",
			Provider:    provider,
			FromChainID: fromChain.ID,
			ToChainID:   toChain.ID,
			FromToken:   routeTokenSymbol(plan.SwapInfo.InputMint, fromToken, toToken),
			ToToken:     routeTokenSymbol(plan.SwapInfo.OutputMint, fromToken, toToken),
		})
	}
	return steps
}

func routeTokenSymbol(mint string, fromToken, toToken tokens.Token) string {
	if strings.EqualFold(mint, nativeSolMint) {
		return "SOL"
	}
	if fromToken.Address != "" && strings.EqualFold(mint, fromToken.Address) {
		return fromToken.Symbol
	}
	if toToken.Address != "" && strings.EqualFold(mint, toToken.Address) {
		return toToken.Symbol
	}
	if len(mint) > 4 {
		return mint[:4] + "…"
	}
	return mint
}

type swapResponse struct {
	SwapTransaction           string          `json:"swapTransaction"`
	LastValidBlockHeight      json.RawMessage `json:"lastValidBlockHeight"`
	SimulationError           json.RawMessage `json:"simulationError"`
	TransactionVersion        json.RawMessage `json:"transactionVersion"`
	PrioritizationFeeLamports json.RawMessage `json:"prioritizationFeeLamports"`
}

// BuildSwap requests an unsigned serialized Solana transaction from Jupiter.
func (p *Provider) BuildSwap(ctx context.Context, req models.SwapBuildRequest, fromChain, toChain chains.Chain, fromToken, toToken tokens.Token) (models.SwapBuildResponse, []string, error) {
	if fromChain.Family != chains.FamilySolana || toChain.Family != chains.FamilySolana || fromChain.ID != toChain.ID {
		return models.SwapBuildResponse{}, nil, fmt.Errorf("jupiter: only Solana same-chain swaps can be built")
	}
	sender := strings.TrimSpace(req.Sender)
	recipient := strings.TrimSpace(req.Recipient)
	if recipient == "" {
		recipient = sender
	}
	if !isSolanaAddress(sender) {
		return models.SwapBuildResponse{}, nil, fmt.Errorf("jupiter: sender must be a valid Solana address")
	}
	if !isSolanaAddress(recipient) {
		return models.SwapBuildResponse{}, nil, fmt.Errorf("jupiter: recipient must be a valid Solana address")
	}
	if recipient != sender {
		return models.SwapBuildResponse{}, nil, fmt.Errorf("jupiter: same-chain swaps currently require the recipient to match the sender")
	}

	quotes, warnings, err := p.GetQuotes(ctx, req.QuoteRequest, fromChain, toChain, fromToken, toToken)
	if err != nil {
		return models.SwapBuildResponse{}, warnings, err
	}
	if len(quotes) == 0 {
		return models.SwapBuildResponse{}, warnings, fmt.Errorf("jupiter: no quote available")
	}
	q := quotes[0]
	if len(q.Raw) == 0 {
		return models.SwapBuildResponse{}, warnings, fmt.Errorf("jupiter: quote response is missing raw data")
	}

	feeBps, _ := p.effectiveFeeBps(req.IntegratorFee)
	payload := map[string]any{
		"quoteResponse":             json.RawMessage(q.Raw),
		"userPublicKey":             sender,
		"wrapAndUnwrapSol":          true,
		"dynamicComputeUnitLimit":   true,
		"prioritizationFeeLamports": "auto",
	}
	if feeBps > 0 {
		payload["feeAccount"] = p.feeAccount
	}
	bodyBytes, err := json.Marshal(payload)
	if err != nil {
		return models.SwapBuildResponse{}, warnings, fmt.Errorf("jupiter: encode swap request: %w", err)
	}
	respBody, err := p.postJSON(ctx, p.swapBase()+"/swap", bodyBytes)
	if err != nil {
		return models.SwapBuildResponse{}, warnings, err
	}
	var out swapResponse
	if err := json.Unmarshal(respBody, &out); err != nil {
		return models.SwapBuildResponse{}, warnings, fmt.Errorf("jupiter: invalid swap response: %w", err)
	}
	if simRaw := strings.TrimSpace(string(out.SimulationError)); simRaw != "" && simRaw != "null" {
		return models.SwapBuildResponse{}, warnings, fmt.Errorf("jupiter: transaction simulation failed: %s", truncateText(simRaw, 300))
	}
	if strings.TrimSpace(out.SwapTransaction) == "" {
		return models.SwapBuildResponse{}, warnings, fmt.Errorf("jupiter: swap response missing swapTransaction")
	}

	tx := models.TransactionPayload{
		Type:                 "solana",
		ChainID:              fromChain.ID,
		From:                 sender,
		To:                   recipient,
		Data:                 strings.TrimSpace(out.SwapTransaction),
		Encoding:             "base64",
		LastValidBlockHeight: transaction.RawString(out.LastValidBlockHeight),
	}
	now := time.Now().UTC()
	expires := now.Add(60 * time.Second)
	resp := models.SwapBuildResponse{
		Provider:     "jupiter",
		ProviderType: "dex",
		QuoteID:      q.ID,
		Bridge:       "Jupiter",
		FromChainID:  fromChain.ID,
		ToChainID:    toChain.ID,
		FromToken:    tokenRef(fromToken),
		ToToken:      tokenRef(toToken),
		Sender:       sender,
		Recipient:    recipient,
		AmountIn:     q.AmountIn,
		AmountOut:    q.AmountOut,
		AmountOutMin: q.AmountOutMin,
		Transaction:  tx,
		ExpiresAt:    &expires,
	}
	return resp, warnings, nil
}

type rpcError struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
}

type signatureStatus struct {
	Slot               uint64          `json:"slot"`
	Confirmations      *uint64         `json:"confirmations"`
	Err                json.RawMessage `json:"err"`
	ConfirmationStatus string          `json:"confirmationStatus"`
}

type statusResult struct {
	Value []*signatureStatus `json:"value"`
}

type rpcResponse struct {
	JSONRPC string       `json:"jsonrpc"`
	ID      int          `json:"id"`
	Result  statusResult `json:"result"`
	Error   *rpcError    `json:"error"`
}

// GetStatus checks a Solana transaction signature through JSON-RPC.
func (p *Provider) GetStatus(ctx context.Context, req models.SwapStatusRequest) (models.SwapStatusResponse, error) {
	signature := strings.TrimSpace(req.TxHash)
	if signature == "" {
		return models.SwapStatusResponse{}, fmt.Errorf("jupiter: tx_hash is required")
	}
	params := []any{[]string{signature}, map[string]any{"searchTransactionHistory": true}}
	payload, err := json.Marshal(map[string]any{
		"jsonrpc": "2.0",
		"id":      1,
		"method":  "getSignatureStatuses",
		"params":  params,
	})
	if err != nil {
		return models.SwapStatusResponse{}, err
	}
	body, err := p.postRPC(ctx, payload)
	if err != nil {
		return models.SwapStatusResponse{}, err
	}
	var out rpcResponse
	if err := json.Unmarshal(body, &out); err != nil {
		return models.SwapStatusResponse{}, fmt.Errorf("jupiter: invalid RPC response: %w", err)
	}
	if out.Error != nil {
		return models.SwapStatusResponse{}, fmt.Errorf("jupiter: RPC error: %s", out.Error.Message)
	}

	now := time.Now().UTC()
	fromChainID := strings.TrimSpace(req.FromChainID)
	toChainID := strings.TrimSpace(req.ToChainID)
	txLink := "https://solscan.io/tx/" + url.PathEscape(signature)
	base := models.SwapStatusResponse{
		Provider:          "jupiter",
		TxHash:            signature,
		ProviderRequestID: req.ProviderRequestID,
		Bridge:            firstNonEmpty(req.Bridge, "Jupiter"),
		FromChainID:       fromChainID,
		ToChainID:         toChainID,
		Tool:              "Jupiter",
		UpdatedAt:         now,
		Raw:               append(json.RawMessage(nil), body...),
	}
	var status *signatureStatus
	if len(out.Result.Value) > 0 {
		status = out.Result.Value[0]
	}
	if status == nil {
		base.Status = models.SwapStatusNotFound
		base.Substatus = "signature_not_found"
		base.SubstatusMessage = "Waiting for the Solana transaction to be indexed."
		return base, nil
	}

	if rawErr := strings.TrimSpace(string(status.Err)); rawErr != "" && rawErr != "null" {
		base.Status = models.SwapStatusFailed
		base.Error = transaction.RawString(status.Err)
		if base.Error == "" {
			base.Error = rawErr
		}
		base.Sending = &models.TransactionStatus{
			ChainID: fromChainID,
			TxHash:  signature,
			TxLink:  txLink,
		}
		return base, nil
	}

	switch strings.ToLower(strings.TrimSpace(status.ConfirmationStatus)) {
	case "confirmed", "finalized":
		base.Status = models.SwapStatusDone
		base.Substatus = "confirmed"
		base.SubstatusMessage = "Solana swap confirmed."
	default:
		base.Status = models.SwapStatusPending
		base.Substatus = "processed"
		base.SubstatusMessage = "Solana transaction processed and awaiting confirmation."
	}
	base.Sending = &models.TransactionStatus{
		ChainID: fromChainID,
		TxHash:  signature,
		TxLink:  txLink,
	}
	base.ExplorerURLs = []models.ExplorerLink{{URL: txLink, Description: "Solscan"}}
	return base, nil
}

func (p *Provider) getJSON(ctx context.Context, endpoint string) ([]byte, []string, error) {
	httpReq, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return nil, nil, err
	}
	p.applyHeaders(httpReq)
	resp, err := p.client.Do(httpReq)
	if err != nil {
		return nil, nil, fmt.Errorf("jupiter: request failed: %w", err)
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(io.LimitReader(resp.Body, 4<<20))
	if err != nil {
		return nil, nil, fmt.Errorf("jupiter: read response: %w", err)
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, nil, fmt.Errorf("jupiter: status %d: %s", resp.StatusCode, truncateText(strings.TrimSpace(string(body)), 300))
	}
	return body, nil, nil
}

func (p *Provider) postJSON(ctx context.Context, endpoint string, payload []byte) ([]byte, error) {
	httpReq, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, bytes.NewReader(payload))
	if err != nil {
		return nil, err
	}
	p.applyHeaders(httpReq)
	httpReq.Header.Set("Content-Type", "application/json")
	resp, err := p.client.Do(httpReq)
	if err != nil {
		return nil, fmt.Errorf("jupiter: request failed: %w", err)
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(io.LimitReader(resp.Body, 8<<20))
	if err != nil {
		return nil, fmt.Errorf("jupiter: read response: %w", err)
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, fmt.Errorf("jupiter: status %d: %s", resp.StatusCode, truncateText(strings.TrimSpace(string(body)), 300))
	}
	return body, nil
}

func (p *Provider) postRPC(ctx context.Context, payload []byte) ([]byte, error) {
	httpReq, err := http.NewRequestWithContext(ctx, http.MethodPost, p.rpcURL, bytes.NewReader(payload))
	if err != nil {
		return nil, err
	}
	httpReq.Header.Set("Content-Type", "application/json")
	httpReq.Header.Set("Accept", "application/json")
	httpReq.Header.Set("User-Agent", userAgent)
	if p.rpcOrigin != "" {
		httpReq.Header.Set("Origin", p.rpcOrigin)
	}
	resp, err := p.client.Do(httpReq)
	if err != nil {
		return nil, fmt.Errorf("jupiter: Solana RPC request failed: %w", err)
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(io.LimitReader(resp.Body, 4<<20))
	if err != nil {
		return nil, fmt.Errorf("jupiter: read RPC response: %w", err)
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, fmt.Errorf("jupiter: Solana RPC status %d: %s", resp.StatusCode, truncateText(strings.TrimSpace(string(body)), 300))
	}
	return body, nil
}

func (p *Provider) applyHeaders(req *http.Request) {
	req.Header.Set("Accept", "application/json")
	req.Header.Set("User-Agent", userAgent)
	if p.apiKey != "" {
		req.Header.Set("x-api-key", p.apiKey)
	}
}

func jupiterMint(t tokens.Token) (string, error) {
	if t.IsNative() {
		return nativeSolMint, nil
	}
	mint := strings.TrimSpace(t.Address)
	if mint == "" {
		return "", fmt.Errorf("jupiter: token %s has no mint address", t.Symbol)
	}
	return mint, nil
}

func (p *Provider) effectiveFeeBps(integratorFee float64) (int, string) {
	if integratorFee > 0 {
		if p.feeAccount == "" {
			return 0, "jupiter: integrator fee requested but SWAP_JUPITER_FEE_ACCOUNT is not configured; fee ignored"
		}
		bps := int(math.Round(integratorFee * 100))
		if bps < 1 {
			bps = 1
		}
		if bps > 10000 {
			bps = 10000
		}
		return bps, ""
	}
	if p.feeBps <= 0 {
		return 0, ""
	}
	if p.feeAccount == "" {
		return 0, "jupiter: SWAP_JUPITER_FEE_ACCOUNT is not configured; fee ignored"
	}
	return p.feeBps, ""
}

func platformFeeUSD(fee *jupiterPlatformFee, out quoteResponse, toToken tokens.Token) string {
	if fee == nil || fee.FeeBps <= 0 || strings.TrimSpace(fee.Amount) == "" || strings.TrimSpace(fee.Amount) == "0" {
		return ""
	}
	feeDecimal, err := pricing.BaseUnitsToDecimal(fee.Amount, toToken.Decimals)
	if err != nil {
		return ""
	}
	outDecimal, err := pricing.BaseUnitsToDecimal(out.OutAmount, toToken.Decimals)
	if err != nil {
		return ""
	}
	feeFloat, err := strconv.ParseFloat(feeDecimal, 64)
	if err != nil {
		return ""
	}
	outFloat, err := strconv.ParseFloat(outDecimal, 64)
	if err != nil || outFloat <= 0 {
		return ""
	}
	swapUSD, err := strconv.ParseFloat(strings.TrimSpace(out.SwapUsdValue), 64)
	if err != nil || swapUSD <= 0 {
		return ""
	}
	feeUSD := feeFloat * (swapUSD / outFloat)
	if feeUSD <= 0 {
		return ""
	}
	s := strconv.FormatFloat(feeUSD, 'f', 6, 64)
	s = strings.TrimRight(strings.TrimRight(s, "0"), ".")
	return s
}

func slippageBps(percent float64) int {
	if percent <= 0 {
		return 50
	}
	bps := int(math.Round(percent * 100))
	if bps < 1 {
		return 1
	}
	if bps > 5000 {
		return 5000
	}
	return bps
}

func normalizePriceImpact(raw string) string {
	s := strings.TrimSpace(raw)
	if s == "" {
		return ""
	}
	v, err := strconv.ParseFloat(s, 64)
	if err != nil || math.IsNaN(v) || math.IsInf(v, 0) {
		return s
	}
	formatted := strconv.FormatFloat(v*100, 'f', 6, 64)
	formatted = strings.TrimRight(strings.TrimRight(formatted, "0"), ".")
	if formatted == "" || formatted == "-0" {
		return "0"
	}
	return formatted
}

func tokenRef(t tokens.Token) models.TokenRef {
	return models.TokenRef{
		ChainID:  t.ChainID,
		Address:  t.Address,
		Symbol:   t.Symbol,
		Name:     t.Name,
		Decimals: t.Decimals,
	}
}

func isSolanaAddress(address string) bool {
	address = strings.TrimSpace(address)
	if len(address) < 32 || len(address) > 44 {
		return false
	}
	const alphabet = "123456789ABCDEFGHJKLMNPQRSTUVWXYZabcdefghijkmnopqrstuvwxyz"
	for _, r := range address {
		if !strings.ContainsRune(alphabet, r) {
			return false
		}
	}
	return true
}

func shortKey(value string) string {
	value = strings.TrimSpace(value)
	if len(value) > 16 {
		value = value[:16]
	}
	if value == "" {
		return "quote"
	}
	return value
}

func firstNonEmpty(values ...string) string {
	for _, v := range values {
		if s := strings.TrimSpace(v); s != "" {
			return s
		}
	}
	return ""
}

func truncateText(value string, max int) string {
	value = strings.TrimSpace(value)
	if len(value) <= max {
		return value
	}
	return value[:max] + "..."
}
