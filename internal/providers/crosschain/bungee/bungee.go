// Package bungee implements cross-chain quotes, swap building and status
// tracking through Socket's Swap V3 API (Bungee).
package bungee

import (
	"context"
	"encoding/base64"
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

	socketNativeAddress       = "0xeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeee"
	socketNativeSolanaAddress = "So11111111111111111111111111111111111111112"
	evmPlaceholder            = "0x000000000000000000000000000000000000dEaD"
	solanaPlaceholder         = "9WzDXwBbmkg8ZTbNMqUxvQRAyrZzDsGYdLVL9zYtAWWM"
	socketSolanaChainID       = "89999"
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

type socketTxData struct {
	Kind   string          `json:"kind"`
	Object json.RawMessage `json:"object"`
}

type socketRoute struct {
	UserOp        string       `json:"userOp"`
	QuoteID       string       `json:"quoteId"`
	ExpiresAt     int64        `json:"expiresAt"`
	Output        socketOutput `json:"output"`
	EstimatedTime float64      `json:"estimatedTime"`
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
	TxData socketTxData `json:"txData"`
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
	Kind   string          `json:"kind"`
	Object json.RawMessage `json:"object"`
}

type rawSocketEvmTx struct {
	ChainID json.RawMessage `json:"chainId"`
	To      json.RawMessage `json:"to"`
	Data    json.RawMessage `json:"data"`
	Value   json.RawMessage `json:"value"`
}

type socketSVMKey struct {
	Pubkey     string `json:"pubkey"`
	IsSigner   bool   `json:"isSigner"`
	IsWritable bool   `json:"isWritable"`
}

type socketSVMInstruction struct {
	ProgramID string          `json:"programId"`
	Keys      []socketSVMKey  `json:"keys"`
	Data      json.RawMessage `json:"data"`
}

type socketSVMInstructionData struct {
	Instructions []socketSVMInstruction `json:"instructions"`
	LookupTables []string               `json:"lookupTables"`
	Signers      []json.RawMessage      `json:"signers"`
}

type socketSVMObject struct {
	ChainID            json.RawMessage        `json:"chainId"`
	Data               json.RawMessage        `json:"data"`
	Instructions       []socketSVMInstruction `json:"instructions"`
	LookupTables       []string               `json:"lookupTables"`
	Signers            []json.RawMessage      `json:"signers"`
	TransactionVersion string                 `json:"transactionVersion"`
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
	if !socketChainSupported(fromChain) || !socketChainSupported(toChain) {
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
		sender = placeholderForChain(fromChain)
		warnings = append(warnings, "bungee: sender not provided; using a placeholder source address for quoting")
	}
	recipient := strings.TrimSpace(req.Recipient)
	if recipient == "" {
		if req.Sender != "" && fromChain.ID == toChain.ID {
			recipient = req.Sender
		} else {
			recipient = placeholderForChain(toChain)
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
	if fromChain.Family == chains.FamilySolana {
		params.Set("solanaTxVersion", "v0")
	}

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
			return nil, warnings, models.RateLimited(fmt.Errorf("bungee: rate limited (status 429): %s", msg))
		}
		err := fmt.Errorf("bungee: quote status %d: %s", status, msg)
		if bungeeNoRouteStatus(status) {
			return nil, warnings, models.NoRoute(err)
		}
		return nil, warnings, err
	}
	var out socketEnvelope
	if err := json.Unmarshal(body, &out); err != nil {
		return nil, warnings, fmt.Errorf("bungee: invalid quote response: %w", err)
	}
	if !out.Success {
		err := fmt.Errorf("bungee: quote error: %s", firstNonEmpty(out.Message, "unknown error"))
		if strings.Contains(strings.ToLower(out.Message), "no route") {
			return nil, warnings, models.NoRoute(err)
		}
		return nil, warnings, err
	}
	route, ok := selectSocketRoute(out.Result.Routes)
	if !ok {
		return nil, warnings, models.NoRoute(fmt.Errorf("bungee: no routes available"))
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

	executable, txIssues, flag := validateRouteTxData(route.TxData, fromChain)
	var tx json.RawMessage
	quoteWarnings := append([]string(nil), warnings...)
	quoteWarnings = append(quoteWarnings, txIssues...)
	risk := models.RiskAssessment{Level: "low"}
	if !executable {
		risk = models.RiskAssessment{Level: "medium", Flags: []string{flag}}
	} else if encoded, err := json.Marshal(route.TxData); err == nil {
		tx = encoded
	} else {
		executable = false
		risk = models.RiskAssessment{Level: "medium", Flags: []string{"invalid_transaction_request"}}
		quoteWarnings = append(quoteWarnings, "bungee: failed to encode transaction payload")
	}

	now := time.Now().UTC()
	expires := now.Add(60 * time.Second)
	if route.ExpiresAt > 0 {
		expires = time.Unix(route.ExpiresAt, 0).UTC()
	}
	eta := int(math.Round(route.EstimatedTime))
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
	if fromChain.Family == chains.FamilyEVM && route.Approval != nil && !fromToken.IsNative() {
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

// BuildSwap re-quotes with real wallet addresses and builds the approval and
// swap transaction for the selected Socket route.
func (p *Provider) BuildSwap(ctx context.Context, req models.SwapBuildRequest, fromChain, toChain chains.Chain, fromToken, toToken tokens.Token) (models.SwapBuildResponse, []string, error) {
	if !socketChainSupported(fromChain) || !socketChainSupported(toChain) {
		return models.SwapBuildResponse{}, nil, fmt.Errorf("bungee: only EVM and Solana chains are supported")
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

	var tx models.TransactionPayload
	var approval *models.ApprovalPayload
	if fromChain.Family == chains.FamilySolana {
		tx, err = buildSolanaTransactionPayload(rawTx.Kind, rawTx.Object, fromChain, sender, q.TX)
		if err != nil {
			return models.SwapBuildResponse{}, warnings, err
		}
	} else {
		if rawTx.Kind != "evm_tx" {
			return models.SwapBuildResponse{}, warnings, fmt.Errorf("bungee: unsupported transaction kind %q", rawTx.Kind)
		}
		var evmTx rawSocketEvmTx
		if err := json.Unmarshal(rawTx.Object, &evmTx); err != nil {
			return models.SwapBuildResponse{}, warnings, fmt.Errorf("bungee: invalid EVM transaction payload: %w", err)
		}
		to := transaction.RawString(evmTx.To)
		if to == "" {
			return models.SwapBuildResponse{}, warnings, fmt.Errorf("bungee: transaction missing to")
		}
		chainID := transaction.NormalizeDecimal(transaction.RawString(evmTx.ChainID))
		if chainID == "" {
			chainID = fromChain.EVMChainID
		}
		if chainID != fromChain.EVMChainID {
			return models.SwapBuildResponse{}, warnings, fmt.Errorf("bungee: transaction chainId %s does not match source chain %s", chainID, fromChain.EVMChainID)
		}
		data := transaction.RawString(evmTx.Data)
		if data == "" {
			return models.SwapBuildResponse{}, warnings, fmt.Errorf("bungee: transaction missing data")
		}
		tx = transaction.EVM(
			chainID,
			sender,
			to,
			data,
			transaction.RawString(evmTx.Value),
			"", "", "", "",
		)
		tx.Raw = append(json.RawMessage(nil), q.TX...)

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

func validateRouteTxData(txData socketTxData, fromChain chains.Chain) (bool, []string, string) {
	switch txData.Kind {
	case "evm_tx":
		if fromChain.Family != chains.FamilyEVM {
			return false, []string{"bungee: selected route returned an EVM transaction for a non-EVM source chain"}, "unsupported_transaction_kind"
		}
		var obj struct {
			To   string `json:"to"`
			Data string `json:"data"`
		}
		if err := json.Unmarshal(txData.Object, &obj); err != nil || strings.TrimSpace(obj.To) == "" || strings.TrimSpace(obj.Data) == "" {
			return false, []string{"bungee: selected route does not include a valid EVM transaction"}, "missing_transaction_request"
		}
		return true, nil, ""
	case "svm_instructions", "svm_tx":
		if fromChain.Family != chains.FamilySolana {
			return false, []string{"bungee: selected route returned Solana instructions for a non-Solana source chain"}, "unsupported_transaction_kind"
		}
		obj, err := parseSocketSVMObject(txData.Object)
		if err != nil {
			return false, []string{"bungee: invalid Solana instruction payload: " + err.Error()}, "invalid_transaction_request"
		}
		data, ok, err := extractSocketSVMInstructionData(obj)
		if err != nil || !ok || len(data.Instructions) == 0 {
			return false, []string{"bungee: selected route is missing Solana instructions"}, "missing_transaction_request"
		}
		instructions, lookups, signers, err := normalizeSocketSVMData(data)
		if err != nil {
			return false, []string{"bungee: invalid Solana instruction payload: " + err.Error()}, "invalid_transaction_request"
		}
		if err := transaction.ValidateSolanaInstructions(instructions, lookups, signers); err != nil {
			return false, []string{"bungee: invalid Solana instruction payload: " + err.Error()}, "invalid_transaction_request"
		}
		return true, nil, ""
	case "svm_versioned_tx":
		if fromChain.Family != chains.FamilySolana {
			return false, []string{"bungee: selected route returned a Solana transaction for a non-Solana source chain"}, "unsupported_transaction_kind"
		}
		obj, err := parseSocketSVMObject(txData.Object)
		if err != nil {
			return false, []string{"bungee: invalid Solana transaction payload: " + err.Error()}, "invalid_transaction_request"
		}
		if strings.EqualFold(strings.TrimSpace(obj.TransactionVersion), "v1") {
			return false, []string{"bungee: Solana v1 transactions are not supported by this wallet flow"}, "unsupported_transaction_kind"
		}
		if data := transaction.RawString(obj.Data); data != "" {
			raw, err := base64.StdEncoding.DecodeString(data)
			if err != nil || len(raw) < 100 {
				return false, []string{"bungee: selected route does not include a valid serialized Solana transaction"}, "missing_transaction_request"
			}
			return true, nil, ""
		}
		data, ok, err := extractSocketSVMInstructionData(obj)
		if err != nil || !ok || len(data.Instructions) == 0 {
			return false, []string{"bungee: selected route does not include Solana transaction data"}, "missing_transaction_request"
		}
		instructions, lookups, signers, err := normalizeSocketSVMData(data)
		if err != nil {
			return false, []string{"bungee: invalid Solana instruction payload: " + err.Error()}, "invalid_transaction_request"
		}
		if err := transaction.ValidateSolanaInstructions(instructions, lookups, signers); err != nil {
			return false, []string{"bungee: invalid Solana instruction payload: " + err.Error()}, "invalid_transaction_request"
		}
		return true, nil, ""
	default:
		return false, []string{fmt.Sprintf("bungee: selected route uses unsupported txData.kind %q", txData.Kind)}, "unsupported_transaction_kind"
	}
}

func parseSocketSVMObject(raw json.RawMessage) (socketSVMObject, error) {
	var obj socketSVMObject
	if err := json.Unmarshal(raw, &obj); err != nil {
		return socketSVMObject{}, err
	}
	return obj, nil
}

func extractSocketSVMInstructionData(obj socketSVMObject) (socketSVMInstructionData, bool, error) {
	trimmed := strings.TrimSpace(string(obj.Data))
	if strings.HasPrefix(trimmed, "{") {
		var data socketSVMInstructionData
		if err := json.Unmarshal(obj.Data, &data); err != nil {
			return socketSVMInstructionData{}, false, err
		}
		if len(data.Instructions) == 0 && len(obj.Instructions) > 0 {
			data.Instructions = obj.Instructions
		}
		if len(data.LookupTables) == 0 && len(obj.LookupTables) > 0 {
			data.LookupTables = obj.LookupTables
		}
		if len(data.Signers) == 0 && len(obj.Signers) > 0 {
			data.Signers = obj.Signers
		}
		return data, len(data.Instructions) > 0, nil
	}
	data := socketSVMInstructionData{
		Instructions: obj.Instructions,
		LookupTables: obj.LookupTables,
		Signers:      obj.Signers,
	}
	return data, len(data.Instructions) > 0, nil
}

func normalizeSocketSVMData(data socketSVMInstructionData) ([]models.SolanaInstruction, []string, []string, error) {
	instructions := make([]models.SolanaInstruction, 0, len(data.Instructions))
	for i, ix := range data.Instructions {
		keys := make([]models.SolanaInstructionKey, 0, len(ix.Keys))
		for _, key := range ix.Keys {
			keys = append(keys, models.SolanaInstructionKey{
				Pubkey:     strings.TrimSpace(key.Pubkey),
				IsSigner:   key.IsSigner,
				IsWritable: key.IsWritable,
			})
		}
		rawData, err := normalizeSVMInstructionData(ix.Data)
		if err != nil {
			return nil, nil, nil, fmt.Errorf("instruction %d data: %w", i, err)
		}
		instructions = append(instructions, models.SolanaInstruction{
			ProgramID: strings.TrimSpace(ix.ProgramID),
			Keys:      keys,
			Data:      rawData,
		})
	}
	lookups := make([]string, 0, len(data.LookupTables))
	for _, table := range data.LookupTables {
		if s := strings.TrimSpace(table); s != "" {
			lookups = append(lookups, s)
		}
	}
	signers, err := normalizeSVMSigners(data.Signers)
	if err != nil {
		return nil, nil, nil, err
	}
	return instructions, lookups, signers, nil
}

func normalizeSVMInstructionData(raw json.RawMessage) (string, error) {
	trimmed := strings.TrimSpace(string(raw))
	if trimmed == "" || trimmed == "null" {
		return "", nil
	}
	if strings.HasPrefix(trimmed, `"`) {
		var encoded string
		if err := json.Unmarshal(raw, &encoded); err != nil {
			return "", err
		}
		encoded = strings.TrimSpace(encoded)
		if encoded == "" {
			return "", nil
		}
		if _, err := base64.StdEncoding.DecodeString(encoded); err != nil {
			return "", fmt.Errorf("data must be valid base64: %w", err)
		}
		return encoded, nil
	}
	var numbers []int
	if err := json.Unmarshal(raw, &numbers); err != nil {
		return "", fmt.Errorf("data must be a byte array or base64 string: %w", err)
	}
	bytes := make([]byte, len(numbers))
	for i, n := range numbers {
		if n < 0 || n > 255 {
			return "", fmt.Errorf("data byte %d is out of range", i)
		}
		bytes[i] = byte(n)
	}
	return base64.StdEncoding.EncodeToString(bytes), nil
}

func normalizeSVMSigners(rawSigners []json.RawMessage) ([]string, error) {
	signers := make([]string, 0, len(rawSigners))
	for i, raw := range rawSigners {
		trimmed := strings.TrimSpace(string(raw))
		if trimmed == "" || trimmed == "null" {
			continue
		}
		if strings.HasPrefix(trimmed, `"`) {
			var encoded string
			if err := json.Unmarshal(raw, &encoded); err != nil {
				return nil, fmt.Errorf("signer %d: %w", i, err)
			}
			encoded = strings.TrimSpace(encoded)
			if _, err := base64.StdEncoding.DecodeString(encoded); err != nil {
				return nil, fmt.Errorf("signer %d must be valid base64: %w", i, err)
			}
			signers = append(signers, encoded)
			continue
		}
		var numbers []int
		if err := json.Unmarshal(raw, &numbers); err != nil {
			return nil, fmt.Errorf("signer %d must be a byte array or base64 string: %w", i, err)
		}
		bytes := make([]byte, len(numbers))
		for j, n := range numbers {
			if n < 0 || n > 255 {
				return nil, fmt.Errorf("signer %d byte %d is out of range", i, j)
			}
			bytes[j] = byte(n)
		}
		signers = append(signers, base64.StdEncoding.EncodeToString(bytes))
	}
	return signers, nil
}

func buildSolanaTransactionPayload(kind string, object json.RawMessage, fromChain chains.Chain, sender string, rawTx json.RawMessage) (models.TransactionPayload, error) {
	obj, err := parseSocketSVMObject(object)
	if err != nil {
		return models.TransactionPayload{}, fmt.Errorf("bungee: invalid Solana transaction payload: %w", err)
	}
	if kind == "svm_versioned_tx" {
		if strings.EqualFold(strings.TrimSpace(obj.TransactionVersion), "v1") {
			return models.TransactionPayload{}, fmt.Errorf("bungee: Solana v1 transactions are not supported by this wallet flow")
		}
		if data := transaction.RawString(obj.Data); data != "" {
			payload := models.TransactionPayload{
				Type:     "solana",
				ChainID:  fromChain.ID,
				From:     sender,
				Data:     data,
				Encoding: "base64",
				Raw:      append(json.RawMessage(nil), rawTx...),
			}
			if err := transaction.ValidateSolanaTransaction(payload, fromChain.ID); err != nil {
				return models.TransactionPayload{}, fmt.Errorf("bungee: invalid Solana transaction: %w", err)
			}
			return payload, nil
		}
	}
	if kind != "svm_instructions" && kind != "svm_tx" && kind != "svm_versioned_tx" {
		return models.TransactionPayload{}, fmt.Errorf("bungee: unsupported transaction kind %q", kind)
	}
	data, ok, err := extractSocketSVMInstructionData(obj)
	if err != nil {
		return models.TransactionPayload{}, fmt.Errorf("bungee: invalid Solana instruction payload: %w", err)
	}
	if !ok || len(data.Instructions) == 0 {
		return models.TransactionPayload{}, fmt.Errorf("bungee: selected route is missing Solana instructions")
	}
	instructions, lookups, signers, err := normalizeSocketSVMData(data)
	if err != nil {
		return models.TransactionPayload{}, fmt.Errorf("bungee: invalid Solana instruction payload: %w", err)
	}
	if err := transaction.ValidateSolanaInstructions(instructions, lookups, signers); err != nil {
		return models.TransactionPayload{}, fmt.Errorf("bungee: invalid Solana instructions: %w", err)
	}
	return models.TransactionPayload{
		Type:               "solana",
		ChainID:            fromChain.ID,
		From:               sender,
		SolanaInstructions: instructions,
		SolanaLookupTables: lookups,
		SolanaSigners:      signers,
		Raw:                append(json.RawMessage(nil), rawTx...),
	}, nil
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
			return models.SwapStatusResponse{}, models.RateLimited(fmt.Errorf("bungee: rate limited (status 429): %s", msg))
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

func socketChainSupported(c chains.Chain) bool {
	return c.Family == chains.FamilyEVM || c.Family == chains.FamilySolana
}

// bungeeNoRouteStatus reports Socket responses that mean no route exists for
// the pair rather than an outage, auth problem or rate limit.
func bungeeNoRouteStatus(status int) bool {
	if status >= 400 && status < 500 {
		return status != http.StatusUnauthorized &&
			status != http.StatusForbidden &&
			status != http.StatusTooManyRequests
	}
	return false
}

func socketChainID(c chains.Chain) (string, error) {
	switch c.Family {
	case chains.FamilySolana:
		return socketSolanaChainID, nil
	case chains.FamilyEVM:
		id := strings.TrimSpace(c.EVMChainID)
		if id == "" {
			return "", fmt.Errorf("bungee: chain %s has no EVM chain id", c.Name)
		}
		return id, nil
	default:
		return "", fmt.Errorf("bungee: chain %s (%s) is not supported", c.Name, c.Family)
	}
}

func placeholderForChain(c chains.Chain) string {
	if c.Family == chains.FamilySolana {
		return solanaPlaceholder
	}
	return evmPlaceholder
}

func socketTokenAddress(t tokens.Token) (string, error) {
	if t.IsNative() {
		if c, ok := chains.ByID(t.ChainID); ok && c.Family == chains.FamilySolana {
			return socketNativeSolanaAddress, nil
		}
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
		Title   string `json:"title"`
		Detail  string `json:"detail"`
		Error   string `json:"error"`
	}
	if err := json.Unmarshal(body, &env); err == nil {
		if msg := strings.TrimSpace(env.Message); msg != "" {
			return msg
		}
		if title := strings.TrimSpace(env.Title); title != "" {
			return title
		}
		if detail := strings.TrimSpace(env.Detail); detail != "" {
			return detail
		}
		if msg := strings.TrimSpace(env.Error); msg != "" {
			return msg
		}
	}
	msg := strings.TrimSpace(string(body))
	if len(msg) > 200 {
		msg = msg[:200] + "..."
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
