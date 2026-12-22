package main

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"strconv"
	"strings"
)

func (p *ParaSwapQuoteProvider) GetQuotes(ctx context.Context, req SwapRateRequest) ([]Quote, []string, error) {
	if req.TickerFrom == "" || req.TickerTo == "" {
		return nil, nil, fmt.Errorf("ticker_from and ticker_to are required")
	}
	if req.AmountFrom == "" {
		return nil, nil, fmt.Errorf("paraswap requires amount_from")
	}

	fromSym := normalizeQuoteSymbol(req.TickerFrom)
	toSym := normalizeQuoteSymbol(req.TickerTo)

	chainID := strings.TrimSpace(os.Getenv("SWAP_PARASWAP_CHAIN_ID"))
	if chainID == "" {
		chainID = "1"
	}
	resolvedChainID, err := resolveOnchainChainID(req, chainID)
	if err != nil {
		return nil, nil, err
	}
	chainID = resolvedChainID
	if _, ok := supportedZeroXChains[chainID]; !ok {
		return nil, nil, fmt.Errorf("unsupported chain id %q; supported values are %v", chainID, supportedZeroXChainsList())
	}

	fromAddr, err := paraSwapTokenAddress(chainID, fromSym)
	if err != nil {
		return nil, nil, fmt.Errorf("unsupported from token: %w", err)
	}
	toAddr, err := paraSwapTokenAddress(chainID, toSym)
	if err != nil {
		return nil, nil, fmt.Errorf("unsupported to token: %w", err)
	}
	// ParaSwap API validates token addresses strictly; lowercase is required.
	fromAddr = strings.ToLower(fromAddr)
	toAddr = strings.ToLower(toAddr)

	fromDecimals := tokenDecimalsForChain(chainID, fromSym)
	toDecimals := tokenDecimalsForChain(chainID, toSym)

	srcAmount, err := decimalToBaseUnits(req.AmountFrom, fromDecimals)
	if err != nil {
		return nil, nil, fmt.Errorf("invalid amount_from: %w", err)
	}

	q := url.Values{}
	q.Set("srcToken", fromAddr)
	q.Set("destToken", toAddr)
	q.Set("amount", srcAmount)
	q.Set("side", "SELL")
	q.Set("network", chainID)
	q.Set("srcDecimals", strconv.Itoa(fromDecimals))
	q.Set("destDecimals", strconv.Itoa(toDecimals))

	quoteURL := fmt.Sprintf("%s/prices?%s", strings.TrimSuffix(p.baseURL, "/"), q.Encode())
	reqHTTP, err := http.NewRequestWithContext(ctx, http.MethodGet, quoteURL, nil)
	if err != nil {
		return nil, nil, err
	}
	reqHTTP.Header.Set("Accept", "application/json")
	reqHTTP.Header.Set("User-Agent", quoteUserAgent)

	resp, err := p.client.Do(reqHTTP)
	if err != nil {
		return nil, nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		data, _ := io.ReadAll(resp.Body)
		return nil, nil, fmt.Errorf("paraswap quote error %d: %s", resp.StatusCode, strings.TrimSpace(string(data)))
	}

	var out struct {
		PriceRoute struct {
			SrcAmount  string `json:"srcAmount"`
			DestAmount string `json:"destAmount"`
			GasCostUSD string `json:"gasCostUSD"`
		} `json:"priceRoute"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&out); err != nil {
		return nil, nil, err
	}
	if strings.TrimSpace(out.PriceRoute.DestAmount) == "" {
		return nil, nil, fmt.Errorf("paraswap response missing priceRoute.destAmount")
	}

	amountToUSD, amountFromUSD, usdWarnings := computeQuoteUSDAmountsForChain(ctx, chainID, fromSym, toSym, out.PriceRoute.SrcAmount, out.PriceRoute.DestAmount)

	quote := Quote{
		Provider:      "paraswap",
		AmountTo:      out.PriceRoute.DestAmount,
		AmountToUSD:   amountToUSD,
		AmountFrom:    out.PriceRoute.SrcAmount,
		AmountFromUSD: amountFromUSD,
		Fixed:         "False",
		Kycrating:     "A",
		Eta:           1,
		Waste:         out.PriceRoute.GasCostUSD,
	}
	return []Quote{quote}, usdWarnings, nil
}
