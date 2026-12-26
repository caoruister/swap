// Package lifi implements the LI.FI cross-chain quote provider.
package lifi

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"math"
	"math/big"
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
	defaultBaseURL = "https://li.quest"
	defaultTimeout = 20 * time.Second
	userAgent      = "Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) swap-backend/1.0"

	evmNativeAddress = "0x0000000000000000000000000000000000000000"
	evmPlaceholder   = "0x000000000000000000000000000000000000dEaD"
	solNativeAddress = "11111111111111111111111111111111"
	// Placeholders are only used when the user quotes without a wallet. They
	// must be valid wallet addresses: LI.FI rejects token mints as recipients
	// and skips some routes for addresses without on-chain activity.
	solPlaceholder    = "9WzDXwBbmkg8ZTbNMqUxvQRAyrZzDsGYdLVL9zYtAWWM"
	btcNativeAddress  = "bitcoin"
	btcPlaceholder    = "bc1qar0srrr7xfkvy5l643lydnw9re59gtzzwf5mdq"
	tronNativeAddress = "T9yD14Nj9j7xAB4dbGeiX9h8unkKHxuWwb"
	tronPlaceholder   = "T9yD14Nj9j7xAB4dbGeiX9h8unkKHxuWwb"
)

// Config configures the LI.FI provider.
type Config struct {
	BaseURL    string
	APIKey     string
	Integrator string
	// FeePercent is the integrator fee percentage (for example 0.2 means 0.2%).
	FeePercent float64
	// Order can be "CHEAPEST" or "FASTEST".
	Order   string
	Timeout time.Duration
}

// ConfigFromEnv loads LI.FI configuration from SWAP_LIFI_* environment variables.
func ConfigFromEnv() Config {
	cfg := Config{
		BaseURL:    strings.TrimSpace(os.Getenv("SWAP_LIFI_BASE_URL")),
		APIKey:     strings.TrimSpace(os.Getenv("SWAP_LIFI_API_KEY")),
		Integrator: strings.TrimSpace(os.Getenv("SWAP_LIFI_INTEGRATOR")),
		Order:      strings.ToUpper(strings.TrimSpace(os.Getenv("SWAP_LIFI_ORDER"))),
	}
	if raw := strings.TrimSpace(os.Getenv("SWAP_LIFI_FEE_PERCENT")); raw != "" {
		if v, err := strconv.ParseFloat(raw, 64); err == nil && v >= 0 && v < 100 {
			cfg.FeePercent = v
		}
	}
	if raw := strings.TrimSpace(os.Getenv("SWAP_LIFI_TIMEOUT_MS")); raw != "" {
		if ms, err := strconv.Atoi(raw); err == nil && ms > 0 {
			cfg.Timeout = time.Duration(ms) * time.Millisecond
		}
	}
	return cfg
}

// Provider implements aggregator.CrossChainProvider for LI.FI.
type Provider struct {
	baseURL    string
	apiKey     string
	integrator string
	feePercent float64
	order      string
	client     *http.Client
}

// New returns a configured LI.FI provider.
func New(cfg Config) *Provider {
	baseURL := strings.TrimRight(strings.TrimSpace(cfg.BaseURL), "/")
	if baseURL == "" {
		baseURL = defaultBaseURL
	}
	timeout := cfg.Timeout
	if timeout <= 0 {
		timeout = defaultTimeout
	}
	order := strings.ToUpper(strings.TrimSpace(cfg.Order))
	if order != "CHEAPEST" && order != "FASTEST" {
		order = ""
	}
	feePercent := cfg.FeePercent
	if feePercent < 0 || feePercent >= 100 {
		feePercent = 0
	}
	return &Provider{
		baseURL:    baseURL,
		apiKey:     strings.TrimSpace(cfg.APIKey),
		integrator: strings.TrimSpace(cfg.Integrator),
		feePercent: feePercent,
		order:      order,
		client:     &http.Client{Timeout: timeout},
	}
}

// Name returns the provider identifier.
func (p *Provider) Name() string { return "lifi" }

// QuotesSameChain reports that LI.FI also aggregates same-chain DEX swaps.
func (p *Provider) QuotesSameChain() bool { return true }

type lifiToken struct {
	Address  string `json:"address"`
	Symbol   string `json:"symbol"`
	Decimals int    `json:"decimals"`
	ChainID  int64  `json:"chainId"`
	Name     string `json:"name"`
	CoinKey  string `json:"coinKey"`
}

type feeCost struct {
	Name      string    `json:"name"`
	Amount    string    `json:"amount"`
	AmountUSD string    `json:"amountUSD"`
	Included  bool      `json:"included"`
	Token     lifiToken `json:"token"`
}

type gasCost struct {
	Type      string    `json:"type"`
	Estimate  string    `json:"estimate"`
	Amount    string    `json:"amount"`
	AmountUSD string    `json:"amountUSD"`
	Token     lifiToken `json:"token"`
}

type lifiAction struct {
	FromChainID int64     `json:"fromChainId"`
	ToChainID   int64     `json:"toChainId"`
	FromToken   lifiToken `json:"fromToken"`
	ToToken     lifiToken `json:"toToken"`
	FromAmount  string    `json:"fromAmount"`
	FromAddress string    `json:"fromAddress"`
	ToAddress   string    `json:"toAddress"`
	Slippage    float64   `json:"slippage"`
}

type lifiEstimate struct {
	Tool              string    `json:"tool"`
	FromAmount        string    `json:"fromAmount"`
	FromAmountUSD     string    `json:"fromAmountUSD"`
	ToAmount          string    `json:"toAmount"`
	ToAmountMin       string    `json:"toAmountMin"`
	ToAmountUSD       string    `json:"toAmountUSD"`
	ApprovalAddress   string    `json:"approvalAddress"`
	ExecutionDuration float64   `json:"executionDuration"`
	FeeCosts          []feeCost `json:"feeCosts"`
	GasCosts          []gasCost `json:"gasCosts"`
}

type toolDetails struct {
	Key     string `json:"key"`
	Name    string `json:"name"`
	LogoURI string `json:"logoURI"`
}

type lifiStep struct {
	ID          string       `json:"id"`
	Type        string       `json:"type"`
	Tool        string       `json:"tool"`
	ToolDetails toolDetails  `json:"toolDetails"`
	Action      lifiAction   `json:"action"`
	Estimate    lifiEstimate `json:"estimate"`
}

type quoteResponse struct {
	ID                 string          `json:"id"`
	Type               string          `json:"type"`
	Tool               string          `json:"tool"`
	ToolDetails        toolDetails     `json:"toolDetails"`
	Action             lifiAction      `json:"action"`
	Estimate           lifiEstimate    `json:"estimate"`
	IncludedSteps      []lifiStep      `json:"includedSteps"`
	TransactionRequest json.RawMessage `json:"transactionRequest"`
	TransactionID      string          `json:"transactionId"`
}

type errorResponse struct {
	Message string `json:"message"`
	Code    int    `json:"code"`
}

// GetQuotes requests a cross-chain quote from LI.FI.
func (p *Provider) GetQuotes(ctx context.Context, req models.QuoteRequest, fromChain chains.Chain, toChain chains.Chain, fromToken tokens.Token, toToken tokens.Token) ([]models.Quote, []string, error) {
	fromChainID, err := lifiChainID(fromChain)
	if err != nil {
		return nil, nil, err
	}
	toChainID, err := lifiChainID(toChain)
	if err != nil {
		return nil, nil, err
	}
	fromAddress, err := lifiTokenAddress(fromChain, fromToken)
	if err != nil {
		return nil, nil, err
	}
	toAddress, err := lifiTokenAddress(toChain, toToken)
	if err != nil {
		return nil, nil, err
	}
	amountBase, err := pricing.DecimalToBaseUnits(req.Amount, fromToken.Decimals)
	if err != nil {
		return nil, nil, fmt.Errorf("lifi: invalid amount: %w", err)
	}
	if amountBase == "0" {
		return nil, nil, fmt.Errorf("lifi: amount must be positive")
	}

	var warnings []string
	sender := strings.TrimSpace(req.Sender)
	if sender == "" {
		sender = placeholderAddress(fromChain)
		warnings = append(warnings, "lifi: sender not provided; using a placeholder source address for quoting")
	}
	recipient := strings.TrimSpace(req.Recipient)
	if recipient == "" {
		if req.Sender != "" && fromChain.Family == toChain.Family {
			recipient = req.Sender
		} else {
			recipient = placeholderAddress(toChain)
			warnings = append(warnings, "lifi: recipient not provided; using a placeholder destination address for quoting")
		}
	}

	slippagePercent := req.Slippage
	if slippagePercent <= 0 {
		slippagePercent = 0.5
	}
	if slippagePercent > 50 {
		return nil, nil, fmt.Errorf("lifi: slippage must be between 0 and 50 percent")
	}

	params := url.Values{}
	params.Set("fromChain", fromChainID)
	params.Set("toChain", toChainID)
	params.Set("fromToken", fromAddress)
	params.Set("toToken", toAddress)
	params.Set("fromAmount", amountBase)
	params.Set("fromAddress", sender)
	params.Set("toAddress", recipient)
	params.Set("slippage", strconv.FormatFloat(slippagePercent/100.0, 'f', -1, 64))
	if p.order != "" {
		params.Set("order", p.order)
	}

	feePercent := req.IntegratorFee
	if feePercent <= 0 {
		feePercent = p.feePercent
	}
	if feePercent > 0 {
		if feePercent >= 100 {
			return nil, nil, fmt.Errorf("lifi: fee must be less than 100%%")
		}
		if p.integrator == "" {
			warnings = append(warnings, "lifi: integrator fee requested but SWAP_LIFI_INTEGRATOR is not configured; fee ignored")
		} else {
			params.Set("integrator", p.integrator)
			params.Set("fee", strconv.FormatFloat(feePercent/100.0, 'f', -1, 64))
		}
	} else if p.integrator != "" {
		params.Set("integrator", p.integrator)
	}

	requestURL := p.baseURL + "/v1/quote?" + params.Encode()
	httpReq, err := http.NewRequestWithContext(ctx, http.MethodGet, requestURL, nil)
	if err != nil {
		return nil, nil, err
	}
	httpReq.Header.Set("Accept", "application/json")
	httpReq.Header.Set("User-Agent", userAgent)
	if p.apiKey != "" {
		httpReq.Header.Set("x-lifi-api-key", p.apiKey)
	}

	resp, err := p.client.Do(httpReq)
	if err != nil {
		return nil, nil, err
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(io.LimitReader(resp.Body, 4<<20))
	if err != nil {
		return nil, nil, err
	}
	if resp.StatusCode != http.StatusOK {
		var er errorResponse
		_ = json.Unmarshal(body, &er)
		msg := strings.TrimSpace(er.Message)
		if msg == "" {
			msg = strings.TrimSpace(string(body))
			if len(msg) > 200 {
				msg = msg[:200] + "..."
			}
		}
		if resp.StatusCode == http.StatusTooManyRequests {
			return nil, warnings, models.RateLimited(fmt.Errorf("lifi: rate limited (status 429): %s", msg))
		}
		err := fmt.Errorf("lifi quote error status=%d code=%d message=%s", resp.StatusCode, er.Code, msg)
		if lifiNoRouteStatus(resp.StatusCode) {
			return nil, warnings, models.NoRoute(err)
		}
		return nil, warnings, err
	}

	var out quoteResponse
	if err := json.Unmarshal(body, &out); err != nil {
		return nil, warnings, fmt.Errorf("lifi: invalid JSON response: %w", err)
	}
	quote, err := toQuote(out, body, req, fromChain, toChain, fromToken, toToken, amountBase, warnings)
	if err != nil {
		return nil, warnings, err
	}
	return []models.Quote{quote}, warnings, nil
}

type rawTransactionRequest struct {
	From                 json.RawMessage `json:"from"`
	To                   json.RawMessage `json:"to"`
	Data                 json.RawMessage `json:"data"`
	Value                json.RawMessage `json:"value"`
	ChainID              json.RawMessage `json:"chainId"`
	GasLimit             json.RawMessage `json:"gasLimit"`
	GasPrice             json.RawMessage `json:"gasPrice"`
	MaxFeePerGas         json.RawMessage `json:"maxFeePerGas"`
	MaxPriorityFeePerGas json.RawMessage `json:"maxPriorityFeePerGas"`
}

// BuildSwap re-quotes with real wallet addresses and returns the unsigned EVM
// swap transaction plus an optional ERC20 approval payload, or a base64 Solana
// transaction when the source chain is Solana.
func (p *Provider) BuildSwap(ctx context.Context, req models.SwapBuildRequest, fromChain, toChain chains.Chain, fromToken, toToken tokens.Token) (models.SwapBuildResponse, []string, error) {
	if fromChain.Family == chains.FamilySolana {
		return p.buildSolanaSwap(ctx, req, fromChain, toChain, fromToken, toToken)
	}
	if fromChain.Family != chains.FamilyEVM {
		return models.SwapBuildResponse{}, nil, fmt.Errorf("lifi: wallet transaction building currently supports EVM and Solana source chains only")
	}
	qreq := req.QuoteRequest
	sender := strings.TrimSpace(qreq.Sender)
	recipient := strings.TrimSpace(qreq.Recipient)
	if sender == "" || recipient == "" {
		return models.SwapBuildResponse{}, nil, fmt.Errorf("lifi: sender and recipient are required to build a swap")
	}

	quotes, warnings, err := p.GetQuotes(ctx, qreq, fromChain, toChain, fromToken, toToken)
	if err != nil {
		return models.SwapBuildResponse{}, warnings, err
	}
	if len(quotes) == 0 {
		return models.SwapBuildResponse{}, warnings, fmt.Errorf("lifi: no quote available")
	}
	q := quotes[0]

	var rawTx rawTransactionRequest
	if len(q.TX) > 0 {
		if err := json.Unmarshal(q.TX, &rawTx); err != nil {
			return models.SwapBuildResponse{}, warnings, fmt.Errorf("lifi: invalid transactionRequest: %w", err)
		}
	}
	to := transaction.RawString(rawTx.To)
	if to == "" {
		return models.SwapBuildResponse{}, warnings, fmt.Errorf("lifi: transactionRequest missing to")
	}
	chainID := transaction.NormalizeDecimal(transaction.RawString(rawTx.ChainID))
	if chainID == "" {
		chainID = fromChain.EVMChainID
	}
	if chainID != fromChain.EVMChainID {
		return models.SwapBuildResponse{}, warnings, fmt.Errorf("lifi: transaction chainId %s does not match source chain %s", chainID, fromChain.EVMChainID)
	}

	tx := transaction.EVM(
		chainID,
		sender,
		to,
		transaction.RawString(rawTx.Data),
		transaction.RawString(rawTx.Value),
		transaction.RawString(rawTx.GasLimit),
		transaction.RawString(rawTx.GasPrice),
		transaction.RawString(rawTx.MaxFeePerGas),
		transaction.RawString(rawTx.MaxPriorityFeePerGas),
	)
	if len(q.TX) > 0 {
		tx.Raw = append(json.RawMessage(nil), q.TX...)
	}

	var approval *models.ApprovalPayload
	if approvalAddress := strings.TrimSpace(q.ApprovalAddress); approvalAddress != "" && !fromToken.IsNative() {
		calldata, err := transaction.ApproveCalldata(approvalAddress, q.AmountInBaseUnits)
		if err != nil {
			return models.SwapBuildResponse{}, warnings, fmt.Errorf("lifi: build approval: %w", err)
		}
		approvalTx := transaction.EVM(chainID, sender, fromToken.Address, calldata, "0x0", "", "", "", "")
		approval = &models.ApprovalPayload{
			Token:       fromToken.Address,
			Spender:     approvalAddress,
			Transaction: approvalTx,
		}
	}

	now := time.Now().UTC()
	expires := now.Add(60 * time.Second)
	if q.ExpiresAt != nil {
		expires = *q.ExpiresAt
	}

	var rawQuote quoteResponse
	if len(q.Raw) > 0 {
		_ = json.Unmarshal(q.Raw, &rawQuote)
	}
	bridge := firstNonEmpty(rawQuote.Tool, rawQuote.ToolDetails.Key)

	resp := models.SwapBuildResponse{
		Provider:     "lifi",
		ProviderType: "crosschain",
		QuoteID:      q.ID,
		Bridge:       bridge,
		FromChainID:  fromChain.ID,
		ToChainID:    toChain.ID,
		FromToken:    tokenRef(fromToken),
		ToToken:      tokenRef(toToken),
		Sender:       sender,
		Recipient:    recipient,
		AmountIn:     q.AmountIn,
		AmountOut:    q.AmountOut,
		AmountOutMin: q.AmountOutMin,
		Approval:     approval,
		Transaction:  tx,
		ExpiresAt:    &expires,
		Warnings:     append([]string(nil), q.Warnings...),
		Raw:          append(json.RawMessage(nil), q.Raw...),
	}
	return resp, warnings, nil
}

func (p *Provider) buildSolanaSwap(ctx context.Context, req models.SwapBuildRequest, fromChain, toChain chains.Chain, fromToken, toToken tokens.Token) (models.SwapBuildResponse, []string, error) {
	qreq := req.QuoteRequest
	sender := strings.TrimSpace(qreq.Sender)
	recipient := strings.TrimSpace(qreq.Recipient)
	if sender == "" || recipient == "" {
		return models.SwapBuildResponse{}, nil, fmt.Errorf("lifi: sender and recipient are required to build a swap")
	}
	quotes, warnings, err := p.GetQuotes(ctx, qreq, fromChain, toChain, fromToken, toToken)
	if err != nil {
		return models.SwapBuildResponse{}, warnings, err
	}
	if len(quotes) == 0 {
		return models.SwapBuildResponse{}, warnings, fmt.Errorf("lifi: no quote available")
	}
	q := quotes[0]
	if len(q.TX) == 0 {
		return models.SwapBuildResponse{}, warnings, fmt.Errorf("lifi: quote is missing transactionRequest")
	}
	var rawTx rawTransactionRequest
	if err := json.Unmarshal(q.TX, &rawTx); err != nil {
		return models.SwapBuildResponse{}, warnings, fmt.Errorf("lifi: invalid transactionRequest: %w", err)
	}
	data := transaction.RawString(rawTx.Data)
	if data == "" {
		return models.SwapBuildResponse{}, warnings, fmt.Errorf("lifi: transactionRequest missing data")
	}
	tx := models.TransactionPayload{
		Type:     "solana",
		ChainID:  fromChain.ID,
		From:     sender,
		Data:     data,
		Encoding: "base64",
	}
	tx.Raw = append(json.RawMessage(nil), q.TX...)

	now := time.Now().UTC()
	expires := now.Add(60 * time.Second)
	if q.ExpiresAt != nil {
		expires = *q.ExpiresAt
	}
	var rawQuote quoteResponse
	if len(q.Raw) > 0 {
		_ = json.Unmarshal(q.Raw, &rawQuote)
	}
	bridge := firstNonEmpty(rawQuote.Tool, rawQuote.ToolDetails.Key)
	resp := models.SwapBuildResponse{
		Provider:     "lifi",
		ProviderType: "crosschain",
		QuoteID:      q.ID,
		Bridge:       bridge,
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
		Warnings:     append([]string(nil), q.Warnings...),
		Raw:          append(json.RawMessage(nil), q.Raw...),
	}
	return resp, warnings, nil
}

func toQuote(out quoteResponse, raw []byte, req models.QuoteRequest, fromChain, toChain chains.Chain, fromToken, toToken tokens.Token, requestedBase string, warnings []string) (models.Quote, error) {
	amountInBase := firstNonEmpty(out.Estimate.FromAmount, out.Action.FromAmount, requestedBase)
	amountOutBase := strings.TrimSpace(out.Estimate.ToAmount)
	if amountOutBase == "" {
		return models.Quote{}, fmt.Errorf("lifi: response missing estimate.toAmount")
	}
	amountIn, err := pricing.BaseUnitsToDecimal(amountInBase, fromToken.Decimals)
	if err != nil {
		amountIn = strings.TrimSpace(req.Amount)
	}
	amountOut, err := pricing.BaseUnitsToDecimal(amountOutBase, toToken.Decimals)
	if err != nil {
		return models.Quote{}, fmt.Errorf("lifi: invalid estimate.toAmount %q: %w", amountOutBase, err)
	}

	gasValues := make([]string, 0, len(out.Estimate.GasCosts))
	for _, gc := range out.Estimate.GasCosts {
		if strings.TrimSpace(gc.AmountUSD) != "" {
			gasValues = append(gasValues, gc.AmountUSD)
		}
	}
	feeValues := make([]string, 0, len(out.Estimate.FeeCosts))
	for _, fc := range out.Estimate.FeeCosts {
		if strings.TrimSpace(fc.AmountUSD) != "" {
			feeValues = append(feeValues, fc.AmountUSD)
		}
	}
	gasUSD := sumDecimals(gasValues...)
	protocolUSD := sumDecimals(feeValues...)
	totalUSD := sumDecimals(gasUSD, protocolUSD)
	fees := models.FeeBreakdown{
		GasUSD:         gasUSD,
		ProtocolFeeUSD: protocolUSD,
		TotalUSD:       totalUSD,
	}
	if len(out.Estimate.GasCosts) > 0 {
		fees.GasRaw = strings.TrimSpace(out.Estimate.GasCosts[0].Estimate)
	}

	var tx json.RawMessage
	if len(out.TransactionRequest) > 0 && strings.TrimSpace(string(out.TransactionRequest)) != "null" {
		tx = append(json.RawMessage(nil), out.TransactionRequest...)
	}
	executable := len(tx) > 0
	risk := models.RiskAssessment{Level: "low"}
	if !executable {
		risk.Level = "medium"
		risk.Flags = []string{"missing_transaction_request"}
	}

	now := time.Now().UTC()
	expires := now.Add(60 * time.Second)
	id := strings.TrimSpace(out.ID)
	if id == "" {
		id = fmt.Sprintf("lifi-%d", now.UnixNano())
	} else {
		id = "lifi-" + id
	}

	amountOutMin := ""
	if rawMin := strings.TrimSpace(out.Estimate.ToAmountMin); rawMin != "" {
		if normalized, err := pricing.BaseUnitsToDecimal(rawMin, toToken.Decimals); err == nil {
			amountOutMin = normalized
		} else {
			amountOutMin = rawMin
		}
	}

	route := buildRoute(out, fromChain, toChain, fromToken, toToken, amountIn, amountOut)
	quoteWarnings := append([]string(nil), warnings...)
	if strings.TrimSpace(out.Estimate.ToAmountMin) == "" {
		quoteWarnings = append(quoteWarnings, "lifi: response missing estimate.toAmountMin")
	}

	q := models.Quote{
		ID:                 id,
		Provider:           "lifi",
		ProviderType:       "crosschain",
		Executable:         executable,
		Fixed:              false,
		FromChainID:        fromChain.ID,
		ToChainID:          toChain.ID,
		FromToken:          tokenRef(fromToken),
		ToToken:            tokenRef(toToken),
		AmountIn:           amountIn,
		AmountInBaseUnits:  amountInBase,
		AmountOut:          amountOut,
		AmountOutBaseUnits: amountOutBase,
		AmountInUSD:        strings.TrimSpace(out.Estimate.FromAmountUSD),
		AmountOutUSD:       strings.TrimSpace(out.Estimate.ToAmountUSD),
		AmountOutMin:       amountOutMin,
		NetAmountOutUSD:    strings.TrimSpace(out.Estimate.ToAmountUSD),
		Fees:               fees,
		ETA:                etaSeconds(out.Estimate.ExecutionDuration),
		Route:              route,
		ApprovalAddress:    strings.TrimSpace(out.Estimate.ApprovalAddress),
		TX:                 tx,
		Risk:               risk,
		Warnings:           quoteWarnings,
		ExpiresAt:          &expires,
		Raw:                append(json.RawMessage(nil), raw...),
	}
	return q, nil
}

func buildRoute(out quoteResponse, fromChain, toChain chains.Chain, fromToken, toToken tokens.Token, amountIn, amountOut string) []models.RouteStep {
	steps := make([]models.RouteStep, 0, len(out.IncludedSteps))
	for _, s := range out.IncludedSteps {
		fromCID := fromChain.ID
		if s.Action.FromChainID != 0 {
			fromCID = chainIDFromLifi(s.Action.FromChainID)
		}
		toCID := toChain.ID
		if s.Action.ToChainID != 0 {
			toCID = chainIDFromLifi(s.Action.ToChainID)
		}
		provider := firstNonEmpty(s.ToolDetails.Name, s.Tool, s.ToolDetails.Key)
		fromSym := firstNonEmpty(s.Action.FromToken.Symbol, fromToken.Symbol)
		toSym := firstNonEmpty(s.Action.ToToken.Symbol, toToken.Symbol)
		steps = append(steps, models.RouteStep{
			Type:        stepType(s.Type),
			Provider:    provider,
			FromChainID: fromCID,
			ToChainID:   toCID,
			FromToken:   fromSym,
			ToToken:     toSym,
			AmountIn:    normalizeStepAmount(s.Estimate.FromAmount, tokenDecimals(s.Action.FromToken, fromToken)),
			AmountOut:   normalizeStepAmount(s.Estimate.ToAmount, tokenDecimals(s.Action.ToToken, toToken)),
			ETA:         etaSeconds(s.Estimate.ExecutionDuration),
		})
	}
	if len(steps) == 0 {
		provider := firstNonEmpty(out.ToolDetails.Name, out.Tool, out.ToolDetails.Key, "lifi")
		steps = append(steps, models.RouteStep{
			Type:        "bridge",
			Provider:    provider,
			FromChainID: fromChain.ID,
			ToChainID:   toChain.ID,
			FromToken:   fromToken.Symbol,
			ToToken:     toToken.Symbol,
			AmountIn:    amountIn,
			AmountOut:   amountOut,
			ETA:         etaSeconds(out.Estimate.ExecutionDuration),
		})
	}
	return steps
}

func stepType(t string) string {
	switch strings.ToLower(strings.TrimSpace(t)) {
	case "cross":
		return "bridge"
	case "swap":
		return "swap"
	case "protocol":
		return "protocol"
	case "lifi":
		return "lifi"
	case "":
		return "unknown"
	default:
		return t
	}
}

func normalizeStepAmount(raw string, decimals int) string {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return ""
	}
	if s, err := pricing.BaseUnitsToDecimal(raw, decimals); err == nil {
		return s
	}
	return raw
}

func tokenDecimals(lt lifiToken, fallback tokens.Token) int {
	if strings.TrimSpace(lt.Symbol) != "" || strings.TrimSpace(lt.Address) != "" {
		return lt.Decimals
	}
	return fallback.Decimals
}

func etaSeconds(d float64) int {
	if d <= 0 || math.IsNaN(d) || math.IsInf(d, 0) {
		return 0
	}
	return int(math.Round(d))
}

func sumDecimals(values ...string) string {
	total := new(big.Rat)
	found := false
	for _, v := range values {
		v = strings.TrimSpace(v)
		if v == "" {
			continue
		}
		r, ok := new(big.Rat).SetString(v)
		if !ok {
			continue
		}
		total.Add(total, r)
		found = true
	}
	if !found {
		return ""
	}
	if total.Sign() == 0 {
		return "0"
	}
	s := total.FloatString(6)
	s = strings.TrimRight(strings.TrimRight(s, "0"), ".")
	if s == "" || s == "-" {
		return "0"
	}
	return s
}

func lifiChainID(c chains.Chain) (string, error) {
	switch c.ID {
	case "eip155:1":
		return "1", nil
	case "eip155:42161":
		return "42161", nil
	case "eip155:8453":
		return "8453", nil
	case "eip155:56":
		return "56", nil
	case "eip155:137":
		return "137", nil
	case "eip155:10":
		return "10", nil
	case "eip155:43114":
		return "43114", nil
	case "solana:5eykt4UsFv8P8NJdTREpY1vzqKqZKvdp":
		return "1151111081099710", nil
	case "bip122:000000000019d6689c085ae165831e93":
		return "20000000000001", nil
	case "tron:728126428":
		return "728126428", nil
	default:
		return "", models.NoRoute(fmt.Errorf("lifi: chain %s (%s) is not supported", c.Name, c.ID))
	}
}

// lifiNoRouteStatus reports LI.FI quote responses that mean the pair cannot be
// routed (no route, no route tx, insufficient sender activity) rather than an
// upstream outage or rate limit.
func lifiNoRouteStatus(status int) bool {
	switch status {
	case http.StatusBadRequest, http.StatusNotFound, http.StatusUnprocessableEntity, http.StatusFailedDependency:
		return true
	default:
		return false
	}
}

func chainIDFromLifi(id int64) string {
	switch id {
	case 1:
		return "eip155:1"
	case 42161:
		return "eip155:42161"
	case 8453:
		return "eip155:8453"
	case 56:
		return "eip155:56"
	case 137:
		return "eip155:137"
	case 10:
		return "eip155:10"
	case 43114:
		return "eip155:43114"
	case 1151111081099710:
		return "solana:5eykt4UsFv8P8NJdTREpY1vzqKqZKvdp"
	case 20000000000001:
		return "bip122:000000000019d6689c085ae165831e93"
	case 728126428:
		return "tron:728126428"
	default:
		return fmt.Sprintf("lifi:%d", id)
	}
}

func lifiTokenAddress(c chains.Chain, t tokens.Token) (string, error) {
	if t.IsNative() {
		switch c.Family {
		case chains.FamilyEVM:
			return evmNativeAddress, nil
		case chains.FamilySolana:
			return solNativeAddress, nil
		case chains.FamilyBitcoin:
			return btcNativeAddress, nil
		case chains.FamilyTron:
			return tronNativeAddress, nil
		default:
			return "", fmt.Errorf("lifi: unsupported chain family %s", c.Family)
		}
	}
	addr := strings.TrimSpace(t.Address)
	if addr == "" {
		return "", fmt.Errorf("lifi: token %s on %s has no address", t.Symbol, c.Name)
	}
	return addr, nil
}

func placeholderAddress(c chains.Chain) string {
	switch c.Family {
	case chains.FamilyEVM:
		return evmPlaceholder
	case chains.FamilySolana:
		return solPlaceholder
	case chains.FamilyBitcoin:
		return btcPlaceholder
	case chains.FamilyTron:
		return tronPlaceholder
	default:
		return ""
	}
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

func firstNonEmpty(values ...string) string {
	for _, v := range values {
		if s := strings.TrimSpace(v); s != "" {
			return s
		}
	}
	return ""
}

type lifiTxStatusInfo struct {
	TxHash       string    `json:"txHash"`
	TxLink       string    `json:"txLink"`
	Amount       string    `json:"amount"`
	Token        lifiToken `json:"token"`
	ChainID      int64     `json:"chainId"`
	Timestamp    int64     `json:"timestamp"`
	GasAmountUSD string    `json:"gasAmountUSD"`
	Value        string    `json:"value"`
}

type lifiStatusResponse struct {
	Sending          *lifiTxStatusInfo `json:"sending"`
	Receiving        *lifiTxStatusInfo `json:"receiving"`
	Status           string            `json:"status"`
	Substatus        string            `json:"substatus"`
	SubstatusMessage string            `json:"substatusMessage"`
	Tool             string            `json:"tool"`
	TransactionID    string            `json:"transactionId"`
	FromAddress      string            `json:"fromAddress"`
	ToAddress        string            `json:"toAddress"`
	LifiExplorerLink string            `json:"lifiExplorerLink"`
}

// GetStatus queries LI.FI for the status of a cross-chain transfer.
func (p *Provider) GetStatus(ctx context.Context, req models.SwapStatusRequest) (models.SwapStatusResponse, error) {
	txHash := strings.TrimSpace(req.TxHash)
	if txHash == "" {
		return models.SwapStatusResponse{}, fmt.Errorf("lifi: tx_hash is required for status")
	}
	params := url.Values{}
	params.Set("txHash", txHash)
	if bridge := strings.TrimSpace(req.Bridge); bridge != "" {
		params.Set("bridge", bridge)
	}
	if raw := strings.TrimSpace(req.FromChainID); raw != "" {
		params.Set("fromChain", lifiStatusChainParam(raw))
	}
	if raw := strings.TrimSpace(req.ToChainID); raw != "" {
		params.Set("toChain", lifiStatusChainParam(raw))
	}

	requestURL := p.baseURL + "/v1/status?" + params.Encode()
	httpReq, err := http.NewRequestWithContext(ctx, http.MethodGet, requestURL, nil)
	if err != nil {
		return models.SwapStatusResponse{}, err
	}
	httpReq.Header.Set("Accept", "application/json")
	httpReq.Header.Set("User-Agent", userAgent)
	if p.apiKey != "" {
		httpReq.Header.Set("x-lifi-api-key", p.apiKey)
	}

	resp, err := p.client.Do(httpReq)
	if err != nil {
		return models.SwapStatusResponse{}, err
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(io.LimitReader(resp.Body, 4<<20))
	if err != nil {
		return models.SwapStatusResponse{}, err
	}
	if resp.StatusCode == http.StatusNotFound {
		return models.SwapStatusResponse{
			Provider:    "lifi",
			TxHash:      txHash,
			Bridge:      strings.TrimSpace(req.Bridge),
			FromChainID: strings.TrimSpace(req.FromChainID),
			ToChainID:   strings.TrimSpace(req.ToChainID),
			Status:      models.SwapStatusNotFound,
			Substatus:   "NOT_FOUND",
			Raw:         append(json.RawMessage(nil), body...),
			UpdatedAt:   time.Now().UTC(),
		}, nil
	}
	if resp.StatusCode != http.StatusOK {
		var er errorResponse
		_ = json.Unmarshal(body, &er)
		msg := strings.TrimSpace(er.Message)
		if msg == "" {
			msg = strings.TrimSpace(string(body))
			if len(msg) > 200 {
				msg = msg[:200] + "..."
			}
		}
		if resp.StatusCode == http.StatusTooManyRequests {
			return models.SwapStatusResponse{}, models.RateLimited(fmt.Errorf("lifi: rate limited (status 429): %s", msg))
		}
		return models.SwapStatusResponse{}, fmt.Errorf("lifi status error status=%d code=%d message=%s", resp.StatusCode, er.Code, msg)
	}

	var out lifiStatusResponse
	if err := json.Unmarshal(body, &out); err != nil {
		return models.SwapStatusResponse{}, fmt.Errorf("lifi: invalid status JSON: %w", err)
	}
	status := normalizeLifiStatus(out.Status)
	result := models.SwapStatusResponse{
		Provider:         "lifi",
		TxHash:           txHash,
		Bridge:           strings.TrimSpace(req.Bridge),
		FromChainID:      strings.TrimSpace(req.FromChainID),
		ToChainID:        strings.TrimSpace(req.ToChainID),
		Status:           status,
		Substatus:        strings.TrimSpace(out.Substatus),
		SubstatusMessage: strings.TrimSpace(out.SubstatusMessage),
		Tool:             strings.TrimSpace(out.Tool),
		Sending:          lifiTxStatusToModel(out.Sending),
		Receiving:        lifiTxStatusToModel(out.Receiving),
		UpdatedAt:        time.Now().UTC(),
		Raw:              append(json.RawMessage(nil), body...),
	}
	if strings.EqualFold(out.Status, "INVALID") && result.Error == "" {
		result.Error = firstNonEmpty(out.SubstatusMessage, "LI.FI reported an invalid transfer")
	}
	if link := strings.TrimSpace(out.LifiExplorerLink); link != "" {
		result.ExplorerURLs = append(result.ExplorerURLs, models.ExplorerLink{
			URL:         link,
			Description: "LI.FI Explorer",
		})
	}
	if result.Receiving != nil {
		result.Output = &models.OutputStatus{
			Amount:          result.Receiving.Amount,
			AmountBaseUnits: result.Receiving.AmountBaseUnits,
			TokenAddress:    result.Receiving.TokenAddress,
			TokenSymbol:     result.Receiving.TokenSymbol,
			TokenDecimals:   result.Receiving.TokenDecimals,
			ChainID:         result.Receiving.ChainID,
		}
	}
	return result, nil
}

func lifiStatusChainParam(identifier string) string {
	if c, ok := chains.Resolve(identifier); ok {
		if id, err := lifiChainID(c); err == nil {
			return id
		}
	}
	return identifier
}

func normalizeLifiStatus(raw string) string {
	switch strings.ToUpper(strings.TrimSpace(raw)) {
	case "DONE":
		return models.SwapStatusDone
	case "PENDING":
		return models.SwapStatusPending
	case "FAILED", "INVALID":
		return models.SwapStatusFailed
	case "NOT_FOUND":
		return models.SwapStatusNotFound
	default:
		return models.SwapStatusUnknown
	}
}

func lifiTxStatusToModel(tx *lifiTxStatusInfo) *models.TransactionStatus {
	if tx == nil {
		return nil
	}
	amountBase := strings.TrimSpace(tx.Amount)
	out := &models.TransactionStatus{
		TxHash:          strings.TrimSpace(tx.TxHash),
		TxLink:          strings.TrimSpace(tx.TxLink),
		Amount:          "",
		AmountBaseUnits: amountBase,
		TokenAddress:    strings.TrimSpace(tx.Token.Address),
		TokenSymbol:     strings.TrimSpace(tx.Token.Symbol),
		TokenDecimals:   tx.Token.Decimals,
		Timestamp:       tx.Timestamp,
	}
	if tx.ChainID != 0 {
		out.ChainID = chainIDFromLifi(tx.ChainID)
	}
	if amountBase != "" && tx.Token.Decimals >= 0 {
		if normalized, err := pricing.BaseUnitsToDecimal(amountBase, tx.Token.Decimals); err == nil {
			out.Amount = normalized
		}
	}
	return out
}
