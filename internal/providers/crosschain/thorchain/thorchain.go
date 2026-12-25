// Package thorchain implements quote-only cross-chain pricing through
// THORChain's public THORNode API.
package thorchain

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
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
)

const (
	defaultBaseURL = "https://gateway.liquify.com/chain/thorchain_api"
	defaultTimeout = 20 * time.Second
	userAgent      = "swap-backend/1.0"
)

// Config configures the THORChain quote provider.
type Config struct {
	BaseURL      string
	Affiliate    string
	AffiliateBps int
	Timeout      time.Duration
}

// ConfigFromEnv loads THORChain configuration from SWAP_THORCHAIN_* variables.
func ConfigFromEnv() Config {
	cfg := Config{
		BaseURL:   strings.TrimSpace(os.Getenv("SWAP_THORCHAIN_BASE_URL")),
		Affiliate: strings.TrimSpace(os.Getenv("SWAP_THORCHAIN_AFFILIATE")),
	}
	if raw := strings.TrimSpace(os.Getenv("SWAP_THORCHAIN_AFFILIATE_BPS")); raw != "" {
		if value, err := strconv.Atoi(raw); err == nil {
			cfg.AffiliateBps = value
		}
	}
	if raw := strings.TrimSpace(os.Getenv("SWAP_THORCHAIN_TIMEOUT_MS")); raw != "" {
		if ms, err := strconv.Atoi(raw); err == nil && ms > 0 {
			cfg.Timeout = time.Duration(ms) * time.Millisecond
		}
	}
	return cfg
}

// Provider implements aggregator.CrossChainProvider for THORChain.
type Provider struct {
	baseURL      string
	affiliate    string
	affiliateBps int
	client       *http.Client
}

// New returns a configured THORChain provider.
func New(cfg Config) *Provider {
	baseURL := strings.TrimRight(strings.TrimSpace(cfg.BaseURL), "/")
	if baseURL == "" {
		baseURL = defaultBaseURL
	}
	timeout := cfg.Timeout
	if timeout <= 0 {
		timeout = defaultTimeout
	}
	affiliate := strings.TrimSpace(cfg.Affiliate)
	affiliateBps := cfg.AffiliateBps
	if affiliate == "" || affiliateBps < 0 || affiliateBps > 1000 {
		affiliateBps = 0
	}
	return &Provider{
		baseURL:      baseURL,
		affiliate:    affiliate,
		affiliateBps: affiliateBps,
		client:       &http.Client{Timeout: timeout},
	}
}

// Name returns the provider identifier.
func (p *Provider) Name() string { return "thorchain" }

type quoteResponse struct {
	Code                       int    `json:"code"`
	Message                    string `json:"message"`
	InboundAddress             string `json:"inbound_address"`
	Memo                       string `json:"memo"`
	Expiry                     int64  `json:"expiry"`
	ExpectedAmountOut          string `json:"expected_amount_out"`
	OutboundDelaySeconds       int    `json:"outbound_delay_seconds"`
	InboundConfirmationSeconds int    `json:"inbound_confirmation_seconds"`
	TotalSwapSeconds           int    `json:"total_swap_seconds"`
	Warning                    string `json:"warning"`
	Notes                      string `json:"notes"`
	Fees                       struct {
		Total       string `json:"total"`
		Outbound    string `json:"outbound"`
		Liquidity   string `json:"liquidity"`
		SlippageBps int    `json:"slippage_bps"`
		TotalBps    int    `json:"total_bps"`
	} `json:"fees"`
}

var assets = map[string]string{
	"bitcoin:BTC":    "BTC.BTC",
	"litecoin:LTC":   "LTC.LTC",
	"ethereum:ETH":   "ETH.ETH",
	"ethereum:USDC":  "ETH.USDC-0XA0B86991C6218B36C1D19D4A2E9EB0CE3606EB48",
	"ethereum:USDT":  "ETH.USDT-0XDAC17F958D2EE523A2206206994597C13D831EC7",
	"ethereum:DAI":   "ETH.DAI-0X6B175474E89094C44DA98B954EEDEAC495271D0F",
	"ethereum:WBTC":  "ETH.WBTC-0X2260FAC5E5542A773AA44FBCFEDF7C193BC2C599",
	"ethereum:AAVE":  "ETH.AAVE-0X7FC66500C84A76AD7E9C93437BFC5AC33E2DDAE9",
	"bsc:BNB":        "BSC.BNB",
	"bsc:USDC":       "BSC.USDC-0X8AC76A51CC950D9822D68B83FE1AD97B32CD580D",
	"bsc:USDT":       "BSC.USDT-0X55D398326F99059FF775485246999027B3197955",
	"bsc:BTCB":       "BSC.BTCB-0X7130D2A12B9BCBFAE4F2634D864A1EE1CE3EAD9C",
	"bsc:ETH":        "BSC.ETH-0X2170ED0880AC9A755FD29B2688956BD959F933F8",
	"base:ETH":       "BASE.ETH",
	"base:USDC":      "BASE.USDC-0X833589FCD6EDB6E08F4C7C32D4F71B54BDA02913",
	"avalanche:AVAX": "AVAX.AVAX",
	"avalanche:USDC": "AVAX.USDC-0XB97EF9EF8734C71904D8002F8B6BC66DD9C48A6E",
	"avalanche:USDT": "AVAX.USDT-0X9702230A8EA53601F5CD2DC00FDBC13D4DF4A8C7",
	"solana:SOL":     "SOL.SOL",
}

func assetForToken(chain chains.Chain, token tokens.Token) (string, bool) {
	key := strings.ToLower(strings.TrimSpace(chain.ShortName)) + ":" + strings.ToUpper(strings.TrimSpace(token.Symbol))
	asset, ok := assets[key]
	return asset, ok
}

func isNoRouteMessage(message string) bool {
	lower := strings.ToLower(strings.TrimSpace(message))
	if lower == "" {
		return false
	}
	for _, marker := range []string{
		"trading is halted",
		"trading is paused",
		"pool does not exist",
		"no pools",
		"not supported",
		"invalid address",
		"throname doesn't exist",
	} {
		if strings.Contains(lower, marker) {
			return true
		}
	}
	return false
}

// GetQuotes fetches a THORChain swap quote. The quote is comparison-only
// because SwapMesh does not build native inbound transfers yet.
func (p *Provider) GetQuotes(ctx context.Context, req models.QuoteRequest, fromChain, toChain chains.Chain, fromToken, toToken tokens.Token) ([]models.Quote, []string, error) {
	fromAsset, ok := assetForToken(fromChain, fromToken)
	if !ok {
		return nil, nil, nil
	}
	toAsset, ok := assetForToken(toChain, toToken)
	if !ok || fromAsset == toAsset {
		return nil, nil, nil
	}
	amountBase, err := pricing.DecimalToBaseUnits(req.Amount, 8)
	if err != nil {
		return nil, nil, fmt.Errorf("thorchain: invalid amount: %w", err)
	}
	if amountBase == "0" {
		return nil, nil, fmt.Errorf("thorchain: amount must be positive")
	}

	params := url.Values{}
	params.Set("from_asset", fromAsset)
	params.Set("to_asset", toAsset)
	params.Set("amount", amountBase)
	if destination := strings.TrimSpace(req.Recipient); destination != "" {
		params.Set("destination", destination)
	}
	if p.affiliate != "" && p.affiliateBps > 0 {
		params.Set("affiliate", p.affiliate)
		params.Set("affiliate_bps", strconv.Itoa(p.affiliateBps))
	}

	httpReq, err := http.NewRequestWithContext(ctx, http.MethodGet, p.baseURL+"/thorchain/quote/swap?"+params.Encode(), nil)
	if err != nil {
		return nil, nil, err
	}
	httpReq.Header.Set("Accept", "application/json")
	httpReq.Header.Set("User-Agent", userAgent)
	resp, err := p.client.Do(httpReq)
	if err != nil {
		return nil, nil, err
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if err != nil {
		return nil, nil, err
	}
	if resp.StatusCode != http.StatusOK {
		var out quoteResponse
		if err := json.Unmarshal(body, &out); err == nil && isNoRouteMessage(out.Message) {
			return nil, nil, nil
		}
		message := strings.TrimSpace(string(body))
		if len(message) > 160 {
			message = message[:160] + "..."
		}
		if resp.StatusCode == http.StatusTooManyRequests {
			return nil, nil, models.RateLimited(fmt.Errorf("thorchain: rate limited (status 429): %s", message))
		}
		return nil, nil, fmt.Errorf("thorchain quote status %d: %s", resp.StatusCode, message)
	}

	var out quoteResponse
	if err := json.Unmarshal(body, &out); err != nil {
		return nil, nil, fmt.Errorf("thorchain invalid quote response: %w", err)
	}
	if out.Code != 0 {
		if isNoRouteMessage(out.Message) {
			return nil, nil, nil
		}
		message := strings.TrimSpace(out.Message)
		if message == "" {
			message = "quote failed"
		}
		return nil, nil, fmt.Errorf("thorchain quote error code=%d: %s", out.Code, message)
	}
	expected := strings.TrimSpace(out.ExpectedAmountOut)
	if expected == "" {
		return nil, nil, nil
	}
	amountOut, err := pricing.BaseUnitsToDecimal(expected, 8)
	if err != nil {
		return nil, nil, fmt.Errorf("thorchain invalid expected_amount_out %q: %w", expected, err)
	}
	amountOutBase, err := pricing.DecimalToBaseUnits(amountOut, toToken.Decimals)
	if err != nil {
		return nil, nil, fmt.Errorf("thorchain output decimals: %w", err)
	}
	eta := out.TotalSwapSeconds
	if eta <= 0 {
		eta = out.InboundConfirmationSeconds + out.OutboundDelaySeconds
	}
	var expiresAt *time.Time
	if out.Expiry > 0 {
		expires := time.Unix(out.Expiry, 0).UTC()
		expiresAt = &expires
	}
	sum := sha256.Sum256([]byte(fromAsset + "|" + toAsset + "|" + amountBase + "|" + strconv.FormatInt(out.Expiry, 10)))
	quote := models.Quote{
		ID:                 "thorchain-" + hex.EncodeToString(sum[:8]),
		Provider:           "thorchain",
		ProviderType:       "crosschain",
		Executable:         false,
		FromChainID:        fromChain.ID,
		ToChainID:          toChain.ID,
		FromToken:          tokenRef(fromToken),
		ToToken:            tokenRef(toToken),
		AmountIn:           strings.TrimSpace(req.Amount),
		AmountInBaseUnits:  amountBase,
		AmountOut:          amountOut,
		AmountOutBaseUnits: amountOutBase,
		ETA:                eta,
		Route: []models.RouteStep{{
			Type:        "bridge",
			Provider:    "THORChain",
			FromChainID: fromChain.ID,
			ToChainID:   toChain.ID,
			FromToken:   fromToken.Symbol,
			ToToken:     toToken.Symbol,
			AmountIn:    strings.TrimSpace(req.Amount),
			AmountOut:   amountOut,
			ETA:         eta,
		}},
		Risk:      models.RiskAssessment{Level: "medium", Flags: []string{"quote_only"}},
		Warnings:  []string{"thorchain: quote-only in SwapMesh; native inbound transfer execution is not enabled yet"},
		ExpiresAt: expiresAt,
		Raw:       append(json.RawMessage(nil), body...),
	}
	return []models.Quote{quote}, nil, nil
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
