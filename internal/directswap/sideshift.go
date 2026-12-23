package directswap

import (
	"bytes"
	"context"
	"crypto/ed25519"
	"encoding/hex"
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
	defaultSideShiftBaseURL = "https://sideshift.ai"
	sideShiftTermsURL       = "https://sideshift.ai/"
	sideShiftRefundPolicy   = "Automatic refund to the refund address when provided; otherwise set a refund address on the SideShift order page. Review SideShift refund rules and restricted regions."
)

// SideShiftConfig configures the SideShift fixed-rate direct-transfer provider.
type SideShiftConfig struct {
	BaseURL     string
	AffiliateID string
	SecretKey   string
	Timeout     time.Duration
	Client      *http.Client
}

// SideShiftProvider implements direct-transfer quotes and fixed-rate shifts
// through the SideShift.ai v2 API using Ed25519 signed requests.
type SideShiftProvider struct {
	baseURL     string
	affiliateID string
	publicKey   string
	privateKey  ed25519.PrivateKey
	client      *http.Client
}

// NewSideShiftProvider validates config and creates a SideShift provider.
func NewSideShiftProvider(cfg SideShiftConfig) (*SideShiftProvider, error) {
	affiliateID := strings.TrimSpace(cfg.AffiliateID)
	if affiliateID == "" {
		return nil, fmt.Errorf("sideshift: affiliate ID is required (SWAP_SIDESHIFT_AFFILIATE_ID)")
	}
	secretHex := strings.TrimSpace(cfg.SecretKey)
	secretHex = strings.TrimPrefix(strings.TrimPrefix(secretHex, "0x"), "0X")
	rawKey, err := hex.DecodeString(secretHex)
	if err != nil {
		return nil, fmt.Errorf("sideshift: secret key must be hex encoded: %w", err)
	}
	var privateKey ed25519.PrivateKey
	switch len(rawKey) {
	case ed25519.SeedSize:
		privateKey = ed25519.NewKeyFromSeed(rawKey)
	case ed25519.PrivateKeySize:
		privateKey = ed25519.PrivateKey(rawKey)
	default:
		return nil, fmt.Errorf("sideshift: secret key must be a 32-byte seed or 64-byte private key (got %d bytes)", len(rawKey))
	}
	publicKey := privateKey.Public().(ed25519.PublicKey)

	baseURL := strings.TrimRight(strings.TrimSpace(cfg.BaseURL), "/")
	if baseURL == "" {
		baseURL = defaultSideShiftBaseURL
	}
	if _, err := url.ParseRequestURI(baseURL); err != nil {
		return nil, fmt.Errorf("sideshift: base URL is invalid: %w", err)
	}
	timeout := cfg.Timeout
	if timeout <= 0 {
		timeout = defaultDirectProviderTimeout
	}
	client := cfg.Client
	if client == nil {
		client = &http.Client{Timeout: timeout}
	}
	return &SideShiftProvider{
		baseURL:     baseURL,
		affiliateID: affiliateID,
		publicKey:   hex.EncodeToString(publicKey),
		privateKey:  privateKey,
		client:      client,
	}, nil
}

// Name returns the stable provider identifier.
func (p *SideShiftProvider) Name() string { return "sideshift" }

var sideShiftNetworks = map[string]string{
	"bip122:000000000019d6689c085ae165831e93": "bitcoin",
	"eip155:1":     "ethereum",
	"eip155:42161": "arbitrum",
	"eip155:8453":  "base",
	"eip155:10":    "optimism",
	"eip155:137":   "polygon",
	"eip155:56":    "bsc",
	"eip155:43114": "avax",
	"solana:5eykt4usfv8p8njdtrepy1vzqkqzkvdp": "solana",
	"tron:728126428": "tron",
}

func sideShiftAsset(chainID, tokenAddress, symbol string) (coin, network string, err error) {
	network, ok := sideShiftNetworks[strings.ToLower(strings.TrimSpace(chainID))]
	if !ok {
		return "", "", fmt.Errorf("sideshift does not support chain %s", chainID)
	}
	address := strings.TrimSpace(tokenAddress)
	if address != "" && !strings.EqualFold(address, tokens.NativeAddress) {
		coin = address
	} else {
		coin = strings.ToLower(strings.TrimSpace(symbol))
	}
	if coin == "" {
		return "", "", fmt.Errorf("missing token identifier for chain %s", chainID)
	}
	return coin, network, nil
}

type sideShiftQuoteRequest struct {
	AffiliateID    string `json:"affiliateId"`
	DepositCoin    string `json:"depositCoin"`
	DepositNetwork string `json:"depositNetwork"`
	SettleCoin     string `json:"settleCoin"`
	SettleNetwork  string `json:"settleNetwork"`
	DepositAmount  string `json:"depositAmount"`
}

type sideShiftQuoteResponse struct {
	ID             string `json:"id"`
	CreatedAt      string `json:"createdAt"`
	DepositCoin    string `json:"depositCoin"`
	SettleCoin     string `json:"settleCoin"`
	DepositNetwork string `json:"depositNetwork"`
	SettleNetwork  string `json:"settleNetwork"`
	ExpiresAt      string `json:"expiresAt"`
	DepositAmount  string `json:"depositAmount"`
	SettleAmount   string `json:"settleAmount"`
	Rate           string `json:"rate"`
	AffiliateID    string `json:"affiliateId"`
}

type sideShiftOrderRequest struct {
	AffiliateID   string `json:"affiliateId"`
	QuoteID       string `json:"quoteId"`
	SettleAddress string `json:"settleAddress"`
	RefundAddress string `json:"refundAddress,omitempty"`
}

type sideShiftShift struct {
	ID                  string `json:"id"`
	CreatedAt           string `json:"createdAt"`
	DepositCoin         string `json:"depositCoin"`
	SettleCoin          string `json:"settleCoin"`
	DepositNetwork      string `json:"depositNetwork"`
	SettleNetwork       string `json:"settleNetwork"`
	DepositAddress      string `json:"depositAddress"`
	DepositMemo         string `json:"depositMemo"`
	SettleAddress       string `json:"settleAddress"`
	SettleMemo          string `json:"settleMemo"`
	RefundAddress       string `json:"refundAddress"`
	RefundMemo          string `json:"refundMemo"`
	Type                string `json:"type"`
	QuoteID             string `json:"quoteId"`
	DepositAmount       string `json:"depositAmount"`
	SettleAmount        string `json:"settleAmount"`
	DepositMin          string `json:"depositMin"`
	DepositMax          string `json:"depositMax"`
	ExpiresAt           string `json:"expiresAt"`
	Status              string `json:"status"`
	AverageShiftSeconds string `json:"averageShiftSeconds"`
	Rate                string `json:"rate"`
	UpdatedAt           string `json:"updatedAt"`
	DepositHash         string `json:"depositHash"`
	SettleHash          string `json:"settleHash"`
	RefundHash          string `json:"refundHash"`
	Issue               string `json:"issue"`
}

// Quote requests a fixed-rate quote from POST /api/v2/quotes.
func (p *SideShiftProvider) Quote(ctx context.Context, req QuoteRequest) (ProviderQuote, error) {
	fromCoin, fromNetwork, err := sideShiftAsset(req.FromChainID, req.FromToken, req.FromSymbol)
	if err != nil {
		return ProviderQuote{}, err
	}
	toCoin, toNetwork, err := sideShiftAsset(req.ToChainID, req.ToToken, req.ToSymbol)
	if err != nil {
		return ProviderQuote{}, err
	}
	payload := sideShiftQuoteRequest{
		AffiliateID:    p.affiliateID,
		DepositCoin:    fromCoin,
		DepositNetwork: fromNetwork,
		SettleCoin:     toCoin,
		SettleNetwork:  toNetwork,
		DepositAmount:  strings.TrimSpace(req.Amount),
	}
	var resp sideShiftQuoteResponse
	if err := p.doJSON(ctx, http.MethodPost, "/api/v2/quotes", payload, &resp); err != nil {
		return ProviderQuote{}, err
	}
	if strings.TrimSpace(resp.ID) == "" {
		return ProviderQuote{}, fmt.Errorf("sideshift: quote response missing id")
	}
	expires, err := parseOptionalTime(&resp.ExpiresAt)
	if err != nil {
		return ProviderQuote{}, fmt.Errorf("sideshift: invalid quote expiresAt: %w", err)
	}
	amountIn := strings.TrimSpace(resp.DepositAmount)
	if amountIn == "" {
		amountIn = strings.TrimSpace(req.Amount)
	}
	return ProviderQuote{
		QuoteID:      strings.TrimSpace(resp.ID),
		AmountIn:     amountIn,
		AmountOut:    strings.TrimSpace(resp.SettleAmount),
		Rate:         strings.TrimSpace(resp.Rate),
		ExpiresAt:    expires,
		Fixed:        true,
		KycRating:    "medium",
		RefundPolicy: sideShiftRefundPolicy,
		TermsURL:     sideShiftTermsURL,
	}, nil
}

// CreateOrder creates a fixed-rate shift via POST /api/v2/shifts/fixed.
func (p *SideShiftProvider) CreateOrder(ctx context.Context, req ProviderOrderRequest) (ProviderOrder, error) {
	quoteID := strings.TrimSpace(req.QuoteID)
	if quoteID == "" {
		return ProviderOrder{}, fmt.Errorf("sideshift: quote id is required")
	}
	recipient := strings.TrimSpace(req.Recipient)
	if recipient == "" {
		return ProviderOrder{}, fmt.Errorf("sideshift: settle address is required")
	}
	payload := sideShiftOrderRequest{
		AffiliateID:   p.affiliateID,
		QuoteID:       quoteID,
		SettleAddress: recipient,
		RefundAddress: strings.TrimSpace(req.RefundTo),
	}
	var resp sideShiftShift
	if err := p.doJSON(ctx, http.MethodPost, "/api/v2/shifts/fixed", payload, &resp); err != nil {
		return ProviderOrder{}, err
	}
	return p.orderFromShift(resp)
}

// OrderStatus refreshes a shift via GET /api/v2/shifts/{id}.
func (p *SideShiftProvider) OrderStatus(ctx context.Context, providerOrderID string) (ProviderOrder, error) {
	id := strings.TrimSpace(providerOrderID)
	if id == "" {
		return ProviderOrder{}, fmt.Errorf("sideshift: shift id is required")
	}
	var resp sideShiftShift
	if err := p.doJSON(ctx, http.MethodGet, "/api/v2/shifts/"+url.PathEscape(id), nil, &resp); err != nil {
		return ProviderOrder{}, err
	}
	return p.orderFromShift(resp)
}

func (p *SideShiftProvider) orderFromShift(resp sideShiftShift) (ProviderOrder, error) {
	expires, err := parseOptionalTime(&resp.ExpiresAt)
	if err != nil {
		return ProviderOrder{}, fmt.Errorf("sideshift: invalid shift expiresAt: %w", err)
	}
	rawStatus := strings.ToLower(strings.TrimSpace(resp.Status))
	status := sideShiftOrderStatus(rawStatus)
	warnings := []string{}
	switch rawStatus {
	case "review":
		warnings = append(warnings, "SideShift flagged this order for human review; it may be settled or refunded.")
	case "multiple":
		warnings = append(warnings, "SideShift detected multiple deposits; only the first valid deposit is settled for fixed-rate shifts.")
	}
	issue := strings.TrimSpace(resp.Issue)
	if issue != "" {
		warnings = append(warnings, "SideShift reported an issue: "+issue)
	}
	refundHash := strings.TrimSpace(resp.RefundHash)
	return ProviderOrder{
		ProviderOrderID:     strings.TrimSpace(resp.ID),
		Status:              status,
		DepositAddress:      strings.TrimSpace(resp.DepositAddress),
		DepositMemo:         strings.TrimSpace(resp.DepositMemo),
		DepositMemoRequired: strings.TrimSpace(resp.DepositMemo) != "",
		AmountIn:            strings.TrimSpace(resp.DepositAmount),
		AmountOut:           strings.TrimSpace(resp.SettleAmount),
		Rate:                strings.TrimSpace(resp.Rate),
		ETA:                 parseSideShiftETA(resp.AverageShiftSeconds),
		ExpiresAt:           expires,
		KycRating:           "medium",
		RefundPolicy:        sideShiftRefundPolicy,
		TermsURL:            sideShiftTermsURL,
		PayoutTXHash:        strings.TrimSpace(resp.SettleHash),
		RefundTXHash:        refundHash,
		FailureReason:       issue,
		Warnings:            warnings,
	}, nil
}

func sideShiftOrderStatus(raw string) string {
	switch strings.ToLower(strings.TrimSpace(raw)) {
	case "waiting", "":
		return StatusAwaitingDeposit
	case "pending", "multiple":
		return StatusConfirming
	case "processing", "review":
		return StatusProcessing
	case "settling":
		return StatusSending
	case "settled":
		return StatusCompleted
	case "refund", "refunding", "refunded":
		return StatusRefunded
	case "expired":
		return StatusExpired
	case "failed", "error", "canceled", "cancelled":
		return StatusFailed
	default:
		return NormalizeStatus(raw)
	}
}

func parseSideShiftETA(raw string) int {
	value := strings.TrimSpace(raw)
	if value == "" {
		return 0
	}
	seconds, err := strconv.ParseFloat(value, 64)
	if err != nil || seconds <= 0 || math.IsNaN(seconds) || math.IsInf(seconds, 0) {
		return 0
	}
	return int(math.Round(seconds))
}

func (p *SideShiftProvider) doJSON(ctx context.Context, method, path string, payload any, out any) error {
	var bodyBytes []byte
	if payload != nil {
		encoded, err := json.Marshal(payload)
		if err != nil {
			return fmt.Errorf("sideshift: encode request: %w", err)
		}
		bodyBytes = encoded
	}
	timestamp := strconv.FormatInt(time.Now().UnixMilli(), 10)
	message := timestamp + strings.ToUpper(method) + path + string(bodyBytes)
	signature := ed25519.Sign(p.privateKey, []byte(message))

	var body io.Reader
	if bodyBytes != nil {
		body = bytes.NewReader(bodyBytes)
	}
	request, err := http.NewRequestWithContext(ctx, method, p.baseURL+path, body)
	if err != nil {
		return fmt.Errorf("sideshift: create request: %w", err)
	}
	request.Header.Set("Accept", "application/json")
	request.Header.Set("User-Agent", directProviderUserAgent)
	request.Header.Set("x-sideshift-key", p.publicKey)
	request.Header.Set("x-sideshift-timestamp", timestamp)
	request.Header.Set("x-sideshift-signature", hex.EncodeToString(signature))
	if payload != nil {
		request.Header.Set("Content-Type", "application/json")
	}
	if ip := userIPFromContext(ctx); ip != "" {
		request.Header.Set("x-user-ip", ip)
	}

	response, err := p.client.Do(request)
	if err != nil {
		return fmt.Errorf("sideshift: request failed: %w", err)
	}
	defer response.Body.Close()
	data, err := io.ReadAll(io.LimitReader(response.Body, 1<<20))
	if err != nil {
		return fmt.Errorf("sideshift: read response: %w", err)
	}
	if response.StatusCode < 200 || response.StatusCode >= 300 {
		var errResp struct {
			Error struct {
				Message string `json:"message"`
				Code    string `json:"code"`
			} `json:"error"`
			Message string `json:"message"`
			Code    string `json:"code"`
		}
		_ = json.Unmarshal(data, &errResp)
		message := strings.TrimSpace(errResp.Error.Message)
		code := strings.TrimSpace(errResp.Error.Code)
		if message == "" {
			message = strings.TrimSpace(errResp.Message)
		}
		if code == "" {
			code = strings.TrimSpace(errResp.Code)
		}
		if message == "" {
			message = strings.TrimSpace(string(data))
		}
		if len(message) > 200 {
			message = message[:200] + "..."
		}
		if code != "" {
			return fmt.Errorf("sideshift: %s (%s)", message, code)
		}
		return fmt.Errorf("sideshift: provider error %d: %s", response.StatusCode, message)
	}
	if out == nil {
		return nil
	}
	if err := json.Unmarshal(data, out); err != nil {
		return fmt.Errorf("sideshift: invalid JSON response: %w", err)
	}
	return nil
}
