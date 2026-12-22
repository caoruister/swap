package main

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
)

func (p *OdosQuoteProvider) GetQuotes(ctx context.Context, req SwapRateRequest) ([]Quote, []string, error) {
	if req.TickerFrom == "" || req.TickerTo == "" {
		return nil, nil, fmt.Errorf("ticker_from and ticker_to are required")
	}
	if req.AmountFrom == "" {
		return nil, nil, fmt.Errorf("odos requires amount_from")
	}

	fromSym := normalizeQuoteSymbol(req.TickerFrom)
	toSym := normalizeQuoteSymbol(req.TickerTo)

	chainID := p.chainID
	resolvedChainID, err := resolveOnchainChainID(req, chainID)
	if err != nil {
		return nil, nil, err
	}
	chainID = resolvedChainID

	chainNum, err := odosChainID(chainID)
	if err != nil {
		return nil, nil, err
	}

	fromAddr, err := zeroXTokenAddress(chainID, fromSym)
	if err != nil {
		return nil, nil, fmt.Errorf("unsupported from token: %w", err)
	}
	toAddr, err := zeroXTokenAddress(chainID, toSym)
	if err != nil {
		return nil, nil, fmt.Errorf("unsupported to token: %w", err)
	}

	fromDecimals := tokenDecimalsForChain(chainID, fromSym)
	amountBase, err := decimalToBaseUnits(req.AmountFrom, fromDecimals)
	if err != nil {
		return nil, nil, fmt.Errorf("invalid amount_from: %w", err)
	}

	reqBody := map[string]interface{}{
		"chainId":              chainNum,
		"inputTokens":          []map[string]string{{"tokenAddress": fromAddr, "amount": amountBase}},
		"outputTokens":         []map[string]string{{"tokenAddress": toAddr}},
		"userAddr":             "0x0000000000000000000000000000000000000000",
		"slippageLimitPercent": 1,
		"referralCode":         0,
		"compact":              true,
	}

	body, err := json.Marshal(reqBody)
	if err != nil {
		return nil, nil, fmt.Errorf("odos request marshal failed: %w", err)
	}

	quoteURL := fmt.Sprintf("%s/sor/quote/v3", strings.TrimSuffix(p.baseURL, "/"))
	reqHTTP, err := http.NewRequestWithContext(ctx, http.MethodPost, quoteURL, bytes.NewReader(body))
	if err != nil {
		return nil, nil, err
	}
	reqHTTP.Header.Set("Accept", "application/json")
	reqHTTP.Header.Set("Content-Type", "application/json")
	reqHTTP.Header.Set("User-Agent", quoteUserAgent)
	if p.apiKey != "" {
		reqHTTP.Header.Set("X-API-Key", p.apiKey)
	}

	resp, err := p.client.Do(reqHTTP)
	if err != nil {
		return nil, nil, err
	}
	defer resp.Body.Close()
	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, nil, err
	}

	if resp.StatusCode != http.StatusOK {
		data := strings.TrimSpace(string(respBody))
		if len(data) > 160 {
			data = data[:160] + "..."
		}
		return nil, nil, fmt.Errorf("odos quote error status=%d content_type=%q body=%s", resp.StatusCode, strings.TrimSpace(resp.Header.Get("Content-Type")), data)
	}

	type odosQuoteResponse struct {
		InAmounts   []string `json:"inAmounts"`
		OutAmounts  []string `json:"outAmounts"`
		GasEstimate string   `json:"gasEstimate"`
		OutTokens   []string `json:"outTokens"`
	}
	type odosEnvelope struct {
		StatusCode  int               `json:"statusCode"`
		Description string            `json:"description"`
		Quote       odosQuoteResponse `json:"quote"`
	}

	var envelope odosEnvelope
	if err := json.Unmarshal(respBody, &envelope); err != nil {
		return nil, nil, fmt.Errorf("odos non-json response: %w", err)
	}

	if envelope.StatusCode != 200 {
		desc := strings.TrimSpace(envelope.Description)
		if desc == "" {
			desc = "odos quote failed"
		}
		return nil, nil, fmt.Errorf("odos quote error code=%d: %s", envelope.StatusCode, desc)
	}

	amountFromBase := ""
	amountToBase := ""

	if len(envelope.Quote.InAmounts) > 0 {
		amountFromBase = strings.TrimSpace(envelope.Quote.InAmounts[0])
	}
	if amountFromBase == "" {
		amountFromBase = req.AmountFrom
	}

	if len(envelope.Quote.OutAmounts) > 0 {
		amountToBase = strings.TrimSpace(envelope.Quote.OutAmounts[0])
	}
	if amountToBase == "" {
		return nil, nil, fmt.Errorf("odos response missing outAmount")
	}

	amountToUSD, amountFromUSD, usdWarnings := computeQuoteUSDAmountsForChain(ctx, chainID, fromSym, toSym, amountFromBase, amountToBase)

	quote := Quote{
		Provider:      "odos",
		AmountTo:      amountToBase,
		AmountToUSD:   amountToUSD,
		AmountFrom:    amountFromBase,
		AmountFromUSD: amountFromUSD,
		Fixed:         "False",
		Kycrating:     "A",
		Eta:           1,
		Waste:         strings.TrimSpace(envelope.Quote.GasEstimate),
	}
	return []Quote{quote}, usdWarnings, nil
}
