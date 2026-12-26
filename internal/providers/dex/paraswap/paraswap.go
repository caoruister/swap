// Package paraswap implements same-chain EVM quotes, swap building and
// on-chain status lookups through Velora's Market API (formerly ParaSwap).
package paraswap

import (
	"bytes"
	"context"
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
	defaultBaseURL = "https://api.velora.xyz"
	defaultTimeout = 20 * time.Second
	defaultPartner = "swapmesh"
	userAgent      = "Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) swap-backend/1.0"

	pricesPath         = "/prices"
	transactionsPrefix = "/transactions/"

	nativeAddress = "0xeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeee"

	// maxFeeBps caps the partner fee this integration will request; Velora
	// enforces the final ceiling per partner tier.
	maxFeeBps = 500
	// defaultSlippageBps is 0.5%.
	defaultSlippageBps = 50
	maxSlippagePercent = 50
	quoteValidFor      = 30 * time.Second
	swapETA            = 10
	bridgeLabel        = "Velora"
)

// Config configures the ParaSwap/Velora same-chain DEX provider.
type Config struct {
	BaseURL string
	// Partner identifies this integration on Velora requests. It defaults to
	// "swapmesh"; Velora tracks request volume per partner id.
	Partner string
	// PartnerAddress receives partner fees on-chain (EVM address).
	PartnerAddress string
	// FeeBps is the partner fee in basis points (0 disables it).
	FeeBps  int
	Timeout time.Duration
	// RPCURLs maps numeric EVM chain ids to JSON-RPC endpoints used for
	// transaction receipt status lookups. Entries override the built-in
	// public endpoints.
	RPCURLs map[string]string
}

// ConfigFromEnv loads ParaSwap configuration from the environment.
func ConfigFromEnv() Config {
	cfg := Config{
		BaseURL:        strings.TrimSpace(os.Getenv("SWAP_PARASWAP_BASE_URL")),
		Partner:        strings.TrimSpace(os.Getenv("SWAP_PARASWAP_PARTNER")),
		PartnerAddress: strings.TrimSpace(os.Getenv("SWAP_PARASWAP_PARTNER_ADDRESS")),
	}
	if raw := strings.TrimSpace(os.Getenv("SWAP_PARASWAP_TIMEOUT_MS")); raw != "" {
		if ms, err := strconv.Atoi(raw); err == nil && ms > 0 {
			cfg.Timeout = time.Duration(ms) * time.Millisecond
		}
	}
	if raw := strings.TrimSpace(os.Getenv("SWAP_PARASWAP_PARTNER_FEE_BPS")); raw != "" {
		if v, err := strconv.Atoi(raw); err == nil && v >= 0 {
			cfg.FeeBps = v
		}
	}
	if raw := strings.TrimSpace(os.Getenv("SWAP_PARASWAP_RPC_URLS")); raw != "" {
		cfg.RPCURLs = parseRPCURLs(raw)
	}
	return cfg
}

func parseRPCURLs(raw string) map[string]string {
	out := map[string]string{}
	for _, entry := range strings.Split(raw, ",") {
		entry = strings.TrimSpace(entry)
		if entry == "" {
			continue
		}
		chainID, endpoint, ok := strings.Cut(entry, "=")
		if !ok {
			continue
		}
		chainID = strings.TrimSpace(chainID)
		endpoint = strings.TrimSpace(endpoint)
		if chainID == "" || endpoint == "" {
			continue
		}
		out[chainID] = endpoint
	}
	return out
}

func defaultRPCURLs() map[string]string {
	return map[string]string{
		"1":     "https://ethereum-rpc.publicnode.com",
		"10":    "https://optimism-rpc.publicnode.com",
		"56":    "https://bsc-rpc.publicnode.com",
		"137":   "https://polygon-bor-rpc.publicnode.com",
		"8453":  "https://base-rpc.publicnode.com",
		"42161": "https://arbitrum-one-rpc.publicnode.com",
		"43114": "https://avalanche-c-chain-rpc.publicnode.com",
	}
}

// Provider implements ParaSwap same-chain EVM quotes, swap building and status
// tracking.
type Provider struct {
	baseURL        string
	partner        string
	partnerAddress string
	feeBps         int
	client         *http.Client
	rpcClient      *http.Client
	rpcURLs        map[string]string
	now            func() time.Time
}

// New returns a configured ParaSwap provider.
func New(cfg Config) *Provider {
	baseURL := strings.TrimRight(strings.TrimSpace(cfg.BaseURL), "/")
	if baseURL == "" {
		baseURL = defaultBaseURL
	}
	timeout := cfg.Timeout
	if timeout <= 0 {
		timeout = defaultTimeout
	}
	partner := strings.TrimSpace(cfg.Partner)
	if partner == "" {
		partner = defaultPartner
	}
	feeBps := cfg.FeeBps
	if feeBps < 0 {
		feeBps = 0
	}
	if feeBps > maxFeeBps {
		log.Printf("SWAP_PARASWAP_PARTNER_FEE_BPS %d exceeds the %d bps cap; using %d bps", feeBps, maxFeeBps, maxFeeBps)
		feeBps = maxFeeBps
	}
	partnerAddress := strings.TrimSpace(cfg.PartnerAddress)
	if feeBps > 0 && !isEthAddress(partnerAddress) {
		log.Printf("SWAP_PARASWAP_PARTNER_FEE_BPS is set but SWAP_PARASWAP_PARTNER_ADDRESS is missing or invalid; ParaSwap partner fee disabled")
		feeBps = 0
	}
	rpcURLs := defaultRPCURLs()
	for chainID, endpoint := range cfg.RPCURLs {
		if strings.TrimSpace(endpoint) != "" {
			rpcURLs[strings.TrimSpace(chainID)] = strings.TrimSpace(endpoint)
		}
	}
	return &Provider{
		baseURL:        baseURL,
		partner:        partner,
		partnerAddress: partnerAddress,
		feeBps:         feeBps,
		client:         &http.Client{Timeout: timeout},
		rpcClient:      &http.Client{Timeout: timeout},
		rpcURLs:        rpcURLs,
		now:            time.Now,
	}
}

// Name returns the provider identifier.
func (p *Provider) Name() string { return "paraswap" }

// QuotesSameChain reports that ParaSwap supplies same-chain swap quotes.
func (p *Provider) QuotesSameChain() bool { return true }

// SameChainOnly marks ParaSwap as same-chain-only so cross-chain fan-out skips it.
func (p *Provider) SameChainOnly() bool { return true }

type pricesResponse struct {
	PriceRoute json.RawMessage `json:"priceRoute"`
}

type priceRoute struct {
	SrcToken           string          `json:"srcToken"`
	DestToken          string          `json:"destToken"`
	SrcAmount          string          `json:"srcAmount"`
	DestAmount         string          `json:"destAmount"`
	DestAmountAfterFee string          `json:"destAmountAfterFee"`
	SrcDecimals        json.RawMessage `json:"srcDecimals"`
	DestDecimals       json.RawMessage `json:"destDecimals"`
	SrcUSD             string          `json:"srcUSD"`
	DestUSD            string          `json:"destUSD"`
	GasCostUSD         string          `json:"gasCostUSD"`
	GasCost            json.RawMessage `json:"gasCost"`
	TokenTransferProxy string          `json:"tokenTransferProxy"`
	ContractAddress    string          `json:"contractAddress"`
	ContractMethod     string          `json:"contractMethod"`
	PartnerFee         json.RawMessage `json:"partnerFee"`
	Hmac               string          `json:"hmac"`
	BestRoute          []routeBranch   `json:"bestRoute"`
}

type routeBranch struct {
	Percent json.RawMessage `json:"percent"`
	Swaps   []routeSwap     `json:"swaps"`
}

type routeSwap struct {
	SrcToken      string          `json:"srcToken"`
	DestToken     string          `json:"destToken"`
	SrcDecimals   json.RawMessage `json:"srcDecimals"`
	DestDecimals  json.RawMessage `json:"destDecimals"`
	SwapExchanges []routeExchange `json:"swapExchanges"`
}

type routeExchange struct {
	Exchange   string `json:"exchange"`
	SrcAmount  string `json:"srcAmount"`
	DestAmount string `json:"destAmount"`
}

type buildResponse struct {
	From     string          `json:"from"`
	To       string          `json:"to"`
	Value    string          `json:"value"`
	Data     string          `json:"data"`
	ChainID  json.RawMessage `json:"chainId"`
	GasPrice string          `json:"gasPrice"`
	Gas      string          `json:"gas"`
}

// routeQuote holds the normalized values derived from one /prices response
// together with the verbatim priceRoute required by the build endpoint.
type routeQuote struct {
	raw            json.RawMessage
	responseBody   []byte
	priceRoute     priceRoute
	chainID        string
	srcAmountBase  string
	amountOutBase  string
	minOutBase     string
	amountInHuman  string
	amountOutHuman string
	minOutHuman    string
	amountInUSD    string
	amountOutUSD   string
	integratorUSD  string
	slippageBps    int
	quoteID        string
	expiresAt      time.Time
}

// GetQuotes requests a same-chain EVM quote from the Velora Market API.
func (p *Provider) GetQuotes(ctx context.Context, req models.QuoteRequest, fromChain, toChain chains.Chain, fromToken, toToken tokens.Token) ([]models.Quote, []string, error) {
	route, err := p.fetchRoute(ctx, req, fromChain, toChain, fromToken, toToken)
	if err != nil {
		return nil, nil, err
	}
	fees := models.FeeBreakdown{
		GasRaw:           normalizeDecimal(transaction.RawString(route.priceRoute.GasCost)),
		GasUSD:           normalizeDecimal(route.priceRoute.GasCostUSD),
		IntegratorFeeUSD: route.integratorUSD,
	}
	fees.TotalUSD = addDecimals(fees.GasUSD, fees.IntegratorFeeUSD)

	spender := firstNonEmpty(route.priceRoute.TokenTransferProxy, route.priceRoute.ContractAddress)
	if !isEthAddress(spender) {
		spender = ""
	}
	quote := models.Quote{
		ID:                 route.quoteID,
		Provider:           "paraswap",
		ProviderType:       "dex",
		Executable:         true,
		FromChainID:        fromChain.ID,
		ToChainID:          toChain.ID,
		FromToken:          tokenRef(fromToken),
		ToToken:            tokenRef(toToken),
		AmountIn:           route.amountInHuman,
		AmountInBaseUnits:  route.srcAmountBase,
		AmountOut:          route.amountOutHuman,
		AmountOutBaseUnits: route.amountOutBase,
		AmountInUSD:        route.amountInUSD,
		AmountOutUSD:       route.amountOutUSD,
		AmountOutMin:       route.minOutHuman,
		NetAmountOutUSD:    route.amountOutUSD,
		Fees:               fees,
		ETA:                swapETA,
		Route:              buildRoute(route.priceRoute, fromChain, toChain, fromToken, toToken, route.srcAmountBase, route.amountOutBase),
		ApprovalAddress:    spender,
		Risk:               models.RiskAssessment{Level: "low"},
		ExpiresAt:          &route.expiresAt,
		Raw:                append(json.RawMessage(nil), route.responseBody...),
	}
	return []models.Quote{quote}, nil, nil
}

// BuildSwap quotes the route again with the sender address and asks Velora to
// turn the fresh priceRoute into ready-to-send router calldata.
func (p *Provider) BuildSwap(ctx context.Context, req models.SwapBuildRequest, fromChain, toChain chains.Chain, fromToken, toToken tokens.Token) (models.SwapBuildResponse, []string, error) {
	if fromChain.Family != chains.FamilyEVM || toChain.Family != chains.FamilyEVM || fromChain.ID != toChain.ID {
		return models.SwapBuildResponse{}, nil, fmt.Errorf("paraswap: only EVM same-chain swaps can be built")
	}
	sender := strings.TrimSpace(req.Sender)
	recipient := strings.TrimSpace(req.Recipient)
	if sender == "" || recipient == "" {
		return models.SwapBuildResponse{}, nil, fmt.Errorf("paraswap: sender and recipient are required to build a swap")
	}
	if !isEthAddress(sender) {
		return models.SwapBuildResponse{}, nil, fmt.Errorf("paraswap: sender must be a valid EVM address")
	}
	if !strings.EqualFold(sender, recipient) {
		return models.SwapBuildResponse{}, nil, fmt.Errorf("paraswap: same-chain swaps send output to the sender; recipient must match sender")
	}

	route, err := p.fetchRoute(ctx, req.QuoteRequest, fromChain, toChain, fromToken, toToken)
	if err != nil {
		return models.SwapBuildResponse{}, nil, err
	}

	payload := map[string]any{
		"priceRoute":  route.raw,
		"srcToken":    route.priceRoute.SrcToken,
		"destToken":   route.priceRoute.DestToken,
		"srcAmount":   route.priceRoute.SrcAmount,
		"slippage":    route.slippageBps,
		"userAddress": sender,
	}
	p.applyPartnerPayload(payload)

	body, err := json.Marshal(payload)
	if err != nil {
		return models.SwapBuildResponse{}, nil, fmt.Errorf("paraswap: encode build request: %w", err)
	}
	buildParams := url.Values{}
	if !fromToken.IsNative() {
		// The allowance is granted by the approval transaction returned below,
		// so the build API must not reject the request for a missing allowance.
		buildParams.Set("ignoreChecks", "true")
	}
	rawResp, err := p.doRequest(ctx, http.MethodPost, transactionsPrefix+route.chainID, buildParams, body)
	if err != nil {
		return models.SwapBuildResponse{}, nil, err
	}
	var built buildResponse
	if err := json.Unmarshal(rawResp, &built); err != nil {
		return models.SwapBuildResponse{}, nil, fmt.Errorf("paraswap: invalid build response: %w", err)
	}
	txTo := strings.TrimSpace(built.To)
	txData := strings.TrimSpace(built.Data)
	if !isEthAddress(txTo) || txData == "" {
		return models.SwapBuildResponse{}, nil, fmt.Errorf("paraswap: build response missing transaction data")
	}
	if builtChainID := transaction.NormalizeDecimal(transaction.RawString(built.ChainID)); builtChainID != "" && builtChainID != fromChain.EVMChainID {
		return models.SwapBuildResponse{}, nil, fmt.Errorf("paraswap: build response chainId %s does not match source chain %s", builtChainID, fromChain.EVMChainID)
	}
	tx := transaction.EVM(
		fromChain.EVMChainID,
		sender,
		txTo,
		txData,
		built.Value,
		built.Gas,
		built.GasPrice,
		"",
		"",
	)

	var approval *models.ApprovalPayload
	if !fromToken.IsNative() {
		spender := firstNonEmpty(route.priceRoute.TokenTransferProxy, route.priceRoute.ContractAddress)
		if !isEthAddress(spender) {
			return models.SwapBuildResponse{}, nil, fmt.Errorf("paraswap: quote missing router address for token approval")
		}
		calldata, err := transaction.ApproveCalldata(spender, route.srcAmountBase)
		if err != nil {
			return models.SwapBuildResponse{}, nil, fmt.Errorf("paraswap: build approval: %w", err)
		}
		approveTx := transaction.EVM(fromChain.EVMChainID, sender, fromToken.Address, calldata, "0x0", "", "", "", "")
		approval = &models.ApprovalPayload{
			Token:       strings.TrimSpace(fromToken.Address),
			Spender:     spender,
			Transaction: approveTx,
		}
	}

	now := p.now().UTC()
	expires := now.Add(quoteValidFor)
	resp := models.SwapBuildResponse{
		Provider:     "paraswap",
		ProviderType: "dex",
		QuoteID:      route.quoteID,
		Bridge:       bridgeLabel,
		FromChainID:  fromChain.ID,
		ToChainID:    toChain.ID,
		FromToken:    tokenRef(fromToken),
		ToToken:      tokenRef(toToken),
		Sender:       sender,
		Recipient:    recipient,
		AmountIn:     route.amountInHuman,
		AmountOut:    route.amountOutHuman,
		AmountOutMin: route.minOutHuman,
		Approval:     approval,
		Transaction:  tx,
		Risk:         models.RiskAssessment{Level: "low"},
		ExpiresAt:    &expires,
		Raw:          append(json.RawMessage(nil), rawResp...),
	}
	return resp, nil, nil
}

// fetchRoute requests a fresh priceRoute and normalizes the amounts Tradefi
// needs for quoting and building.
func (p *Provider) fetchRoute(ctx context.Context, req models.QuoteRequest, fromChain, toChain chains.Chain, fromToken, toToken tokens.Token) (routeQuote, error) {
	if fromChain.ID != toChain.ID {
		return routeQuote{}, models.NoRoute(fmt.Errorf("paraswap: only same-chain swaps are supported"))
	}
	if fromChain.Family != chains.FamilyEVM || toChain.Family != chains.FamilyEVM {
		return routeQuote{}, models.NoRoute(fmt.Errorf("paraswap: only EVM chains are supported"))
	}
	chainID, ok := networkIDForChain(fromChain)
	if !ok {
		return routeQuote{}, models.NoRoute(fmt.Errorf("paraswap: chain %s is not supported", fromChain.ID))
	}
	fromAddr, err := tokenAddress(fromToken)
	if err != nil {
		return routeQuote{}, models.NoRoute(err)
	}
	toAddr, err := tokenAddress(toToken)
	if err != nil {
		return routeQuote{}, models.NoRoute(err)
	}
	if strings.EqualFold(fromAddr, toAddr) {
		return routeQuote{}, fmt.Errorf("paraswap: from_token and to_token must differ")
	}
	amount, err := pricing.ValidatePositive(req.Amount)
	if err != nil {
		return routeQuote{}, fmt.Errorf("paraswap: invalid amount: %w", err)
	}
	amountBase, err := pricing.DecimalToBaseUnits(amount, fromToken.Decimals)
	if err != nil {
		return routeQuote{}, fmt.Errorf("paraswap: invalid amount: %w", err)
	}
	if amountBase == "0" {
		return routeQuote{}, fmt.Errorf("paraswap: amount must be positive")
	}
	slippageBps, err := effectiveSlippageBps(req.Slippage)
	if err != nil {
		return routeQuote{}, err
	}

	params := url.Values{}
	params.Set("srcToken", fromAddr)
	params.Set("destToken", toAddr)
	params.Set("amount", amountBase)
	params.Set("side", "SELL")
	params.Set("network", chainID)
	params.Set("srcDecimals", strconv.Itoa(fromToken.Decimals))
	params.Set("destDecimals", strconv.Itoa(toToken.Decimals))
	if userAddress := strings.TrimSpace(req.Sender); isEthAddress(userAddress) {
		params.Set("userAddress", userAddress)
	}
	p.applyPartnerParams(params)

	rawBody, err := p.doRequest(ctx, http.MethodGet, pricesPath, params, nil)
	if err != nil {
		return routeQuote{}, err
	}
	var resp pricesResponse
	if err := json.Unmarshal(rawBody, &resp); err != nil {
		return routeQuote{}, fmt.Errorf("paraswap: invalid quote response: %w", err)
	}
	trimmedRoute := bytes.TrimSpace(resp.PriceRoute)
	if len(trimmedRoute) == 0 || bytes.Equal(trimmedRoute, []byte("null")) {
		return routeQuote{}, models.NoRoute(fmt.Errorf("paraswap: no quote returned"))
	}
	var pr priceRoute
	if err := json.Unmarshal(trimmedRoute, &pr); err != nil {
		return routeQuote{}, fmt.Errorf("paraswap: invalid priceRoute: %w", err)
	}
	if !pricing.IsBaseUnits(pr.DestAmount) || strings.TrimSpace(pr.DestAmount) == "0" {
		return routeQuote{}, fmt.Errorf("paraswap: quote response missing destAmount")
	}
	if pr.SrcAmount != "" && pricing.IsBaseUnits(pr.SrcAmount) && strings.TrimSpace(pr.SrcAmount) != "0" {
		amountBase = strings.TrimSpace(pr.SrcAmount)
	}

	amountOutBase := strings.TrimSpace(pr.DestAmount)
	if netBase := strings.TrimSpace(pr.DestAmountAfterFee); pricing.IsBaseUnits(netBase) && netBase != "0" {
		amountOutBase = netBase
	}
	amountInHuman, err := pricing.BaseUnitsToDecimal(amountBase, fromToken.Decimals)
	if err != nil {
		amountInHuman = amount
	}
	amountOutHuman, err := pricing.BaseUnitsToDecimal(amountOutBase, toToken.Decimals)
	if err != nil {
		return routeQuote{}, fmt.Errorf("paraswap: invalid destAmount %q: %w", amountOutBase, err)
	}
	minOutBase := applySlippageBps(amountOutBase, slippageBps)
	minOutHuman, err := pricing.BaseUnitsToDecimal(minOutBase, toToken.Decimals)
	if err != nil {
		minOutHuman = ""
	}

	amountOutUSD := scaleUSD(pr.DestUSD, amountOutBase, pr.DestAmount)
	integratorUSD := ""
	if p.feeBps > 0 && amountOutBase != strings.TrimSpace(pr.DestAmount) {
		integratorUSD = scaleUSD(pr.DestUSD, feeUnits(pr.DestAmount, amountOutBase), pr.DestAmount)
	}

	now := p.now().UTC()
	quoteID := "paraswap-" + strings.TrimSpace(pr.Hmac)
	if strings.TrimSpace(pr.Hmac) == "" {
		quoteID = fmt.Sprintf("paraswap-%d", now.UnixNano())
	}
	return routeQuote{
		raw:            append(json.RawMessage(nil), trimmedRoute...),
		responseBody:   rawBody,
		priceRoute:     pr,
		chainID:        chainID,
		srcAmountBase:  amountBase,
		amountOutBase:  amountOutBase,
		minOutBase:     minOutBase,
		amountInHuman:  amountInHuman,
		amountOutHuman: amountOutHuman,
		minOutHuman:    minOutHuman,
		amountInUSD:    normalizeDecimal(pr.SrcUSD),
		amountOutUSD:   amountOutUSD,
		integratorUSD:  integratorUSD,
		slippageBps:    slippageBps,
		quoteID:        quoteID,
		expiresAt:      now.Add(quoteValidFor),
	}, nil
}

// GetStatus looks up the on-chain status of a wallet-signed ParaSwap swap
// transaction through an EVM JSON-RPC receipt lookup.
func (p *Provider) GetStatus(ctx context.Context, req models.SwapStatusRequest) (models.SwapStatusResponse, error) {
	txHash := strings.TrimSpace(req.TxHash)
	if txHash == "" {
		return models.SwapStatusResponse{}, fmt.Errorf("paraswap: tx_hash is required")
	}
	fromChain, ok := chains.Resolve(req.FromChainID)
	if !ok || fromChain.Family != chains.FamilyEVM {
		return models.SwapStatusResponse{}, fmt.Errorf("paraswap: from_chain_id is required for status tracking")
	}
	rpcURL := strings.TrimSpace(p.rpcURLs[fromChain.EVMChainID])
	if rpcURL == "" {
		return models.SwapStatusResponse{}, fmt.Errorf("paraswap: no EVM RPC endpoint configured for chain %s", fromChain.ID)
	}
	now := p.now().UTC()
	base := models.SwapStatusResponse{
		Provider:    "paraswap",
		TxHash:      txHash,
		Bridge:      firstNonEmpty(req.Bridge, bridgeLabel),
		FromChainID: fromChain.ID,
		ToChainID:   firstNonEmpty(req.ToChainID, fromChain.ID),
		Tool:        bridgeLabel + " Market",
		UpdatedAt:   now,
	}
	if explorer := explorerTxURL(fromChain, txHash); explorer != "" {
		base.ExplorerURLs = []models.ExplorerLink{{URL: explorer, Description: fromChain.Name + " explorer"}}
		base.Sending = &models.TransactionStatus{ChainID: fromChain.ID, TxHash: txHash, TxLink: explorer}
	}

	result, raw, err := p.rpcCall(ctx, rpcURL, "eth_getTransactionReceipt", []any{txHash})
	if err != nil {
		return models.SwapStatusResponse{}, err
	}
	base.Raw = raw
	trimmed := bytes.TrimSpace(result)
	if len(trimmed) == 0 || bytes.Equal(trimmed, []byte("null")) {
		base.Status = models.SwapStatusPending
		base.Substatus = "pending"
		base.SubstatusMessage = "Waiting for the swap transaction to be mined."
		return base, nil
	}
	var receipt struct {
		Status      string `json:"status"`
		BlockNumber string `json:"blockNumber"`
	}
	if err := json.Unmarshal(trimmed, &receipt); err != nil {
		return models.SwapStatusResponse{}, fmt.Errorf("paraswap: invalid receipt response: %w", err)
	}
	receiptStatus := strings.ToLower(strings.TrimSpace(receipt.Status))
	if receiptStatus != "0x1" && receiptStatus != "0x01" {
		if receiptStatus == "0x0" || receiptStatus == "0x00" || receiptStatus == "0" {
			base.Status = models.SwapStatusFailed
			base.Substatus = "failed"
			base.Error = "Swap transaction reverted on-chain"
			base.SubstatusMessage = base.Error
			return base, nil
		}
		base.Status = models.SwapStatusPending
		base.Substatus = "pending"
		base.SubstatusMessage = "Swap receipt is not final yet."
		return base, nil
	}
	if fromChain.Confirmations > 1 && receipt.BlockNumber != "" {
		if confirmations, ok := p.confirmations(ctx, rpcURL, receipt.BlockNumber); ok && confirmations < uint64(fromChain.Confirmations) {
			base.Status = models.SwapStatusPending
			base.Substatus = "confirming"
			base.SubstatusMessage = fmt.Sprintf("Swap transaction confirmed in block %d; waiting for %d confirmations.", hexToUint64(receipt.BlockNumber), fromChain.Confirmations)
			return base, nil
		}
	}
	base.Status = models.SwapStatusDone
	base.Substatus = "success"
	base.SubstatusMessage = "Swap confirmed on-chain."
	return base, nil
}

func (p *Provider) confirmations(ctx context.Context, rpcURL, receiptBlockHex string) (uint64, bool) {
	receiptBlock, ok := parseHexUint64(receiptBlockHex)
	if !ok {
		return 0, false
	}
	result, _, err := p.rpcCall(ctx, rpcURL, "eth_blockNumber", []any{})
	if err != nil {
		return 0, false
	}
	var latestHex string
	if err := json.Unmarshal(bytes.TrimSpace(result), &latestHex); err != nil {
		return 0, false
	}
	latest, ok := parseHexUint64(latestHex)
	if !ok || latest < receiptBlock {
		return 0, false
	}
	return latest - receiptBlock + 1, true
}

func (p *Provider) rpcCall(ctx context.Context, rpcURL, method string, params []any) (json.RawMessage, []byte, error) {
	payload, err := json.Marshal(map[string]any{
		"jsonrpc": "2.0",
		"id":      1,
		"method":  method,
		"params":  params,
	})
	if err != nil {
		return nil, nil, err
	}
	httpReq, err := http.NewRequestWithContext(ctx, http.MethodPost, rpcURL, bytes.NewReader(payload))
	if err != nil {
		return nil, nil, err
	}
	httpReq.Header.Set("Content-Type", "application/json")
	httpReq.Header.Set("Accept", "application/json")
	httpReq.Header.Set("User-Agent", userAgent)
	resp, err := p.rpcClient.Do(httpReq)
	if err != nil {
		return nil, nil, fmt.Errorf("paraswap: RPC request failed: %w", err)
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if err != nil {
		return nil, nil, fmt.Errorf("paraswap: read RPC response: %w", err)
	}
	if resp.StatusCode != http.StatusOK {
		return nil, body, fmt.Errorf("paraswap: RPC status %d: %s", resp.StatusCode, truncateText(strings.TrimSpace(string(body)), 200))
	}
	var out struct {
		Result json.RawMessage `json:"result"`
		Error  *struct {
			Message string `json:"message"`
		} `json:"error"`
	}
	if err := json.Unmarshal(body, &out); err != nil {
		return nil, body, fmt.Errorf("paraswap: invalid RPC response: %w", err)
	}
	if out.Error != nil && strings.TrimSpace(out.Error.Message) != "" {
		return nil, body, fmt.Errorf("paraswap: RPC error: %s", strings.TrimSpace(out.Error.Message))
	}
	return out.Result, body, nil
}

func (p *Provider) doRequest(ctx context.Context, method, path string, params url.Values, body []byte) ([]byte, error) {
	requestURL := p.baseURL + path
	if encoded := params.Encode(); encoded != "" {
		requestURL += "?" + encoded
	}
	var reader io.Reader
	if body != nil {
		reader = bytes.NewReader(body)
	}
	httpReq, err := http.NewRequestWithContext(ctx, method, requestURL, reader)
	if err != nil {
		return nil, err
	}
	httpReq.Header.Set("Accept", "application/json")
	httpReq.Header.Set("User-Agent", userAgent)
	if body != nil {
		httpReq.Header.Set("Content-Type", "application/json")
	}
	resp, err := p.client.Do(httpReq)
	if err != nil {
		return nil, fmt.Errorf("paraswap: request failed: %w", err)
	}
	defer resp.Body.Close()
	respBody, err := io.ReadAll(io.LimitReader(resp.Body, 4<<20))
	if err != nil {
		return nil, fmt.Errorf("paraswap: read response: %w", err)
	}
	if resp.StatusCode == http.StatusTooManyRequests {
		return respBody, models.RateLimited(fmt.Errorf("paraswap: rate limited (status 429): %s", apiErrorMessage(respBody)))
	}
	if resp.StatusCode != http.StatusOK {
		msg := apiErrorMessage(respBody)
		err := fmt.Errorf("paraswap: HTTP %d: %s", resp.StatusCode, msg)
		if isNoRouteMessage(msg) {
			return respBody, models.NoRoute(err)
		}
		return respBody, err
	}
	return respBody, nil
}

func (p *Provider) applyPartnerParams(params url.Values) {
	if p == nil {
		return
	}
	if p.partner != "" {
		params.Set("partner", p.partner)
	}
	if p.feeBps > 0 && isEthAddress(p.partnerAddress) {
		params.Set("partnerAddress", p.partnerAddress)
		params.Set("partnerFeeBps", strconv.Itoa(p.feeBps))
	}
}

func (p *Provider) applyPartnerPayload(payload map[string]any) {
	if p == nil {
		return
	}
	if p.partner != "" {
		payload["partner"] = p.partner
	}
	if p.feeBps > 0 && isEthAddress(p.partnerAddress) {
		payload["partnerAddress"] = p.partnerAddress
		payload["partnerFeeBps"] = strconv.Itoa(p.feeBps)
	}
}

func apiErrorMessage(body []byte) string {
	var envelope struct {
		Error     string `json:"error"`
		Details   string `json:"details"`
		Message   string `json:"message"`
		ErrorType string `json:"errorType"`
	}
	if err := json.Unmarshal(body, &envelope); err == nil {
		for _, value := range []string{envelope.Error, envelope.Details, envelope.Message} {
			if v := strings.TrimSpace(value); v != "" {
				return v
			}
		}
		if v := strings.TrimSpace(envelope.ErrorType); v != "" {
			return v
		}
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
		"invalid tokens",
		"insufficient liquidity",
		"no liquidity",
		"cannot find",
		"token not found",
		"no dex",
		"max_impact",
	} {
		if strings.Contains(lower, hint) {
			return true
		}
	}
	return false
}

// networkIDForChain maps a chain to the numeric network id Velora expects.
func networkIDForChain(c chains.Chain) (string, bool) {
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
		return "", fmt.Errorf("paraswap: token %s has unsupported address %q", t.Symbol, t.Address)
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

func effectiveSlippageBps(raw float64) (int, error) {
	if math.IsNaN(raw) || math.IsInf(raw, 0) || raw < 0 || raw > maxSlippagePercent {
		return 0, fmt.Errorf("paraswap: slippage must be between 0 and 50 percent")
	}
	if raw == 0 {
		return defaultSlippageBps, nil
	}
	return int(math.Round(raw * 100)), nil
}

func applySlippageBps(amountBase string, slippageBps int) string {
	out, ok := new(big.Int).SetString(strings.TrimSpace(amountBase), 10)
	if !ok {
		return amountBase
	}
	if slippageBps < 0 {
		slippageBps = 0
	}
	if slippageBps > 10000 {
		slippageBps = 10000
	}
	min := new(big.Int).Mul(out, big.NewInt(int64(10000-slippageBps)))
	min.Div(min, big.NewInt(10000))
	return min.String()
}

// feeUnits returns the base-unit difference between the gross and net output.
func feeUnits(grossBase, netBase string) string {
	gross, ok := new(big.Int).SetString(strings.TrimSpace(grossBase), 10)
	if !ok {
		return ""
	}
	net, ok := new(big.Int).SetString(strings.TrimSpace(netBase), 10)
	if !ok || gross.Cmp(net) <= 0 {
		return ""
	}
	return new(big.Int).Sub(gross, net).String()
}

// scaleUSD scales a USD value quoted for totalBase to partBase units.
func scaleUSD(usd, partBase, totalBase string) string {
	usdRat, ok := new(big.Rat).SetString(strings.TrimSpace(usd))
	if !ok {
		return ""
	}
	part, ok := new(big.Rat).SetString(strings.TrimSpace(partBase))
	if !ok {
		return ""
	}
	total, ok := new(big.Rat).SetString(strings.TrimSpace(totalBase))
	if !ok || total.Sign() <= 0 {
		return ""
	}
	out := new(big.Rat).Mul(usdRat, part)
	out.Quo(out, total)
	return formatRat(out)
}

func buildRoute(pr priceRoute, fromChain, toChain chains.Chain, fromToken, toToken tokens.Token, amountInBase, amountOutBase string) []models.RouteStep {
	fromAddr, _ := tokenAddress(fromToken)
	toAddr, _ := tokenAddress(toToken)
	amountIn, _ := pricing.BaseUnitsToDecimal(amountInBase, fromToken.Decimals)
	amountOut, _ := pricing.BaseUnitsToDecimal(amountOutBase, toToken.Decimals)

	symbolFor := func(address string) (string, int) {
		addr := strings.ToLower(strings.TrimSpace(address))
		switch addr {
		case fromAddr:
			return fromToken.Symbol, fromToken.Decimals
		case toAddr:
			return toToken.Symbol, toToken.Decimals
		}
		if len(addr) >= 10 {
			return addr[:6] + "…" + addr[len(addr)-4:], -1
		}
		return "token", -1
	}

	var steps []models.RouteStep
	for _, branch := range pr.BestRoute {
		for _, swap := range branch.Swaps {
			srcSymbol, srcDecimals := symbolFor(swap.SrcToken)
			destSymbol, destDecimals := symbolFor(swap.DestToken)
			if srcDecimals < 0 {
				srcDecimals = rawInt(swap.SrcDecimals)
			}
			if destDecimals < 0 {
				destDecimals = rawInt(swap.DestDecimals)
			}
			if len(swap.SwapExchanges) == 0 {
				steps = append(steps, models.RouteStep{
					Type:        "swap",
					Provider:    bridgeLabel,
					FromChainID: fromChain.ID,
					ToChainID:   toChain.ID,
					FromToken:   srcSymbol,
					ToToken:     destSymbol,
					ETA:         swapETA,
				})
				continue
			}
			for _, exchange := range swap.SwapExchanges {
				stepIn, stepOut := "", ""
				if srcDecimals >= 0 && pricing.IsBaseUnits(exchange.SrcAmount) {
					if v, err := pricing.BaseUnitsToDecimal(exchange.SrcAmount, srcDecimals); err == nil {
						stepIn = v
					}
				}
				if destDecimals >= 0 && pricing.IsBaseUnits(exchange.DestAmount) {
					if v, err := pricing.BaseUnitsToDecimal(exchange.DestAmount, destDecimals); err == nil {
						stepOut = v
					}
				}
				steps = append(steps, models.RouteStep{
					Type:        "swap",
					Provider:    firstNonEmpty(exchange.Exchange, bridgeLabel),
					FromChainID: fromChain.ID,
					ToChainID:   toChain.ID,
					FromToken:   srcSymbol,
					ToToken:     destSymbol,
					AmountIn:    stepIn,
					AmountOut:   stepOut,
					ETA:         swapETA,
				})
			}
		}
	}
	if len(steps) == 0 {
		steps = append(steps, models.RouteStep{
			Type:        "swap",
			Provider:    bridgeLabel,
			FromChainID: fromChain.ID,
			ToChainID:   toChain.ID,
			FromToken:   fromToken.Symbol,
			ToToken:     toToken.Symbol,
			AmountIn:    amountIn,
			AmountOut:   amountOut,
			ETA:         swapETA,
		})
	}
	return steps
}

func rawInt(raw json.RawMessage) int {
	value := strings.TrimSpace(transaction.RawString(raw))
	if value == "" {
		return -1
	}
	n, err := strconv.Atoi(value)
	if err != nil {
		return -1
	}
	return n
}

func hexToUint64(value string) uint64 {
	n, _ := parseHexUint64(value)
	return n
}

func parseHexUint64(value string) (uint64, bool) {
	v := strings.TrimSpace(value)
	if strings.HasPrefix(v, "0x") || strings.HasPrefix(v, "0X") {
		v = v[2:]
	}
	if v == "" {
		return 0, false
	}
	n, err := strconv.ParseUint(v, 16, 64)
	if err != nil {
		return 0, false
	}
	return n, true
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

func truncateText(value string, max int) string {
	if len(value) <= max {
		return value
	}
	return value[:max-3] + "..."
}

func normalizeDecimal(value string) string {
	r, ok := new(big.Rat).SetString(strings.TrimSpace(value))
	if !ok {
		return ""
	}
	return formatRat(r)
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
