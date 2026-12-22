package main

import (
	"net/http"
	"sync"
	"time"
)

const (
	defaultZeroXChainID = "1"
	defaultZeroXTaker   = "0x0000000000000000000000000000000000010000"
)

var supportedZeroXChains = map[string]struct{}{
	"1":     {},
	"10":    {},
	"137":   {},
	"42161": {},
	"56":    {},
	"8453":  {}, // Base
	"43114": {}, // Avalanche C-Chain
}

var (
	quoteProvider QuoteProvider
	coins         = []Coin{
		{Name: "Bitcoin", Ticker: "btc", Network: "Mainnet", Minimum: 0.00001, Maximum: 10000},
		{Name: "Bitcoin (Optimism)", Ticker: "btc", Network: "Optimism", Minimum: 0.00001, Maximum: 10000},
		{Name: "Bitcoin (Arbitrum One)", Ticker: "btc", Network: "Arbitrum One", Minimum: 0.00001, Maximum: 10000},
		{Name: "Bitcoin (Polygon)", Ticker: "btc", Network: "Polygon", Minimum: 0.00001, Maximum: 10000},
		{Name: "Bitcoin (BEP20)", Ticker: "btc", Network: "BEP20", Minimum: 0.00001, Maximum: 10000},
		{Name: "Bitcoin (Avalanche)", Ticker: "btc", Network: "Avalanche", Minimum: 0.00001, Maximum: 10000},
		{Name: "Ethereum", Ticker: "eth", Network: "Mainnet", Minimum: 0.001, Maximum: 50000},
		{Name: "Ethereum (Optimism)", Ticker: "eth", Network: "Optimism", Minimum: 0.001, Maximum: 50000},
		{Name: "Ethereum (Arbitrum One)", Ticker: "eth", Network: "Arbitrum One", Minimum: 0.001, Maximum: 50000},
		{Name: "Ethereum (Polygon)", Ticker: "eth", Network: "Polygon", Minimum: 0.001, Maximum: 50000},
		{Name: "Ethereum (BEP20)", Ticker: "eth", Network: "BEP20", Minimum: 0.001, Maximum: 50000},
		{Name: "Ethereum (Base)", Ticker: "eth", Network: "Base", Minimum: 0.001, Maximum: 50000},
		{Name: "Ethereum (Avalanche)", Ticker: "eth", Network: "Avalanche", Minimum: 0.001, Maximum: 50000},
		{Name: "USD Coin", Ticker: "usdc", Network: "Mainnet", Minimum: 1, Maximum: 1000000},
		{Name: "USD Coin (Optimism)", Ticker: "usdc", Network: "Optimism", Minimum: 1, Maximum: 1000000},
		{Name: "USD Coin (Arbitrum One)", Ticker: "usdc", Network: "Arbitrum One", Minimum: 1, Maximum: 1000000},
		{Name: "USD Coin (Polygon)", Ticker: "usdc", Network: "Polygon", Minimum: 1, Maximum: 1000000},
		{Name: "USD Coin (BEP20)", Ticker: "usdc", Network: "BEP20", Minimum: 1, Maximum: 1000000},
		{Name: "USD Coin (Base)", Ticker: "usdc", Network: "Base", Minimum: 1, Maximum: 1000000},
		{Name: "USD Coin (Avalanche)", Ticker: "usdc", Network: "Avalanche", Minimum: 1, Maximum: 1000000},
		{Name: "Tether", Ticker: "usdt", Network: "Mainnet", Minimum: 1, Maximum: 1000000},
		{Name: "Tether (Optimism)", Ticker: "usdt", Network: "Optimism", Minimum: 1, Maximum: 1000000},
		{Name: "Tether (Arbitrum One)", Ticker: "usdt", Network: "Arbitrum One", Minimum: 1, Maximum: 1000000},
		{Name: "Tether (Polygon)", Ticker: "usdt", Network: "Polygon", Minimum: 1, Maximum: 1000000},
		{Name: "Tether (BEP20)", Ticker: "usdt", Network: "BEP20", Minimum: 1, Maximum: 1000000},
		{Name: "Tether (Base)", Ticker: "usdt", Network: "Base", Minimum: 1, Maximum: 1000000},
		{Name: "Tether (Avalanche)", Ticker: "usdt", Network: "Avalanche", Minimum: 1, Maximum: 1000000},
		{Name: "DAI", Ticker: "dai", Network: "Mainnet", Minimum: 1, Maximum: 1000000},
		{Name: "DAI (Optimism)", Ticker: "dai", Network: "Optimism", Minimum: 1, Maximum: 1000000},
		{Name: "DAI (Arbitrum One)", Ticker: "dai", Network: "Arbitrum One", Minimum: 1, Maximum: 1000000},
		{Name: "DAI (Polygon)", Ticker: "dai", Network: "Polygon", Minimum: 1, Maximum: 1000000},
		{Name: "DAI (BEP20)", Ticker: "dai", Network: "BEP20", Minimum: 1, Maximum: 1000000},
		{Name: "DAI (Base)", Ticker: "dai", Network: "Base", Minimum: 1, Maximum: 1000000},
		{Name: "DAI (Avalanche)", Ticker: "dai", Network: "Avalanche", Minimum: 1, Maximum: 1000000},
	}
	coinsClient = &http.Client{Timeout: 10 * time.Second}
	coinsCache  = struct {
		sync.RWMutex
		data      []Coin
		expiresAt time.Time
	}{}
	trades = struct {
		sync.Mutex
		data map[string]*tradeRecord
	}{data: make(map[string]*tradeRecord)}
	usdPriceClient = &http.Client{Timeout: 6 * time.Second}
	usdPriceCache  = struct {
		sync.RWMutex
		prices    map[string]float64
		updatedAt time.Time
		expiresAt time.Time
	}{prices: make(map[string]float64)}
	externalCircuit = struct {
		sync.Mutex
		state map[string]externalCircuitState
	}{state: make(map[string]externalCircuitState)}
)

const usdPriceStaleWarning = "usd prices: using cached market data"

// quoteUserAgent is used for outbound requests to quote providers.
// A standard-looking UA avoids Cloudflare bot detection on public APIs.
const quoteUserAgent = "Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) swap-backend/1.0"
