package directswap

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

const directProviderUserAgent = "swapmesh-direct/1.0"

const defaultDirectProviderTimeout = 15 * time.Second

// HTTPProviderConfig configures the generic HTTP direct-transfer provider
// adapter. The adapter contract is documented in docs/API.md.
type HTTPProviderConfig struct {
	Name    string
	BaseURL string
	APIKey  string
	Timeout time.Duration
	Client  *http.Client
}

// HTTPProvider talks to a direct-transfer gateway over HTTP/JSON.
type HTTPProvider struct {
	name    string
	baseURL string
	apiKey  string
	client  *http.Client
}

// NewHTTPProvider validates the config and creates a provider adapter.
func NewHTTPProvider(cfg HTTPProviderConfig) (*HTTPProvider, error) {
	name := strings.ToLower(strings.TrimSpace(cfg.Name))
	if name == "" {
		return nil, fmt.Errorf("direct provider name is required")
	}
	baseURL := strings.TrimRight(strings.TrimSpace(cfg.BaseURL), "/")
	if baseURL == "" {
		return nil, fmt.Errorf("direct provider %s base URL is required", name)
	}
	if _, err := url.ParseRequestURI(baseURL); err != nil {
		return nil, fmt.Errorf("direct provider %s base URL is invalid: %w", name, err)
	}
	client := cfg.Client
	if client == nil {
		timeout := cfg.Timeout
		if timeout <= 0 {
			timeout = defaultDirectProviderTimeout
		}
		client = &http.Client{Timeout: timeout}
	}
	return &HTTPProvider{
		name:    name,
		baseURL: baseURL,
		apiKey:  strings.TrimSpace(cfg.APIKey),
		client:  client,
	}, nil
}

// Name returns the provider identifier.
func (p *HTTPProvider) Name() string { return p.name }

type httpQuoteRequest struct {
	FromChainID string `json:"from_chain_id"`
	ToChainID   string `json:"to_chain_id"`
	FromToken   string `json:"from_token"`
	ToToken     string `json:"to_token"`
	FromSymbol  string `json:"from_symbol"`
	ToSymbol    string `json:"to_symbol"`
	FromNetwork string `json:"from_network"`
	ToNetwork   string `json:"to_network"`
	Amount      string `json:"amount"`
	Recipient   string `json:"recipient,omitempty"`
	RefundTo    string `json:"refund_to,omitempty"`
}

type httpQuoteResponse struct {
	QuoteID      string   `json:"provider_quote_id"`
	AmountIn     string   `json:"amount_in"`
	AmountOut    string   `json:"amount_out"`
	AmountOutUSD string   `json:"amount_out_usd"`
	Rate         string   `json:"rate"`
	MinAmount    string   `json:"min_amount"`
	MaxAmount    string   `json:"max_amount"`
	ETA          int      `json:"eta_seconds"`
	ExpiresAt    *string  `json:"expires_at"`
	Fixed        bool     `json:"fixed"`
	KycRating    string   `json:"kyc_rating"`
	KycRequired  *bool    `json:"kyc_required"`
	RefundPolicy string   `json:"refund_policy"`
	TermsURL     string   `json:"terms_url"`
	Warnings     []string `json:"warnings"`
}

type httpOrderRequest struct {
	ProviderQuoteID string `json:"provider_quote_id,omitempty"`
	FromChainID     string `json:"from_chain_id"`
	ToChainID       string `json:"to_chain_id"`
	FromToken       string `json:"from_token"`
	ToToken         string `json:"to_token"`
	FromSymbol      string `json:"from_symbol"`
	ToSymbol        string `json:"to_symbol"`
	FromNetwork     string `json:"from_network"`
	ToNetwork       string `json:"to_network"`
	Amount          string `json:"amount"`
	Recipient       string `json:"recipient"`
	RefundTo        string `json:"refund_to,omitempty"`
}

type httpOrderResponse struct {
	ProviderOrderID     string   `json:"provider_order_id"`
	Status              string   `json:"status"`
	DepositAddress      string   `json:"deposit_address"`
	DepositMemo         string   `json:"deposit_memo"`
	DepositMemoRequired bool     `json:"deposit_memo_required"`
	AmountIn            string   `json:"amount_in"`
	AmountOut           string   `json:"amount_out"`
	AmountOutUSD        string   `json:"amount_out_usd"`
	Rate                string   `json:"rate"`
	ETA                 int      `json:"eta_seconds"`
	ExpiresAt           *string  `json:"expires_at"`
	KycRating           string   `json:"kyc_rating"`
	KycRequired         *bool    `json:"kyc_required"`
	RefundPolicy        string   `json:"refund_policy"`
	TermsURL            string   `json:"terms_url"`
	PayoutTXHash        string   `json:"payout_tx_hash"`
	RefundTXHash        string   `json:"refund_tx_hash"`
	FailureReason       string   `json:"failure_reason"`
	Warnings            []string `json:"warnings"`
}

// Quote requests an estimate from POST {baseURL}/quote.
func (p *HTTPProvider) Quote(ctx context.Context, req QuoteRequest) (ProviderQuote, error) {
	payload := httpQuoteRequest{
		FromChainID: req.FromChainID,
		ToChainID:   req.ToChainID,
		FromToken:   req.FromToken,
		ToToken:     req.ToToken,
		FromSymbol:  req.FromSymbol,
		ToSymbol:    req.ToSymbol,
		FromNetwork: req.FromNetwork,
		ToNetwork:   req.ToNetwork,
		Amount:      req.Amount,
		Recipient:   req.Recipient,
		RefundTo:    req.RefundTo,
	}
	var resp httpQuoteResponse
	if err := p.doJSON(ctx, http.MethodPost, "/quote", payload, &resp); err != nil {
		return ProviderQuote{}, err
	}
	expires, err := parseOptionalTime(resp.ExpiresAt)
	if err != nil {
		return ProviderQuote{}, fmt.Errorf("%s: invalid expires_at: %w", p.name, err)
	}
	return ProviderQuote{
		QuoteID:      strings.TrimSpace(resp.QuoteID),
		AmountIn:     resp.AmountIn,
		AmountOut:    resp.AmountOut,
		AmountOutUSD: resp.AmountOutUSD,
		Rate:         resp.Rate,
		MinAmount:    resp.MinAmount,
		MaxAmount:    resp.MaxAmount,
		ETA:          resp.ETA,
		ExpiresAt:    expires,
		Fixed:        resp.Fixed,
		KycRating:    resp.KycRating,
		KycRequired:  resp.KycRequired,
		RefundPolicy: resp.RefundPolicy,
		TermsURL:     resp.TermsURL,
		Warnings:     append([]string(nil), resp.Warnings...),
	}, nil
}

// CreateOrder creates a deposit-address order via POST {baseURL}/orders.
func (p *HTTPProvider) CreateOrder(ctx context.Context, req ProviderOrderRequest) (ProviderOrder, error) {
	payload := httpOrderRequest{
		ProviderQuoteID: req.QuoteID,
		FromChainID:     req.FromChainID,
		ToChainID:       req.ToChainID,
		FromToken:       req.FromToken,
		ToToken:         req.ToToken,
		FromSymbol:      req.FromSymbol,
		ToSymbol:        req.ToSymbol,
		FromNetwork:     req.FromNetwork,
		ToNetwork:       req.ToNetwork,
		Amount:          req.Amount,
		Recipient:       req.Recipient,
		RefundTo:        req.RefundTo,
	}
	var resp httpOrderResponse
	if err := p.doJSON(ctx, http.MethodPost, "/orders", payload, &resp); err != nil {
		return ProviderOrder{}, err
	}
	return p.orderFromResponse(resp)
}

// OrderStatus refreshes an order via GET {baseURL}/orders/{id}.
func (p *HTTPProvider) OrderStatus(ctx context.Context, providerOrderID string) (ProviderOrder, error) {
	id := strings.TrimSpace(providerOrderID)
	if id == "" {
		return ProviderOrder{}, fmt.Errorf("%s: provider order id is required", p.name)
	}
	var resp httpOrderResponse
	if err := p.doJSON(ctx, http.MethodGet, "/orders/"+url.PathEscape(id), nil, &resp); err != nil {
		return ProviderOrder{}, err
	}
	return p.orderFromResponse(resp)
}

func (p *HTTPProvider) orderFromResponse(resp httpOrderResponse) (ProviderOrder, error) {
	expires, err := parseOptionalTime(resp.ExpiresAt)
	if err != nil {
		return ProviderOrder{}, fmt.Errorf("%s: invalid expires_at: %w", p.name, err)
	}
	return ProviderOrder{
		ProviderOrderID:     strings.TrimSpace(resp.ProviderOrderID),
		Status:              resp.Status,
		DepositAddress:      resp.DepositAddress,
		DepositMemo:         resp.DepositMemo,
		DepositMemoRequired: resp.DepositMemoRequired,
		AmountIn:            resp.AmountIn,
		AmountOut:           resp.AmountOut,
		AmountOutUSD:        resp.AmountOutUSD,
		Rate:                resp.Rate,
		ETA:                 resp.ETA,
		ExpiresAt:           expires,
		KycRating:           resp.KycRating,
		KycRequired:         resp.KycRequired,
		RefundPolicy:        resp.RefundPolicy,
		TermsURL:            resp.TermsURL,
		PayoutTXHash:        resp.PayoutTXHash,
		RefundTXHash:        resp.RefundTXHash,
		FailureReason:       resp.FailureReason,
		Warnings:            append([]string(nil), resp.Warnings...),
	}, nil
}

func (p *HTTPProvider) doJSON(ctx context.Context, method, path string, payload any, out any) error {
	var body io.Reader
	if payload != nil {
		encoded, err := json.Marshal(payload)
		if err != nil {
			return fmt.Errorf("%s: encode request: %w", p.name, err)
		}
		body = bytes.NewReader(encoded)
	}
	request, err := http.NewRequestWithContext(ctx, method, p.baseURL+path, body)
	if err != nil {
		return fmt.Errorf("%s: create request: %w", p.name, err)
	}
	request.Header.Set("Accept", "application/json")
	request.Header.Set("User-Agent", directProviderUserAgent)
	if payload != nil {
		request.Header.Set("Content-Type", "application/json")
	}
	if p.apiKey != "" {
		request.Header.Set("Authorization", "Bearer "+p.apiKey)
	}
	resp, err := p.client.Do(request)
	if err != nil {
		return fmt.Errorf("%s: request failed: %w", p.name, err)
	}
	defer resp.Body.Close()
	data, err := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if err != nil {
		return fmt.Errorf("%s: read response: %w", p.name, err)
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		message := strings.TrimSpace(string(data))
		if len(message) > 200 {
			message = message[:200] + "..."
		}
		if message == "" {
			return fmt.Errorf("%s: provider error %d", p.name, resp.StatusCode)
		}
		return fmt.Errorf("%s: provider error %d: %s", p.name, resp.StatusCode, message)
	}
	if out == nil {
		return nil
	}
	if err := json.Unmarshal(data, out); err != nil {
		return fmt.Errorf("%s: invalid JSON response: %w", p.name, err)
	}
	return nil
}

func parseOptionalTime(raw *string) (*time.Time, error) {
	if raw == nil {
		return nil, nil
	}
	value := strings.TrimSpace(*raw)
	if value == "" {
		return nil, nil
	}
	parsed, err := time.Parse(time.RFC3339, value)
	if err != nil {
		return nil, err
	}
	parsed = parsed.UTC()
	return &parsed, nil
}
