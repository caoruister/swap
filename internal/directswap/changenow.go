package directswap

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"math"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	"github.com/lfaoro/swap/internal/tokens"
)

const (
	defaultChangeNOWBaseURL = "https://api.changenow.io"
	changeNOWTermsURL       = "https://changenow.io/"
	changeNOWRefundPolicy   = "ChangeNOW refunds failed or rejected deposits to the refund address when provided. Review ChangeNOW refund rules, KYC requirements and restricted regions before sending funds."
	changeNOWQuoteOnlyNote  = "ChangeNOW quote is informational only: configure SWAP_CHANGENOW_API_KEY to create ChangeNOW orders."
)

// ChangeNOWConfig configures the ChangeNOW direct-transfer provider. When
// APIKey is empty the provider can still fetch public v1 quotes, but quotes are
// marked non-executable and order creation is disabled.
type ChangeNOWConfig struct {
	BaseURL string
	APIKey  string
	Timeout time.Duration
	Client  *http.Client
}

// ChangeNOWProvider implements direct-transfer quotes and orders through the
// ChangeNOW API (v2 with an API key, public v1 estimate fallback without one).
type ChangeNOWProvider struct {
	baseURL string
	apiKey  string
	client  *http.Client
}

// NewChangeNOWProvider validates config and creates a ChangeNOW provider.
func NewChangeNOWProvider(cfg ChangeNOWConfig) (*ChangeNOWProvider, error) {
	baseURL := strings.TrimRight(strings.TrimSpace(cfg.BaseURL), "/")
	if baseURL == "" {
		baseURL = defaultChangeNOWBaseURL
	}
	if _, err := url.ParseRequestURI(baseURL); err != nil {
		return nil, fmt.Errorf("changenow: base URL is invalid: %w", err)
	}
	timeout := cfg.Timeout
	if timeout <= 0 {
		timeout = defaultDirectProviderTimeout
	}
	client := cfg.Client
	if client == nil {
		client = &http.Client{Timeout: timeout}
	}
	return &ChangeNOWProvider{
		baseURL: baseURL,
		apiKey:  strings.TrimSpace(cfg.APIKey),
		client:  client,
	}, nil
}

// Name returns the stable provider identifier.
func (p *ChangeNOWProvider) Name() string { return "changenow" }

type changeNOWAsset struct {
	Ticker   string
	Network  string
	V1Ticker string
}

var changeNOWAssets = map[string]changeNOWAsset{
	// Ethereum
	"eip155:1|native": {Ticker: "eth", Network: "eth", V1Ticker: "eth"},
	"eip155:1|0xa0b86991c6218b36c1d19d4a2e9eb0ce3606eb48": {Ticker: "usdc", Network: "eth", V1Ticker: "usdc"},
	"eip155:1|0xdac17f958d2ee523a2206206994597c13d831ec7": {Ticker: "usdt", Network: "eth", V1Ticker: "usdterc20"},
	"eip155:1|0x6b175474e89094c44da98b954eedeac495271d0f": {Ticker: "dai", Network: "eth", V1Ticker: "dai"},
	"eip155:1|0x2260fac5e5542a773aa44fbcfedf7c193bc2c599": {Ticker: "wbtc", Network: "eth", V1Ticker: "wbtc"},
	"eip155:1|0x514910771af9ca656af840dff83e8264ecf986ca": {Ticker: "link", Network: "eth", V1Ticker: "link"},
	"eip155:1|0x1f9840a85d5af5bf1d1762f925bdaddc4201f984": {Ticker: "uni", Network: "eth", V1Ticker: "uni"},
	"eip155:1|0x7fc66500c84a76ad7e9c93437bfc5ac33e2ddae9": {Ticker: "aave", Network: "eth", V1Ticker: "aave"},

	// Arbitrum One
	"eip155:42161|native": {Ticker: "eth", Network: "arbitrum", V1Ticker: "etharb"},
	"eip155:42161|0xaf88d065e77c8cc2239327c5edb3a432268e5831": {Ticker: "usdc", Network: "arbitrum", V1Ticker: "usdcarb"},
	"eip155:42161|0xff970a61a04b1ca14834a43f5de4533ebddb5cc8": {Ticker: "arbusdce", Network: "arbitrum", V1Ticker: "arbusdce"},
	"eip155:42161|0xfd086bc7cd5c481dcc9c85ebe478a1c0b69fcbb9": {Ticker: "usdt", Network: "arbitrum", V1Ticker: "usdtarb"},
	"eip155:42161|0xda10009cbd5d07dd0cecc66161fc93d7c9000da1": {Ticker: "dai", Network: "arbitrum", V1Ticker: "daiarb"},
	"eip155:42161|0x2f2a2543b76a4166549f7aab2e75bef0aefc5b0f": {Ticker: "wbtc", Network: "arbitrum", V1Ticker: "wbtcarb"},
	"eip155:42161|0x912ce59144191c1204e64559fe8253a0e49e6548": {Ticker: "arb", Network: "arbitrum", V1Ticker: "arb"},
	"eip155:42161|0xfa7f8980b0f1e64a2062791cc3b0871572f1f7f0": {Ticker: "uni", Network: "arbitrum", V1Ticker: "uniarb"},

	// Base
	"eip155:8453|native": {Ticker: "eth", Network: "base", V1Ticker: "ethbase"},
	"eip155:8453|0x833589fcd6edb6e08f4c7c32d4f71b54bda02913": {Ticker: "usdc", Network: "base", V1Ticker: "usdcbase"},
	"eip155:8453|0xfde4c96c8593536e31f229ea8f37b2ada2699bb2": {Ticker: "usdt", Network: "base", V1Ticker: "usdtbase"},

	// BNB Smart Chain
	"eip155:56|native": {Ticker: "bnb", Network: "bsc", V1Ticker: "bnbbsc"},
	"eip155:56|0x2170ed0880ac9a755fd29b2688956bd959f933f8": {Ticker: "eth", Network: "bsc", V1Ticker: "ethbsc"},
	"eip155:56|0x8ac76a51cc950d9822d68b83fe1ad97b32cd580d": {Ticker: "usdc", Network: "bsc", V1Ticker: "usdcbsc"},
	"eip155:56|0x55d398326f99059ff775485246999027b3197955": {Ticker: "usdt", Network: "bsc", V1Ticker: "usdtbsc"},
	"eip155:56|0x1af3f329e8be154074d8769d1ffa4ee058b1dbc3": {Ticker: "dai", Network: "bsc", V1Ticker: "daibsc"},
	"eip155:56|0x7130d2a12b9bcbfae4f2634d864a1ee1ce3ead9c": {Ticker: "btcb", Network: "bsc", V1Ticker: "btcb"},
	"eip155:56|0xf8a0bf9cf54bb92f17374d9e9a321e6a111a51bd": {Ticker: "link", Network: "bsc", V1Ticker: "linkbsc"},
	"eip155:56|0x0e09fabb73bd3ade0a17ecc321fd13a19e81ce82": {Ticker: "cake", Network: "bsc", V1Ticker: "cake"},

	// Polygon
	"eip155:137|native": {Ticker: "matic", Network: "matic", V1Ticker: "maticmainnet"},
	"eip155:137|0x7ceb23fd6bc0add59e62ac25578270cff1b9f619": {Ticker: "weth", Network: "matic", V1Ticker: "wethmatic"},
	"eip155:137|0x3c499c542cef5e3811e1192ce70d8cc03d5c3359": {Ticker: "usdc", Network: "matic", V1Ticker: "usdcmatic"},
	"eip155:137|0x2791bca1f2de4661ed88a30c99a7a9449aa84174": {Ticker: "maticusdce", Network: "matic", V1Ticker: "maticusdce"},
	"eip155:137|0xc2132d05d31c914a87c6611c10748aeb04b58e8f": {Ticker: "usdt", Network: "matic", V1Ticker: "usdtmatic"},
	"eip155:137|0x8f3cf7ad23cd3cadbd9735aff958023239c6a063": {Ticker: "dai", Network: "matic", V1Ticker: "daimatic"},
	"eip155:137|0x1bfd67037b42cf73acf2047067bd4f2c47d9bfd6": {Ticker: "wbtc", Network: "matic", V1Ticker: "wbtcmatic"},
	"eip155:137|0x53e0bca35ec356bd5dddfebbd1fc0fd03fabad39": {Ticker: "link", Network: "matic", V1Ticker: "linkmatic"},

	// Optimism
	"eip155:10|native": {Ticker: "eth", Network: "op", V1Ticker: "ethop"},
	"eip155:10|0x7f5c764cbc14f9669b88837ca1490cca17c31607": {Ticker: "opusdce", Network: "op", V1Ticker: "opusdce"},
	"eip155:10|0x94b008aa00579c1307b0ef2c499ad98a8ce58e58": {Ticker: "usdtopold", Network: "op", V1Ticker: "usdtopold"},
	"eip155:10|0xda10009cbd5d07dd0cecc66161fc93d7c9000da1": {Ticker: "dai", Network: "op", V1Ticker: "daiop"},
	"eip155:10|0x68f180fcce6836688e9084f035309e29bf0a2095": {Ticker: "wbtc", Network: "op", V1Ticker: "wbtcop"},
	"eip155:10|0x4200000000000000000000000000000000000042": {Ticker: "op", Network: "op", V1Ticker: "op"},

	// Avalanche C-Chain
	"eip155:43114|native": {Ticker: "avax", Network: "cchain", V1Ticker: "avaxc"},
	"eip155:43114|0xb97ef9ef8734c71904d8002f8b6bc66dd9c48a6e": {Ticker: "usdc", Network: "avaxc", V1Ticker: "usdcarc20"},
	"eip155:43114|0x9702230a8ea53601f5cd2dc00fdbc13d4df4a8c7": {Ticker: "usdt", Network: "avaxc", V1Ticker: "usdtarc20"},

	// Solana
	"solana:5eykt4usfv8p8njdtrepy1vzqkqzkvdp|native":                                       {Ticker: "sol", Network: "sol", V1Ticker: "sol"},
	"solana:5eykt4usfv8p8njdtrepy1vzqkqzkvdp|epjfwdd5aufqssqem2qn1xzybapc8g4weggkzwytdt1v": {Ticker: "usdc", Network: "sol", V1Ticker: "usdcsol"},
	"solana:5eykt4usfv8p8njdtrepy1vzqkqzkvdp|es9vmfrzacermjfrf4h2fyd4kconky11mcce8benwnyb": {Ticker: "usdt", Network: "sol", V1Ticker: "usdtsol"},
	"solana:5eykt4usfv8p8njdtrepy1vzqkqzkvdp|jupyiwryjfskupiha7hker8vutaefosybkedznsdvcn":  {Ticker: "jup", Network: "sol", V1Ticker: "jup"},
	"solana:5eykt4usfv8p8njdtrepy1vzqkqzkvdp|4k3dyjzvzp8emzwuxbbcjevwskkk59s5icnly3qrkx6r": {Ticker: "ray", Network: "sol", V1Ticker: "raysol"},
	"solana:5eykt4usfv8p8njdtrepy1vzqkqzkvdp|dezxaz8z7pnrnrjjz3wxborgixca6xjnb7yab1ppb263": {Ticker: "bonk", Network: "sol", V1Ticker: "bonk"},

	// Bitcoin, Tron, Litecoin and TON
	"bip122:000000000019d6689c085ae165831e93|native":            {Ticker: "btc", Network: "btc", V1Ticker: "btc"},
	"tron:728126428|native":                                     {Ticker: "trx", Network: "trx", V1Ticker: "trx"},
	"tron:728126428|tr7nhqjekqxgtci8q8zy4pl8otszgjlj6t":         {Ticker: "usdt", Network: "trx", V1Ticker: "usdttrc20"},
	"litecoin:mainnet|native":                                   {Ticker: "ltc", Network: "ltc", V1Ticker: "ltc"},
	"ton:-239|native":                                           {Ticker: "ton", Network: "ton", V1Ticker: "ton"},
	"ton:-239|eqcxe6mutqjkfngfarotkot1lzbdiix1kcixrv7nw2id_sds": {Ticker: "usdt", Network: "ton", V1Ticker: "usdtton"},
}

func changeNOWAssetKey(chainID, address string) string {
	addr := strings.ToLower(strings.TrimSpace(address))
	if addr == "" || addr == tokens.NativeAddress {
		addr = "native"
	}
	return strings.ToLower(strings.TrimSpace(chainID)) + "|" + addr
}

func changeNOWAssetFor(chainID, address, symbol string) (changeNOWAsset, error) {
	asset, ok := changeNOWAssets[changeNOWAssetKey(chainID, address)]
	if !ok {
		label := strings.TrimSpace(symbol)
		if label == "" {
			label = strings.TrimSpace(address)
		}
		return changeNOWAsset{}, businessErrorf("changenow does not support %s on %s", label, chainID)
	}
	return asset, nil
}

// changeNOWNumber accepts either JSON numbers or JSON strings for decimal
// fields returned by ChangeNOW.
type changeNOWNumber string

func (n *changeNOWNumber) UnmarshalJSON(data []byte) error {
	trimmed := strings.TrimSpace(string(data))
	if trimmed == "" || trimmed == "null" {
		*n = ""
		return nil
	}
	if strings.HasPrefix(trimmed, `"`) {
		var value string
		if err := json.Unmarshal(data, &value); err != nil {
			return err
		}
		*n = changeNOWNumber(value)
		return nil
	}
	*n = changeNOWNumber(trimmed)
	return nil
}

func (n changeNOWNumber) String() string {
	return strings.TrimSpace(string(n))
}

type changeNOWV1AmountResponse struct {
	EstimatedAmount          changeNOWNumber `json:"estimatedAmount"`
	TransactionSpeedForecast string          `json:"transactionSpeedForecast"`
	WarningMessage           string          `json:"warningMessage"`
}

type changeNOWRangeResponse struct {
	MinAmount changeNOWNumber `json:"minAmount"`
	MaxAmount changeNOWNumber `json:"maxAmount"`
}

type changeNOWV2QuoteResponse struct {
	FromAmount               changeNOWNumber `json:"fromAmount"`
	ToAmount                 changeNOWNumber `json:"toAmount"`
	Rate                     changeNOWNumber `json:"rate"`
	RateID                   string          `json:"rateId"`
	ValidUntil               string          `json:"validUntil"`
	TransactionSpeedForecast string          `json:"transactionSpeedForecast"`
	WarningMessage           string          `json:"warningMessage"`
}

type changeNOWCreateOrderRequest struct {
	FromCurrency  string `json:"fromCurrency"`
	ToCurrency    string `json:"toCurrency"`
	FromNetwork   string `json:"fromNetwork"`
	ToNetwork     string `json:"toNetwork"`
	FromAmount    string `json:"fromAmount"`
	Address       string `json:"address"`
	RefundAddress string `json:"refundAddress,omitempty"`
	Flow          string `json:"flow"`
	Type          string `json:"type"`
	RateID        string `json:"rateId,omitempty"`
}

type changeNOWOrderResponse struct {
	ID                       string          `json:"id"`
	Status                   string          `json:"status"`
	Flow                     string          `json:"flow"`
	Type                     string          `json:"type"`
	FromCurrency             string          `json:"fromCurrency"`
	ToCurrency               string          `json:"toCurrency"`
	FromAmount               changeNOWNumber `json:"fromAmount"`
	ToAmount                 changeNOWNumber `json:"toAmount"`
	ExpectedAmountTo         changeNOWNumber `json:"expectedAmountTo"`
	PayinAddress             string          `json:"payinAddress"`
	PayinExtraID             string          `json:"payinExtraId"`
	PayoutAddress            string          `json:"payoutAddress"`
	RefundAddress            string          `json:"refundAddress"`
	RateID                   string          `json:"rateId"`
	ValidUntil               string          `json:"validUntil"`
	CreatedAt                string          `json:"createdAt"`
	UpdatedAt                string          `json:"updatedAt"`
	PayinHash                string          `json:"payinHash"`
	PayoutHash               string          `json:"payoutHash"`
	RefundHash               string          `json:"refundHash"`
	Reason                   string          `json:"reason"`
	Error                    string          `json:"error"`
	ErrorDescription         string          `json:"errorDescription"`
	TransactionSpeedForecast string          `json:"transactionSpeedForecast"`
}

// Quote returns a fixed-rate quote when an API key is configured (falling
// back to standard variable rate when fixed rate is unavailable). Without an
// API key it returns a quote-only public v1 estimate.
func (p *ChangeNOWProvider) Quote(ctx context.Context, req QuoteRequest) (ProviderQuote, error) {
	from, err := changeNOWAssetFor(req.FromChainID, req.FromToken, req.FromSymbol)
	if err != nil {
		return ProviderQuote{}, err
	}
	to, err := changeNOWAssetFor(req.ToChainID, req.ToToken, req.ToSymbol)
	if err != nil {
		return ProviderQuote{}, err
	}
	if strings.TrimSpace(req.Amount) == "" {
		return ProviderQuote{}, businessErrorf("changenow: amount is required")
	}
	if p.apiKey == "" {
		return p.quoteV1(ctx, req, from, to)
	}
	return p.quoteV2(ctx, req, from, to)
}

func (p *ChangeNOWProvider) quoteV1(ctx context.Context, req QuoteRequest, from, to changeNOWAsset) (ProviderQuote, error) {
	amount := strings.TrimSpace(req.Amount)
	pair := from.V1Ticker + "_" + to.V1Ticker
	path := "/v1/exchange-amount/" + url.PathEscape(amount) + "/" + url.PathEscape(pair)
	var resp changeNOWV1AmountResponse
	if err := p.doJSON(ctx, http.MethodGet, path, nil, &resp); err != nil {
		return ProviderQuote{}, err
	}
	amountOut := resp.EstimatedAmount.String()
	if amountOut == "" {
		return ProviderQuote{}, fmt.Errorf("changenow: quote response missing estimatedAmount")
	}
	var rangeResp changeNOWRangeResponse
	if err := p.doJSON(ctx, http.MethodGet, "/v1/exchange-range/"+url.PathEscape(pair), nil, &rangeResp); err != nil {
		rangeResp = changeNOWRangeResponse{}
	}
	warnings := []string{changeNOWQuoteOnlyNote}
	if warning := strings.TrimSpace(resp.WarningMessage); warning != "" {
		warnings = append(warnings, "ChangeNOW: "+warning)
	}
	return ProviderQuote{
		AmountIn:     amount,
		AmountOut:    amountOut,
		MinAmount:    rangeResp.MinAmount.String(),
		MaxAmount:    rangeResp.MaxAmount.String(),
		ETA:          parseChangeNOWETA(resp.TransactionSpeedForecast),
		Fixed:        false,
		QuoteOnly:    true,
		KycRating:    "medium",
		RefundPolicy: changeNOWRefundPolicy,
		TermsURL:     changeNOWTermsURL,
		Warnings:     warnings,
	}, nil
}

func (p *ChangeNOWProvider) quoteV2(ctx context.Context, req QuoteRequest, from, to changeNOWAsset) (ProviderQuote, error) {
	fixedResp, fixedRange, err := p.fetchV2Quote(ctx, req, from, to, "fixed-rate")
	if err == nil && strings.TrimSpace(fixedResp.RateID) != "" {
		return buildChangeNOWV2Quote(req, fixedResp, fixedRange, true)
	}
	if err != nil && isChangeNOWAuthError(err) {
		return ProviderQuote{}, err
	}
	standardResp, standardRange, standardErr := p.fetchV2Quote(ctx, req, from, to, "standard")
	if standardErr != nil {
		if err != nil {
			return ProviderQuote{}, err
		}
		return ProviderQuote{}, standardErr
	}
	return buildChangeNOWV2Quote(req, standardResp, standardRange, false)
}

func (p *ChangeNOWProvider) fetchV2Quote(ctx context.Context, req QuoteRequest, from, to changeNOWAsset, flow string) (changeNOWV2QuoteResponse, changeNOWRangeResponse, error) {
	values := url.Values{}
	values.Set("fromCurrency", from.Ticker)
	values.Set("toCurrency", to.Ticker)
	values.Set("fromNetwork", from.Network)
	values.Set("toNetwork", to.Network)
	values.Set("fromAmount", strings.TrimSpace(req.Amount))
	values.Set("flow", flow)
	values.Set("type", "direct")
	if flow == "fixed-rate" {
		values.Set("useRateId", "true")
	} else {
		values.Set("useRateId", "false")
	}
	var quoteResp changeNOWV2QuoteResponse
	if err := p.doJSON(ctx, http.MethodGet, "/v2/exchange/estimated-amount?"+values.Encode(), nil, &quoteResp); err != nil {
		return changeNOWV2QuoteResponse{}, changeNOWRangeResponse{}, err
	}
	if quoteResp.ToAmount.String() == "" {
		return changeNOWV2QuoteResponse{}, changeNOWRangeResponse{}, fmt.Errorf("changenow: quote response missing toAmount")
	}

	rangeValues := url.Values{}
	rangeValues.Set("fromCurrency", from.Ticker)
	rangeValues.Set("toCurrency", to.Ticker)
	rangeValues.Set("fromNetwork", from.Network)
	rangeValues.Set("toNetwork", to.Network)
	rangeValues.Set("flow", flow)
	var rangeResp changeNOWRangeResponse
	if err := p.doJSON(ctx, http.MethodGet, "/v2/exchange/range?"+rangeValues.Encode(), nil, &rangeResp); err != nil {
		rangeResp = changeNOWRangeResponse{}
	}
	return quoteResp, rangeResp, nil
}

func buildChangeNOWV2Quote(req QuoteRequest, resp changeNOWV2QuoteResponse, rangeResp changeNOWRangeResponse, fixed bool) (ProviderQuote, error) {
	amountIn := resp.FromAmount.String()
	if amountIn == "" {
		amountIn = strings.TrimSpace(req.Amount)
	}
	amountOut := resp.ToAmount.String()
	if amountOut == "" {
		return ProviderQuote{}, fmt.Errorf("changenow: quote response missing toAmount")
	}
	var expires *time.Time
	if strings.TrimSpace(resp.ValidUntil) != "" {
		parsed, err := parseOptionalTime(&resp.ValidUntil)
		if err != nil {
			return ProviderQuote{}, fmt.Errorf("changenow: invalid quote validUntil: %w", err)
		}
		expires = parsed
	}
	warnings := []string{}
	if warning := strings.TrimSpace(resp.WarningMessage); warning != "" {
		warnings = append(warnings, "ChangeNOW: "+warning)
	}
	if !fixed {
		warnings = append(warnings, "ChangeNOW standard-rate route: the final rate is determined when your deposit is confirmed.")
	}
	rate := resp.Rate.String()
	if rate == "" {
		rate = computeRate(amountIn, amountOut)
	}
	return ProviderQuote{
		QuoteID:      strings.TrimSpace(resp.RateID),
		AmountIn:     amountIn,
		AmountOut:    amountOut,
		Rate:         rate,
		MinAmount:    rangeResp.MinAmount.String(),
		MaxAmount:    rangeResp.MaxAmount.String(),
		ETA:          parseChangeNOWETA(resp.TransactionSpeedForecast),
		ExpiresAt:    expires,
		Fixed:        fixed,
		KycRating:    "medium",
		RefundPolicy: changeNOWRefundPolicy,
		TermsURL:     changeNOWTermsURL,
		Warnings:     warnings,
	}, nil
}

// CreateOrder creates a fixed-rate ChangeNOW exchange when the quote has a
// rateId, or a standard-rate exchange otherwise.
func (p *ChangeNOWProvider) CreateOrder(ctx context.Context, req ProviderOrderRequest) (ProviderOrder, error) {
	if p.apiKey == "" {
		return ProviderOrder{}, fmt.Errorf("changenow: API key is required to create orders (SWAP_CHANGENOW_API_KEY)")
	}
	recipient := strings.TrimSpace(req.Recipient)
	if recipient == "" {
		return ProviderOrder{}, businessErrorf("changenow: payout address is required")
	}
	from, err := changeNOWAssetFor(req.FromChainID, req.FromToken, req.FromSymbol)
	if err != nil {
		return ProviderOrder{}, err
	}
	to, err := changeNOWAssetFor(req.ToChainID, req.ToToken, req.ToSymbol)
	if err != nil {
		return ProviderOrder{}, err
	}
	flow := "standard"
	rateID := ""
	if strings.TrimSpace(req.QuoteID) != "" {
		flow = "fixed-rate"
		rateID = strings.TrimSpace(req.QuoteID)
	}
	payload := changeNOWCreateOrderRequest{
		FromCurrency:  from.Ticker,
		ToCurrency:    to.Ticker,
		FromNetwork:   from.Network,
		ToNetwork:     to.Network,
		FromAmount:    strings.TrimSpace(req.Amount),
		Address:       recipient,
		RefundAddress: strings.TrimSpace(req.RefundTo),
		Flow:          flow,
		Type:          "direct",
		RateID:        rateID,
	}
	var resp changeNOWOrderResponse
	if err := p.doJSON(ctx, http.MethodPost, "/v2/exchange", payload, &resp); err != nil {
		return ProviderOrder{}, err
	}
	return changeNOWOrderFromResponse(resp, flow, req.Amount)
}

// OrderStatus refreshes a ChangeNOW exchange via GET /v2/exchange/by-id.
func (p *ChangeNOWProvider) OrderStatus(ctx context.Context, providerOrderID string) (ProviderOrder, error) {
	if p.apiKey == "" {
		return ProviderOrder{}, fmt.Errorf("changenow: API key is required to refresh orders (SWAP_CHANGENOW_API_KEY)")
	}
	id := strings.TrimSpace(providerOrderID)
	if id == "" {
		return ProviderOrder{}, fmt.Errorf("changenow: order id is required")
	}
	values := url.Values{}
	values.Set("id", id)
	var resp changeNOWOrderResponse
	if err := p.doJSON(ctx, http.MethodGet, "/v2/exchange/by-id?"+values.Encode(), nil, &resp); err != nil {
		return ProviderOrder{}, err
	}
	return changeNOWOrderFromResponse(resp, resp.Flow, "")
}

func changeNOWOrderFromResponse(resp changeNOWOrderResponse, flow, fallbackAmount string) (ProviderOrder, error) {
	id := strings.TrimSpace(resp.ID)
	if id == "" {
		return ProviderOrder{}, fmt.Errorf("changenow: order response missing id")
	}
	amountIn := resp.FromAmount.String()
	if amountIn == "" {
		amountIn = strings.TrimSpace(fallbackAmount)
	}
	amountOut := resp.ToAmount.String()
	if amountOut == "" {
		amountOut = resp.ExpectedAmountTo.String()
	}
	var expires *time.Time
	if strings.TrimSpace(resp.ValidUntil) != "" {
		parsed, err := parseOptionalTime(&resp.ValidUntil)
		if err != nil {
			return ProviderOrder{}, fmt.Errorf("changenow: invalid order validUntil: %w", err)
		}
		expires = parsed
	}
	effectiveFlow := strings.TrimSpace(flow)
	if effectiveFlow == "" {
		effectiveFlow = strings.TrimSpace(resp.Flow)
	}
	warnings := []string{}
	if effectiveFlow == "standard" {
		warnings = append(warnings, "ChangeNOW standard-rate order: final output is determined when your deposit is confirmed.")
	}
	if strings.EqualFold(strings.TrimSpace(resp.Status), "verifying") {
		warnings = append(warnings, "ChangeNOW is verifying this order; additional KYC or compliance checks may be required.")
	}
	failureReason := firstNonEmpty(resp.Reason, resp.ErrorDescription, resp.Error)
	if failureReason != "" {
		warnings = append(warnings, "ChangeNOW reported an issue: "+failureReason)
	}
	rate := ""
	if amountIn != "" && amountOut != "" {
		rate = computeRate(amountIn, amountOut)
	}
	return ProviderOrder{
		ProviderOrderID:     id,
		Status:              changeNOWOrderStatus(resp.Status),
		DepositAddress:      strings.TrimSpace(resp.PayinAddress),
		DepositMemo:         strings.TrimSpace(resp.PayinExtraID),
		DepositMemoRequired: strings.TrimSpace(resp.PayinExtraID) != "",
		AmountIn:            amountIn,
		AmountOut:           amountOut,
		Rate:                rate,
		ETA:                 parseChangeNOWETA(resp.TransactionSpeedForecast),
		ExpiresAt:           expires,
		KycRating:           "medium",
		RefundPolicy:        changeNOWRefundPolicy,
		TermsURL:            changeNOWTermsURL,
		PayoutTXHash:        strings.TrimSpace(resp.PayoutHash),
		RefundTXHash:        strings.TrimSpace(resp.RefundHash),
		FailureReason:       failureReason,
		Warnings:            warnings,
	}, nil
}

func changeNOWOrderStatus(raw string) string {
	switch strings.ToLower(strings.TrimSpace(raw)) {
	case "new", "waiting":
		return StatusAwaitingDeposit
	case "confirming":
		return StatusConfirming
	case "verifying":
		return StatusProcessing
	case "exchanging":
		return StatusProcessing
	case "sending":
		return StatusSending
	case "finished":
		return StatusCompleted
	case "refunded", "finished_with_refund":
		return StatusRefunded
	case "failed", "error":
		return StatusFailed
	case "expired":
		return StatusExpired
	default:
		return NormalizeStatus(raw)
	}
}

func parseChangeNOWETA(raw string) int {
	value := strings.TrimSpace(raw)
	if value == "" {
		return 0
	}
	parts := strings.Split(value, "-")
	best := 0.0
	for _, part := range parts {
		number, err := strconv.ParseFloat(strings.TrimSpace(part), 64)
		if err != nil || number <= 0 || math.IsNaN(number) || math.IsInf(number, 0) {
			continue
		}
		if number > best {
			best = number
		}
	}
	if best <= 0 {
		return 0
	}
	return int(math.Round(best * 60))
}

type changeNOWAPIError struct {
	StatusCode int
	Code       string
	Message    string
}

// Business reports whether ChangeNOW rejected the request parameters (for
// example an amount outside the pair limits) instead of failing availability.
func (e *changeNOWAPIError) Business() bool {
	if e == nil {
		return false
	}
	return isBusinessStatusCode(e.StatusCode) || isBusinessErrorDetail(e.Code, e.Message)
}

func (e *changeNOWAPIError) Error() string {
	if e.Code != "" && e.Message != "" {
		return fmt.Sprintf("changenow: %s (%s)", e.Message, e.Code)
	}
	if e.Code != "" {
		return fmt.Sprintf("changenow: provider error %d (%s)", e.StatusCode, e.Code)
	}
	if e.Message != "" {
		return fmt.Sprintf("changenow: provider error %d: %s", e.StatusCode, e.Message)
	}
	return fmt.Sprintf("changenow: provider error %d", e.StatusCode)
}

func isChangeNOWAuthError(err error) bool {
	apiErr, ok := err.(*changeNOWAPIError)
	if !ok {
		return false
	}
	return apiErr.StatusCode == http.StatusUnauthorized || apiErr.StatusCode == http.StatusForbidden ||
		strings.EqualFold(apiErr.Code, "unauthorized") || strings.EqualFold(apiErr.Code, "forbidden")
}

func (p *ChangeNOWProvider) doJSON(ctx context.Context, method, path string, payload any, out any) error {
	var bodyBytes []byte
	if payload != nil {
		encoded, err := json.Marshal(payload)
		if err != nil {
			return fmt.Errorf("changenow: encode request: %w", err)
		}
		bodyBytes = encoded
	}
	var body io.Reader
	if bodyBytes != nil {
		body = bytes.NewReader(bodyBytes)
	}
	request, err := http.NewRequestWithContext(ctx, method, p.baseURL+path, body)
	if err != nil {
		return fmt.Errorf("changenow: create request: %w", err)
	}
	request.Header.Set("Accept", "application/json")
	request.Header.Set("User-Agent", directProviderUserAgent)
	if payload != nil {
		request.Header.Set("Content-Type", "application/json")
	}
	if p.apiKey != "" {
		request.Header.Set("x-changenow-api-key", p.apiKey)
	}
	response, err := p.client.Do(request)
	if err != nil {
		return fmt.Errorf("changenow: request failed: %w", err)
	}
	defer response.Body.Close()
	data, err := io.ReadAll(io.LimitReader(response.Body, 1<<20))
	if err != nil {
		return fmt.Errorf("changenow: read response: %w", err)
	}
	if response.StatusCode < 200 || response.StatusCode >= 300 {
		var errResp struct {
			Error   json.RawMessage `json:"error"`
			Message string          `json:"message"`
			Code    string          `json:"code"`
		}
		_ = json.Unmarshal(data, &errResp)
		code := strings.TrimSpace(errResp.Code)
		if len(errResp.Error) > 0 {
			var errorText string
			if err := json.Unmarshal(errResp.Error, &errorText); err == nil {
				if code == "" {
					code = strings.TrimSpace(errorText)
				}
			} else if code == "" {
				code = strings.TrimSpace(string(errResp.Error))
			}
		}
		message := strings.TrimSpace(errResp.Message)
		if message == "" {
			message = strings.TrimSpace(string(data))
		}
		if len(message) > 200 {
			message = message[:200] + "..."
		}
		return &changeNOWAPIError{StatusCode: response.StatusCode, Code: code, Message: message}
	}
	if out == nil {
		return nil
	}
	if err := json.Unmarshal(data, out); err != nil {
		return fmt.Errorf("changenow: invalid JSON response: %w", err)
	}
	return nil
}
