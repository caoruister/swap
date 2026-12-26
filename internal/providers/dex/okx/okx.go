// Package okx implements same-chain EVM quotes, swap building and status
// lookups through OKX's Web3 DEX aggregator API (v6).
package okx

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"log"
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
	defaultBaseURL = "https://web3.okx.com"
	defaultTimeout = 20 * time.Second
	userAgent      = "Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) swap-backend/1.0"

	quotePath   = "/api/v6/dex/aggregator/quote"
	swapPath    = "/api/v6/dex/aggregator/swap"
	approvePath = "/api/v6/dex/aggregator/approve-transaction"
	historyPath = "/api/v6/dex/aggregator/history"

	nativeAddress = "0xeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeee"
)

// Config configures the OKX DEX aggregator provider.
type Config struct {
	BaseURL    string
	APIKey     string
	SecretKey  string
	Passphrase string
	Timeout    time.Duration
	// FeePercent is the OKX partner/referrer fee percentage (0 disables it;
	// OKX allows up to 3% on EVM chains).
	FeePercent float64
	// ReferrerAddress receives the partner fee on-chain (EVM address).
	ReferrerAddress string
	// FeeSide selects which leg pays the fee: "from" (default) charges the
	// input token via fromTokenReferrerWalletAddress, "to" charges the output
	// token via toTokenReferrerWalletAddress.
	FeeSide string
}

// ConfigFromEnv loads OKX configuration from the environment.
func ConfigFromEnv() Config {
	cfg := Config{
		BaseURL:         strings.TrimSpace(os.Getenv("SWAP_OKX_BASE_URL")),
		APIKey:          strings.TrimSpace(os.Getenv("OKX_API_KEY")),
		SecretKey:       strings.TrimSpace(os.Getenv("OKX_SECRET_KEY")),
		Passphrase:      strings.TrimSpace(os.Getenv("OKX_PASSPHRASE")),
		ReferrerAddress: strings.TrimSpace(os.Getenv("SWAP_OKX_REFERRER_ADDRESS")),
		FeeSide:         strings.TrimSpace(os.Getenv("SWAP_OKX_FEE_SIDE")),
	}
	if raw := strings.TrimSpace(os.Getenv("SWAP_OKX_TIMEOUT_MS")); raw != "" {
		if ms, err := strconv.Atoi(raw); err == nil && ms > 0 {
			cfg.Timeout = time.Duration(ms) * time.Millisecond
		}
	}
	if raw := strings.TrimSpace(os.Getenv("SWAP_OKX_FEE_PERCENT")); raw != "" {
		if v, err := strconv.ParseFloat(raw, 64); err == nil && !math.IsNaN(v) && !math.IsInf(v, 0) {
			cfg.FeePercent = v
		}
	}
	return cfg
}

// Provider implements OKX same-chain EVM quotes and swap building.
type Provider struct {
	baseURL         string
	apiKey          string
	secretKey       string
	passphrase      string
	feePercent      float64
	referrerAddress string
	feeSide         string
	client          *http.Client
	now             func() time.Time
}

// New returns a configured OKX provider.
func New(cfg Config) *Provider {
	baseURL := strings.TrimRight(strings.TrimSpace(cfg.BaseURL), "/")
	if baseURL == "" {
		baseURL = defaultBaseURL
	}
	timeout := cfg.Timeout
	if timeout <= 0 {
		timeout = defaultTimeout
	}
	feePercent := cfg.FeePercent
	if feePercent < 0 {
		feePercent = 0
	}
	if feePercent > 3 {
		log.Printf("SWAP_OKX_FEE_PERCENT %.4f exceeds the OKX 3%% cap; using 3%%", feePercent)
		feePercent = 3
	}
	referrerAddress := strings.TrimSpace(cfg.ReferrerAddress)
	feeSide := strings.ToLower(strings.TrimSpace(cfg.FeeSide))
	switch feeSide {
	case "", "from", "fromtoken", "from_token":
		feeSide = "from"
	case "to", "totoken", "to_token":
		feeSide = "to"
	default:
		log.Printf("unknown SWAP_OKX_FEE_SIDE %q; using from", cfg.FeeSide)
		feeSide = "from"
	}
	if feePercent > 0 {
		if !isEthAddress(referrerAddress) {
			log.Printf("SWAP_OKX_FEE_PERCENT is set but SWAP_OKX_REFERRER_ADDRESS is missing or invalid; OKX partner fee disabled")
			feePercent = 0
		} else {
			referrerAddress = strings.TrimSpace(referrerAddress)
		}
	}
	return &Provider{
		baseURL:         baseURL,
		apiKey:          strings.TrimSpace(cfg.APIKey),
		secretKey:       strings.TrimSpace(cfg.SecretKey),
		passphrase:      strings.TrimSpace(cfg.Passphrase),
		feePercent:      feePercent,
		referrerAddress: referrerAddress,
		feeSide:         feeSide,
		client:          &http.Client{Timeout: timeout},
		now:             time.Now,
	}
}

// Name returns the provider identifier.
func (p *Provider) Name() string { return "okx" }

// QuotesSameChain reports that OKX supplies same-chain swap quotes.
func (p *Provider) QuotesSameChain() bool { return true }

// SameChainOnly marks OKX as same-chain-only so cross-chain fan-out skips it.
func (p *Provider) SameChainOnly() bool { return true }

type apiEnvelope struct {
	Code string          `json:"code"`
	Msg  string          `json:"msg"`
	Data json.RawMessage `json:"data"`
}

type tokenQuoteInfo struct {
	TokenSymbol          string `json:"tokenSymbol"`
	Decimal              string `json:"decimal"`
	TokenUnitPrice       string `json:"tokenUnitPrice"`
	TokenContractAddress string `json:"tokenContractAddress"`
}

type dexRouterInfo struct {
	DexProtocol struct {
		DexName string `json:"dexName"`
		Percent string `json:"percent"`
	} `json:"dexProtocol"`
}

type quoteData struct {
	ChainIndex         string          `json:"chainIndex"`
	QuoteID            string          `json:"quoteId"`
	FromTokenAmount    string          `json:"fromTokenAmount"`
	ToTokenAmount      string          `json:"toTokenAmount"`
	TradeFee           string          `json:"tradeFee"`
	EstimateGasFee     string          `json:"estimateGasFee"`
	PriceImpactPercent string          `json:"priceImpactPercent"`
	Router             string          `json:"router"`
	FromToken          tokenQuoteInfo  `json:"fromToken"`
	ToToken            tokenQuoteInfo  `json:"toToken"`
	DexRouterList      []dexRouterInfo `json:"dexRouterList"`
}

type swapTxData struct {
	Data                 string `json:"data"`
	From                 string `json:"from"`
	Gas                  string `json:"gas"`
	GasPrice             string `json:"gasPrice"`
	MaxPriorityFeePerGas string `json:"maxPriorityFeePerGas"`
	MinReceiveAmount     string `json:"minReceiveAmount"`
	To                   string `json:"to"`
	Value                string `json:"value"`
}

type swapData struct {
	RouterResult quoteData  `json:"routerResult"`
	Tx           swapTxData `json:"tx"`
}

type approveData struct {
	Data               string `json:"data"`
	DexContractAddress string `json:"dexContractAddress"`
	GasLimit           string `json:"gasLimit"`
	GasPrice           string `json:"gasPrice"`
}

type historyToken struct {
	Symbol       string `json:"symbol"`
	Amount       string `json:"amount"`
	TokenAddress string `json:"tokenAddress"`
}

type historyData struct {
	ChainIndex       string        `json:"chainIndex"`
	TxHash           string        `json:"txHash"`
	Height           string        `json:"height"`
	TxTime           string        `json:"txTime"`
	Status           string        `json:"status"`
	ErrorMsg         string        `json:"errorMsg"`
	FromTokenDetails *historyToken `json:"fromTokenDetails"`
	ToTokenDetails   *historyToken `json:"toTokenDetails"`
}

// GetQuotes requests same-chain EVM quotes from OKX's DEX aggregator.
func (p *Provider) GetQuotes(ctx context.Context, req models.QuoteRequest, fromChain, toChain chains.Chain, fromToken, toToken tokens.Token) ([]models.Quote, []string, error) {
	if fromChain.ID != toChain.ID {
		return nil, nil, models.NoRoute(fmt.Errorf("okx: only same-chain swaps are supported"))
	}
	if fromChain.Family != chains.FamilyEVM || toChain.Family != chains.FamilyEVM {
		return nil, nil, models.NoRoute(fmt.Errorf("okx: only EVM chains are supported"))
	}
	chainIndex, ok := chainIndexForChain(fromChain)
	if !ok {
		return nil, nil, models.NoRoute(fmt.Errorf("okx: chain %s is not supported", fromChain.ID))
	}
	fromAddr, err := tokenAddress(fromToken)
	if err != nil {
		return nil, nil, models.NoRoute(err)
	}
	toAddr, err := tokenAddress(toToken)
	if err != nil {
		return nil, nil, models.NoRoute(err)
	}
	if strings.EqualFold(fromAddr, toAddr) {
		return nil, nil, fmt.Errorf("okx: from_token and to_token must differ")
	}
	amount, err := pricing.ValidatePositive(req.Amount)
	if err != nil {
		return nil, nil, fmt.Errorf("okx: invalid amount: %w", err)
	}
	amountBase, err := pricing.DecimalToBaseUnits(amount, fromToken.Decimals)
	if err != nil {
		return nil, nil, fmt.Errorf("okx: invalid amount: %w", err)
	}
	if amountBase == "0" {
		return nil, nil, fmt.Errorf("okx: amount must be positive")
	}
	slippage, err := effectiveSlippage(req.Slippage)
	if err != nil {
		return nil, nil, err
	}

	params := url.Values{}
	params.Set("chainIndex", chainIndex)
	params.Set("amount", amountBase)
	params.Set("fromTokenAddress", fromAddr)
	params.Set("toTokenAddress", toAddr)
	params.Set("swapMode", "exactIn")
	p.applyFeeParams(params)
	data, body, err := p.get(ctx, quotePath, params)
	if err != nil {
		return nil, nil, err
	}
	var rows []quoteData
	if err := json.Unmarshal(data, &rows); err != nil {
		return nil, nil, fmt.Errorf("okx: invalid quote response: %w", err)
	}
	if len(rows) == 0 {
		return nil, nil, models.NoRoute(fmt.Errorf("okx: no quote returned"))
	}
	row := rows[0]
	if !pricing.IsBaseUnits(row.ToTokenAmount) || strings.TrimSpace(row.ToTokenAmount) == "0" {
		return nil, nil, fmt.Errorf("okx: quote response missing toTokenAmount")
	}
	amountInBase := amountBase
	if pricing.IsBaseUnits(row.FromTokenAmount) && strings.TrimSpace(row.FromTokenAmount) != "0" {
		amountInBase = strings.TrimSpace(row.FromTokenAmount)
	}
	amountInHuman, err := pricing.BaseUnitsToDecimal(amountInBase, fromToken.Decimals)
	if err != nil {
		amountInHuman = amount
	}
	amountOutHuman, err := pricing.BaseUnitsToDecimal(strings.TrimSpace(row.ToTokenAmount), toToken.Decimals)
	if err != nil {
		return nil, nil, fmt.Errorf("okx: invalid toTokenAmount %q: %w", row.ToTokenAmount, err)
	}
	minBase := applySlippage(strings.TrimSpace(row.ToTokenAmount), slippage)
	amountOutMin, err := pricing.BaseUnitsToDecimal(minBase, toToken.Decimals)
	if err != nil {
		amountOutMin = ""
	}

	now := p.now().UTC()
	expires := now.Add(60 * time.Second)
	id := "okx-" + strings.TrimSpace(row.QuoteID)
	if strings.TrimSpace(row.QuoteID) == "" {
		id = fmt.Sprintf("okx-%d", now.UnixNano())
	}
	fees := models.FeeBreakdown{}
	gasUSD := normalizeDecimal(row.TradeFee)
	integratorUSD := p.feeUSD(amountInHuman, amountOutHuman, row.FromToken.TokenUnitPrice, row.ToToken.TokenUnitPrice)
	if gasUSD != "" {
		fees.GasUSD = gasUSD
	}
	if integratorUSD != "" {
		fees.IntegratorFeeUSD = integratorUSD
	}
	fees.TotalUSD = addDecimals(gasUSD, integratorUSD)
	if gasRaw := strings.TrimSpace(row.EstimateGasFee); gasRaw != "" {
		fees.GasRaw = gasRaw
	}
	amountInUSD := mulDecimals(amountInHuman, row.FromToken.TokenUnitPrice)
	amountOutUSD := mulDecimals(amountOutHuman, row.ToToken.TokenUnitPrice)
	quote := models.Quote{
		ID:                 id,
		Provider:           "okx",
		ProviderType:       "dex",
		Executable:         true,
		FromChainID:        fromChain.ID,
		ToChainID:          toChain.ID,
		FromToken:          tokenRef(fromToken),
		ToToken:            tokenRef(toToken),
		AmountIn:           amountInHuman,
		AmountInBaseUnits:  amountInBase,
		AmountOut:          amountOutHuman,
		AmountOutBaseUnits: strings.TrimSpace(row.ToTokenAmount),
		AmountInUSD:        amountInUSD,
		AmountOutUSD:       amountOutUSD,
		AmountOutMin:       amountOutMin,
		NetAmountOutUSD:    amountOutUSD,
		Fees:               fees,
		ETA:                10,
		PriceImpact:        strings.TrimSpace(row.PriceImpactPercent),
		Route:              buildRoute(row, fromChain, toChain, fromToken, toToken, amountInHuman, amountOutHuman),
		Risk:               models.RiskAssessment{Level: "low"},
		ExpiresAt:          &expires,
		Raw:                append(json.RawMessage(nil), body...),
	}
	return []models.Quote{quote}, nil, nil
}

// BuildSwap requests swap transaction data from OKX for a same-chain EVM swap.
func (p *Provider) BuildSwap(ctx context.Context, req models.SwapBuildRequest, fromChain, toChain chains.Chain, fromToken, toToken tokens.Token) (models.SwapBuildResponse, []string, error) {
	if fromChain.Family != chains.FamilyEVM || toChain.Family != chains.FamilyEVM || fromChain.ID != toChain.ID {
		return models.SwapBuildResponse{}, nil, fmt.Errorf("okx: only EVM same-chain swaps can be built")
	}
	sender := strings.TrimSpace(req.Sender)
	recipient := strings.TrimSpace(req.Recipient)
	if sender == "" || recipient == "" {
		return models.SwapBuildResponse{}, nil, fmt.Errorf("okx: sender and recipient are required to build a swap")
	}
	if !strings.EqualFold(sender, recipient) {
		return models.SwapBuildResponse{}, nil, fmt.Errorf("okx: same-chain swaps send output to the sender; recipient must match sender")
	}
	if !isEthAddress(sender) {
		return models.SwapBuildResponse{}, nil, fmt.Errorf("okx: sender must be a valid EVM address")
	}
	chainIndex, ok := chainIndexForChain(fromChain)
	if !ok {
		return models.SwapBuildResponse{}, nil, fmt.Errorf("okx: chain %s is not supported", fromChain.ID)
	}
	fromAddr, err := tokenAddress(fromToken)
	if err != nil {
		return models.SwapBuildResponse{}, nil, err
	}
	toAddr, err := tokenAddress(toToken)
	if err != nil {
		return models.SwapBuildResponse{}, nil, err
	}
	if strings.EqualFold(fromAddr, toAddr) {
		return models.SwapBuildResponse{}, nil, fmt.Errorf("okx: from_token and to_token must differ")
	}
	amount, err := pricing.ValidatePositive(req.Amount)
	if err != nil {
		return models.SwapBuildResponse{}, nil, fmt.Errorf("okx: invalid amount: %w", err)
	}
	amountBase, err := pricing.DecimalToBaseUnits(amount, fromToken.Decimals)
	if err != nil {
		return models.SwapBuildResponse{}, nil, fmt.Errorf("okx: invalid amount: %w", err)
	}
	slippage, err := effectiveSlippage(req.Slippage)
	if err != nil {
		return models.SwapBuildResponse{}, nil, err
	}

	params := url.Values{}
	params.Set("chainIndex", chainIndex)
	params.Set("amount", amountBase)
	params.Set("fromTokenAddress", fromAddr)
	params.Set("toTokenAddress", toAddr)
	params.Set("slippagePercent", strconv.FormatFloat(slippage, 'f', -1, 64))
	params.Set("userWalletAddress", sender)
	params.Set("swapMode", "exactIn")
	p.applyFeeParams(params)
	data, body, err := p.get(ctx, swapPath, params)
	if err != nil {
		return models.SwapBuildResponse{}, nil, err
	}
	var rows []swapData
	if err := json.Unmarshal(data, &rows); err != nil {
		return models.SwapBuildResponse{}, nil, fmt.Errorf("okx: invalid swap response: %w", err)
	}
	if len(rows) == 0 {
		return models.SwapBuildResponse{}, nil, fmt.Errorf("okx: swap response is empty")
	}
	row := rows[0]
	txTo := strings.TrimSpace(row.Tx.To)
	txData := strings.TrimSpace(row.Tx.Data)
	if !isEthAddress(txTo) || txData == "" {
		return models.SwapBuildResponse{}, nil, fmt.Errorf("okx: swap response missing transaction data")
	}
	tx := transaction.EVM(
		fromChain.EVMChainID,
		sender,
		txTo,
		txData,
		row.Tx.Value,
		row.Tx.Gas,
		row.Tx.GasPrice,
		"",
		row.Tx.MaxPriorityFeePerGas,
	)

	amountOutBase := strings.TrimSpace(row.RouterResult.ToTokenAmount)
	if !pricing.IsBaseUnits(amountOutBase) || amountOutBase == "0" {
		amountOutBase = strings.TrimSpace(row.Tx.MinReceiveAmount)
	}
	if !pricing.IsBaseUnits(amountOutBase) || amountOutBase == "0" {
		return models.SwapBuildResponse{}, nil, fmt.Errorf("okx: swap response missing output amount")
	}
	amountOut, err := pricing.BaseUnitsToDecimal(amountOutBase, toToken.Decimals)
	if err != nil {
		return models.SwapBuildResponse{}, nil, fmt.Errorf("okx: invalid swap output amount: %w", err)
	}
	minBase := strings.TrimSpace(row.Tx.MinReceiveAmount)
	if !pricing.IsBaseUnits(minBase) || minBase == "0" {
		minBase = applySlippage(amountOutBase, slippage)
	}
	amountOutMin, err := pricing.BaseUnitsToDecimal(minBase, toToken.Decimals)
	if err != nil {
		amountOutMin = ""
	}

	var approval *models.ApprovalPayload
	if !fromToken.IsNative() {
		approval, err = p.buildApproval(ctx, chainIndex, fromToken, amountBase, sender, fromChain)
		if err != nil {
			return models.SwapBuildResponse{}, nil, err
		}
	}

	quoteID := strings.TrimSpace(row.RouterResult.QuoteID)
	now := p.now().UTC()
	expires := now.Add(60 * time.Second)
	resp := models.SwapBuildResponse{
		Provider:          "okx",
		ProviderType:      "dex",
		QuoteID:           "okx-" + quoteID,
		ProviderRequestID: quoteID,
		Bridge:            "OKX DEX",
		FromChainID:       fromChain.ID,
		ToChainID:         toChain.ID,
		FromToken:         tokenRef(fromToken),
		ToToken:           tokenRef(toToken),
		Sender:            sender,
		Recipient:         recipient,
		AmountIn:          amount,
		AmountOut:         amountOut,
		AmountOutMin:      amountOutMin,
		Approval:          approval,
		Transaction:       tx,
		Risk:              models.RiskAssessment{Level: "low"},
		ExpiresAt:         &expires,
		Raw:               append(json.RawMessage(nil), body...),
	}
	return resp, nil, nil
}

func (p *Provider) buildApproval(ctx context.Context, chainIndex string, fromToken tokens.Token, amountBase, sender string, fromChain chains.Chain) (*models.ApprovalPayload, error) {
	params := url.Values{}
	params.Set("chainIndex", chainIndex)
	params.Set("tokenContractAddress", strings.ToLower(strings.TrimSpace(fromToken.Address)))
	params.Set("approveAmount", amountBase)
	data, _, err := p.get(ctx, approvePath, params)
	if err != nil {
		return nil, err
	}
	var rows []approveData
	if err := json.Unmarshal(data, &rows); err != nil {
		return nil, fmt.Errorf("okx: invalid approve response: %w", err)
	}
	if len(rows) == 0 {
		return nil, fmt.Errorf("okx: approve response is empty")
	}
	spender := strings.TrimSpace(rows[0].DexContractAddress)
	if !isEthAddress(spender) {
		return nil, fmt.Errorf("okx: approve response missing dex contract address")
	}
	calldata, err := transaction.ApproveCalldata(spender, amountBase)
	if err != nil {
		return nil, fmt.Errorf("okx: build approval: %w", err)
	}
	approveTx := transaction.EVM(
		fromChain.EVMChainID,
		sender,
		fromToken.Address,
		calldata,
		"0",
		rows[0].GasLimit,
		rows[0].GasPrice,
		"",
		"",
	)
	return &models.ApprovalPayload{
		Token:       strings.TrimSpace(fromToken.Address),
		Spender:     spender,
		Transaction: approveTx,
	}, nil
}

// GetStatus looks up the final status of an OKX-routed swap transaction.
func (p *Provider) GetStatus(ctx context.Context, req models.SwapStatusRequest) (models.SwapStatusResponse, error) {
	txHash := strings.TrimSpace(req.TxHash)
	if txHash == "" {
		return models.SwapStatusResponse{}, fmt.Errorf("okx: tx_hash is required")
	}
	fromChain, ok := chains.Resolve(req.FromChainID)
	if !ok {
		return models.SwapStatusResponse{}, fmt.Errorf("okx: from_chain_id is required for status tracking")
	}
	chainIndex, ok := chainIndexForChain(fromChain)
	if !ok {
		return models.SwapStatusResponse{}, fmt.Errorf("okx: chain %s does not support status tracking", fromChain.ID)
	}
	params := url.Values{}
	params.Set("chainIndex", chainIndex)
	params.Set("txHash", txHash)
	data, body, err := p.get(ctx, historyPath, params)
	if err != nil {
		return models.SwapStatusResponse{}, err
	}
	now := p.now().UTC()
	base := models.SwapStatusResponse{
		Provider:    "okx",
		TxHash:      txHash,
		Bridge:      firstNonEmpty(req.Bridge, "OKX DEX"),
		FromChainID: fromChain.ID,
		ToChainID:   firstNonEmpty(req.ToChainID, fromChain.ID),
		Tool:        "OKX DEX",
		UpdatedAt:   now,
		Raw:         append(json.RawMessage(nil), body...),
	}
	explorer := explorerTxURL(fromChain, txHash)
	if explorer != "" {
		base.ExplorerURLs = []models.ExplorerLink{{URL: explorer, Description: fromChain.Name + " explorer"}}
		base.Sending = &models.TransactionStatus{ChainID: fromChain.ID, TxHash: txHash, TxLink: explorer}
	}
	entry, found := parseHistoryData(data)
	if !found {
		base.Status = models.SwapStatusPending
		base.Substatus = "not_indexed"
		base.SubstatusMessage = "Waiting for OKX DEX to index the transaction."
		return base, nil
	}
	switch strings.ToLower(strings.TrimSpace(entry.Status)) {
	case "success":
		base.Status = models.SwapStatusDone
		base.Substatus = "success"
		base.SubstatusMessage = "Swap confirmed on-chain."
	case "fail", "failed":
		base.Status = models.SwapStatusFailed
		base.Substatus = "failed"
		base.Error = firstNonEmpty(entry.ErrorMsg, "Swap failed on-chain")
		base.SubstatusMessage = base.Error
	default:
		base.Status = models.SwapStatusPending
		base.Substatus = "pending"
		base.SubstatusMessage = "Swap is pending on-chain."
	}
	if entry.ToTokenDetails != nil && strings.TrimSpace(entry.ToTokenDetails.Amount) != "" {
		base.Output = &models.OutputStatus{
			AmountBaseUnits: strings.TrimSpace(entry.ToTokenDetails.Amount),
			TokenSymbol:     strings.TrimSpace(entry.ToTokenDetails.Symbol),
			TokenAddress:    strings.TrimSpace(entry.ToTokenDetails.TokenAddress),
			ChainID:         fromChain.ID,
		}
	}
	return base, nil
}

func (p *Provider) get(ctx context.Context, path string, params url.Values) (json.RawMessage, []byte, error) {
	requestPath := path
	if encoded := params.Encode(); encoded != "" {
		requestPath += "?" + encoded
	}
	timestamp := p.now().UTC().Format("2006-01-02T15:04:05.000Z")
	httpReq, err := http.NewRequestWithContext(ctx, http.MethodGet, p.baseURL+requestPath, nil)
	if err != nil {
		return nil, nil, err
	}
	httpReq.Header.Set("Accept", "application/json")
	httpReq.Header.Set("User-Agent", userAgent)
	httpReq.Header.Set("Content-Type", "application/json")
	httpReq.Header.Set("OK-ACCESS-KEY", p.apiKey)
	httpReq.Header.Set("OK-ACCESS-SIGN", signature(p.secretKey, timestamp, http.MethodGet, requestPath))
	httpReq.Header.Set("OK-ACCESS-TIMESTAMP", timestamp)
	httpReq.Header.Set("OK-ACCESS-PASSPHRASE", p.passphrase)

	resp, err := p.client.Do(httpReq)
	if err != nil {
		return nil, nil, fmt.Errorf("okx: request failed: %w", err)
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(io.LimitReader(resp.Body, 4<<20))
	if err != nil {
		return nil, nil, fmt.Errorf("okx: read response: %w", err)
	}
	if resp.StatusCode == http.StatusTooManyRequests {
		return nil, body, models.RateLimited(fmt.Errorf("okx: rate limited (status 429): %s", apiErrorMessage(body)))
	}
	if resp.StatusCode != http.StatusOK {
		msg := apiErrorMessage(body)
		err := fmt.Errorf("okx: HTTP %d: %s", resp.StatusCode, msg)
		if isNoRouteMessage(msg) {
			return nil, body, models.NoRoute(err)
		}
		return nil, body, err
	}
	var env apiEnvelope
	if err := json.Unmarshal(body, &env); err != nil {
		return nil, body, fmt.Errorf("okx: invalid JSON response: %w", err)
	}
	if strings.TrimSpace(env.Code) != "0" {
		msg := firstNonEmpty(env.Msg, "unknown error")
		err := fmt.Errorf("okx: API error %s: %s", strings.TrimSpace(env.Code), msg)
		if isNoRouteMessage(msg) {
			return nil, body, models.NoRoute(err)
		}
		return nil, body, err
	}
	return env.Data, body, nil
}

func signature(secretKey, timestamp, method, requestPath string) string {
	mac := hmac.New(sha256.New, []byte(secretKey))
	mac.Write([]byte(timestamp + strings.ToUpper(method) + requestPath))
	return base64.StdEncoding.EncodeToString(mac.Sum(nil))
}

func apiErrorMessage(body []byte) string {
	var env apiEnvelope
	if err := json.Unmarshal(body, &env); err == nil && strings.TrimSpace(env.Msg) != "" {
		return strings.TrimSpace(env.Msg)
	}
	msg := strings.TrimSpace(string(body))
	if len(msg) > 200 {
		msg = msg[:200]
	}
	return msg
}

func isNoRouteMessage(msg string) bool {
	lower := strings.ToLower(strings.TrimSpace(msg))
	for _, hint := range []string{
		"no route",
		"not support",
		"unsupported",
		"insufficient liquidity",
		"no liquidity",
		"token not found",
	} {
		if strings.Contains(lower, hint) {
			return true
		}
	}
	return false
}

func chainIndexForChain(c chains.Chain) (string, bool) {
	if c.Family != chains.FamilyEVM {
		return "", false
	}
	id := strings.TrimSpace(c.EVMChainID)
	switch id {
	case "1", "10", "56", "137", "8453", "42161", "43114":
		return id, true
	default:
		return "", false
	}
}

func tokenAddress(t tokens.Token) (string, error) {
	if t.IsNative() {
		return nativeAddress, nil
	}
	addr := strings.TrimSpace(t.Address)
	if !isEthAddress(addr) {
		return "", fmt.Errorf("okx: token %s has unsupported address %q", t.Symbol, t.Address)
	}
	return strings.ToLower(addr), nil
}

func isEthAddress(address string) bool {
	address = strings.TrimSpace(address)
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

func effectiveSlippage(raw float64) (float64, error) {
	if math.IsNaN(raw) || math.IsInf(raw, 0) || raw < 0 || raw > 50 {
		return 0, fmt.Errorf("okx: slippage must be between 0 and 50 percent")
	}
	if raw == 0 {
		return 0.5, nil
	}
	return raw, nil
}

func applySlippage(amountBase string, slippagePercent float64) string {
	out, ok := new(big.Int).SetString(strings.TrimSpace(amountBase), 10)
	if !ok {
		return amountBase
	}
	bps := int64(math.Round(slippagePercent * 100))
	if bps < 0 {
		bps = 0
	}
	if bps > 10000 {
		bps = 10000
	}
	min := new(big.Int).Mul(out, big.NewInt(10000-bps))
	min.Div(min, big.NewInt(10000))
	return min.String()
}

func buildRoute(row quoteData, fromChain, toChain chains.Chain, fromToken, toToken tokens.Token, amountIn, amountOut string) []models.RouteStep {
	steps := make([]models.RouteStep, 0, len(row.DexRouterList))
	for _, item := range row.DexRouterList {
		provider := firstNonEmpty(item.DexProtocol.DexName, "OKX DEX")
		stepIn, stepOut := amountIn, amountOut
		if len(row.DexRouterList) > 1 {
			percent := strings.TrimSpace(item.DexProtocol.Percent)
			stepIn = scalePercent(amountIn, percent)
			stepOut = scalePercent(amountOut, percent)
		}
		steps = append(steps, models.RouteStep{
			Type:        "swap",
			Provider:    provider,
			FromChainID: fromChain.ID,
			ToChainID:   toChain.ID,
			FromToken:   fromToken.Symbol,
			ToToken:     toToken.Symbol,
			AmountIn:    stepIn,
			AmountOut:   stepOut,
			ETA:         10,
		})
	}
	if len(steps) == 0 {
		steps = append(steps, models.RouteStep{
			Type:        "swap",
			Provider:    "OKX DEX",
			FromChainID: fromChain.ID,
			ToChainID:   toChain.ID,
			FromToken:   fromToken.Symbol,
			ToToken:     toToken.Symbol,
			AmountIn:    amountIn,
			AmountOut:   amountOut,
			ETA:         10,
		})
	}
	return steps
}

func parseHistoryData(raw json.RawMessage) (historyData, bool) {
	trimmed := strings.TrimSpace(string(raw))
	if trimmed == "" || trimmed == "null" || trimmed == "{}" || trimmed == "[]" {
		return historyData{}, false
	}
	if strings.HasPrefix(trimmed, "[") {
		var rows []historyData
		if err := json.Unmarshal(raw, &rows); err == nil && len(rows) > 0 {
			row := rows[0]
			if strings.TrimSpace(row.TxHash) != "" || strings.TrimSpace(row.Status) != "" {
				return row, true
			}
		}
		return historyData{}, false
	}
	var row historyData
	if err := json.Unmarshal(raw, &row); err != nil {
		return historyData{}, false
	}
	if strings.TrimSpace(row.TxHash) == "" && strings.TrimSpace(row.Status) == "" {
		return historyData{}, false
	}
	return row, true
}

func explorerTxURL(c chains.Chain, txHash string) string {
	base := strings.TrimRight(strings.TrimSpace(c.ExplorerURL), "/")
	if base == "" {
		return ""
	}
	return base + "/tx/" + url.PathEscape(txHash)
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

func normalizeDecimal(value string) string {
	r, ok := new(big.Rat).SetString(strings.TrimSpace(value))
	if !ok {
		return ""
	}
	return formatRat(r)
}

func mulDecimals(a, b string) string {
	ra, ok := new(big.Rat).SetString(strings.TrimSpace(a))
	if !ok {
		return ""
	}
	rb, ok := new(big.Rat).SetString(strings.TrimSpace(b))
	if !ok {
		return ""
	}
	return formatRat(new(big.Rat).Mul(ra, rb))
}

func (p *Provider) applyFeeParams(params url.Values) {
	if p == nil || p.feePercent <= 0 || p.referrerAddress == "" {
		return
	}
	params.Set("feePercent", strconv.FormatFloat(p.feePercent, 'f', -1, 64))
	if p.feeSide == "to" {
		params.Set("toTokenReferrerWalletAddress", p.referrerAddress)
	} else {
		params.Set("fromTokenReferrerWalletAddress", p.referrerAddress)
	}
}

func (p *Provider) feeUSD(amountIn, amountOut, fromUnitPrice, toUnitPrice string) string {
	if p == nil || p.feePercent <= 0 || p.referrerAddress == "" {
		return ""
	}
	rate, ok := new(big.Rat).SetString(strconv.FormatFloat(p.feePercent, 'f', -1, 64))
	if !ok {
		return ""
	}
	hundred := big.NewRat(100, 1)
	if p.feeSide == "to" {
		net, ok := new(big.Rat).SetString(strings.TrimSpace(amountOut))
		if !ok {
			return ""
		}
		denom := new(big.Rat).Sub(hundred, rate)
		if denom.Sign() <= 0 {
			return ""
		}
		fee := new(big.Rat).Mul(net, rate)
		fee.Quo(fee, denom)
		return mulDecimals(formatRat(fee), toUnitPrice)
	}
	in, ok := new(big.Rat).SetString(strings.TrimSpace(amountIn))
	if !ok {
		return ""
	}
	fee := new(big.Rat).Mul(in, rate)
	fee.Quo(fee, hundred)
	return mulDecimals(formatRat(fee), fromUnitPrice)
}

func addDecimals(values ...string) string {
	total := new(big.Rat)
	found := false
	for _, raw := range values {
		v := strings.TrimSpace(raw)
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
	return formatRat(total)
}

func scalePercent(amount, percent string) string {
	ra, ok := new(big.Rat).SetString(strings.TrimSpace(amount))
	if !ok {
		return ""
	}
	rp, ok := new(big.Rat).SetString(strings.TrimSpace(percent))
	if !ok {
		return ""
	}
	result := new(big.Rat).Mul(ra, rp)
	result.Quo(result, big.NewRat(100, 1))
	return formatRat(result)
}

func formatRat(r *big.Rat) string {
	if r == nil || r.Sign() == 0 {
		return "0"
	}
	s := r.FloatString(8)
	s = strings.TrimRight(s, "0")
	s = strings.TrimRight(s, ".")
	if s == "" || s == "-" {
		return "0"
	}
	return s
}
