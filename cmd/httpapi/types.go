package main

import (
	"context"
	"net/http"
	"time"
)

type Coin struct {
	Name    string  `json:"name"`
	Ticker  string  `json:"ticker"`
	Network string  `json:"network"`
	Minimum float64 `json:"minimum"`
	Maximum float64 `json:"maximum"`
}

type Quote struct {
	Provider      string  `json:"provider"`
	AmountTo      string  `json:"amount_to"`
	AmountToUSD   string  `json:"amount_to_usd"`
	AmountFrom    string  `json:"amount_from"`
	AmountFromUSD string  `json:"amount_from_usd"`
	Fixed         string  `json:"fixed"`
	Kycrating     string  `json:"kyc"`
	Eta           float64 `json:"eta"`
	Waste         string  `json:"waste"`
}

type SwapRateRequest struct {
	AmountFrom  string `json:"amount_from"`
	AmountTo    string `json:"amount_to"`
	TickerFrom  string `json:"ticker_from"`
	NetworkFrom string `json:"network_from"`
	TickerTo    string `json:"ticker_to"`
	NetworkTo   string `json:"network_to"`
	ChainID     string `json:"chain_id"`
	Taker       string `json:"taker"`
	Payment     bool   `json:"payment"`
}

type SwapRateResponse struct {
	TickerFrom string   `json:"ticker_from"`
	TickerTo   string   `json:"ticker_to"`
	Quotes     []Quote  `json:"quotes"`
	Warnings   []string `json:"warnings,omitempty"`
}

type SwapTradeRequest struct {
	ID          string `json:"id"`
	TickerFrom  string `json:"ticker_from"`
	NetworkFrom string `json:"network_from"`
	TickerTo    string `json:"ticker_to"`
	NetworkTo   string `json:"network_to"`
	AmountFrom  string `json:"amount_from"`
	AmountTo    string `json:"amount_to"`
	Payment     bool   `json:"payment"`
	Address     string `json:"address"`
	Provider    string `json:"provider"`
}

type SwapTradeResponse struct {
	Status  string `json:"status"`
	TradeId string `json:"trade_id"`
}

type SwapStatusEvent struct {
	Status          string  `json:"status"`
	TradeId         string  `json:"trade_id"`
	Date            string  `json:"date"`
	Provider        string  `json:"provider"`
	Fixed           bool    `json:"fixed"`
	Payment         bool    `json:"payment"`
	TickerFrom      string  `json:"ticker_from"`
	TickerTo        string  `json:"ticker_to"`
	CoinFrom        string  `json:"coin_from"`
	CoinTo          string  `json:"coin_to"`
	NetworkFrom     string  `json:"network_from"`
	NetworkTo       string  `json:"network_to"`
	AmountFrom      float64 `json:"amount_from"`
	AmountTo        float64 `json:"amount_to"`
	AddressProvider string  `json:"address_provider"`
	AddressUser     string  `json:"address_user"`
}

type tradeRecord struct {
	request     SwapTradeRequest
	createdAt   time.Time
	status      string
	addressTo   string
	addressUser string
}

type QuoteProvider interface {
	GetQuotes(ctx context.Context, req SwapRateRequest) ([]Quote, []string, error)
}

type MockQuoteProvider struct{}

type ExternalQuoteProvider struct {
	client  *http.Client
	baseURL string
	apiKey  string
	path    string
	cKey    string
	cbFails int
	cbTTL   time.Duration
}

type OneInchQuoteProvider struct {
	client  *http.Client
	baseURL string
	apiKey  string
}

type OpenOceanQuoteProvider struct {
	client  *http.Client
	baseURL string
	chainID string
	apiKey  string
}

type OdosQuoteProvider struct {
	client  *http.Client
	baseURL string
	chainID string
	apiKey  string
}

type ParaSwapQuoteProvider struct {
	client  *http.Client
	baseURL string
}

type ZeroXQuoteProvider struct {
	client  *http.Client
	baseURL string
	apiKey  string
	chainID string
	taker   string
}

type namedQuoteProvider struct {
	name     string
	provider QuoteProvider
}

type MultiQuoteProvider struct {
	providers []namedQuoteProvider
}

type requestIDContextKey struct{}

type externalCircuitState struct {
	fails            int
	openUntil        time.Time
	halfOpenInFlight bool
}
