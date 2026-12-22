package main

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"net/url"
	"strings"
)

func (p *ZeroXQuoteProvider) GetQuotes(ctx context.Context, req SwapRateRequest) ([]Quote, []string, error) {
	if req.TickerFrom == "" || req.TickerTo == "" {
		return nil, nil, fmt.Errorf("ticker_from and ticker_to are required")
	}
	if req.AmountFrom == "" {
		return nil, nil, fmt.Errorf("0x API requires amount_from")
	}

	fromSym := normalizeQuoteSymbol(req.TickerFrom)
	toSym := normalizeQuoteSymbol(req.TickerTo)

	chainID := p.chainID
	resolvedChainID, err := resolveOnchainChainID(req, chainID)
	if err != nil {
		return nil, nil, err
	}
	chainID = resolvedChainID

	taker := p.taker
	if strings.TrimSpace(req.Taker) != "" {
		if !isValidEthAddress(req.Taker) {
			return nil, nil, fmt.Errorf("invalid taker address")
		}
		taker = req.Taker
	}

	dec := tokenDecimalsForChain(chainID, fromSym)

	sellAmount, err := decimalToBaseUnits(req.AmountFrom, dec)
	if err != nil {
		return nil, nil, fmt.Errorf("invalid amount_from: %w", err)
	}

	if _, ok := supportedZeroXChains[chainID]; !ok {
		return nil, nil, fmt.Errorf("unsupported chain id %q; supported values are %v", chainID, supportedZeroXChainsList())
	}

	fromAddr, err := zeroXTokenAddress(chainID, fromSym)
	if err != nil {
		return nil, nil, fmt.Errorf("unsupported from token: %w", err)
	}
	toAddr, err := zeroXTokenAddress(chainID, toSym)
	if err != nil {
		return nil, nil, fmt.Errorf("unsupported to token: %w", err)
	}

	log.Printf("0x request params: chain=%s sellToken=%s buyToken=%s sellAmount=%s taker=%s",
		chainID, fromAddr, toAddr, sellAmount, taker)

	quoteURL := fmt.Sprintf("%s/swap/permit2/quote?chainId=%s&sellToken=%s&buyToken=%s&sellAmount=%s&taker=%s",
		strings.TrimSuffix(p.baseURL, "/"), url.QueryEscape(chainID), url.QueryEscape(fromAddr), url.QueryEscape(toAddr), url.QueryEscape(sellAmount), url.QueryEscape(taker))

	reqHTTP, err := http.NewRequestWithContext(ctx, http.MethodGet, quoteURL, nil)
	if err != nil {
		return nil, nil, err
	}
	reqHTTP.Header.Set("User-Agent", quoteUserAgent)
	reqHTTP.Header.Set("Accept", "application/json")

	if p.apiKey == "" {
		return nil, nil, fmt.Errorf("0x API requires SWAP_0X_API_KEY environment variable")
	}
	reqHTTP.Header.Set("0x-api-key", p.apiKey)
	reqHTTP.Header.Set("0x-version", "v2")

	resp, err := p.client.Do(reqHTTP)
	if err != nil {
		return nil, nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		data, _ := io.ReadAll(resp.Body)
		bodyStr := strings.TrimSpace(string(data))
		// If 0x complains about sellToken being invalid, and we're quoting ETH,
		// try once more using the chain WETH contract address as a fallback.
		if strings.Contains(bodyStr, "sellToken") && strings.Contains(bodyStr, "Invalid ethereum address") && fromSym == "ETH" {
			if w, ok := wrappedETHAddress(chainID); ok {
				log.Printf("0x sellToken invalid; retrying with WETH=%s on chain %s", w, chainID)
				fromAddr = w
				// rebuild URL with wrapped ETH
				quoteURL = fmt.Sprintf("%s/swap/permit2/quote?chainId=%s&sellToken=%s&buyToken=%s&sellAmount=%s&taker=%s",
					strings.TrimSuffix(p.baseURL, "/"), url.QueryEscape(chainID), url.QueryEscape(fromAddr), url.QueryEscape(toAddr), url.QueryEscape(sellAmount), url.QueryEscape(taker))
				reqHTTP, err = http.NewRequestWithContext(ctx, http.MethodGet, quoteURL, nil)
				if err != nil {
					return nil, nil, err
				}
				reqHTTP.Header.Set("User-Agent", quoteUserAgent)
				reqHTTP.Header.Set("Accept", "application/json")
				reqHTTP.Header.Set("0x-api-key", p.apiKey)
				reqHTTP.Header.Set("0x-version", "v2")

				resp2, err := p.client.Do(reqHTTP)
				if err != nil {
					return nil, nil, err
				}
				defer resp2.Body.Close()
				if resp2.StatusCode != http.StatusOK {
					data2, _ := io.ReadAll(resp2.Body)
					return nil, nil, fmt.Errorf("0x quote error %d: %s", resp2.StatusCode, strings.TrimSpace(string(data2)))
				}
				// use resp2 as the successful response
				resp = resp2
			} else {
				return nil, nil, fmt.Errorf("0x quote error %d: %s", resp.StatusCode, bodyStr)
			}
		} else {
			return nil, nil, fmt.Errorf("0x quote error %d: %s", resp.StatusCode, bodyStr)
		}
	}

	var out struct {
		BuyAmount  string `json:"buyAmount"`
		SellAmount string `json:"sellAmount"`
		Gas        int64  `json:"gas"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&out); err != nil {
		return nil, nil, err
	}

	amountToUSD, amountFromUSD, usdWarnings := computeQuoteUSDAmountsForChain(ctx, chainID, fromSym, toSym, out.SellAmount, out.BuyAmount)

	quote := Quote{
		Provider:      "0x",
		AmountTo:      out.BuyAmount,
		AmountToUSD:   amountToUSD,
		AmountFrom:    out.SellAmount,
		AmountFromUSD: amountFromUSD,
		Fixed:         "False",
		Kycrating:     "A",
		Eta:           1,
		Waste:         fmt.Sprintf("gas=%d", out.Gas),
	}
	return []Quote{quote}, usdWarnings, nil
}
