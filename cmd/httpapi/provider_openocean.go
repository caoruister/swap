package main

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
)

func (p *OpenOceanQuoteProvider) GetQuotes(ctx context.Context, req SwapRateRequest) ([]Quote, []string, error) {
	if req.TickerFrom == "" || req.TickerTo == "" {
		return nil, nil, fmt.Errorf("ticker_from and ticker_to are required")
	}
	if req.AmountFrom == "" {
		return nil, nil, fmt.Errorf("openocean requires amount_from")
	}

	fromSym := normalizeQuoteSymbol(req.TickerFrom)
	toSym := normalizeQuoteSymbol(req.TickerTo)

	chainID := p.chainID
	resolvedChainID, err := resolveOnchainChainID(req, chainID)
	if err != nil {
		return nil, nil, err
	}
	chainID = resolvedChainID
	chainSlug, err := openOceanChainSlug(chainID)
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

	quoteURL := fmt.Sprintf("%s/%s/swap?inTokenAddress=%s&outTokenAddress=%s&amount=%s&gasPrice=30000000000&slippage=1",
		strings.TrimSuffix(p.baseURL, "/"),
		url.PathEscape(chainSlug),
		url.QueryEscape(fromAddr),
		url.QueryEscape(toAddr),
		url.QueryEscape(amountBase),
	)

	reqHTTP, err := http.NewRequestWithContext(ctx, http.MethodGet, quoteURL, nil)
	if err != nil {
		return nil, nil, err
	}
	reqHTTP.Header.Set("Accept", "application/json")
	reqHTTP.Header.Set("User-Agent", quoteUserAgent)
	if p.apiKey != "" {
		reqHTTP.Header.Set("API-Key", p.apiKey)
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

	if resp.StatusCode != http.StatusOK {
		data := strings.TrimSpace(string(body))
		if len(data) > 160 {
			data = data[:160] + "..."
		}
		return nil, nil, fmt.Errorf("openocean quote error status=%d content_type=%q body=%s", resp.StatusCode, strings.TrimSpace(resp.Header.Get("Content-Type")), data)
	}

	type openOceanPayload struct {
		InAmount       string `json:"inAmount"`
		OutAmount      string `json:"outAmount"`
		EstimatedGas   string `json:"estimatedGas"`
		InTokenAmount  string `json:"inTokenAmount"`
		OutTokenAmount string `json:"outTokenAmount"`
	}
	type openOceanEnvelope struct {
		Code    int             `json:"code"`
		Message string          `json:"message"`
		Data    json.RawMessage `json:"data"`
		Result  json.RawMessage `json:"result"`
	}

	var envelope openOceanEnvelope
	if err := json.Unmarshal(body, &envelope); err != nil {
		return nil, nil, fmt.Errorf("openocean non-json response: %w", err)
	}
	if envelope.Code != 0 && envelope.Code != 200 {
		msg := strings.TrimSpace(envelope.Message)
		if msg == "" {
			msg = "openocean quote failed"
		}
		return nil, nil, fmt.Errorf("openocean quote error code=%d: %s", envelope.Code, msg)
	}

	decodePayload := func(raw json.RawMessage) (openOceanPayload, error) {
		var payload openOceanPayload
		if len(raw) == 0 {
			return payload, fmt.Errorf("empty openocean payload")
		}
		if err := json.Unmarshal(raw, &payload); err != nil {
			return payload, err
		}
		return payload, nil
	}

	payload, err := decodePayload(envelope.Data)
	if err != nil || strings.TrimSpace(payload.OutAmount) == "" {
		if len(envelope.Result) > 0 {
			payload, err = decodePayload(envelope.Result)
			if err != nil {
				return nil, nil, fmt.Errorf("openocean decode failed: %w", err)
			}
		}
	}
	if strings.TrimSpace(payload.OutAmount) == "" {
		if err := json.Unmarshal(body, &payload); err != nil {
			return nil, nil, fmt.Errorf("openocean response missing outAmount")
		}
	}

	amountToBase := strings.TrimSpace(payload.OutAmount)
	if amountToBase == "" {
		amountToBase = strings.TrimSpace(payload.OutTokenAmount)
	}
	amountFromBase := strings.TrimSpace(payload.InAmount)
	if amountFromBase == "" {
		amountFromBase = strings.TrimSpace(payload.InTokenAmount)
	}
	if amountFromBase == "" {
		amountFromBase = req.AmountFrom
	}
	if amountToBase == "" {
		return nil, nil, fmt.Errorf("openocean response missing outAmount")
	}

	amountToUSD, amountFromUSD, usdWarnings := computeQuoteUSDAmountsForChain(ctx, chainID, fromSym, toSym, amountFromBase, amountToBase)

	quote := Quote{
		Provider:      "openocean",
		AmountTo:      amountToBase,
		AmountToUSD:   amountToUSD,
		AmountFrom:    amountFromBase,
		AmountFromUSD: amountFromUSD,
		Fixed:         "False",
		Kycrating:     "A",
		Eta:           1,
		Waste:         strings.TrimSpace(payload.EstimatedGas),
	}
	return []Quote{quote}, usdWarnings, nil
}
