package main

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"strconv"
	"strings"
	"time"
)

func coinsHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	items, err := getCoins(r.Context())
	if err != nil {
		log.Printf("coins: dynamic source failed, fallback to static: %v", err)
		items = cloneCoins(coins)
	}
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]any{"coins": items})
}

func getCoins(ctx context.Context) ([]Coin, error) {
	source := strings.ToLower(strings.TrimSpace(os.Getenv("SWAP_COINS_SOURCE")))
	if source == "" {
		source = "coingecko"
	}

	if source == "static" {
		return filterCoinsForActiveProviders(cloneCoins(coins)), nil
	}

	now := time.Now()
	coinsCache.RLock()
	if len(coinsCache.data) > 0 && now.Before(coinsCache.expiresAt) {
		cached := cloneCoins(coinsCache.data)
		coinsCache.RUnlock()
		return cached, nil
	}
	coinsCache.RUnlock()

	fresh, err := fetchCoinsFromCoinGecko(ctx)
	if err != nil {
		coinsCache.RLock()
		stale := cloneCoins(coinsCache.data)
		coinsCache.RUnlock()
		if len(stale) > 0 {
			return stale, nil
		}
		return nil, err
	}

	ttl := 10 * time.Minute
	if v := strings.TrimSpace(os.Getenv("SWAP_COINS_CACHE_TTL")); v != "" {
		if d, derr := time.ParseDuration(v); derr == nil && d > 0 {
			ttl = d
		}
	}

	coinsCache.Lock()
	coinsCache.data = cloneCoins(fresh)
	coinsCache.expiresAt = now.Add(ttl)
	coinsCache.Unlock()

	return filterCoinsForActiveProviders(fresh), nil
}

func fetchCoinsFromCoinGecko(ctx context.Context) ([]Coin, error) {
	limit := 100
	if raw := strings.TrimSpace(os.Getenv("SWAP_COINS_LIMIT")); raw != "" {
		if n, err := strconv.Atoi(raw); err == nil {
			if n < 1 {
				n = 1
			}
			if n > 250 {
				n = 250
			}
			limit = n
		}
	}

	u := fmt.Sprintf("https://api.coingecko.com/api/v3/coins/markets?vs_currency=usd&order=market_cap_desc&per_page=%d&page=1&sparkline=false", limit)
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Accept", "application/json")
	req.Header.Set("User-Agent", quoteUserAgent)

	resp, err := coinsClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		data, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("coingecko error %d: %s", resp.StatusCode, strings.TrimSpace(string(data)))
	}

	var payload []struct {
		Symbol string `json:"symbol"`
		Name   string `json:"name"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&payload); err != nil {
		return nil, err
	}
	if len(payload) == 0 {
		return nil, fmt.Errorf("coingecko returned empty coin list")
	}

	out := make([]Coin, 0, len(payload))
	seen := make(map[string]struct{}, len(payload))
	for _, it := range payload {
		ticker := strings.ToLower(strings.TrimSpace(it.Symbol))
		name := strings.TrimSpace(it.Name)
		if ticker == "" || name == "" {
			continue
		}
		if _, ok := seen[ticker]; ok {
			continue
		}
		if !isTickerSupportedByActiveProviders(ticker) {
			continue
		}
		seen[ticker] = struct{}{}
		for _, c := range expandCoinAcrossSupportedNetworks(name, ticker) {
			out = append(out, c)
		}
	}

	if len(out) == 0 {
		return nil, fmt.Errorf("coingecko returned no usable coins")
	}

	return out, nil
}

func expandCoinAcrossSupportedNetworks(name, ticker string) []Coin {
	ticker = strings.ToLower(strings.TrimSpace(ticker))
	name = strings.TrimSpace(name)
	if ticker == "" || name == "" {
		return nil
	}

	networks := supportedNetworksForTickerByActiveProviders(ticker)
	if len(networks) == 0 {
		return nil
	}

	min, max := defaultLimitsForTicker(ticker)
	out := make([]Coin, 0, len(networks))
	for _, network := range networks {
		displayName := name
		if !strings.EqualFold(network, "Mainnet") {
			displayName = fmt.Sprintf("%s (%s)", name, network)
		}
		out = append(out, Coin{
			Name:    displayName,
			Ticker:  ticker,
			Network: network,
			Minimum: min,
			Maximum: max,
		})
	}
	return out
}

func defaultLimitsForTicker(ticker string) (float64, float64) {
	switch strings.ToUpper(strings.TrimSpace(ticker)) {
	case "BTC", "WBTC":
		return 0.00001, 10000
	case "ETH":
		return 0.001, 50000
	case "USDC", "USDT", "DAI":
		return 1, 1000000
	case "LINK":
		return 0.1, 100000
	case "UNI":
		return 0.1, 500000
	case "AAVE":
		return 0.01, 10000
	case "MATIC", "POL":
		return 1, 5000000
	case "OP":
		return 1, 1000000
	case "ARB":
		return 1, 5000000
	case "SHIB":
		return 1000000, 100000000000
	case "CRV":
		return 1, 10000000
	default:
		return 0.00001, 100000
	}
}

func supportedNetworksForTickerByActiveProviders(ticker string) []string {
	normalized := normalizeQuoteSymbol(ticker)
	if normalized == "" {
		return nil
	}

	names := parseProviderList(strings.TrimSpace(os.Getenv("SWAP_QUOTE_PROVIDER")))
	if len(names) == 0 {
		return []string{"Mainnet"}
	}

	type networkChain struct {
		network string
		chainID string
	}
	candidates := []networkChain{
		{network: "Mainnet", chainID: "1"},
		{network: "Optimism", chainID: "10"},
		{network: "Polygon", chainID: "137"},
		{network: "Arbitrum One", chainID: "42161"},
		{network: "BEP20", chainID: "56"},
		{network: "Base", chainID: "8453"},
		{network: "Avalanche", chainID: "43114"},
	}

	out := make([]string, 0, len(candidates))
	seen := make(map[string]struct{}, len(candidates))
	add := func(network string) {
		if _, ok := seen[network]; ok {
			return
		}
		seen[network] = struct{}{}
		out = append(out, network)
	}

	for _, name := range names {
		switch name {
		case "0x", "zerox", "0x_public", "0x-public":
			for _, c := range candidates {
				if _, err := zeroXTokenAddress(c.chainID, normalized); err == nil {
					add(c.network)
				}
			}
		case "1inch", "oneinch", "1inch_public", "1inch-public":
			for _, c := range candidates {
				if _, err := oneInchTokenAddress(c.chainID, normalized); err == nil {
					add(c.network)
				}
			}
		case "paraswap", "paraswap_public", "paraswap-public", "para", "ps":
			for _, c := range candidates {
				if _, err := paraSwapTokenAddress(c.chainID, normalized); err == nil {
					add(c.network)
				}
			}
		case "openocean", "open-ocean", "oo":
			for _, c := range candidates {
				if _, err := zeroXTokenAddress(c.chainID, normalized); err == nil {
					add(c.network)
				}
			}
		case "odos", "odos_public", "odos-public":
			for _, c := range candidates {
				if _, err := zeroXTokenAddress(c.chainID, normalized); err == nil {
					add(c.network)
				}
			}
		case "mock", "none", "external", "generic", "simple":
			add("Mainnet")
		}
	}

	return out
}

func cloneCoins(src []Coin) []Coin {
	out := make([]Coin, len(src))
	copy(out, src)
	return out
}

func filterCoinsForActiveProviders(src []Coin) []Coin {
	out := make([]Coin, 0, len(src))
	for _, c := range src {
		if isCoinSupportedByActiveProviders(c) {
			out = append(out, c)
		}
	}
	if len(out) == 0 {
		// Never return an empty list; fallback to original source list.
		return src
	}
	return out
}

func isCoinSupportedByActiveProviders(c Coin) bool {
	ticker := strings.ToUpper(strings.TrimSpace(c.Ticker))
	if ticker == "" {
		return false
	}
	networkRaw := strings.TrimSpace(c.Network)
	mappedChain, hasMappedChain := chainIDFromNetwork(networkRaw)

	names := parseProviderList(strings.TrimSpace(os.Getenv("SWAP_QUOTE_PROVIDER")))
	if len(names) == 0 {
		return true
	}

	chain0x := strings.TrimSpace(os.Getenv("SWAP_0X_CHAIN_ID"))
	if chain0x == "" {
		chain0x = defaultZeroXChainID
	}
	chain1inch := strings.TrimSpace(os.Getenv("SWAP_1INCH_CHAIN_ID"))
	if chain1inch == "" {
		chain1inch = "1"
	}
	chainParaSwap := strings.TrimSpace(os.Getenv("SWAP_PARASWAP_CHAIN_ID"))
	if chainParaSwap == "" {
		chainParaSwap = "1"
	}
	chainOpenOcean := strings.TrimSpace(os.Getenv("SWAP_OPENOCEAN_CHAIN_ID"))
	if chainOpenOcean == "" {
		chainOpenOcean = "1"
	}
	chainOdos := strings.TrimSpace(os.Getenv("SWAP_ODOS_CHAIN_ID"))
	if chainOdos == "" {
		chainOdos = "1"
	}

	if hasMappedChain {
		chain0x = mappedChain
		chain1inch = mappedChain
		chainParaSwap = mappedChain
		chainOpenOcean = mappedChain
		chainOdos = mappedChain
	}

	normalized := normalizeQuoteSymbol(ticker)
	for _, name := range names {
		switch name {
		case "0x", "zerox", "0x_public", "0x-public":
			if networkRaw != "" && !hasMappedChain {
				continue
			}
			if _, err := zeroXTokenAddress(chain0x, normalized); err == nil {
				return true
			}
		case "1inch", "oneinch", "1inch_public", "1inch-public":
			if networkRaw != "" && !hasMappedChain {
				continue
			}
			if _, err := oneInchTokenAddress(chain1inch, normalized); err == nil {
				return true
			}
		case "paraswap", "paraswap_public", "paraswap-public", "para", "ps":
			if networkRaw != "" && !hasMappedChain {
				continue
			}
			if _, err := paraSwapTokenAddress(chainParaSwap, normalized); err == nil {
				return true
			}
		case "openocean", "open-ocean", "oo":
			if networkRaw != "" && !hasMappedChain {
				continue
			}
			if _, err := zeroXTokenAddress(chainOpenOcean, normalized); err == nil {
				return true
			}
		case "odos", "odos_public", "odos-public":
			if networkRaw != "" && !hasMappedChain {
				continue
			}
			if _, err := zeroXTokenAddress(chainOdos, normalized); err == nil {
				return true
			}
		case "mock", "none", "external", "generic", "simple":
			return true
		}
	}

	return false
}

func isTickerSupportedByActiveProviders(ticker string) bool {
	return isCoinSupportedByActiveProviders(Coin{Ticker: ticker})
}

func normalizeQuoteSymbol(symbol string) string {
	symbol = strings.ToUpper(strings.TrimSpace(symbol))
	if symbol == "BTC" {
		return "WBTC"
	}
	if symbol == "POL" {
		return "MATIC"
	}
	return symbol
}

func chainIDFromNetwork(network string) (string, bool) {
	n := strings.ToLower(strings.TrimSpace(network))
	if n == "" {
		return "", false
	}
	switch n {
	case "mainnet", "ethereum", "erc20":
		return "1", true
	case "optimism", "op":
		return "10", true
	case "polygon", "matic":
		return "137", true
	case "arbitrum", "arbitrum one":
		return "42161", true
	case "bep20", "bsc", "binance smart chain":
		return "56", true
	case "base":
		return "8453", true
	case "avalanche", "avalanche c-chain", "avaxc":
		return "43114", true
	default:
		return "", false
	}
}

func supportedOnchainNetworksHint() string {
	return "Mainnet/ERC20, Optimism, Polygon/MATIC, Arbitrum One, BEP20/BSC, Base, Avalanche"
}

func resolveChainID(req SwapRateRequest, fallback string) string {
	if req.ChainID != "" {
		return req.ChainID
	}
	if chainID, ok := chainIDFromNetwork(req.NetworkFrom); ok {
		return chainID
	}
	if chainID, ok := chainIDFromNetwork(req.NetworkTo); ok {
		return chainID
	}
	return fallback
}

func resolveOnchainChainID(req SwapRateRequest, fallback string) (string, error) {
	if req.ChainID != "" {
		return req.ChainID, nil
	}
	if v := strings.TrimSpace(req.NetworkFrom); v != "" {
		if chainID, ok := chainIDFromNetwork(v); ok {
			return chainID, nil
		}
		return "", fmt.Errorf("unsupported network_from %q; supported networks: %s; or provide chain_id explicitly", req.NetworkFrom, supportedOnchainNetworksHint())
	}
	if v := strings.TrimSpace(req.NetworkTo); v != "" {
		if chainID, ok := chainIDFromNetwork(v); ok {
			return chainID, nil
		}
		return "", fmt.Errorf("unsupported network_to %q; supported networks: %s; or provide chain_id explicitly", req.NetworkTo, supportedOnchainNetworksHint())
	}
	return fallback, nil
}
