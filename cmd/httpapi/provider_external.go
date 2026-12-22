package main

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

func (p *ExternalQuoteProvider) GetQuotes(ctx context.Context, req SwapRateRequest) ([]Quote, []string, error) {
	key := p.circuitKey()
	if err := externalCircuitBeforeAttempt(key, time.Now()); err != nil {
		return nil, nil, err
	}

	payload := map[string]any{
		"amount_from":  req.AmountFrom,
		"amount_to":    req.AmountTo,
		"ticker_from":  req.TickerFrom,
		"network_from": req.NetworkFrom,
		"ticker_to":    req.TickerTo,
		"network_to":   req.NetworkTo,
		"payment":      req.Payment,
	}

	body, err := json.Marshal(payload)
	if err != nil {
		return nil, nil, err
	}

	path := normalizeExternalQuotePath(p.path)

	quoteURL, err := url.JoinPath(p.baseURL, strings.TrimPrefix(path, "/"))
	if err != nil {
		return nil, nil, err
	}

	reqHTTP, err := http.NewRequestWithContext(ctx, http.MethodPost, quoteURL, bytes.NewReader(body))
	if err != nil {
		externalCircuitRecordFailure(key, p.cbFails, p.cbTTL, time.Now())
		return nil, nil, err
	}
	reqHTTP.Header.Set("Content-Type", "application/json")
	if p.apiKey != "" {
		reqHTTP.Header.Set("Authorization", "Bearer "+p.apiKey)
	}

	resp, err := p.client.Do(reqHTTP)
	if err != nil {
		externalCircuitRecordFailure(key, p.cbFails, p.cbTTL, time.Now())
		return nil, nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		data, _ := io.ReadAll(resp.Body)
		externalCircuitRecordFailure(key, p.cbFails, p.cbTTL, time.Now())
		return nil, nil, fmt.Errorf("quote provider error %d: %s", resp.StatusCode, strings.TrimSpace(string(data)))
	}

	var out SwapRateResponse
	if err := json.NewDecoder(resp.Body).Decode(&out); err != nil {
		externalCircuitRecordFailure(key, p.cbFails, p.cbTTL, time.Now())
		return nil, nil, err
	}
	externalCircuitRecordSuccess(key)
	return out.Quotes, out.Warnings, nil
}
