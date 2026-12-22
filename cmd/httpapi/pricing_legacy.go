package main

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"math/big"
	"net/http"
	"strconv"
	"strings"
	"time"
)

func computeQuoteUSDAmounts(ctx context.Context, fromSym, toSym, amountFromBase, amountToBase string) (string, string, []string) {
	return computeQuoteUSDAmountsWithDecimals(ctx, fromSym, toSym, amountFromBase, amountToBase, tokenDecimalsForSymbol(fromSym), tokenDecimalsForSymbol(toSym))
}

func computeQuoteUSDAmountsForChain(ctx context.Context, chainID, fromSym, toSym, amountFromBase, amountToBase string) (string, string, []string) {
	return computeQuoteUSDAmountsWithDecimals(ctx, fromSym, toSym, amountFromBase, amountToBase, tokenDecimalsForChain(chainID, fromSym), tokenDecimalsForChain(chainID, toSym))
}

func computeQuoteUSDAmountsWithDecimals(ctx context.Context, fromSym, toSym, amountFromBase, amountToBase string, fromDecimals, toDecimals int) (string, string, []string) {
	fromAmt, err := baseUnitsToFloat(amountFromBase, fromDecimals)
	if err != nil {
		fromAmt = 0
	}
	toAmt, err := baseUnitsToFloat(amountToBase, toDecimals)
	if err != nil {
		toAmt = 0
	}

	fromPrice, fromOK, fromStale, fromStaleAge := tokenUSDPrice(ctx, fromSym)
	toPrice, toOK, toStale, toStaleAge := tokenUSDPrice(ctx, toSym)

	warnings := make([]string, 0, 1)
	if fromStale || toStale {
		staleAge := fromStaleAge
		if toStaleAge > staleAge {
			staleAge = toStaleAge
		}
		warnings = append(warnings, formatUSDStaleWarning(staleAge))
	}

	var fromUSD float64
	var toUSD float64
	if fromOK {
		fromUSD = fromAmt * fromPrice
		toUSD = fromUSD
	}
	if toOK {
		toUSD = toAmt * toPrice
		if fromUSD == 0 {
			fromUSD = toUSD
		}
	}

	if fromUSD == 0 && toUSD > 0 {
		fromUSD = toUSD
	}
	if toUSD == 0 && fromUSD > 0 {
		toUSD = fromUSD
	}

	return fmt.Sprintf("%.2f", toUSD), fmt.Sprintf("%.2f", fromUSD), uniqueStrings(warnings)
}

func baseUnitsToFloat(raw string, decimals int) (float64, error) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return 0, fmt.Errorf("empty amount")
	}
	bi, ok := new(big.Int).SetString(raw, 10)
	if !ok {
		return 0, fmt.Errorf("invalid integer amount")
	}
	if decimals <= 0 {
		f, _ := strconv.ParseFloat(raw, 64)
		return f, nil
	}

	denom := new(big.Float).SetInt(new(big.Int).Exp(big.NewInt(10), big.NewInt(int64(decimals)), nil))
	val := new(big.Float).Quo(new(big.Float).SetInt(bi), denom)
	out, _ := val.Float64()
	return out, nil
}

// tokenDecimalsForChain returns the token decimals for a specific EVM chain.
// Some chains (notably BSC) use 18 decimals for stablecoins and BTC-pegged
// assets where Ethereum uses 6 or 8 decimals.
func tokenDecimalsForChain(chainID, symbol string) int {
	if strings.TrimSpace(chainID) == "56" {
		switch normalizeQuoteSymbol(symbol) {
		case "USDC", "USDT", "DAI", "WBTC", "BTC", "LINK", "UNI", "AAVE", "CRV", "SHIB":
			return 18
		}
	}
	return tokenDecimalsForSymbol(symbol)
}

func tokenDecimalsForSymbol(symbol string) int {
	switch normalizeQuoteSymbol(symbol) {
	case "ETH", "DAI", "LINK", "UNI", "AAVE", "MATIC", "OP", "ARB", "CRV":
		return 18
	case "USDC", "USDT":
		return 6
	case "BTC", "WBTC":
		return 8
	case "SHIB":
		return 18
	default:
		return 18
	}
}

func tokenUSDPrice(ctx context.Context, symbol string) (float64, bool, bool, int) {
	s := normalizeQuoteSymbol(symbol)
	if s == "USDC" || s == "USDT" || s == "DAI" {
		return 1, true, false, 0
	}

	prices, stale, staleAgeMinutes, err := getUSDPriceMap(ctx)
	if err != nil {
		return 0, false, false, 0
	}
	id, ok := tokenCoinGeckoID(s)
	if !ok {
		return 0, false, stale, staleAgeMinutes
	}
	p, ok := prices[id]
	return p, ok, stale, staleAgeMinutes
}

func tokenCoinGeckoID(symbol string) (string, bool) {
	switch normalizeQuoteSymbol(symbol) {
	case "ETH":
		return "ethereum", true
	case "BTC", "WBTC":
		return "bitcoin", true
	case "USDC":
		return "usd-coin", true
	case "USDT":
		return "tether", true
	case "DAI":
		return "dai", true
	case "LINK":
		return "chainlink", true
	case "UNI":
		return "uniswap", true
	case "AAVE":
		return "aave", true
	case "MATIC":
		return "matic-network", true
	case "OP":
		return "optimism", true
	case "ARB":
		return "arbitrum", true
	case "SHIB":
		return "shiba-inu", true
	case "CRV":
		return "curve-dao-token", true
	default:
		return "", false
	}
}

func getUSDPriceMap(ctx context.Context) (map[string]float64, bool, int, error) {
	now := time.Now()
	usdPriceCache.RLock()
	if len(usdPriceCache.prices) > 0 && now.Before(usdPriceCache.expiresAt) {
		cached := make(map[string]float64, len(usdPriceCache.prices))
		for k, v := range usdPriceCache.prices {
			cached[k] = v
		}
		usdPriceCache.RUnlock()
		return cached, false, 0, nil
	}
	usdPriceCache.RUnlock()

	req, err := http.NewRequestWithContext(ctx, http.MethodGet,
		"https://api.coingecko.com/api/v3/simple/price?ids=bitcoin,ethereum,tether,usd-coin,dai,chainlink,uniswap,aave,matic-network,optimism,arbitrum,shiba-inu,curve-dao-token&vs_currencies=usd", nil)
	if err != nil {
		return nil, false, 0, err
	}
	req.Header.Set("Accept", "application/json")
	req.Header.Set("User-Agent", quoteUserAgent)

	resp, err := usdPriceClient.Do(req)
	if err != nil {
		stale, staleAge := cloneStalePriceCache()
		if len(stale) > 0 {
			return stale, true, staleAge, nil
		}
		return nil, false, 0, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		b, _ := io.ReadAll(resp.Body)
		stale, staleAge := cloneStalePriceCache()
		if len(stale) > 0 {
			return stale, true, staleAge, nil
		}
		return nil, false, 0, fmt.Errorf("coingecko price error %d: %s", resp.StatusCode, strings.TrimSpace(string(b)))
	}

	var raw map[string]map[string]float64
	if err := json.NewDecoder(resp.Body).Decode(&raw); err != nil {
		stale, staleAge := cloneStalePriceCache()
		if len(stale) > 0 {
			return stale, true, staleAge, nil
		}
		return nil, false, 0, err
	}
	out := make(map[string]float64, len(raw))
	for id, priceObj := range raw {
		if usd, ok := priceObj["usd"]; ok && usd > 0 {
			out[id] = usd
		}
	}

	usdPriceCache.Lock()
	usdPriceCache.prices = out
	usdPriceCache.updatedAt = now
	usdPriceCache.expiresAt = now.Add(5 * time.Minute)
	usdPriceCache.Unlock()

	return out, false, 0, nil
}

func cloneStalePriceCache() (map[string]float64, int) {
	usdPriceCache.RLock()
	defer usdPriceCache.RUnlock()
	if len(usdPriceCache.prices) == 0 {
		return nil, 0
	}
	stale := make(map[string]float64, len(usdPriceCache.prices))
	for k, v := range usdPriceCache.prices {
		stale[k] = v
	}
	ageMinutes := 0
	if !usdPriceCache.updatedAt.IsZero() {
		ageMinutes = int(time.Since(usdPriceCache.updatedAt).Minutes())
		if ageMinutes < 0 {
			ageMinutes = 0
		}
	}
	return stale, ageMinutes
}

func formatUSDStaleWarning(ageMinutes int) string {
	if ageMinutes <= 0 {
		return usdPriceStaleWarning
	}
	return fmt.Sprintf("%s (%dm old)", usdPriceStaleWarning, ageMinutes)
}

// decimalToBaseUnits converts a decimal amount string (e.g. "0.1") to base units
// for the given decimals (e.g. 18 -> wei). It returns an integer string.
func decimalToBaseUnits(amount string, decimals int) (string, error) {
	f, ok := new(big.Float).SetPrec(256).SetString(amount)
	if !ok {
		return "", fmt.Errorf("invalid decimal amount")
	}
	mul := new(big.Float).SetInt(new(big.Int).Exp(big.NewInt(10), big.NewInt(int64(decimals)), nil))
	f.Mul(f, mul)
	bi := new(big.Int)
	f.Int(bi) // truncate toward zero
	return bi.String(), nil
}
