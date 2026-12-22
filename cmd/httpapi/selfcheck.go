package main

import (
	"context"
	"log"
	"os"
	"strconv"
	"strings"
	"sync"
	"time"
)

// runProviderSelfCheck probes each configured provider at startup and removes
// any that are unreachable. It returns the (possibly reduced) QuoteProvider.
func runProviderSelfCheck(qp QuoteProvider) QuoteProvider {
	v := strings.ToLower(strings.TrimSpace(os.Getenv("SWAP_SELF_CHECK")))
	if v == "0" || v == "false" || v == "no" || v == "off" {
		log.Printf("self-check: skipped (SWAP_SELF_CHECK=0)")
		return qp
	}

	fromTicker := strings.TrimSpace(os.Getenv("SWAP_SELF_CHECK_FROM"))
	if fromTicker == "" {
		fromTicker = "ETH"
	}
	toTicker := strings.TrimSpace(os.Getenv("SWAP_SELF_CHECK_TO"))
	if toTicker == "" {
		toTicker = "USDC"
	}
	amount := strings.TrimSpace(os.Getenv("SWAP_SELF_CHECK_AMOUNT"))
	if amount == "" {
		amount = "1"
	}
	checkChainID := strings.TrimSpace(os.Getenv("SWAP_SELF_CHECK_CHAIN_ID"))
	minProviders := 1
	if raw := strings.TrimSpace(os.Getenv("SWAP_SELF_CHECK_MIN_PROVIDERS")); raw != "" {
		if n, err := strconv.Atoi(raw); err == nil && n > 0 {
			minProviders = n
		}
	}

	probeReq := SwapRateRequest{
		TickerFrom: fromTicker,
		TickerTo:   toTicker,
		AmountFrom: amount,
		ChainID:    checkChainID,
	}

	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	switch p := qp.(type) {
	case *MultiQuoteProvider:
		var available []namedQuoteProvider
		var wg sync.WaitGroup
		type probeResult struct {
			idx     int
			ok      bool
			err     string
			latency time.Duration
		}
		results := make([]probeResult, len(p.providers))
		for i, np := range p.providers {
			i, np := i, np
			wg.Add(1)
			go func() {
				defer wg.Done()
				start := time.Now()
				_, _, err := np.provider.GetQuotes(ctx, probeReq)
				latency := time.Since(start)
				if err != nil {
					results[i] = probeResult{idx: i, ok: false, err: firstLine(err.Error(), 120), latency: latency}
				} else {
					results[i] = probeResult{idx: i, ok: true, latency: latency}
				}
			}()
		}
		wg.Wait()

		for _, r := range results {
			np := p.providers[r.idx]
			if r.ok {
				log.Printf("self-check: provider %s ✓ (%dms)", np.name, r.latency.Milliseconds())
				available = append(available, np)
			} else {
				log.Printf("self-check: provider %s ✗ (%s)", np.name, r.err)
			}
		}

		if len(available) < minProviders {
			log.Printf("self-check: only %d/%d providers available (min=%d); keeping all providers as fallback", len(available), len(p.providers), minProviders)
			return qp
		}

		if len(available) == 0 {
			log.Printf("self-check: no providers available; using mock provider")
			return MockQuoteProvider{}
		}
		if len(available) == 1 {
			log.Printf("self-check: 1 provider available: %s", available[0].name)
			return available[0].provider
		}
		names := make([]string, len(available))
		for i, a := range available {
			names[i] = a.name
		}
		log.Printf("self-check: %d/%d providers available: %v", len(available), len(p.providers), names)
		return &MultiQuoteProvider{providers: available}

	default:
		// Single provider: just probe it
		start := time.Now()
		_, _, err := qp.GetQuotes(ctx, probeReq)
		latency := time.Since(start)
		if err != nil {
			log.Printf("self-check: single provider %T ✗ (%s) (%dms); keeping as fallback", qp, firstLine(err.Error(), 120), latency.Milliseconds())
		} else {
			log.Printf("self-check: single provider %T ✓ (%dms)", qp, latency.Milliseconds())
		}
		return qp
	}
}
