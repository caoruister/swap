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

// ExecutionMode classifies how a quote can be acted on.
const (
	// ExecutionModeWallet marks a quote that SwapMesh can build and submit
	// through the wallet-signed flow.
	ExecutionModeWallet = "wallet"
	// ExecutionModeDirect marks a direct-transfer quote that creates a
	// deposit-address order at a third-party provider.
	ExecutionModeDirect = "direct"
	// ExecutionModeIndicative marks a quote shown for comparison only because
	// SwapMesh cannot execute it for the requested route.
	ExecutionModeIndicative = "indicative"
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
	// Strategy selects how quotes are ranked. Empty defaults to best_output.
	Strategy string `json:"strategy,omitempty"`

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
	ExecutionMode      string          `json:"execution_mode,omitempty"`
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
	AmountOutMin       string          `json:"amount_out_min,omitempty"`
	NetAmountOutUSD    string          `json:"net_amount_out_usd,omitempty"`
	Fees               FeeBreakdown    `json:"fees"`
	ETA                int             `json:"eta_seconds"`
	PriceImpact        string          `json:"price_impact,omitempty"`
	Route              []RouteStep     `json:"route,omitempty"`
	ApprovalAddress    string          `json:"approval_address,omitempty"`
	TX                 json.RawMessage `json:"tx,omitempty"`
	Risk               RiskAssessment  `json:"risk"`
	Warnings           []string        `json:"warnings,omitempty"`
	ExpiresAt          *time.Time      `json:"expires_at,omitempty"`
	Raw                json.RawMessage `json:"raw,omitempty"`
}

// QuoteResponse is returned by POST /v1/quotes.
type QuoteResponse struct {
	RequestID      string    `json:"request_id,omitempty"`
	FromChainID    string    `json:"from_chain_id"`
	ToChainID      string    `json:"to_chain_id"`
	FromToken      TokenRef  `json:"from_token"`
	ToToken        TokenRef  `json:"to_token"`
	Side           QuoteSide `json:"side"`
	Quotes         []Quote   `json:"quotes"`
	Warnings       []string  `json:"warnings,omitempty"`
	BestQuoteID    string    `json:"best_quote_id,omitempty"`
	Strategy       string    `json:"strategy,omitempty"`
	StrategyReason string    `json:"strategy_reason,omitempty"`
}

// ErrorResponse is the JSON error envelope for v2 endpoints.
type ErrorResponse struct {
	Error    string   `json:"error"`
	Warnings []string `json:"warnings,omitempty"`
}

// SwapBuildRequest asks a provider to build unsigned wallet transactions for a
// quote. Sender and recipient must be real addresses.
type SwapBuildRequest struct {
	QuoteRequest
	Provider string `json:"provider"`
	QuoteID  string `json:"quote_id,omitempty"`
}

// SolanaInstructionKey describes an account referenced by a Solana instruction.
type SolanaInstructionKey struct {
	Pubkey     string `json:"pubkey"`
	IsSigner   bool   `json:"is_signer"`
	IsWritable bool   `json:"is_writable"`
}

// SolanaInstruction is a base64-encoded Solana program instruction.
type SolanaInstruction struct {
	ProgramID string                 `json:"program_id"`
	Keys      []SolanaInstructionKey `json:"keys"`
	Data      string                 `json:"data"`
}

// TransactionPayload is a chain transaction ready for wallet signing.
type TransactionPayload struct {
	Type                 string              `json:"type,omitempty"`
	ChainID              string              `json:"chain_id,omitempty"`
	From                 string              `json:"from,omitempty"`
	To                   string              `json:"to,omitempty"`
	Value                string              `json:"value,omitempty"`
	Data                 string              `json:"data,omitempty"`
	Encoding             string              `json:"encoding,omitempty"`
	LastValidBlockHeight string              `json:"last_valid_block_height,omitempty"`
	GasLimit             string              `json:"gas_limit,omitempty"`
	GasPrice             string              `json:"gas_price,omitempty"`
	MaxFeePerGas         string              `json:"max_fee_per_gas,omitempty"`
	MaxPriorityFeePerGas string              `json:"max_priority_fee_per_gas,omitempty"`
	SolanaInstructions   []SolanaInstruction `json:"solana_instructions,omitempty"`
	SolanaLookupTables   []string            `json:"solana_lookup_tables,omitempty"`
	SolanaSigners        []string            `json:"solana_signers,omitempty"`
	Raw                  json.RawMessage     `json:"raw,omitempty"`
}

// ApprovalPayload is an optional token approval transaction that must be
// confirmed before the main swap transaction.
type ApprovalPayload struct {
	Token       string             `json:"token,omitempty"`
	Spender     string             `json:"spender,omitempty"`
	Transaction TransactionPayload `json:"transaction"`
}

// SwapBuildResponse returns the unsigned approval and swap transactions.
type SwapBuildResponse struct {
	RequestID         string             `json:"request_id,omitempty"`
	Provider          string             `json:"provider"`
	ProviderType      string             `json:"provider_type"`
	QuoteID           string             `json:"quote_id,omitempty"`
	ProviderRequestID string             `json:"provider_request_id,omitempty"`
	Bridge            string             `json:"bridge,omitempty"`
	FromChainID       string             `json:"from_chain_id"`
	ToChainID         string             `json:"to_chain_id"`
	FromToken         TokenRef           `json:"from_token"`
	ToToken           TokenRef           `json:"to_token"`
	Sender            string             `json:"sender"`
	Recipient         string             `json:"recipient"`
	AmountIn          string             `json:"amount_in"`
	AmountOut         string             `json:"amount_out"`
	AmountOutMin      string             `json:"amount_out_min,omitempty"`
	Approval          *ApprovalPayload   `json:"approval,omitempty"`
	Transaction       TransactionPayload `json:"transaction"`
	Risk              RiskAssessment     `json:"risk"`
	ExpiresAt         *time.Time         `json:"expires_at,omitempty"`
	Warnings          []string           `json:"warnings,omitempty"`
	Raw               json.RawMessage    `json:"raw,omitempty"`
}
