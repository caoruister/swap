// Package models defines the unified cross-chain quote API models.
package models

import (
	"encoding/json"
	"time"
)

// QuoteSide identifies whether the input or output amount is fixed.
type QuoteSide string

const (
	SideExactIn  QuoteSide = "exact_in"
	SideExactOut QuoteSide = "exact_out"
)

// QuoteRequest is the unified multi-chain quote request. Amount is expressed in
// human-readable units for the from token.
type QuoteRequest struct {
	FromChainID   string    `json:"from_chain_id"`
	ToChainID     string    `json:"to_chain_id"`
	FromToken     string    `json:"from_token"`
	ToToken       string    `json:"to_token"`
	Amount        string    `json:"amount"`
	Side          QuoteSide `json:"side,omitempty"`
	Slippage      float64   `json:"slippage,omitempty"`
	Sender        string    `json:"sender,omitempty"`
	Recipient     string    `json:"recipient,omitempty"`
	RefundTo      string    `json:"refund_to,omitempty"`
	IntegratorFee float64   `json:"integrator_fee,omitempty"`

	// Legacy-compatible fields accepted as fallbacks.
	NetworkFrom string `json:"network_from,omitempty"`
	NetworkTo   string `json:"network_to,omitempty"`
	ChainID     string `json:"chain_id,omitempty"`
	TickerFrom  string `json:"ticker_from,omitempty"`
	TickerTo    string `json:"ticker_to,omitempty"`
	Taker       string `json:"taker,omitempty"`
	Payment     bool   `json:"payment,omitempty"`
}

// TokenRef is the resolved token information echoed back in responses.
type TokenRef struct {
	ChainID  string `json:"chain_id"`
	Address  string `json:"address"`
	Symbol   string `json:"symbol"`
	Name     string `json:"name,omitempty"`
	Decimals int    `json:"decimals"`
}

// FeeBreakdown captures the fee components known for a quote.
type FeeBreakdown struct {
	GasRaw           string `json:"gas_raw,omitempty"`
	GasUSD           string `json:"gas_usd,omitempty"`
	BridgeFeeUSD     string `json:"bridge_fee_usd,omitempty"`
	ProtocolFeeUSD   string `json:"protocol_fee_usd,omitempty"`
	IntegratorFeeUSD string `json:"integrator_fee_usd,omitempty"`
	TotalUSD         string `json:"total_usd,omitempty"`
}

// RouteStep describes one hop in a swap or bridge route.
type RouteStep struct {
	Type        string `json:"type"`
	Provider    string `json:"provider,omitempty"`
	FromChainID string `json:"from_chain_id"`
	ToChainID   string `json:"to_chain_id"`
	FromToken   string `json:"from_token"`
	ToToken     string `json:"to_token"`
	AmountIn    string `json:"amount_in,omitempty"`
	AmountOut   string `json:"amount_out,omitempty"`
	ETA         int    `json:"eta_seconds,omitempty"`
}

// RiskAssessment summarizes execution risk signals for a quote.
type RiskAssessment struct {
	Level string   `json:"level"`
	Flags []string `json:"flags,omitempty"`
}

// Quote is the normalized cross-chain or same-chain quote.
type Quote struct {
	ID                 string          `json:"id"`
	Provider           string          `json:"provider"`
	ProviderType       string          `json:"provider_type"`
	Executable         bool            `json:"executable"`
	Fixed              bool            `json:"fixed,omitempty"`
	KycRating          string          `json:"kyc_rating,omitempty"`
	FromChainID        string          `json:"from_chain_id"`
	ToChainID          string          `json:"to_chain_id"`
	FromToken          TokenRef        `json:"from_token"`
	ToToken            TokenRef        `json:"to_token"`
	AmountIn           string          `json:"amount_in"`
	AmountInBaseUnits  string          `json:"amount_in_base_units,omitempty"`
	AmountOut          string          `json:"amount_out"`
	AmountOutBaseUnits string          `json:"amount_out_base_units,omitempty"`
	AmountInUSD        string          `json:"amount_in_usd,omitempty"`
	AmountOutUSD       string          `json:"amount_out_usd,omitempty"`
	NetAmountOutUSD    string          `json:"net_amount_out_usd,omitempty"`
	Fees               FeeBreakdown    `json:"fees"`
	ETA                int             `json:"eta_seconds"`
	PriceImpact        string          `json:"price_impact,omitempty"`
	Route              []RouteStep     `json:"route,omitempty"`
	TX                 json.RawMessage `json:"tx,omitempty"`
	Risk               RiskAssessment  `json:"risk"`
	Warnings           []string        `json:"warnings,omitempty"`
	ExpiresAt          *time.Time      `json:"expires_at,omitempty"`
	Raw                json.RawMessage `json:"raw,omitempty"`
}

// QuoteResponse is returned by POST /v1/quotes.
type QuoteResponse struct {
	RequestID   string    `json:"request_id,omitempty"`
	FromChainID string    `json:"from_chain_id"`
	ToChainID   string    `json:"to_chain_id"`
	FromToken   TokenRef  `json:"from_token"`
	ToToken     TokenRef  `json:"to_token"`
	Side        QuoteSide `json:"side"`
	Quotes      []Quote   `json:"quotes"`
	Warnings    []string  `json:"warnings,omitempty"`
	BestQuoteID string    `json:"best_quote_id,omitempty"`
}

// ErrorResponse is the JSON error envelope for v2 endpoints.
type ErrorResponse struct {
	Error    string   `json:"error"`
	Warnings []string `json:"warnings,omitempty"`
}
