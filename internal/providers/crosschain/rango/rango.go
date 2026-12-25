// Package rango implements the Rango Exchange Basic API quote provider.
package rango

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
	defaultBaseURL = "https://api.rango.exchange"
	defaultTimeout = 20 * time.Second
	userAgent      = "Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) swap-backend/1.0"

	maxSlippagePercent = 30.0
	minSlippagePercent = 0.01
	defaultSlippage    = 0.5
	maxReferrerPercent = 3.0
)

// Config configures the Rango provider.
type Config struct {
	BaseURL            string
	APIKey             string
	ReferrerCode       string
	ReferrerAddress    string
	ReferrerFeePercent float64
	Timeout            time.Duration
}

// ConfigFromEnv loads Rango configuration from SWAP_RANGO_* environment variables.
func ConfigFromEnv() Config {
	cfg := Config{
		BaseURL:         strings.TrimSpace(os.Getenv("SWAP_RANGO_BASE_URL")),
		APIKey:          strings.TrimSpace(os.Getenv("SWAP_RANGO_API_KEY")),
		ReferrerCode:    strings.TrimSpace(os.Getenv("SWAP_RANGO_REFERRER_CODE")),
		ReferrerAddress: strings.TrimSpace(os.Getenv("SWAP_RANGO_REFERRER_ADDRESS")),
	}
	if raw := strings.TrimSpace(os.Getenv("SWAP_RANGO_REFERRER_FEE_PERCENT")); raw != "" {
		if v, err := strconv.ParseFloat(raw, 64); err == nil && v >= 0 && v <= maxReferrerPercent {
			cfg.ReferrerFeePercent = v
		}
	}
	if raw := strings.TrimSpace(os.Getenv("SWAP_RANGO_TIMEOUT_MS")); raw != "" {
		if ms, err := strconv.Atoi(raw); err == nil && ms > 0 {
			cfg.Timeout = time.Duration(ms) * time.Millisecond
		}
	}
	return cfg
}

// Provider implements aggregator.CrossChainProvider for Rango.
type Provider struct {
	baseURL            string
	apiKey             string
	referrerCode       string
	referrerAddress    string
	referrerFeePercent float64
	client             *http.Client
}

// New returns a configured Rango provider.
func New(cfg Config) *Provider {
	baseURL := strings.TrimRight(strings.TrimSpace(cfg.BaseURL), "/")
	if baseURL == "" {
		baseURL = defaultBaseURL
	}
	timeout := cfg.Timeout
	if timeout <= 0 {
		timeout = defaultTimeout
	}
	fee := cfg.ReferrerFeePercent
	if fee < 0 || fee > maxReferrerPercent {
		fee = 0
	}
	return &Provider{
		baseURL:            baseURL,
		apiKey:             strings.TrimSpace(cfg.APIKey),
		referrerCode:       strings.TrimSpace(cfg.ReferrerCode),
		referrerAddress:    strings.TrimSpace(cfg.ReferrerAddress),
		referrerFeePercent: fee,
		client:             &http.Client{Timeout: timeout},
	}
}

// Name returns the provider identifier.
func (p *Provider) Name() string { return "rango" }

type flexFloat float64

func (f *flexFloat) UnmarshalJSON(b []byte) error {
	s := strings.TrimSpace(string(b))
	if s == "" || s == "null" || s == `""` {
		*f = 0
		return nil
	}
	if strings.HasPrefix(s, `"`) {
		var str string
		if err := json.Unmarshal(b, &str); err != nil {
			return err
		}
		s = strings.TrimSpace(str)
	}
	if s == "" {
		*f = 0
		return nil
	}
	v, err := strconv.ParseFloat(s, 64)
	if err != nil {
		return fmt.Errorf("invalid number %q: %w", s, err)
	}
	*f = flexFloat(v)
	return nil
}

func (f flexFloat) Float64() float64 { return float64(f) }

type flexInt int

func (i *flexInt) UnmarshalJSON(b []byte) error {
	s := strings.TrimSpace(string(b))
	if s == "" || s == "null" || s == `""` {
		*i = 0
		return nil
	}
	if strings.HasPrefix(s, `"`) {
		var str string
		if err := json.Unmarshal(b, &str); err != nil {
			return err
		}
		s = strings.TrimSpace(str)
	}
	v, err := strconv.ParseFloat(s, 64)
	if err != nil {
		return fmt.Errorf("invalid integer %q: %w", s, err)
	}
	*i = flexInt(math.Round(v))
	return nil
}

type rangoToken struct {
	Address    string    `json:"address"`
	Blockchain string    `json:"blockchain"`
	Symbol     string    `json:"symbol"`
	Name       string    `json:"name"`
	Decimals   int       `json:"decimals"`
	USDPrice   flexFloat `json:"usdPrice"`
}

type rangoSwapFee struct {
	Name        string     `json:"name"`
	Amount      string     `json:"amount"`
	ExpenseType string     `json:"expenseType"`
	Token       rangoToken `json:"token"`
}

type rangoSwapper struct {
	ID           string   `json:"id"`
	Title        string   `json:"title"`
	SwapperGroup string   `json:"swapperGroup"`
	Types        []string `json:"types"`
}

type rangoPathStep struct {
	EstimatedTimeInSeconds flexInt      `json:"estimatedTimeInSeconds"`
	ExpectedOutput         string       `json:"expectedOutput"`
	InputAmount            string       `json:"inputAmount"`
	From                   rangoToken   `json:"from"`
	To                     rangoToken   `json:"to"`
	Swapper                rangoSwapper `json:"swapper"`
	SwapperType            string       `json:"swapperType"`
}

type rangoAmountRestriction struct {
	Type string `json:"type"`
	Min  string `json:"min"`
	Max  string `json:"max"`
}

type rangoRoute struct {
	AmountRestriction      rangoAmountRestriction `json:"amountRestriction"`
	EstimatedTimeInSeconds flexInt                `json:"estimatedTimeInSeconds"`
	Fee                    []rangoSwapFee         `json:"fee"`
	FeeUsd                 flexFloat              `json:"feeUsd"`
	From                   rangoToken             `json:"from"`
	OutputAmount           string                 `json:"outputAmount"`
	OutputAmountMin        string                 `json:"outputAmountMin"`
	OutputAmountUsd        flexFloat              `json:"outputAmountUsd"`
	Path                   []rangoPathStep        `json:"path"`
	PriceImpactUsd         flexFloat              `json:"priceImpactUsd"`
	PriceImpactUsdPercent  flexFloat              `json:"priceImpactUsdPercent"`
	Swapper                rangoSwapper           `json:"swapper"`
	To                     rangoToken             `json:"to"`
}

type rangoQuoteResponse struct {
	RequestID  string          `json:"requestId"`
	ResultType string          `json:"resultType"`
	Route      *rangoRoute     `json:"route"`
	Tx         json.RawMessage `json:"tx"`
	Error      string          `json:"error"`
	ErrorCode  int             `json:"errorCode"`
	TraceID    int64           `json:"traceId"`
}

// GetQuotes requests a quote from Rango Basic API.
func (p *Provider) GetQuotes(ctx context.Context, req models.QuoteRequest, fromChain chains.Chain, toChain chains.Chain, fromToken tokens.Token, toToken tokens.Token) ([]models.Quote, []string, error) {
	if p.apiKey == "" {
		return nil, nil, fmt.Errorf("rango: API key required (set SWAP_RANGO_API_KEY)")
	}
	fromAsset, err := rangoAsset(fromChain, fromToken)
	if err != nil {
		return nil, nil, err
	}
	toAsset, err := rangoAsset(toChain, toToken)
	if err != nil {
		return nil, nil, err
	}
	amountBase, err := pricing.DecimalToBaseUnits(req.Amount, fromToken.Decimals)
	if err != nil {
		return nil, nil, fmt.Errorf("rango: invalid amount: %w", err)
	}
	if amountBase == "0" {
		return nil, nil, fmt.Errorf("rango: amount must be positive")
	}

	var warnings []string
	slippage := req.Slippage
	if slippage <= 0 {
		slippage = defaultSlippage
	}
	if slippage < minSlippagePercent {
		slippage = minSlippagePercent
	}
	if slippage > maxSlippagePercent {
		slippage = maxSlippagePercent
		warnings = append(warnings, fmt.Sprintf("rango: slippage clamped to %.2f%%", maxSlippagePercent))
	}

	feePercent := req.IntegratorFee
	if feePercent <= 0 {
		feePercent = p.referrerFeePercent
	}
	if feePercent > maxReferrerPercent {
		feePercent = maxReferrerPercent
		warnings = append(warnings, fmt.Sprintf("rango: referrer fee clamped to %.2f%%", maxReferrerPercent))
	}

	params := url.Values{}
	params.Set("from", fromAsset)
	params.Set("to", toAsset)
	params.Set("amount", amountBase)
	params.Set("slippage", strconv.FormatFloat(slippage, 'f', -1, 64))
	params.Set("apiKey", p.apiKey)
	if feePercent > 0 {
		params.Set("referrerFee", strconv.FormatFloat(feePercent, 'f', -1, 64))
	}
	if p.referrerCode != "" {
		params.Set("referrerCode", p.referrerCode)
	}

	requestURL := p.baseURL + "/basic/quote?" + params.Encode()
	httpReq, err := http.NewRequestWithContext(ctx, http.MethodGet, requestURL, nil)
	if err != nil {
		return nil, nil, err
	}
	httpReq.Header.Set("Accept", "application/json")
	httpReq.Header.Set("User-Agent", userAgent)

	resp, err := p.client.Do(httpReq)
	if err != nil {
		return nil, warnings, err
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(io.LimitReader(resp.Body, 4<<20))
	if err != nil {
		return nil, warnings, err
	}

	if resp.StatusCode != http.StatusOK {
		var er rangoQuoteResponse
		_ = json.Unmarshal(body, &er)
		msg := strings.TrimSpace(er.Error)
		if msg == "" {
			msg = strings.TrimSpace(string(body))
			if len(msg) > 200 {
				msg = msg[:200] + "..."
			}
		}
		if resp.StatusCode == http.StatusTooManyRequests {
			return nil, warnings, models.RateLimited(fmt.Errorf("rango: rate limited (status 429): %s", msg))
		}
		err := fmt.Errorf("rango quote error status=%d code=%d message=%s", resp.StatusCode, er.ErrorCode, msg)
		if rangoNoRouteStatus(resp.StatusCode) {
			return nil, warnings, models.NoRoute(err)
		}
		return nil, warnings, err
	}

	var out rangoQuoteResponse
	if err := json.Unmarshal(body, &out); err != nil {
		return nil, warnings, fmt.Errorf("rango: invalid JSON response: %w", err)
	}
	if msg := strings.TrimSpace(out.Error); msg != "" {
		return nil, warnings, fmt.Errorf("rango quote error code=%d message=%s", out.ErrorCode, msg)
	}

	resultType := strings.ToUpper(strings.TrimSpace(out.ResultType))
	switch resultType {
	case "NO_ROUTE":
		return nil, warnings, models.NoRoute(fmt.Errorf("rango: no route found (resultType=%s)", resultType))
	case "INPUT_LIMIT_ISSUE":
		details := ""
		if out.Route != nil {
			r := out.Route.AmountRestriction
			if r.Min != "" || r.Max != "" {
				details = fmt.Sprintf(" (min=%s max=%s)", r.Min, r.Max)
			}
		}
		return nil, warnings, models.NoRoute(fmt.Errorf("rango: input amount outside route limits%s", details))
	case "HIGH_IMPACT":
		warnings = append(warnings, "rango: route flagged HIGH_IMPACT")
	case "OK", "":
		// continue
	default:
		warnings = append(warnings, fmt.Sprintf("rango: resultType=%s", resultType))
	}

	if out.Route == nil {
		return nil, warnings, fmt.Errorf("rango: response missing route")
	}
	quote, err := toQuote(out, body, fromChain, toChain, fromToken, toToken, amountBase, resultType, warnings)
	if err != nil {
		return nil, warnings, err
	}
	return []models.Quote{quote}, warnings, nil
}

type rangoSwapTx struct {
	Type       string `json:"type"`
	BlockChain struct {
		ChainID string `json:"chainId"`
	} `json:"blockChain"`
	From                 string          `json:"from"`
	TxTo                 string          `json:"txTo"`
	ApproveTo            string          `json:"approveTo"`
	ApproveData          string          `json:"approveData"`
	TxData               string          `json:"txData"`
	Value                string          `json:"value"`
	GasLimit             string          `json:"gasLimit"`
	GasPrice             string          `json:"gasPrice"`
	MaxFeePerGas         json.RawMessage `json:"maxFeePerGas"`
	MaxPriorityFeePerGas json.RawMessage `json:"maxPriorityFeePerGas"`
}

// BuildSwap calls Rango Basic /basic/swap with real wallet addresses and
// returns the unsigned EVM transaction plus optional approval transaction.
func (p *Provider) BuildSwap(ctx context.Context, req models.SwapBuildRequest, fromChain, toChain chains.Chain, fromToken, toToken tokens.Token) (models.SwapBuildResponse, []string, error) {
	if p.apiKey == "" {
		return models.SwapBuildResponse{}, nil, fmt.Errorf("rango: API key required (set SWAP_RANGO_API_KEY)")
	}
	if fromChain.Family != chains.FamilyEVM {
		return models.SwapBuildResponse{}, nil, fmt.Errorf("rango: wallet transaction building currently supports EVM source chains only")
	}
	qreq := req.QuoteRequest
	sender := strings.TrimSpace(qreq.Sender)
	recipient := strings.TrimSpace(qreq.Recipient)
	if sender == "" || recipient == "" {
		return models.SwapBuildResponse{}, nil, fmt.Errorf("rango: sender and recipient are required to build a swap")
	}
	fromAsset, err := rangoAsset(fromChain, fromToken)
	if err != nil {
		return models.SwapBuildResponse{}, nil, err
	}
	toAsset, err := rangoAsset(toChain, toToken)
	if err != nil {
		return models.SwapBuildResponse{}, nil, err
	}
	amountBase, err := pricing.DecimalToBaseUnits(qreq.Amount, fromToken.Decimals)
	if err != nil {
		return models.SwapBuildResponse{}, nil, fmt.Errorf("rango: invalid amount: %w", err)
	}
	if amountBase == "0" {
		return models.SwapBuildResponse{}, nil, fmt.Errorf("rango: amount must be positive")
	}

	var warnings []string
	slippage := qreq.Slippage
	if slippage <= 0 {
		slippage = defaultSlippage
	}
	if slippage < minSlippagePercent {
		slippage = minSlippagePercent
	}
	if slippage > maxSlippagePercent {
		slippage = maxSlippagePercent
		warnings = append(warnings, fmt.Sprintf("rango: slippage clamped to %.2f%%", maxSlippagePercent))
	}
	feePercent := qreq.IntegratorFee
	if feePercent <= 0 {
		feePercent = p.referrerFeePercent
	}
	if feePercent > maxReferrerPercent {
		feePercent = maxReferrerPercent
		warnings = append(warnings, fmt.Sprintf("rango: referrer fee clamped to %.2f%%", maxReferrerPercent))
	}

	params := url.Values{}
	params.Set("from", fromAsset)
	params.Set("to", toAsset)
	params.Set("amount", amountBase)
	params.Set("slippage", strconv.FormatFloat(slippage, 'f', -1, 64))
	params.Set("fromAddress", sender)
	params.Set("toAddress", recipient)
	params.Set("disableEstimate", "true")
	params.Set("apiKey", p.apiKey)
	if feePercent > 0 {
		params.Set("referrerFee", strconv.FormatFloat(feePercent, 'f', -1, 64))
		if p.referrerAddress != "" {
			params.Set("referrerAddress", p.referrerAddress)
		} else {
			warnings = append(warnings, "rango: referrerAddress not configured; referrer fee may not be applied")
		}
	}
	if p.referrerCode != "" {
		params.Set("referrerCode", p.referrerCode)
	}

	requestURL := p.baseURL + "/basic/swap?" + params.Encode()
	httpReq, err := http.NewRequestWithContext(ctx, http.MethodGet, requestURL, nil)
	if err != nil {
		return models.SwapBuildResponse{}, nil, err
	}
	httpReq.Header.Set("Accept", "application/json")
	httpReq.Header.Set("User-Agent", userAgent)

	resp, err := p.client.Do(httpReq)
	if err != nil {
		return models.SwapBuildResponse{}, warnings, err
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(io.LimitReader(resp.Body, 4<<20))
	if err != nil {
		return models.SwapBuildResponse{}, warnings, err
	}
	if resp.StatusCode != http.StatusOK {
		var er rangoQuoteResponse
		_ = json.Unmarshal(body, &er)
		msg := strings.TrimSpace(er.Error)
		if msg == "" {
			msg = strings.TrimSpace(string(body))
			if len(msg) > 200 {
				msg = msg[:200] + "..."
			}
		}
		if resp.StatusCode == http.StatusTooManyRequests {
			return models.SwapBuildResponse{}, warnings, models.RateLimited(fmt.Errorf("rango: rate limited (status 429): %s", msg))
		}
		return models.SwapBuildResponse{}, warnings, fmt.Errorf("rango swap error status=%d code=%d message=%s", resp.StatusCode, er.ErrorCode, msg)
	}

	var out rangoQuoteResponse
	if err := json.Unmarshal(body, &out); err != nil {
		return models.SwapBuildResponse{}, warnings, fmt.Errorf("rango: invalid JSON response: %w", err)
	}
	if msg := strings.TrimSpace(out.Error); msg != "" {
		return models.SwapBuildResponse{}, warnings, fmt.Errorf("rango swap error code=%d message=%s", out.ErrorCode, msg)
	}
	resultType := strings.ToUpper(strings.TrimSpace(out.ResultType))
	switch resultType {
	case "NO_ROUTE":
		return models.SwapBuildResponse{}, warnings, fmt.Errorf("rango: no route found (resultType=%s)", resultType)
	case "INPUT_LIMIT_ISSUE":
		return models.SwapBuildResponse{}, warnings, fmt.Errorf("rango: input amount outside route limits")
	case "HIGH_IMPACT":
		warnings = append(warnings, "rango: route flagged HIGH_IMPACT")
	case "OK", "":
	default:
		warnings = append(warnings, fmt.Sprintf("rango: resultType=%s", resultType))
	}
	if out.Route == nil {
		return models.SwapBuildResponse{}, warnings, fmt.Errorf("rango: response missing route")
	}
	txRaw := strings.TrimSpace(string(out.Tx))
	if txRaw == "" || txRaw == "null" {
		return models.SwapBuildResponse{}, warnings, fmt.Errorf("rango: response missing tx")
	}
	var rtx rangoSwapTx
	if err := json.Unmarshal(out.Tx, &rtx); err != nil {
		return models.SwapBuildResponse{}, warnings, fmt.Errorf("rango: invalid tx payload: %w", err)
	}
	if rtx.Type != "" && !strings.EqualFold(rtx.Type, "EVM") {
		return models.SwapBuildResponse{}, warnings, fmt.Errorf("rango: transaction type %q is not supported for wallet execution yet", rtx.Type)
	}
	chainID := strings.TrimSpace(rtx.BlockChain.ChainID)
	if chainID == "" {
		chainID = fromChain.EVMChainID
	}
	if chainID != fromChain.EVMChainID {
		return models.SwapBuildResponse{}, warnings, fmt.Errorf("rango: transaction chainId %s does not match source chain %s", chainID, fromChain.EVMChainID)
	}
	txTo := strings.TrimSpace(rtx.TxTo)
	if txTo == "" {
		return models.SwapBuildResponse{}, warnings, fmt.Errorf("rango: tx missing txTo")
	}

	txPayload := transaction.EVM(
		chainID,
		sender,
		txTo,
		rtx.TxData,
		rtx.Value,
		rtx.GasLimit,
		rtx.GasPrice,
		transaction.RawString(rtx.MaxFeePerGas),
		transaction.RawString(rtx.MaxPriorityFeePerGas),
	)
	txPayload.Raw = append(json.RawMessage(nil), out.Tx...)

	var approval *models.ApprovalPayload
	if approveTo := strings.TrimSpace(rtx.ApproveTo); approveTo != "" && strings.TrimSpace(rtx.ApproveData) != "" {
		approvalTx := transaction.EVM(chainID, sender, approveTo, rtx.ApproveData, "0x0", "", "", "", "")
		approval = &models.ApprovalPayload{
			Token:       fromToken.Address,
			Transaction: approvalTx,
		}
	}

	amountOutBase := strings.TrimSpace(out.Route.OutputAmount)
	if amountOutBase == "" {
		return models.SwapBuildResponse{}, warnings, fmt.Errorf("rango: response missing route.outputAmount")
	}
	amountIn, err := pricing.BaseUnitsToDecimal(amountBase, fromToken.Decimals)
	if err != nil {
		amountIn = ""
	}
	amountOut, err := pricing.BaseUnitsToDecimal(amountOutBase, toToken.Decimals)
	if err != nil {
		return models.SwapBuildResponse{}, warnings, fmt.Errorf("rango: invalid route.outputAmount %q: %w", amountOutBase, err)
	}
	amountOutMin := ""
	if rawMin := strings.TrimSpace(out.Route.OutputAmountMin); rawMin != "" {
		if normalized, err := pricing.BaseUnitsToDecimal(rawMin, toToken.Decimals); err == nil {
			amountOutMin = normalized
		} else {
			amountOutMin = rawMin
		}
	}

	now := time.Now().UTC()
	expires := now.Add(5 * time.Minute)
	id := strings.TrimSpace(out.RequestID)
	if id == "" {
		id = fmt.Sprintf("rango-%d", now.UnixNano())
	} else {
		id = "rango-" + id
	}

	build := models.SwapBuildResponse{
		Provider:          "rango",
		ProviderType:      "crosschain",
		QuoteID:           id,
		ProviderRequestID: strings.TrimSpace(out.RequestID),
		FromChainID:       fromChain.ID,
		ToChainID:         toChain.ID,
		FromToken:         tokenRef(fromToken),
		ToToken:           tokenRef(toToken),
		Sender:            sender,
		Recipient:         recipient,
		AmountIn:          amountIn,
		AmountOut:         amountOut,
		AmountOutMin:      amountOutMin,
		Approval:          approval,
		Transaction:       txPayload,
		ExpiresAt:         &expires,
		Warnings:          warnings,
		Raw:               append(json.RawMessage(nil), body...),
	}
	return build, warnings, nil
}

func toQuote(out rangoQuoteResponse, raw []byte, fromChain, toChain chains.Chain, fromToken, toToken tokens.Token, amountInBase, resultType string, warnings []string) (models.Quote, error) {
	route := out.Route
	if route == nil {
		return models.Quote{}, fmt.Errorf("rango: response missing route")
	}
	amountOutBase := strings.TrimSpace(route.OutputAmount)
	if amountOutBase == "" {
		return models.Quote{}, fmt.Errorf("rango: response missing route.outputAmount")
	}
	amountIn, err := pricing.BaseUnitsToDecimal(amountInBase, fromToken.Decimals)
	if err != nil {
		amountIn = ""
	}
	amountOut, err := pricing.BaseUnitsToDecimal(amountOutBase, toToken.Decimals)
	if err != nil {
		return models.Quote{}, fmt.Errorf("rango: invalid route.outputAmount %q: %w", amountOutBase, err)
	}
	amountOutMin := ""
	if rawMin := strings.TrimSpace(route.OutputAmountMin); rawMin != "" {
		if normalized, err := pricing.BaseUnitsToDecimal(rawMin, toToken.Decimals); err == nil {
			amountOutMin = normalized
		} else {
			amountOutMin = rawMin
		}
	}

	fees := models.FeeBreakdown{}
	if route.FeeUsd > 0 {
		fees.ProtocolFeeUSD = formatFloat(route.FeeUsd.Float64())
		fees.TotalUSD = fees.ProtocolFeeUSD
	}
	for _, fee := range route.Fee {
		if strings.Contains(strings.ToLower(fee.Name), "network") && strings.TrimSpace(fee.Amount) != "" {
			fees.GasRaw = strings.TrimSpace(fee.Amount)
			break
		}
	}

	risk := models.RiskAssessment{Level: "low"}
	if resultType == "HIGH_IMPACT" {
		risk.Level = "medium"
		risk.Flags = append(risk.Flags, "high_price_impact")
	}
	if route.PriceImpactUsdPercent != 0 {
		abs := math.Abs(route.PriceImpactUsdPercent.Float64())
		if abs >= 5 {
			risk.Level = "medium"
			risk.Flags = appendUnique(risk.Flags, "high_price_impact")
		}
	}

	quoteWarnings := append([]string(nil), warnings...)
	priceImpact := ""
	if route.PriceImpactUsdPercent != 0 {
		priceImpact = formatFloat(route.PriceImpactUsdPercent.Float64()) + "%"
	}

	now := time.Now().UTC()
	expires := now.Add(5 * time.Minute)
	id := strings.TrimSpace(out.RequestID)
	if id == "" {
		id = fmt.Sprintf("rango-%d", now.UnixNano())
	} else {
		id = "rango-" + id
	}

	routeSteps := buildRoute(route, fromChain, toChain, fromToken, toToken, amountIn, amountOut)

	q := models.Quote{
		ID:                 id,
		Provider:           "rango",
		ProviderType:       "crosschain",
		Executable:         true,
		Fixed:              false,
		FromChainID:        fromChain.ID,
		ToChainID:          toChain.ID,
		FromToken:          tokenRef(fromToken),
		ToToken:            tokenRef(toToken),
		AmountIn:           amountIn,
		AmountInBaseUnits:  amountInBase,
		AmountOut:          amountOut,
		AmountOutBaseUnits: amountOutBase,
		AmountInUSD:        multiplyByPrice(amountIn, route.From.USDPrice.Float64()),
		AmountOutUSD:       formatFloat(route.OutputAmountUsd.Float64()),
		AmountOutMin:       amountOutMin,
		NetAmountOutUSD:    formatFloat(route.OutputAmountUsd.Float64()),
		Fees:               fees,
		ETA:                etaSeconds(int(route.EstimatedTimeInSeconds)),
		PriceImpact:        priceImpact,
		Route:              routeSteps,
		Risk:               risk,
		Warnings:           quoteWarnings,
		ExpiresAt:          &expires,
		Raw:                append(json.RawMessage(nil), raw...),
	}
	return q, nil
}

func buildRoute(route *rangoRoute, fromChain, toChain chains.Chain, fromToken, toToken tokens.Token, amountIn, amountOut string) []models.RouteStep {
	steps := make([]models.RouteStep, 0, len(route.Path))
	for _, step := range route.Path {
		fromCID := fromChain.ID
		if step.From.Blockchain != "" {
			fromCID = chainIDFromRango(step.From.Blockchain)
		}
		toCID := toChain.ID
		if step.To.Blockchain != "" {
			toCID = chainIDFromRango(step.To.Blockchain)
		}
		provider := firstNonEmpty(step.Swapper.Title, step.Swapper.ID)
		fromSym := firstNonEmpty(step.From.Symbol, fromToken.Symbol)
		toSym := firstNonEmpty(step.To.Symbol, toToken.Symbol)
		steps = append(steps, models.RouteStep{
			Type:        rangoStepType(step.SwapperType),
			Provider:    provider,
			FromChainID: fromCID,
			ToChainID:   toCID,
			FromToken:   fromSym,
			ToToken:     toSym,
			AmountIn:    normalizeStepAmount(step.InputAmount, tokenDecimals(step.From, fromToken)),
			AmountOut:   normalizeStepAmount(step.ExpectedOutput, tokenDecimals(step.To, toToken)),
			ETA:         etaSeconds(int(step.EstimatedTimeInSeconds)),
		})
	}
	if len(steps) == 0 {
		provider := firstNonEmpty(route.Swapper.Title, route.Swapper.ID, "rango")
		steps = append(steps, models.RouteStep{
			Type:        "bridge",
			Provider:    provider,
			FromChainID: fromChain.ID,
			ToChainID:   toChain.ID,
			FromToken:   fromToken.Symbol,
			ToToken:     toToken.Symbol,
			AmountIn:    amountIn,
			AmountOut:   amountOut,
			ETA:         etaSeconds(int(route.EstimatedTimeInSeconds)),
		})
	}
	return steps
}

func rangoStepType(t string) string {
	switch strings.ToUpper(strings.TrimSpace(t)) {
	case "BRIDGE":
		return "bridge"
	case "DEX", "AGGREGATOR":
		return "swap"
	case "OFF_CHAIN":
		return "off_chain"
	case "":
		return "unknown"
	default:
		return strings.ToLower(t)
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

func tokenDecimals(rt rangoToken, fallback tokens.Token) int {
	if strings.TrimSpace(rt.Symbol) != "" || strings.TrimSpace(rt.Blockchain) != "" {
		return rt.Decimals
	}
	return fallback.Decimals
}

func etaSeconds(seconds int) int {
	if seconds <= 0 {
		return 0
	}
	return seconds
}

func formatFloat(v float64) string {
	if math.IsNaN(v) || math.IsInf(v, 0) {
		return ""
	}
	return strconv.FormatFloat(v, 'f', -1, 64)
}

func multiplyByPrice(amount string, price float64) string {
	if strings.TrimSpace(amount) == "" || price <= 0 || math.IsNaN(price) || math.IsInf(price, 0) {
		return ""
	}
	amountRat, ok := new(big.Rat).SetString(strings.TrimSpace(amount))
	if !ok {
		return ""
	}
	priceRat, ok := new(big.Rat).SetString(strconv.FormatFloat(price, 'f', -1, 64))
	if !ok {
		return ""
	}
	out := new(big.Rat).Mul(amountRat, priceRat)
	return out.FloatString(2)
}

func appendUnique(values []string, v string) []string {
	for _, existing := range values {
		if existing == v {
			return values
		}
	}
	return append(values, v)
}

func rangoBlockchain(c chains.Chain) (string, error) {
	switch c.ID {
	case "eip155:1":
		return "ETH", nil
	case "eip155:42161":
		return "ARBITRUM", nil
	case "eip155:8453":
		return "BASE", nil
	case "eip155:56":
		return "BSC", nil
	case "eip155:137":
		return "POLYGON", nil
	case "eip155:10":
		return "OPTIMISM", nil
	case "eip155:43114":
		return "AVAX_CCHAIN", nil
	case "solana:5eykt4UsFv8P8NJdTREpY1vzqKqZKvdp":
		return "SOLANA", nil
	case "bip122:000000000019d6689c085ae165831e93":
		return "BTC", nil
	case "tron:728126428":
		return "TRON", nil
	default:
		return "", fmt.Errorf("rango: chain %s (%s) is not supported", c.Name, c.ID)
	}
}

func chainIDFromRango(blockchain string) string {
	switch strings.ToUpper(strings.TrimSpace(blockchain)) {
	case "ETH":
		return "eip155:1"
	case "ARBITRUM":
		return "eip155:42161"
	case "BASE":
		return "eip155:8453"
	case "BSC":
		return "eip155:56"
	case "POLYGON":
		return "eip155:137"
	case "OPTIMISM":
		return "eip155:10"
	case "AVAX_CCHAIN":
		return "eip155:43114"
	case "SOLANA":
		return "solana:5eykt4UsFv8P8NJdTREpY1vzqKqZKvdp"
	case "BTC":
		return "bip122:000000000019d6689c085ae165831e93"
	case "TRON":
		return "tron:728126428"
	default:
		return "rango:" + strings.ToLower(strings.TrimSpace(blockchain))
	}
}

func rangoAsset(c chains.Chain, t tokens.Token) (string, error) {
	chainCode, err := rangoBlockchain(c)
	if err != nil {
		return "", err
	}
	if t.IsNative() {
		return chainCode, nil
	}
	addr := strings.TrimSpace(t.Address)
	if addr == "" {
		return "", fmt.Errorf("rango: token %s on %s has no address", t.Symbol, c.Name)
	}
	if strings.HasPrefix(addr, "0x") || strings.HasPrefix(addr, "0X") {
		addr = strings.ToLower(addr)
	}
	return chainCode + "--" + addr, nil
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

type rangoStatusExplorer struct {
	URL         string `json:"url"`
	Description string `json:"description"`
}

type rangoStatusOutput struct {
	Amount        string     `json:"amount"`
	ReceivedToken rangoToken `json:"receivedToken"`
	Type          string     `json:"type"`
}

type rangoBridgeData struct {
	SrcChainID        flexInt `json:"srcChainId"`
	DestChainID       flexInt `json:"destChainId"`
	SrcToken          string  `json:"srcToken"`
	DestToken         string  `json:"destToken"`
	SrcTokenAmt       string  `json:"srcTokenAmt"`
	DestTokenAmt      string  `json:"destTokenAmt"`
	SrcTokenDecimals  flexInt `json:"srcTokenDecimals"`
	DestTokenDecimals flexInt `json:"destTokenDecimals"`
	SrcTxHash         string  `json:"srcTxHash"`
	DestTxHash        string  `json:"destTxHash"`
}

type rangoStatusResponse struct {
	Status       string                `json:"status"`
	Error        string                `json:"error"`
	ExplorerURL  []rangoStatusExplorer `json:"explorerUrl"`
	DiagnosisURL string                `json:"diagnosisUrl"`
	Output       *rangoStatusOutput    `json:"output"`
	BridgeData   *rangoBridgeData      `json:"bridgeData"`
}

// GetStatus queries Rango Basic API for the status of a swap transaction.
func (p *Provider) GetStatus(ctx context.Context, req models.SwapStatusRequest) (models.SwapStatusResponse, error) {
	if p.apiKey == "" {
		return models.SwapStatusResponse{}, fmt.Errorf("rango: API key required (set SWAP_RANGO_API_KEY)")
	}
	requestID := strings.TrimSpace(req.ProviderRequestID)
	if requestID == "" {
		return models.SwapStatusResponse{}, fmt.Errorf("rango: provider_request_id is required for status (requestId from /basic/swap)")
	}
	txID := strings.TrimSpace(req.TxHash)
	if txID == "" {
		return models.SwapStatusResponse{}, fmt.Errorf("rango: tx_hash is required for status")
	}

	params := url.Values{}
	params.Set("requestId", requestID)
	params.Set("txId", txID)
	params.Set("apiKey", p.apiKey)

	requestURL := p.baseURL + "/basic/status?" + params.Encode()
	httpReq, err := http.NewRequestWithContext(ctx, http.MethodGet, requestURL, nil)
	if err != nil {
		return models.SwapStatusResponse{}, err
	}
	httpReq.Header.Set("Accept", "application/json")
	httpReq.Header.Set("User-Agent", userAgent)

	resp, err := p.client.Do(httpReq)
	if err != nil {
		return models.SwapStatusResponse{}, err
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(io.LimitReader(resp.Body, 4<<20))
	if err != nil {
		return models.SwapStatusResponse{}, err
	}
	if resp.StatusCode != http.StatusOK {
		var er rangoQuoteResponse
		_ = json.Unmarshal(body, &er)
		msg := strings.TrimSpace(er.Error)
		if msg == "" {
			msg = strings.TrimSpace(string(body))
			if len(msg) > 200 {
				msg = msg[:200] + "..."
			}
		}
		if resp.StatusCode == http.StatusTooManyRequests {
			return models.SwapStatusResponse{}, models.RateLimited(fmt.Errorf("rango: rate limited (status 429): %s", msg))
		}
		return models.SwapStatusResponse{}, fmt.Errorf("rango status error status=%d code=%d message=%s", resp.StatusCode, er.ErrorCode, msg)
	}

	var out rangoStatusResponse
	if err := json.Unmarshal(body, &out); err != nil {
		return models.SwapStatusResponse{}, fmt.Errorf("rango: invalid status JSON: %w", err)
	}
	rawStatus := strings.TrimSpace(out.Status)
	status := normalizeRangoStatus(rawStatus)
	if status == models.SwapStatusUnknown && strings.TrimSpace(out.Error) != "" {
		status = models.SwapStatusFailed
	}
	result := models.SwapStatusResponse{
		Provider:          "rango",
		TxHash:            txID,
		ProviderRequestID: requestID,
		FromChainID:       strings.TrimSpace(req.FromChainID),
		ToChainID:         strings.TrimSpace(req.ToChainID),
		Status:            status,
		Substatus:         strings.ToLower(rawStatus),
		Error:             strings.TrimSpace(out.Error),
		DiagnosisURL:      strings.TrimSpace(out.DiagnosisURL),
		UpdatedAt:         time.Now().UTC(),
		Raw:               append(json.RawMessage(nil), body...),
	}
	for _, link := range out.ExplorerURL {
		if url := strings.TrimSpace(link.URL); url != "" {
			result.ExplorerURLs = append(result.ExplorerURLs, models.ExplorerLink{
				URL:         url,
				Description: strings.TrimSpace(link.Description),
			})
		}
	}
	if out.Output != nil {
		output := &models.OutputStatus{
			AmountBaseUnits: strings.TrimSpace(out.Output.Amount),
			TokenAddress:    strings.TrimSpace(out.Output.ReceivedToken.Address),
			TokenSymbol:     strings.TrimSpace(out.Output.ReceivedToken.Symbol),
			TokenDecimals:   out.Output.ReceivedToken.Decimals,
			Type:            strings.TrimSpace(out.Output.Type),
		}
		if out.Output.ReceivedToken.Blockchain != "" {
			output.ChainID = chainIDFromRango(out.Output.ReceivedToken.Blockchain)
		}
		if output.AmountBaseUnits != "" && out.Output.ReceivedToken.Decimals >= 0 {
			if normalized, err := pricing.BaseUnitsToDecimal(output.AmountBaseUnits, out.Output.ReceivedToken.Decimals); err == nil {
				output.Amount = normalized
			}
		}
		result.Output = output
	}
	if bd := out.BridgeData; bd != nil {
		sending := &models.TransactionStatus{
			ChainID:         rangoBridgeChainID(bd.SrcChainID, req.FromChainID),
			TxHash:          firstNonEmpty(strings.TrimSpace(bd.SrcTxHash), txID),
			AmountBaseUnits: strings.TrimSpace(bd.SrcTokenAmt),
			TokenAddress:    strings.TrimSpace(bd.SrcToken),
			TokenDecimals:   int(bd.SrcTokenDecimals),
		}
		if sending.AmountBaseUnits != "" && sending.TokenDecimals >= 0 {
			if normalized, err := pricing.BaseUnitsToDecimal(sending.AmountBaseUnits, sending.TokenDecimals); err == nil {
				sending.Amount = normalized
			}
		}
		result.Sending = sending

		receiving := &models.TransactionStatus{
			ChainID:         rangoBridgeChainID(bd.DestChainID, req.ToChainID),
			TxHash:          strings.TrimSpace(bd.DestTxHash),
			AmountBaseUnits: strings.TrimSpace(bd.DestTokenAmt),
			TokenAddress:    strings.TrimSpace(bd.DestToken),
			TokenDecimals:   int(bd.DestTokenDecimals),
		}
		if receiving.AmountBaseUnits != "" && receiving.TokenDecimals >= 0 {
			if normalized, err := pricing.BaseUnitsToDecimal(receiving.AmountBaseUnits, receiving.TokenDecimals); err == nil {
				receiving.Amount = normalized
			}
		}
		if result.Output != nil {
			receiving.TokenSymbol = result.Output.TokenSymbol
		}
		if receiving.TxHash != "" || receiving.AmountBaseUnits != "" {
			result.Receiving = receiving
		}
	}
	if result.Sending == nil {
		result.Sending = &models.TransactionStatus{
			ChainID: strings.TrimSpace(req.FromChainID),
			TxHash:  txID,
		}
	}
	return result, nil
}

func normalizeRangoStatus(raw string) string {
	switch strings.ToLower(strings.TrimSpace(raw)) {
	case "running":
		return models.SwapStatusPending
	case "success":
		return models.SwapStatusDone
	case "failed":
		return models.SwapStatusFailed
	default:
		return models.SwapStatusUnknown
	}
}

func rangoBridgeChainID(id flexInt, fallback string) string {
	if int(id) > 0 {
		if chain, ok := chains.ByEVMChainID(strconv.Itoa(int(id))); ok {
			return chain.ID
		}
		return strconv.Itoa(int(id))
	}
	return strings.TrimSpace(fallback)
}

// rangoNoRouteStatus reports Rango responses that mean no route exists for the
// pair rather than an outage, auth problem or rate limit.
func rangoNoRouteStatus(status int) bool {
	if status >= 400 && status < 500 {
		return status != http.StatusUnauthorized &&
			status != http.StatusForbidden &&
			status != http.StatusTooManyRequests
	}
	return false
}
