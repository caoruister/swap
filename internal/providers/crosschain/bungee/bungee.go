// Package bungee implements cross-chain quotes, swap building and status
// tracking through Socket's Swap V3 API (Bungee).
package bungee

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
	defaultBaseURL = "https://public-backend.socket.tech"
	defaultTimeout = 20 * time.Second
	userAgent      = "swap-backend/1.0"

	socketNativeAddress = "0xeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeee"
	evmPlaceholder      = "0x000000000000000000000000000000000000dEaD"
)

// Config configures the Bungee/Socket provider.
type Config struct {
	BaseURL         string
	APIKey          string
	Affiliate       string
	FeeTakerAddress string
	FeeBps          int
	Timeout         time.Duration
}

// ConfigFromEnv loads Bungee configuration from SWAP_BUNGEE_* variables.
func ConfigFromEnv() Config {
	cfg := Config{
		BaseURL:         strings.TrimSpace(os.Getenv("SWAP_BUNGEE_BASE_URL")),
		APIKey:          strings.TrimSpace(os.Getenv("SWAP_BUNGEE_API_KEY")),
		Affiliate:       strings.TrimSpace(os.Getenv("SWAP_BUNGEE_AFFILIATE")),
		FeeTakerAddress: strings.TrimSpace(os.Getenv("SWAP_BUNGEE_FEE_TAKER_ADDRESS")),
	}
	if raw := strings.TrimSpace(os.Getenv("SWAP_BUNGEE_FEE_BPS")); raw != "" {
		if bps, err := strconv.Atoi(raw); err == nil && bps >= 0 && bps <= 10000 {
			cfg.FeeBps = bps
		}
	}
	if raw := strings.TrimSpace(os.Getenv("SWAP_BUNGEE_TIMEOUT_MS")); raw != "" {
		if ms, err := strconv.Atoi(raw); err == nil && ms > 0 {
			cfg.Timeout = time.Duration(ms) * time.Millisecond
		}
	}
	return cfg
}

// Provider implements aggregator.CrossChainProvider for Bungee/Socket V3.
type Provider struct {
	baseURL         string
	apiKey          string
	affiliate       string
	feeTakerAddress string
	feeBps          int
	client          *http.Client
}

// New returns a configured Bungee provider.
func New(cfg Config) *Provider {
	baseURL := strings.TrimRight(strings.TrimSpace(cfg.BaseURL), "/")
	if baseURL == "" {
		baseURL = defaultBaseURL
	}
	timeout := cfg.Timeout
	if timeout <= 0 {
		timeout = defaultTimeout
	}
	feeBps := cfg.FeeBps
	if feeBps < 0 || feeBps > 10000 {
		feeBps = 0
	}
	return &Provider{
		baseURL:         baseURL,
		apiKey:          strings.TrimSpace(cfg.APIKey),
		affiliate:       strings.TrimSpace(cfg.Affiliate),
		feeTakerAddress: strings.TrimSpace(cfg.FeeTakerAddress),
		feeBps:          feeBps,
		client:          &http.Client{Timeout: timeout},
	}
}

// Name returns the provider identifier.
func (p *Provider) Name() string { return "bungee" }

type socketToken struct {
	ChainID  int64  `json:"chainId"`
	Address  string `json:"address"`
	Name     string `json:"name"`
	Symbol   string `json:"symbol"`
	Decimals int    `json:"decimals"`
}

type socketInput struct {
	Token      socketToken `json:"token"`
	Amount     string      `json:"amount"`
	PriceInUsd float64     `json:"priceInUsd"`
	ValueInUsd float64     `json:"valueInUsd"`
}

type socketOutput struct {
	Token        socketToken `json:"token"`
	Amount       string      `json:"amount"`
	MinAmountOut string      `json:"minAmountOut"`
	PriceInUsd   float64     `json:"priceInUsd"`
	ValueInUsd   float64     `json:"valueInUsd"`
}

type socketRoute struct {
	UserOp        string       `json:"userOp"`
	QuoteID       string       `json:"quoteId"`
	ExpiresAt     int64        `json:"expiresAt"`
	Output        socketOutput `json:"output"`
	EstimatedTime int          `json:"estimatedTime"`
	Slippage      float64      `json:"slippage"`
	RouteTags     []string     `json:"routeTags"`
	RouteDetails  struct {
		DexDetails    json.RawMessage `json:"dexDetails"`
		BridgeDetails struct {
			Protocol struct {
				Name        string `json:"name"`
				DisplayName string `json:"displayName"`
			} `json:"protocol"`
		} `json:"bridgeDetails"`
		FeeDetails *struct {
			FeeTakerAddress   string      `json:"feeTakerAddress"`
			FeeBps            int         `json:"feeBps"`
			FeeAmount         string      `json:"feeAmount"`
			IsFeeInInputToken bool        `json:"isFeeInInputToken"`
			FeeToken          socketToken `json:"feeToken"`
		} `json:"feeDetails"`
	} `json:"routeDetails"`
	Approval *struct {
		SpenderAddress string `json:"spenderAddress"`
		Amount         string `json:"amount"`
		TokenAddress   string `json:"tokenAddress"`
		UserAddress    string `json:"userAddress"`
	} `json:"approval"`
	TxData struct {
		Kind   string          `json:"kind"`
		Object json.RawMessage `json:"object"`
	} `json:"txData"`
	GasFee struct {
		GasLimit     string  `json:"gasLimit"`
		GasPrice     string  `json:"gasPrice"`
		EstimatedFee string  `json:"estimatedFee"`
		FeeInUsd     float64 `json:"feeInUsd"`
	} `json:"gasFee"`
	StatusCheck struct {
		Endpoint       string `json:"endpoint"`
		Method         string `json:"method"`
		IntervalSec    int    `json:"intervalSec"`
		MaxDurationSec int    `json:"maxDurationSec"`
	} `json:"statusCheck"`
}

type socketQuoteResult struct {
	OriginChainID      int64         `json:"originChainId"`
	DestinationChainID int64         `json:"destinationChainId"`
	QuoteType          string        `json:"quoteType"`
	Input              socketInput   `json:"input"`
	Routes             []socketRoute `json:"routes"`
}

type socketEnvelope struct {
	Success    bool              `json:"success"`
	StatusCode int               `json:"statusCode"`
	Result     socketQuoteResult `json:"result"`
	Message    string            `json:"message"`
}

type rawSocketTx struct {
	Kind   string `json:"kind"`
	Object struct {
		ChainID json.RawMessage `json:"chainId"`
		To      json.RawMessage `json:"to"`
		Data    json.RawMessage `json:"data"`
		Value   json.RawMessage `json:"value"`
	} `json:"object"`
}

type socketAmount struct {
	Token        socketToken `json:"token"`
	Amount       string      `json:"amount"`
	MinAmountOut string      `json:"minAmountOut"`
	PriceInUsd   float64     `json:"priceInUsd"`
	ValueInUsd   float64     `json:"valueInUsd"`
}

type socketStatusEnvelope struct {
	Success    bool   `json:"success"`
	StatusCode int    `json:"statusCode"`
	Message    string `json:"message"`
	Result     *struct {
		QuoteID string `json:"quoteId"`
		UserOp  string `json:"userOp"`
		Status  string `json:"status"`
		Origin  struct {
			ChainID     int64          `json:"chainId"`
			Status      string         `json:"status"`
			TxHash      *string        `json:"txHash"`
			Timestamp   *int64         `json:"timestamp"`
			UserAddress string         `json:"userAddress"`
			Input       []socketAmount `json:"input"`
		} `json:"origin"`
		Destination struct {
			ChainID         int64          `json:"chainId"`
			Status          string         `json:"status"`
			TxHash          *string        `json:"txHash"`
			Timestamp       *int64         `json:"timestamp"`
			ReceiverAddress string         `json:"receiverAddress"`
			Output          []socketAmount `json:"output"`
		} `json:"destination"`
		RouteDetails struct {
			Name string `json:"name"`
		} `json:"routeDetails"`
	} `json:"result"`
}

// GetQuotes requests a quote from Socket Swap V3 and maps the best route into
// the unified quote model.
func (p *Provider) GetQuotes(ctx context.Context, req models.QuoteRequest, fromChain, toChain chains.Chain, fromToken, toToken tokens.Token) ([]models.Quote, []string, error) {
	if fromChain.Family != chains.FamilyEVM || toChain.Family != chains.FamilyEVM {
		return nil, nil, nil
	}
	originChainID, err := socketChainID(fromChain)
	if err != nil {
		return nil, nil, err
	}
	destinationChainID, err := socketChainID(toChain)
	if err != nil {
		return nil, nil, err
	}
	inputToken, err := socketTokenAddress(fromToken)
	if err != nil {
		return nil, nil, err
	}
	outputToken, err := socketTokenAddress(toToken)
	if err != nil {
		return nil, nil, err
	}
	amountBase, err := pricing.DecimalToBaseUnits(req.Amount, fromToken.Decimals)
	if err != nil {
		return nil, nil, fmt.Errorf("bungee: invalid amount: %w", err)
	}
	if amountBase == "0" {
		return nil, nil, fmt.Errorf("bungee: amount must be positive")
	}
	slippagePercent := req.Slippage
	if slippagePercent <= 0 {
		slippagePercent = 0.5
	}
	if slippagePercent > 50 {
		return nil, nil, fmt.Errorf("bungee: slippage must be between 0 and 50 percent")
	}

	var warnings []string
	sender := strings.TrimSpace(req.Sender)
	if sender == "" {
		sender = evmPlaceholder
		warnings = append(warnings, "bungee: sender not provided; using a placeholder source address for quoting")
	}
	recipient := strings.TrimSpace(req.Recipient)
	if recipient == "" {
		if req.Sender != "" && fromChain.ID == toChain.ID {
			recipient = req.Sender
		} else {
			recipient = evmPlaceholder
			warnings = append(warnings, "bungee: recipient not provided; using a placeholder destination address for quoting")
		}
	}

	params := url.Values{}
	params.Set("userOps", "tx")
	params.Set("originChainId", originChainID)
	params.Set("destinationChainId", destinationChainID)
	params.Set("inputToken", inputToken)
	params.Set("outputToken", outputToken)
	params.Set("inputAmount", amountBase)
	params.Set("userAddress", sender)
	params.Set("receiverAddress", recipient)
	params.Set("slippage", strconv.FormatFloat(slippagePercent, 'f', -1, 64))

	feeBps := 0
	if req.IntegratorFee > 0 {
		feeBps = int(math.Round(req.IntegratorFee * 100))
		if p.feeTakerAddress == "" {
			warnings = append(warnings, "bungee: integrator fee requested but SWAP_BUNGEE_FEE_TAKER_ADDRESS is not configured; fee ignored")
			feeBps = 0
		}
	} else if p.feeBps > 0 && p.feeTakerAddress != "" {
		feeBps = p.feeBps
	}
	if feeBps < 0 {
		feeBps = 0
	}
	if feeBps > 10000 {
		feeBps = 10000
	}
	if feeBps > 0 && p.feeTakerAddress != "" {
		params.Set("feeBps", strconv.Itoa(feeBps))
		params.Set("feeTakerAddress", p.feeTakerAddress)
	}

	endpoint := p.baseURL + "/v3/swap/quote?" + params.Encode()
	body, status, err := p.doRequest(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return nil, warnings, err
	}
	if status < 200 || status >= 300 {
		msg := socketErrorMessage(body)
		if status == http.StatusTooManyRequests {
			return nil, warnings, fmt.Errorf("bungee: rate limited (status 429): %s", msg)
		}
		return nil, warnings, fmt.Errorf("bungee: quote status %d: %s", status, msg)
	}
	var out socketEnvelope
	if err := json.Unmarshal(body, &out); err != nil {
		return nil, warnings, fmt.Errorf("bungee: invalid quote response: %w", err)
	}
	if !out.Success {
		return nil, warnings, fmt.Errorf("bungee: quote error: %s", firstNonEmpty(out.Message, "unknown error"))
	}
	route, ok := selectSocketRoute(out.Result.Routes)
	if !ok {
		return nil, warnings, fmt.Errorf("bungee: no routes available")
	}
	q, err := routeToQuote(route, out, req, fromChain, toChain, fromToken, toToken, amountBase, warnings, body)
	if err != nil {
		return nil, warnings, err
	}
	return []models.Quote{q}, warnings, nil
}

func routeToQuote(route socketRoute, out socketEnvelope, req models.QuoteRequest, fromChain, toChain chains.Chain, fromToken, toToken tokens.Token, amountBase string, warnings []string, raw []byte) (models.Quote, error) {
	amountIn, err := pricing.NormalizeDecimalString(req.Amount)
	if err != nil {
		return models.Quote{}, fmt.Errorf("bungee: invalid amount: %w", err)
	}
	amountInBase := strings.TrimSpace(out.Result.Input.Amount)
	if amountInBase == "" || !pricing.IsBaseUnits(amountInBase) {
		amountInBase = amountBase
	}
	amountOutBase := strings.TrimSpace(route.Output.Amount)
	if amountOutBase == "" || !pricing.IsBaseUnits(amountOutBase) {
		return models.Quote{}, fmt.Errorf("bungee: route response missing output amount")
	}
	amountOut, err := pricing.BaseUnitsToDecimal(amountOutBase, toToken.Decimals)
	if err != nil {
		return models.Quote{}, fmt.Errorf("bungee: invalid output amount: %w", err)
	}
	minRaw := strings.TrimSpace(route.Output.MinAmountOut)
	if minRaw == "" {
		minRaw = amountOutBase
	}
	amountOutMin, err := pricing.BaseUnitsToDecimal(minRaw, toToken.Decimals)
	if err != nil {
		amountOutMin = ""
	}

	gasUSD := formatUSD(route.GasFee.FeeInUsd)
	protocolUSD := routeFeeUSD(route, out, fromToken)
	fees := models.FeeBreakdown{
		GasRaw:         firstNonEmpty(route.GasFee.EstimatedFee, route.GasFee.GasLimit),
		GasUSD:         gasUSD,
		ProtocolFeeUSD: protocolUSD,
		TotalUSD:       sumDecimals(gasUSD, protocolUSD),
	}

	executable := route.TxData.Kind == "evm_tx" && len(route.TxData.Object) > 0
	var tx json.RawMessage
	quoteWarnings := append([]string(nil), warnings...)
	risk := models.RiskAssessment{Level: "low"}
	if executable {
		var obj struct {
			To   string `json:"to"`
			Data string `json:"data"`
		}
		if err := json.Unmarshal(route.TxData.Object, &obj); err != nil || strings.TrimSpace(obj.To) == "" || strings.TrimSpace(obj.Data) == "" {
			executable = false
			risk = models.RiskAssessment{Level: "medium", Flags: []string{"missing_transaction_request"}}
			quoteWarnings = append(quoteWarnings, "bungee: selected route does not include a valid EVM transaction")
		} else if encoded, err := json.Marshal(route.TxData); err == nil {
			tx = encoded
		} else {
			executable = false
			risk = models.RiskAssessment{Level: "medium", Flags: []string{"invalid_transaction_request"}}
			quoteWarnings = append(quoteWarnings, "bungee: failed to encode transaction payload")
		}
	} else {
		risk = models.RiskAssessment{Level: "medium", Flags: []string{"unsupported_transaction_kind"}}
		quoteWarnings = append(quoteWarnings, fmt.Sprintf("bungee: selected route uses unsupported txData.kind %q", route.TxData.Kind))
	}

	now := time.Now().UTC()
	expires := now.Add(60 * time.Second)
	if route.ExpiresAt > 0 {
		expires = time.Unix(route.ExpiresAt, 0).UTC()
	}
	eta := route.EstimatedTime
	if eta <= 0 {
		eta = 10
	}
	bridgeName := firstNonEmpty(route.RouteDetails.BridgeDetails.Protocol.DisplayName, route.RouteDetails.BridgeDetails.Protocol.Name, "Bungee")
	routeSteps := []models.RouteStep{{
		Type:        "bridge",
		Provider:    bridgeName,
		FromChainID: fromChain.ID,
		ToChainID:   toChain.ID,
		FromToken:   fromToken.Symbol,
		ToToken:     toToken.Symbol,
		AmountIn:    amountIn,
		AmountOut:   amountOut,
		ETA:         eta,
	}}
	approvalAddress := ""
	if route.Approval != nil && !fromToken.IsNative() {
		approvalAddress = strings.TrimSpace(route.Approval.SpenderAddress)
	}
	quoteID := strings.TrimSpace(route.QuoteID)
	if quoteID == "" {
		quoteID = fmt.Sprintf("%d", now.UnixNano())
	}
	return models.Quote{
		ID:                 "bungee-" + quoteID,
		Provider:           "bungee",
		ProviderType:       "crosschain",
		Executable:         executable,
		FromChainID:        fromChain.ID,
		ToChainID:          toChain.ID,
		FromToken:          tokenRef(fromToken),
		ToToken:            tokenRef(toToken),
		AmountIn:           amountIn,
		AmountInBaseUnits:  amountInBase,
		AmountOut:          amountOut,
		AmountOutBaseUnits: amountOutBase,
		AmountInUSD:        formatUSD(out.Result.Input.ValueInUsd),
		AmountOutUSD:       formatUSD(route.Output.ValueInUsd),
		AmountOutMin:       amountOutMin,
		NetAmountOutUSD:    formatUSD(route.Output.ValueInUsd),
		Fees:               fees,
		ETA:                eta,
		Route:              routeSteps,
		ApprovalAddress:    approvalAddress,
		TX:                 tx,
		Risk:               risk,
		Warnings:           quoteWarnings,
		ExpiresAt:          &expires,
		Raw:                append(json.RawMessage(nil), raw...),
	}, nil
}

// BuildSwap re-quotes with real wallet addresses and builds the EVM approval
// (when required) and swap transaction for the selected Socket route.
func (p *Provider) BuildSwap(ctx context.Context, req models.SwapBuildRequest, fromChain, toChain chains.Chain, fromToken, toToken tokens.Token) (models.SwapBuildResponse, []string, error) {
	if fromChain.Family != chains.FamilyEVM || toChain.Family != chains.FamilyEVM {
		return models.SwapBuildResponse{}, nil, fmt.Errorf("bungee: only EVM source and destination chains are supported currently")
	}
	qreq := req.QuoteRequest
	sender := strings.TrimSpace(qreq.Sender)
	recipient := strings.TrimSpace(qreq.Recipient)
	if sender == "" || recipient == "" {
		return models.SwapBuildResponse{}, nil, fmt.Errorf("bungee: sender and recipient are required to build a swap")
	}
	quotes, warnings, err := p.GetQuotes(ctx, qreq, fromChain, toChain, fromToken, toToken)
	if err != nil {
		return models.SwapBuildResponse{}, warnings, err
	}
	if len(quotes) == 0 {
		return models.SwapBuildResponse{}, warnings, fmt.Errorf("bungee: no quote available")
	}
	q := quotes[0]
	if !q.Executable || len(q.TX) == 0 {
		return models.SwapBuildResponse{}, warnings, fmt.Errorf("bungee: selected quote is not executable")
	}
	var rawTx rawSocketTx
	if err := json.Unmarshal(q.TX, &rawTx); err != nil {
		return models.SwapBuildResponse{}, warnings, fmt.Errorf("bungee: invalid transaction payload: %w", err)
	}
	if rawTx.Kind != "evm_tx" {
		return models.SwapBuildResponse{}, warnings, fmt.Errorf("bungee: unsupported transaction kind %q", rawTx.Kind)
	}
	to := transaction.RawString(rawTx.Object.To)
	if to == "" {
		return models.SwapBuildResponse{}, warnings, fmt.Errorf("bungee: transaction missing to")
	}
	chainID := transaction.NormalizeDecimal(transaction.RawString(rawTx.Object.ChainID))
	if chainID == "" {
		chainID = fromChain.EVMChainID
	}
	if chainID != fromChain.EVMChainID {
		return models.SwapBuildResponse{}, warnings, fmt.Errorf("bungee: transaction chainId %s does not match source chain %s", chainID, fromChain.EVMChainID)
	}
	data := transaction.RawString(rawTx.Object.Data)
	if data == "" {
		return models.SwapBuildResponse{}, warnings, fmt.Errorf("bungee: transaction missing data")
	}
	tx := transaction.EVM(
		chainID,
		sender,
		to,
		data,
		transaction.RawString(rawTx.Object.Value),
		"", "", "", "",
	)
	tx.Raw = append(json.RawMessage(nil), q.TX...)

	var approval *models.ApprovalPayload
	if approvalAddress := strings.TrimSpace(q.ApprovalAddress); approvalAddress != "" && !fromToken.IsNative() {
		approvalAmount := strings.TrimSpace(q.AmountInBaseUnits)
		tokenAddress := strings.TrimSpace(fromToken.Address)
		if route, ok := findRouteFromQuoteRaw(q.Raw, strings.TrimPrefix(q.ID, "bungee-")); ok && route.Approval != nil {
			if v := strings.TrimSpace(route.Approval.Amount); v != "" {
				approvalAmount = v
			}
			if v := strings.TrimSpace(route.Approval.TokenAddress); v != "" {
				tokenAddress = v
			}
			if v := strings.TrimSpace(route.Approval.SpenderAddress); v != "" {
				approvalAddress = v
			}
		}
		calldata, err := transaction.ApproveCalldata(approvalAddress, approvalAmount)
		if err != nil {
			return models.SwapBuildResponse{}, warnings, fmt.Errorf("bungee: build approval: %w", err)
		}
		approvalTx := transaction.EVM(chainID, sender, tokenAddress, calldata, "0x0", "", "", "", "")
		approval = &models.ApprovalPayload{
			Token:       tokenAddress,
			Spender:     approvalAddress,
			Transaction: approvalTx,
		}
	}

	now := time.Now().UTC()
	expires := now.Add(60 * time.Second)
	if q.ExpiresAt != nil {
		expires = *q.ExpiresAt
	}
	bridge := "Bungee"
	if len(q.Route) > 0 {
		bridge = firstNonEmpty(q.Route[0].Provider, bridge)
	}
	providerRequestID := strings.TrimPrefix(q.ID, "bungee-")
	resp := models.SwapBuildResponse{
		Provider:          "bungee",
		ProviderType:      "crosschain",
		QuoteID:           q.ID,
		ProviderRequestID: providerRequestID,
		Bridge:            bridge,
		FromChainID:       fromChain.ID,
		ToChainID:         toChain.ID,
		FromToken:         tokenRef(fromToken),
		ToToken:           tokenRef(toToken),
		Sender:            sender,
		Recipient:         recipient,
		AmountIn:          q.AmountIn,
		AmountOut:         q.AmountOut,
		AmountOutMin:      q.AmountOutMin,
		Approval:          approval,
		Transaction:       tx,
		ExpiresAt:         &expires,
		Warnings:          append([]string(nil), q.Warnings...),
		Raw:               append(json.RawMessage(nil), q.Raw...),
	}
	return resp, warnings, nil
}

// GetStatus polls Socket's swap status endpoint using the quoteId stored in
// provider_request_id.
func (p *Provider) GetStatus(ctx context.Context, req models.SwapStatusRequest) (models.SwapStatusResponse, error) {
	quoteID := strings.TrimSpace(req.ProviderRequestID)
	if quoteID == "" {
		return models.SwapStatusResponse{}, fmt.Errorf("bungee: provider_request_id (quoteId) is required for status tracking")
	}
	endpoint := p.baseURL + "/v3/swap/status?quoteId=" + url.QueryEscape(quoteID)
	body, status, err := p.doRequest(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return models.SwapStatusResponse{}, err
	}
	now := time.Now().UTC()
	base := models.SwapStatusResponse{
		Provider:          "bungee",
		TxHash:            strings.TrimSpace(req.TxHash),
		ProviderRequestID: quoteID,
		Bridge:            firstNonEmpty(req.Bridge, "Bungee"),
		FromChainID:       strings.TrimSpace(req.FromChainID),
		ToChainID:         strings.TrimSpace(req.ToChainID),
		Tool:              "Bungee",
		UpdatedAt:         now,
		Raw:               append(json.RawMessage(nil), body...),
	}
	if status == http.StatusNotFound {
		base.Status = models.SwapStatusNotFound
		base.Substatus = "quote_not_found"
		base.SubstatusMessage = "Waiting for Socket to index the swap."
		return base, nil
	}
	if status < 200 || status >= 300 {
		msg := socketErrorMessage(body)
		if status == http.StatusTooManyRequests {
			return models.SwapStatusResponse{}, fmt.Errorf("bungee: rate limited (status 429): %s", msg)
		}
		return models.SwapStatusResponse{}, fmt.Errorf("bungee: status %d: %s", status, msg)
	}
	var out socketStatusEnvelope
	if err := json.Unmarshal(body, &out); err != nil {
		return models.SwapStatusResponse{}, fmt.Errorf("bungee: invalid status response: %w", err)
	}
	if !out.Success || out.Result == nil {
		return models.SwapStatusResponse{}, fmt.Errorf("bungee: status error: %s", firstNonEmpty(out.Message, "unknown error"))
	}
	res := out.Result
	base.Bridge = firstNonEmpty(res.RouteDetails.Name, base.Bridge)
	base.Tool = firstNonEmpty(res.RouteDetails.Name, base.Tool)
	normalized, substatus, substatusMsg := normalizeSocketStatus(res.Status)
	base.Status = normalized
	base.Substatus = substatus
	base.SubstatusMessage = substatusMsg
	if normalized == models.SwapStatusFailed {
		base.Error = firstNonEmpty(substatusMsg, res.Status)
	}

	originChainID := chainIDFromSocketNumber(res.Origin.ChainID)
	if originChainID == "" {
		originChainID = base.FromChainID
	}
	destinationChainID := chainIDFromSocketNumber(res.Destination.ChainID)
	if destinationChainID == "" {
		destinationChainID = base.ToChainID
	}
	if originChainID != "" {
		base.FromChainID = originChainID
	}
	if destinationChainID != "" {
		base.ToChainID = destinationChainID
	}
	if res.Origin.TxHash != nil && strings.TrimSpace(*res.Origin.TxHash) != "" {
		txHash := strings.TrimSpace(*res.Origin.TxHash)
		status := &models.TransactionStatus{
			ChainID: originChainID,
			TxHash:  txHash,
			TxLink:  explorerTxLink(originChainID, txHash),
		}
		if len(res.Origin.Input) > 0 {
			applyAmountToTransaction(status, res.Origin.Input[0])
		}
		base.Sending = status
		if base.TxHash == "" {
			base.TxHash = txHash
		}
	}
	if res.Destination.TxHash != nil && strings.TrimSpace(*res.Destination.TxHash) != "" {
		txHash := strings.TrimSpace(*res.Destination.TxHash)
		receiving := &models.TransactionStatus{
			ChainID: destinationChainID,
			TxHash:  txHash,
			TxLink:  explorerTxLink(destinationChainID, txHash),
		}
		if len(res.Destination.Output) > 0 {
			applyAmountToTransaction(receiving, res.Destination.Output[0])
		}
		base.Receiving = receiving
	}
	if len(res.Destination.Output) > 0 {
		out := res.Destination.Output[0]
		normalizedAmount, amountBase := normalizeSocketAmount(out)
		base.Output = &models.OutputStatus{
			Amount:          normalizedAmount,
			AmountBaseUnits: amountBase,
			TokenAddress:    out.Token.Address,
			TokenSymbol:     out.Token.Symbol,
			TokenDecimals:   out.Token.Decimals,
			ChainID:         destinationChainID,
			Type:            "destination",
		}
	}
	if base.Sending != nil && base.Sending.TxLink != "" {
		base.ExplorerURLs = append(base.ExplorerURLs, models.ExplorerLink{URL: base.Sending.TxLink, Description: "Source tx"})
	}
	if base.Receiving != nil && base.Receiving.TxLink != "" {
		base.ExplorerURLs = append(base.ExplorerURLs, models.ExplorerLink{URL: base.Receiving.TxLink, Description: "Destination tx"})
	}
	return base, nil
}

func (p *Provider) doRequest(ctx context.Context, method, endpoint string, payload []byte) ([]byte, int, error) {
	var reader io.Reader
	if payload != nil {
		reader = strings.NewReader(string(payload))
	}
	httpReq, err := http.NewRequestWithContext(ctx, method, endpoint, reader)
	if err != nil {
		return nil, 0, err
	}
	httpReq.Header.Set("Accept", "application/json")
	httpReq.Header.Set("User-Agent", userAgent)
	if payload != nil {
		httpReq.Header.Set("Content-Type", "application/json")
	}
	if p.apiKey != "" {
		httpReq.Header.Set("x-api-key", p.apiKey)
	}
	if p.affiliate != "" {
		httpReq.Header.Set("affiliate", p.affiliate)
	}
	resp, err := p.client.Do(httpReq)
	if err != nil {
		return nil, 0, fmt.Errorf("bungee: request failed: %w", err)
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(io.LimitReader(resp.Body, 4<<20))
	if err != nil {
		return nil, resp.StatusCode, fmt.Errorf("bungee: read response: %w", err)
	}
	return body, resp.StatusCode, nil
}

func selectSocketRoute(routes []socketRoute) (socketRoute, bool) {
	var best socketRoute
	bestOut := ""
	found := false
	for _, route := range routes {
		out := strings.TrimSpace(route.Output.Amount)
		if out == "" || !pricing.IsBaseUnits(out) {
			continue
		}
		if !found {
			best, bestOut, found = route, out, true
			continue
		}
		if cmp, err := pricing.Compare(out, bestOut); err == nil && cmp > 0 {
			best, bestOut = route, out
			continue
		}
		if cmp, err := pricing.Compare(out, bestOut); err == nil && cmp == 0 {
			if route.EstimatedTime > 0 && (best.EstimatedTime <= 0 || route.EstimatedTime < best.EstimatedTime) {
				best = route
			}
		}
	}
	return best, found
}

func findRouteFromQuoteRaw(raw json.RawMessage, quoteID string) (socketRoute, bool) {
	if len(raw) == 0 {
		return socketRoute{}, false
	}
	var out socketEnvelope
	if err := json.Unmarshal(raw, &out); err != nil || !out.Success {
		return socketRoute{}, false
	}
	if quoteID != "" {
		for _, route := range out.Result.Routes {
			if route.QuoteID == quoteID {
				return route, true
			}
		}
	}
	return selectSocketRoute(out.Result.Routes)
}

func socketChainID(c chains.Chain) (string, error) {
	if c.Family != chains.FamilyEVM {
		return "", fmt.Errorf("bungee: chain %s (%s) is not supported", c.Name, c.Family)
	}
	id := strings.TrimSpace(c.EVMChainID)
	if id == "" {
		return "", fmt.Errorf("bungee: chain %s has no EVM chain id", c.Name)
	}
	return id, nil
}

func socketTokenAddress(t tokens.Token) (string, error) {
	if t.IsNative() {
		return socketNativeAddress, nil
	}
	addr := strings.TrimSpace(t.Address)
	if addr == "" {
		return "", fmt.Errorf("bungee: token %s has no address", t.Symbol)
	}
	return addr, nil
}

func chainIDFromSocketNumber(id int64) string {
	switch id {
	case 89999:
		return "solana:5eykt4UsFv8P8NJdTREpY1vzqKqZKvdp"
	case 8253038:
		return "bip122:000000000019d6689c085ae165831e93"
	}
	if id <= 0 {
		return ""
	}
	if c, ok := chains.ByEVMChainID(strconv.FormatInt(id, 10)); ok {
		return c.ID
	}
	return ""
}

func explorerTxLink(chainID, hash string) string {
	if chainID == "" || hash == "" {
		return ""
	}
	c, ok := chains.ByID(chainID)
	if !ok || strings.TrimSpace(c.ExplorerURL) == "" {
		return ""
	}
	return strings.TrimRight(c.ExplorerURL, "/") + "/tx/" + hash
}

func applyAmountToTransaction(tx *models.TransactionStatus, amount socketAmount) {
	if tx == nil {
		return
	}
	normalized, base := normalizeSocketAmount(amount)
	tx.Amount = normalized
	tx.AmountBaseUnits = base
	tx.TokenAddress = amount.Token.Address
	tx.TokenSymbol = amount.Token.Symbol
	tx.TokenDecimals = amount.Token.Decimals
}

func normalizeSocketAmount(amount socketAmount) (string, string) {
	base := strings.TrimSpace(amount.Amount)
	if base == "" {
		return "", ""
	}
	if !pricing.IsBaseUnits(base) || amount.Token.Decimals <= 0 {
		return base, base
	}
	normalized, err := pricing.BaseUnitsToDecimal(base, amount.Token.Decimals)
	if err != nil {
		return base, base
	}
	return normalized, base
}

func normalizeSocketStatus(status string) (string, string, string) {
	raw := strings.ToUpper(strings.TrimSpace(status))
	switch raw {
	case "COMPLETED":
		return models.SwapStatusDone, "completed", "Cross-chain swap completed."
	case "FAILED":
		return models.SwapStatusFailed, "failed", "Cross-chain swap failed."
	case "EXPIRED":
		return models.SwapStatusFailed, "expired", "Cross-chain swap expired."
	case "REFUNDED":
		return models.SwapStatusFailed, "refunded", "Swap was refunded on the origin chain."
	case "REFUND_FAILED":
		return models.SwapStatusFailed, "refund_failed", "Refund failed; manual review may be required."
	case "PENDING", "IN_PROGRESS":
		return models.SwapStatusPending, strings.ToLower(raw), "Cross-chain swap in progress."
	case "REFUNDING":
		return models.SwapStatusPending, "refunding", "Swap is being refunded."
	case "MANUAL_REVIEW_REQUIRED":
		return models.SwapStatusPending, "manual_review_required", "Swap requires manual review."
	default:
		return models.SwapStatusUnknown, strings.ToLower(raw), "Status is temporarily unavailable."
	}
}

func routeFeeUSD(route socketRoute, out socketEnvelope, fromToken tokens.Token) string {
	feeDetails := route.RouteDetails.FeeDetails
	if feeDetails == nil || strings.TrimSpace(feeDetails.FeeAmount) == "" {
		return ""
	}
	feeDecimals := feeDetails.FeeToken.Decimals
	if feeDecimals <= 0 {
		feeDecimals = fromToken.Decimals
	}
	feeAmount, err := pricing.BaseUnitsToDecimal(feeDetails.FeeAmount, feeDecimals)
	if err != nil {
		return ""
	}
	inputAmount, err := pricing.BaseUnitsToDecimal(out.Result.Input.Amount, fromToken.Decimals)
	if err != nil {
		return ""
	}
	inputFloat, err := strconv.ParseFloat(inputAmount, 64)
	if err != nil || inputFloat <= 0 {
		return ""
	}
	feeFloat, err := strconv.ParseFloat(feeAmount, 64)
	if err != nil {
		return ""
	}
	feeUSD := feeFloat * (out.Result.Input.ValueInUsd / inputFloat)
	if feeUSD <= 0 {
		return ""
	}
	return formatUSD(feeUSD)
}

func socketErrorMessage(body []byte) string {
	var env struct {
		Message string `json:"message"`
	}
	if err := json.Unmarshal(body, &env); err == nil && strings.TrimSpace(env.Message) != "" {
		return env.Message
	}
	msg := strings.TrimSpace(string(body))
	if len(msg) > 300 {
		msg = msg[:300] + "..."
	}
	return msg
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

func formatUSD(value float64) string {
	if math.IsNaN(value) || math.IsInf(value, 0) || value <= 0 {
		return ""
	}
	s := strconv.FormatFloat(value, 'f', 6, 64)
	s = strings.TrimRight(strings.TrimRight(s, "0"), ".")
	if s == "" {
		return ""
	}
	return s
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

func firstNonEmpty(values ...string) string {
	for _, v := range values {
		if s := strings.TrimSpace(v); s != "" {
			return s
		}
	}
	return ""
}
