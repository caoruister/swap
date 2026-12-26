package models

import (
	"encoding/json"
	"time"
)

const (
	SwapStatusNotFound = "not_found"
	SwapStatusPending  = "pending"
	SwapStatusDone     = "done"
	SwapStatusFailed   = "failed"
	SwapStatusUnknown  = "unknown"
)

// SwapTrackRequest registers a broadcast swap for status tracking and history.
type SwapTrackRequest struct {
	Provider          string   `json:"provider"`
	TxHash            string   `json:"tx_hash"`
	ApprovalTxHash    string   `json:"approval_tx_hash,omitempty"`
	ProviderRequestID string   `json:"provider_request_id,omitempty"`
	Bridge            string   `json:"bridge,omitempty"`
	Sender            string   `json:"sender"`
	Recipient         string   `json:"recipient,omitempty"`
	FromChainID       string   `json:"from_chain_id"`
	ToChainID         string   `json:"to_chain_id"`
	FromToken         TokenRef `json:"from_token"`
	ToToken           TokenRef `json:"to_token"`
	AmountIn          string   `json:"amount_in,omitempty"`
	AmountOut         string   `json:"amount_out,omitempty"`
	AmountOutMin      string   `json:"amount_out_min,omitempty"`
}

// SwapStatusRequest identifies a transfer to query from a status provider.
type SwapStatusRequest struct {
	ID                string `json:"id,omitempty"`
	Provider          string `json:"provider"`
	TxHash            string `json:"tx_hash"`
	ProviderRequestID string `json:"provider_request_id,omitempty"`
	Bridge            string `json:"bridge,omitempty"`
	FromChainID       string `json:"from_chain_id,omitempty"`
	ToChainID         string `json:"to_chain_id,omitempty"`
}

// TransactionStatus describes one side of a cross-chain transfer.
type TransactionStatus struct {
	ChainID         string `json:"chain_id,omitempty"`
	TxHash          string `json:"tx_hash,omitempty"`
	TxLink          string `json:"tx_link,omitempty"`
	Amount          string `json:"amount,omitempty"`
	AmountBaseUnits string `json:"amount_base_units,omitempty"`
	TokenAddress    string `json:"token_address,omitempty"`
	TokenSymbol     string `json:"token_symbol,omitempty"`
	TokenDecimals   int    `json:"token_decimals,omitempty"`
	Timestamp       int64  `json:"timestamp,omitempty"`
}

// ExplorerLink is a provider-supplied explorer URL with an optional label.
type ExplorerLink struct {
	URL         string `json:"url"`
	Description string `json:"description,omitempty"`
}

// OutputStatus summarizes the received asset reported by a provider.
type OutputStatus struct {
	Amount          string `json:"amount,omitempty"`
	AmountBaseUnits string `json:"amount_base_units,omitempty"`
	TokenAddress    string `json:"token_address,omitempty"`
	TokenSymbol     string `json:"token_symbol,omitempty"`
	TokenDecimals   int    `json:"token_decimals,omitempty"`
	ChainID         string `json:"chain_id,omitempty"`
	Type            string `json:"type,omitempty"`
}

// SwapStatusResponse is the normalized status returned by a tracking provider.
type SwapStatusResponse struct {
	ID                string             `json:"id,omitempty"`
	Provider          string             `json:"provider"`
	TxHash            string             `json:"tx_hash"`
	ProviderRequestID string             `json:"provider_request_id,omitempty"`
	Bridge            string             `json:"bridge,omitempty"`
	FromChainID       string             `json:"from_chain_id,omitempty"`
	ToChainID         string             `json:"to_chain_id,omitempty"`
	Status            string             `json:"status"`
	Substatus         string             `json:"substatus,omitempty"`
	SubstatusMessage  string             `json:"substatus_message,omitempty"`
	Error             string             `json:"error,omitempty"`
	Tool              string             `json:"tool,omitempty"`
	Sending           *TransactionStatus `json:"sending,omitempty"`
	Receiving         *TransactionStatus `json:"receiving,omitempty"`
	ExplorerURLs      []ExplorerLink     `json:"explorer_urls,omitempty"`
	DiagnosisURL      string             `json:"diagnosis_url,omitempty"`
	Output            *OutputStatus      `json:"output,omitempty"`
	UpdatedAt         time.Time          `json:"updated_at"`
	Raw               json.RawMessage    `json:"raw,omitempty"`
}

// SwapRecord is a tracked swap with route metadata and its latest status.
type SwapRecord struct {
	SwapStatusResponse
	ApprovalTxHash string    `json:"approval_tx_hash,omitempty"`
	Sender         string    `json:"sender,omitempty"`
	Recipient      string    `json:"recipient,omitempty"`
	FromToken      *TokenRef `json:"from_token,omitempty"`
	ToToken        *TokenRef `json:"to_token,omitempty"`
	AmountIn       string    `json:"amount_in,omitempty"`
	AmountOut      string    `json:"amount_out,omitempty"`
	AmountOutMin   string    `json:"amount_out_min,omitempty"`
	// AmountInUSD and PlatformFeeUSD are copied from the quote that built the
	// swap so tracked executions carry the fee the platform charged.
	AmountInUSD    string    `json:"amount_in_usd,omitempty"`
	PlatformFeeUSD string    `json:"platform_fee_usd,omitempty"`
	CreatedAt      time.Time `json:"created_at"`
}
