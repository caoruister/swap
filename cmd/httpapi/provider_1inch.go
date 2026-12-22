package main

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"strings"
)

func (p *OneInchQuoteProvider) GetQuotes(ctx context.Context, req SwapRateRequest) ([]Quote, []string, error) {
	if req.TickerFrom == "" || req.TickerTo == "" {
		return nil, nil, fmt.Errorf("ticker_from and ticker_to are required")
	}
	if req.AmountFrom == "" {
		return nil, nil, fmt.Errorf("1inch requires amount_from")
	}

	fromToken := normalizeQuoteSymbol(req.TickerFrom)
	toToken := normalizeQuoteSymbol(req.TickerTo)
	chainId := os.Getenv("SWAP_1INCH_CHAIN_ID")
	if chainId == "" {
		chainId = "1"
	}
	chainId, err := resolveOnchainChainID(req, chainId)
	if err != nil {
		return nil, nil, err
	}

	fromAddr, err := oneInchTokenAddress(chainId, fromToken)
	if err != nil {
		return nil, nil, fmt.Errorf("unsupported from token: %w", err)
	}
	toAddr, err := oneInchTokenAddress(chainId, toToken)
	if err != nil {
		return nil, nil, fmt.Errorf("unsupported to token: %w", err)
	}

	// 1inch v6 API requires amounts in base units (wei for ETH)
	fromDecimals := tokenDecimalsForChain(chainId, fromToken)
	amountBase, err := decimalToBaseUnits(req.AmountFrom, fromDecimals)
	if err != nil {
		return nil, nil, fmt.Errorf("invalid amount_from: %w", err)
	}

	// v6 API uses src/dst params and requires Authorization header
	quoteURL := fmt.Sprintf("%s/%s/quote?src=%s&dst=%s&amount=%s",
		strings.TrimSuffix(p.baseURL, "/"),
		chainId,
		url.QueryEscape(fromAddr),
		url.QueryEscape(toAddr),
		url.QueryEscape(amountBase),
	)

	reqHTTP, err := http.NewRequestWithContext(ctx, http.MethodGet, quoteURL, nil)
	if err != nil {
		return nil, nil, err
	}
	reqHTTP.Header.Set("User-Agent", quoteUserAgent)
	reqHTTP.Header.Set("Accept", "application/json")
	if p.apiKey != "" {
		reqHTTP.Header.Set("Authorization", "Bearer "+p.apiKey)
	}

	resp, err := p.client.Do(reqHTTP)
	if err != nil {
		return nil, nil, err
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, nil, err
	}
	contentType := strings.TrimSpace(resp.Header.Get("Content-Type"))
	bodySnippet := strings.TrimSpace(string(body))
	if len(bodySnippet) > 160 {
		bodySnippet = bodySnippet[:160] + "..."
	}

	if resp.StatusCode != http.StatusOK {
		return nil, nil, fmt.Errorf("1inch quote error status=%d content_type=%q body=%s", resp.StatusCode, contentType, bodySnippet)
	}

	// v6 response format
	var out struct {
		SrcAmount string `json:"srcAmount"`
		DstAmount string `json:"dstAmount"`
		Gas       int64  `json:"gas"`
	}
	if err := json.Unmarshal(body, &out); err != nil {
		trimmed := strings.TrimSpace(string(body))
		if strings.HasPrefix(trimmed, "<") {
			snippet := trimmed
			if len(snippet) > 120 {
				snippet = snippet[:120] + "..."
			}
			return nil, nil, fmt.Errorf("1inch non-json response status=%d content_type=%q (possible endpoint issue or upstream block): %s", resp.StatusCode, contentType, snippet)
		}
		return nil, nil, fmt.Errorf("1inch non-json response status=%d content_type=%q parse_error=%v body=%s", resp.StatusCode, contentType, err, bodySnippet)
	}

	if out.DstAmount == "" {
		return nil, nil, fmt.Errorf("1inch response missing dstAmount")
	}

	amountToUSD, amountFromUSD, usdWarnings := computeQuoteUSDAmountsForChain(ctx, chainId, fromToken, toToken, out.SrcAmount, out.DstAmount)

	quote := Quote{
		Provider:      "1inch",
		AmountTo:      out.DstAmount,
		AmountToUSD:   amountToUSD,
		AmountFrom:    out.SrcAmount,
		AmountFromUSD: amountFromUSD,
		Fixed:         "False",
		Kycrating:     "A",
		Eta:           1,
		Waste:         fmt.Sprintf("gas=%d", out.Gas),
	}
	return []Quote{quote}, usdWarnings, nil
}
