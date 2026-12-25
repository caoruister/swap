// Package relay implements cross-chain quotes, swap building and status
// tracking through Relay's v3 API.
package relay

import (
	"bytes"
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
	defaultBaseURL = "https://api.relay.link"
	defaultTimeout = 20 * time.Second
	userAgent      = "swap-backend/1.0"

	evmNativeAddress = "0x0000000000000000000000000000000000000000"
	evmPlaceholder   = "0x000000000000000000000000000000000000dEaD"
)

// Config configures the Relay provider.
type Config struct {
	BaseURL string
	APIKey  string
	Timeout time.Duration
}

// ConfigFromEnv loads Relay configuration from SWAP_RELAY_* variables.
func ConfigFromEnv() Config {
	cfg := Config{
		BaseURL: strings.TrimSpace(os.Getenv("SWAP_RELAY_BASE_URL")),
		APIKey:  strings.TrimSpace(os.Getenv("SWAP_RELAY_API_KEY")),
	}
	if raw := strings.TrimSpace(os.Getenv("SWAP_RELAY_TIMEOUT_MS")); raw != "" {
		if ms, err := strconv.Atoi(raw); err == nil && ms > 0 {
			cfg.Timeout = time.Duration(ms) * time.Millisecond
		}
	}
	return cfg
}

// Provider implements aggregator.CrossChainProvider for Relay.
type Provider struct {
	baseURL string
	apiKey  string
	client  *http.Client
}

// New returns a configured Relay provider.
func New(cfg Config) *Provider {
	baseURL := strings.TrimRight(strings.TrimSpace(cfg.BaseURL), "/")
	if baseURL == "" {
		baseURL = defaultBaseURL
	}
	timeout := cfg.Timeout
	if timeout <= 0 {
		timeout = defaultTimeout
	}
	return &Provider{
		baseURL: baseURL,
		apiKey:  strings.TrimSpace(cfg.APIKey),
		client:  &http.Client{Timeout: timeout},
	}
}

// Name returns the provider identifier.
func (p *Provider) Name() string { return "relay" }

type relayCurrency struct {
	ChainID  int64  `json:"chainId"`
	Address  string `json:"address"`
	Symbol   string `json:"symbol"`
	Name     string `json:"name"`
	Decimals int    `json:"decimals"`
}

type relayCurrencyAmount struct {
	Currency        relayCurrency   `json:"currency"`
	Amount          string          `json:"amount"`
	AmountFormatted string          `json:"amountFormatted"`
	AmountUSD       json.RawMessage `json:"amountUsd"`
	MinimumAmount   string          `json:"minimumAmount"`
}

type relayFee struct {
	USD             json.RawMessage `json:"usd"`
	Amount          string          `json:"amount"`
	AmountFormatted string          `json:"amountFormatted"`
}

type relayFees struct {
	Execution relayFee      `json:"execution"`
	Swap      relayFee      `json:"swap"`
	Platform  relayFee      `json:"platform"`
	App       relayFee      `json:"app"`
	Sponsored relayFee      `json:"sponsored"`
	Currency  relayCurrency `json:"currency"`
}

type relayStep struct {
	ID          string          `json:"id"`
	Action      string          `json:"action"`
	Description string          `json:"description"`
	Kind        string          `json:"kind"`
	Status      string          `json:"status"`
	Data        json.RawMessage `json:"data"`
	Check       struct {
		Endpoint string `json:"endpoint"`
		Method   string `json:"method"`
	} `json:"check"`
}

type relayQuoteResponse struct {
	RequestID string `json:"requestId"`
	Warnings  []struct {
		Code    string `json:"code"`
		Message string `json:"message"`
	} `json:"warnings"`
	Steps     []relayStep `json:"steps"`
	Fees      relayFees   `json:"fees"`
	OriginGas *struct {
		Currency        relayCurrency   `json:"currency"`
		Amount          string          `json:"amount"`
		AmountFormatted string          `json:"amountFormatted"`
		AmountUSD       json.RawMessage `json:"amountUsd"`
	} `json:"originGas"`
	Details struct {
		Operation    string              `json:"operation"`
		Sender       string              `json:"sender"`
		Recipient    string              `json:"recipient"`
		TimeEstimate int                 `json:"timeEstimate"`
		CurrencyIn   relayCurrencyAmount `json:"currencyIn"`
		CurrencyOut  relayCurrencyAmount `json:"currencyOut"`
		TotalImpact  *struct {
			USD     string `json:"usd"`
			Percent string `json:"percent"`
		} `json:"totalImpact"`
		SwapImpact *struct {
			USD     string `json:"usd"`
			Percent string `json:"percent"`
		} `json:"swapImpact"`
	} `json:"details"`
}

type relayTxData struct {
	From                 json.RawMessage `json:"from"`
	To                   json.RawMessage `json:"to"`
	Data                 json.RawMessage `json:"data"`
	Value                json.RawMessage `json:"value"`
	ChainID              json.RawMessage `json:"chainId"`
	Gas                  json.RawMessage `json:"gas"`
	MaxFeePerGas         json.RawMessage `json:"maxFeePerGas"`
	MaxPriorityFeePerGas json.RawMessage `json:"maxPriorityFeePerGas"`
}

// GetQuotes requests a Relay v3 quote and maps it into the unified quote model.
func (p *Provider) GetQuotes(ctx context.Context, req models.QuoteRequest, fromChain, toChain chains.Chain, fromToken, toToken tokens.Token) ([]models.Quote, []string, error) {
	if strings.TrimSpace(p.apiKey) == "" {
		return nil, nil, fmt.Errorf("relay: SWAP_RELAY_API_KEY is required")
	}
	if fromChain.Family != chains.FamilyEVM || toChain.Family != chains.FamilyEVM {
		return nil, nil, nil
	}
	originChainID, err := relayChainID(fromChain)
	if err != nil {
		return nil, nil, err
	}
	destinationChainID, err := relayChainID(toChain)
	if err != nil {
		return nil, nil, err
	}
	originCurrency, err := relayCurrencyAddress(fromToken)
	if err != nil {
		return nil, nil, err
	}
	destinationCurrency, err := relayCurrencyAddress(toToken)
	if err != nil {
		return nil, nil, err
	}
	amountBase, err := pricing.DecimalToBaseUnits(req.Amount, fromToken.Decimals)
	if err != nil {
		return nil, nil, fmt.Errorf("relay: invalid amount: %w", err)
	}
	if amountBase == "0" {
		return nil, nil, fmt.Errorf("relay: amount must be positive")
	}
	slippage := req.Slippage
	if slippage <= 0 {
		slippage = 0.5
	}
	if slippage > 50 {
		return nil, nil, fmt.Errorf("relay: slippage must be between 0 and 50 percent")
	}

	var warnings []string
	sender := strings.TrimSpace(req.Sender)
	if sender == "" {
		sender = evmPlaceholder
		warnings = append(warnings, "relay: sender not provided; using a placeholder source address for quoting")
	}
	recipient := strings.TrimSpace(req.Recipient)
	if recipient == "" {
		if req.Sender != "" && fromChain.ID == toChain.ID {
			recipient = req.Sender
		} else {
			recipient = evmPlaceholder
			warnings = append(warnings, "relay: recipient not provided; using a placeholder destination address for quoting")
		}
	}

	bodyPayload := map[string]any{
		"user":                sender,
		"recipient":           recipient,
		"originChainId":       originChainID,
		"destinationChainId":  destinationChainID,
		"originCurrency":      originCurrency,
		"destinationCurrency": destinationCurrency,
		"amount":              amountBase,
		"tradeType":           "EXACT_INPUT",
		"slippageTolerance":   strconv.Itoa(slippageBps(slippage)),
	}
	payload, err := json.Marshal(bodyPayload)
	if err != nil {
		return nil, nil, err
	}
	body, status, err := p.doRequest(ctx, http.MethodPost, p.baseURL+"/quote/v3", payload)
	if err != nil {
		return nil, warnings, err
	}
	if status < 200 || status >= 300 {
		msg := relayErrorMessage(body)
		if status == http.StatusTooManyRequests {
			return nil, warnings, models.RateLimited(fmt.Errorf("relay: rate limited (status 429): %s", msg))
		}
		err := fmt.Errorf("relay: quote status %d: %s", status, msg)
		if relayNoRouteStatus(status) {
			return nil, warnings, models.NoRoute(err)
		}
		return nil, warnings, err
	}
	var out relayQuoteResponse
	if err := json.Unmarshal(body, &out); err != nil {
		return nil, warnings, fmt.Errorf("relay: invalid quote response: %w", err)
	}
	q, err := relayQuoteToModel(out, body, req, fromChain, toChain, fromToken, toToken, amountBase, warnings)
	if err != nil {
		return nil, warnings, err
	}
	return []models.Quote{q}, warnings, nil
}

func relayQuoteToModel(out relayQuoteResponse, raw []byte, req models.QuoteRequest, fromChain, toChain chains.Chain, fromToken, toToken tokens.Token, requestedBase string, warnings []string) (models.Quote, error) {
	amountInBase := strings.TrimSpace(out.Details.CurrencyIn.Amount)
	if amountInBase == "" {
		amountInBase = requestedBase
	}
	amountIn, err := pricing.NormalizeDecimalString(req.Amount)
	if err != nil {
		amountIn = strings.TrimSpace(req.Amount)
	}
	amountOutBase := strings.TrimSpace(out.Details.CurrencyOut.Amount)
	if amountOutBase == "" || !pricing.IsBaseUnits(amountOutBase) {
		return models.Quote{}, fmt.Errorf("relay: response missing details.currencyOut.amount")
	}
	amountOut, err := pricing.BaseUnitsToDecimal(amountOutBase, toToken.Decimals)
	if err != nil {
		return models.Quote{}, fmt.Errorf("relay: invalid output amount: %w", err)
	}
	minRaw := strings.TrimSpace(out.Details.CurrencyOut.MinimumAmount)
	if minRaw == "" {
		minRaw = amountOutBase
	}
	amountOutMin, err := pricing.BaseUnitsToDecimal(minRaw, toToken.Decimals)
	if err != nil {
		amountOutMin = ""
	}

	gasUSD := absDecimal(transaction.RawString(out.Fees.Execution.USD))
	if out.OriginGas != nil {
		if v := absDecimal(transaction.RawString(out.OriginGas.AmountUSD)); v != "" {
			gasUSD = v
		}
	}
	protocolUSD := sumDecimals(
		absDecimal(transaction.RawString(out.Fees.Swap.USD)),
		absDecimal(transaction.RawString(out.Fees.Platform.USD)),
		absDecimal(transaction.RawString(out.Fees.App.USD)),
	)
	fees := models.FeeBreakdown{
		GasRaw:         strings.TrimSpace(out.Fees.Execution.Amount),
		GasUSD:         gasUSD,
		ProtocolFeeUSD: protocolUSD,
		TotalUSD:       sumDecimals(gasUSD, protocolUSD),
	}

	quoteWarnings := append([]string(nil), warnings...)
	for _, w := range out.Warnings {
		if msg := strings.TrimSpace(w.Message); msg != "" {
			quoteWarnings = append(quoteWarnings, "relay: "+msg)
		}
	}
	var mainTx json.RawMessage
	approvalCount := 0
	mainCount := 0
	unsupported := ""
	for _, step := range out.Steps {
		switch strings.ToLower(strings.TrimSpace(step.Kind)) {
		case "transaction":
			if strings.EqualFold(strings.TrimSpace(step.ID), "approve") {
				approvalCount++
				continue
			}
			mainCount++
			if mainCount == 1 {
				mainTx = append(json.RawMessage(nil), step.Data...)
			}
		case "signature":
			unsupported = "signature"
		default:
			if unsupported == "" {
				unsupported = step.Kind
			}
		}
	}
	executable := unsupported == "" && mainCount == 1 && approvalCount <= 1 && len(mainTx) > 0
	risk := models.RiskAssessment{Level: "low"}
	if executable {
		var txData relayTxData
		if err := json.Unmarshal(mainTx, &txData); err != nil {
			executable = false
			risk = models.RiskAssessment{Level: "medium", Flags: []string{"invalid_transaction_request"}}
			quoteWarnings = append(quoteWarnings, "relay: quote returned an invalid transaction step")
		} else if transaction.RawString(txData.To) == "" || transaction.RawString(txData.Data) == "" {
			executable = false
			risk = models.RiskAssessment{Level: "medium", Flags: []string{"missing_transaction_request"}}
			quoteWarnings = append(quoteWarnings, "relay: quote transaction step is missing to/data")
		}
	} else {
		risk = models.RiskAssessment{Level: "medium", Flags: []string{"unsupported_steps"}}
		switch {
		case unsupported == "signature":
			quoteWarnings = append(quoteWarnings, "relay: signature steps are not supported by the wallet flow yet")
		case unsupported != "":
			quoteWarnings = append(quoteWarnings, fmt.Sprintf("relay: unsupported step kind %q", unsupported))
		case approvalCount > 1:
			quoteWarnings = append(quoteWarnings, "relay: multiple approval steps are not supported")
		case mainCount != 1:
			quoteWarnings = append(quoteWarnings, "relay: quote does not contain exactly one executable transaction")
		}
	}

	now := time.Now().UTC()
	expires := now.Add(60 * time.Second)
	id := strings.TrimSpace(out.RequestID)
	if id == "" {
		id = fmt.Sprintf("quote-%d", now.UnixNano())
	} else {
		id = "relay-" + id
	}
	eta := out.Details.TimeEstimate
	if eta <= 0 {
		eta = 10
	}
	quote := models.Quote{
		ID:                 id,
		Provider:           "relay",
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
		AmountInUSD:        transaction.RawString(out.Details.CurrencyIn.AmountUSD),
		AmountOutUSD:       transaction.RawString(out.Details.CurrencyOut.AmountUSD),
		AmountOutMin:       amountOutMin,
		NetAmountOutUSD:    transaction.RawString(out.Details.CurrencyOut.AmountUSD),
		Fees:               fees,
		ETA:                eta,
		Route: []models.RouteStep{{
			Type:        "bridge",
			Provider:    "Relay",
			FromChainID: fromChain.ID,
			ToChainID:   toChain.ID,
			FromToken:   fromToken.Symbol,
			ToToken:     toToken.Symbol,
			AmountIn:    amountIn,
			AmountOut:   amountOut,
			ETA:         eta,
		}},
		TX:        mainTx,
		Risk:      risk,
		Warnings:  quoteWarnings,
		ExpiresAt: &expires,
		Raw:       append(json.RawMessage(nil), raw...),
	}
	return quote, nil
}

// BuildSwap re-quotes with real wallet addresses and builds the EVM approval
// (when present) and swap transaction from Relay's step list.
func (p *Provider) BuildSwap(ctx context.Context, req models.SwapBuildRequest, fromChain, toChain chains.Chain, fromToken, toToken tokens.Token) (models.SwapBuildResponse, []string, error) {
	if strings.TrimSpace(p.apiKey) == "" {
		return models.SwapBuildResponse{}, nil, fmt.Errorf("relay: SWAP_RELAY_API_KEY is required")
	}
	if fromChain.Family != chains.FamilyEVM || toChain.Family != chains.FamilyEVM {
		return models.SwapBuildResponse{}, nil, fmt.Errorf("relay: only EVM source and destination chains are supported currently")
	}
	qreq := req.QuoteRequest
	sender := strings.TrimSpace(qreq.Sender)
	recipient := strings.TrimSpace(qreq.Recipient)
	if sender == "" || recipient == "" {
		return models.SwapBuildResponse{}, nil, fmt.Errorf("relay: sender and recipient are required to build a swap")
	}
	quotes, warnings, err := p.GetQuotes(ctx, qreq, fromChain, toChain, fromToken, toToken)
	if err != nil {
		return models.SwapBuildResponse{}, warnings, err
	}
	if len(quotes) == 0 {
		return models.SwapBuildResponse{}, warnings, fmt.Errorf("relay: no quote available")
	}
	q := quotes[0]
	if len(q.Raw) == 0 {
		return models.SwapBuildResponse{}, warnings, fmt.Errorf("relay: quote is missing raw response")
	}
	var rawQuote relayQuoteResponse
	if err := json.Unmarshal(q.Raw, &rawQuote); err != nil {
		return models.SwapBuildResponse{}, warnings, fmt.Errorf("relay: invalid raw quote: %w", err)
	}

	var approval *models.ApprovalPayload
	var mainTx *models.TransactionPayload
	approvalCount := 0
	for _, step := range rawQuote.Steps {
		kind := strings.ToLower(strings.TrimSpace(step.Kind))
		if kind == "signature" {
			return models.SwapBuildResponse{}, warnings, fmt.Errorf("relay: signature steps are not supported by the wallet flow yet")
		}
		if kind != "transaction" {
			return models.SwapBuildResponse{}, warnings, fmt.Errorf("relay: unsupported step kind %q", step.Kind)
		}
		var data relayTxData
		if err := json.Unmarshal(step.Data, &data); err != nil {
			return models.SwapBuildResponse{}, warnings, fmt.Errorf("relay: invalid step data: %w", err)
		}
		to := transaction.RawString(data.To)
		calldata := transaction.RawString(data.Data)
		if to == "" || calldata == "" {
			return models.SwapBuildResponse{}, warnings, fmt.Errorf("relay: transaction step missing to/data")
		}
		chainID := transaction.NormalizeDecimal(transaction.RawString(data.ChainID))
		if chainID == "" {
			chainID = fromChain.EVMChainID
		}
		if chainID != fromChain.EVMChainID {
			return models.SwapBuildResponse{}, warnings, fmt.Errorf("relay: transaction chainId %s does not match source chain %s", chainID, fromChain.EVMChainID)
		}
		tx := transaction.EVM(
			chainID,
			sender,
			to,
			calldata,
			transaction.RawString(data.Value),
			transaction.RawString(data.Gas),
			"",
			transaction.RawString(data.MaxFeePerGas),
			transaction.RawString(data.MaxPriorityFeePerGas),
		)
		tx.Raw = append(json.RawMessage(nil), step.Data...)
		if strings.EqualFold(strings.TrimSpace(step.ID), "approve") {
			approvalCount++
			if approvalCount > 1 {
				return models.SwapBuildResponse{}, warnings, fmt.Errorf("relay: multiple approval steps are not supported")
			}
			approval = &models.ApprovalPayload{
				Token:       to,
				Spender:     decodeApproveSpender(calldata),
				Transaction: tx,
			}
			continue
		}
		if mainTx != nil {
			return models.SwapBuildResponse{}, warnings, fmt.Errorf("relay: multiple swap transaction steps are not supported")
		}
		txCopy := tx
		mainTx = &txCopy
	}
	if mainTx == nil {
		return models.SwapBuildResponse{}, warnings, fmt.Errorf("relay: quote has no executable transaction step")
	}

	now := time.Now().UTC()
	expires := now.Add(60 * time.Second)
	if q.ExpiresAt != nil {
		expires = *q.ExpiresAt
	}
	providerRequestID := strings.TrimSpace(rawQuote.RequestID)
	if providerRequestID == "" {
		providerRequestID = strings.TrimPrefix(q.ID, "relay-")
	}
	resp := models.SwapBuildResponse{
		Provider:          "relay",
		ProviderType:      "crosschain",
		QuoteID:           q.ID,
		ProviderRequestID: providerRequestID,
		Bridge:            "Relay",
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
		Transaction:       *mainTx,
		ExpiresAt:         &expires,
		Warnings:          append([]string(nil), q.Warnings...),
		Raw:               append(json.RawMessage(nil), q.Raw...),
	}
	return resp, warnings, nil
}

type relayStatusResponse struct {
	Status             string   `json:"status"`
	Details            string   `json:"details"`
	InTxHashes         []string `json:"inTxHashes"`
	TxHashes           []string `json:"txHashes"`
	UpdatedAt          int64    `json:"updatedAt"`
	OriginChainID      int64    `json:"originChainId"`
	DestinationChainID int64    `json:"destinationChainId"`
	FailReason         string   `json:"failReason"`
	RefundFailReason   string   `json:"refundFailReason"`
	RevertReason       string   `json:"revertReason"`
}

// GetStatus polls Relay's intent status endpoint using provider_request_id.
func (p *Provider) GetStatus(ctx context.Context, req models.SwapStatusRequest) (models.SwapStatusResponse, error) {
	requestID := strings.TrimSpace(req.ProviderRequestID)
	if requestID == "" {
		return models.SwapStatusResponse{}, fmt.Errorf("relay: provider_request_id (requestId) is required for status tracking")
	}
	endpoint := p.baseURL + "/intents/status/v3?requestId=" + url.QueryEscape(requestID)
	body, status, err := p.doRequest(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return models.SwapStatusResponse{}, err
	}
	now := time.Now().UTC()
	base := models.SwapStatusResponse{
		Provider:          "relay",
		TxHash:            strings.TrimSpace(req.TxHash),
		ProviderRequestID: requestID,
		Bridge:            firstNonEmpty(req.Bridge, "Relay"),
		FromChainID:       strings.TrimSpace(req.FromChainID),
		ToChainID:         strings.TrimSpace(req.ToChainID),
		Tool:              "Relay",
		UpdatedAt:         now,
		Raw:               append(json.RawMessage(nil), body...),
	}
	if status == http.StatusNotFound {
		base.Status = models.SwapStatusNotFound
		base.Substatus = "request_not_found"
		base.SubstatusMessage = "Waiting for Relay to index the swap."
		return base, nil
	}
	if status < 200 || status >= 300 {
		msg := relayErrorMessage(body)
		if status == http.StatusTooManyRequests {
			return models.SwapStatusResponse{}, models.RateLimited(fmt.Errorf("relay: rate limited (status 429): %s", msg))
		}
		return models.SwapStatusResponse{}, fmt.Errorf("relay: status %d: %s", status, msg)
	}
	var out relayStatusResponse
	if err := json.Unmarshal(body, &out); err != nil {
		return models.SwapStatusResponse{}, fmt.Errorf("relay: invalid status response: %w", err)
	}
	normalized, substatus, message := normalizeRelayStatus(out)
	base.Status = normalized
	base.Substatus = substatus
	base.SubstatusMessage = message
	if normalized == models.SwapStatusFailed {
		base.Error = firstNonEmpty(out.RefundFailReason, out.FailReason, out.RevertReason, out.Details, message)
	}
	if out.UpdatedAt > 0 {
		if out.UpdatedAt > 1_000_000_000_000 {
			base.UpdatedAt = time.UnixMilli(out.UpdatedAt).UTC()
		} else {
			base.UpdatedAt = time.Unix(out.UpdatedAt, 0).UTC()
		}
	}
	originChainID := chainIDFromRelayNumber(out.OriginChainID)
	if originChainID == "" {
		originChainID = base.FromChainID
	}
	destinationChainID := chainIDFromRelayNumber(out.DestinationChainID)
	if destinationChainID == "" {
		destinationChainID = base.ToChainID
	}
	if originChainID != "" {
		base.FromChainID = originChainID
	}
	if destinationChainID != "" {
		base.ToChainID = destinationChainID
	}
	if len(out.InTxHashes) > 0 && strings.TrimSpace(out.InTxHashes[0]) != "" {
		hash := strings.TrimSpace(out.InTxHashes[0])
		base.Sending = &models.TransactionStatus{
			ChainID: originChainID,
			TxHash:  hash,
			TxLink:  explorerTxLink(originChainID, hash),
		}
		if base.TxHash == "" {
			base.TxHash = hash
		}
	} else if base.TxHash != "" {
		base.Sending = &models.TransactionStatus{
			ChainID: originChainID,
			TxHash:  base.TxHash,
			TxLink:  explorerTxLink(originChainID, base.TxHash),
		}
	}
	if len(out.TxHashes) > 0 && strings.TrimSpace(out.TxHashes[0]) != "" {
		hash := strings.TrimSpace(out.TxHashes[0])
		base.Receiving = &models.TransactionStatus{
			ChainID: destinationChainID,
			TxHash:  hash,
			TxLink:  explorerTxLink(destinationChainID, hash),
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
		reader = bytes.NewReader(payload)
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
	resp, err := p.client.Do(httpReq)
	if err != nil {
		return nil, 0, fmt.Errorf("relay: request failed: %w", err)
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(io.LimitReader(resp.Body, 4<<20))
	if err != nil {
		return nil, resp.StatusCode, fmt.Errorf("relay: read response: %w", err)
	}
	return body, resp.StatusCode, nil
}

func normalizeRelayStatus(out relayStatusResponse) (string, string, string) {
	raw := strings.ToLower(strings.TrimSpace(out.Status))
	switch raw {
	case "success":
		return models.SwapStatusDone, "success", "Cross-chain swap completed."
	case "refund":
		return models.SwapStatusFailed, "refund", "Swap was refunded on the origin chain."
	case "failure":
		if strings.TrimSpace(out.RefundFailReason) != "" {
			return models.SwapStatusFailed, "failure", "Relay fill failed and refund requires attention."
		}
		return models.SwapStatusPending, "failure", "Relay fill failed; retry or refund may still complete."
	case "waiting", "depositing", "pending", "submitted":
		return models.SwapStatusPending, raw, "Cross-chain swap in progress."
	default:
		return models.SwapStatusUnknown, raw, "Status is temporarily unavailable."
	}
}

func relayChainID(c chains.Chain) (int, error) {
	if c.Family != chains.FamilyEVM {
		return 0, fmt.Errorf("relay: chain %s (%s) is not supported", c.Name, c.Family)
	}
	id, err := strconv.Atoi(strings.TrimSpace(c.EVMChainID))
	if err != nil || id <= 0 {
		return 0, fmt.Errorf("relay: chain %s has invalid EVM chain id", c.Name)
	}
	return id, nil
}

func relayCurrencyAddress(t tokens.Token) (string, error) {
	if t.IsNative() {
		return evmNativeAddress, nil
	}
	addr := strings.TrimSpace(t.Address)
	if addr == "" {
		return "", fmt.Errorf("relay: token %s has no address", t.Symbol)
	}
	return addr, nil
}

func chainIDFromRelayNumber(id int64) string {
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

func slippageBps(percent float64) int {
	bps := int(math.Round(percent * 100))
	if bps < 1 {
		return 1
	}
	if bps > 5000 {
		return 5000
	}
	return bps
}

func relayErrorMessage(body []byte) string {
	var env struct {
		Message   string `json:"message"`
		Error     string `json:"error"`
		ErrorCode string `json:"errorCode"`
	}
	if err := json.Unmarshal(body, &env); err == nil {
		if msg := firstNonEmpty(env.Message, env.Error, env.ErrorCode); msg != "" {
			return msg
		}
	}
	msg := strings.TrimSpace(string(body))
	if len(msg) > 300 {
		msg = msg[:300] + "..."
	}
	return msg
}

func decodeApproveSpender(calldata string) string {
	data := strings.TrimSpace(calldata)
	if !strings.HasPrefix(strings.ToLower(data), "0x095ea7b3") {
		return ""
	}
	hexPart := data[10:]
	if len(hexPart) < 64 {
		return ""
	}
	spender := "0x" + hexPart[24:64]
	if !isEVMAddress(spender) {
		return ""
	}
	return spender
}

func isEVMAddress(address string) bool {
	if len(address) != 42 || (!strings.HasPrefix(address, "0x") && !strings.HasPrefix(address, "0X")) {
		return false
	}
	for _, r := range address[2:] {
		if !((r >= '0' && r <= '9') || (r >= 'a' && r <= 'f') || (r >= 'A' && r <= 'F')) {
			return false
		}
	}
	return true
}

func absDecimal(value string) string {
	v := strings.TrimSpace(value)
	if strings.HasPrefix(v, "-") {
		v = strings.TrimPrefix(v, "-")
	}
	return v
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

// relayNoRouteStatus reports Relay responses that mean no route exists for the
// pair rather than an outage, auth problem or rate limit.
func relayNoRouteStatus(status int) bool {
	if status >= 400 && status < 500 {
		return status != http.StatusUnauthorized &&
			status != http.StatusForbidden &&
			status != http.StatusTooManyRequests
	}
	return false
}
