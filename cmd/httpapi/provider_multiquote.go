package main

import (
	"context"
	"errors"
	"fmt"
	"log"
	"math/big"
	"os"
	"sort"
	"strings"
	"sync"
)

func (MockQuoteProvider) GetQuotes(ctx context.Context, req SwapRateRequest) ([]Quote, []string, error) {
	return []Quote{buildQuote(req)}, nil, nil
}

func (p *MultiQuoteProvider) GetQuotes(ctx context.Context, req SwapRateRequest) ([]Quote, []string, error) {
	type result struct {
		provider string
		quotes   []Quote
		warnings []string
		err      error
	}

	results := make(chan result, len(p.providers))
	var wg sync.WaitGroup
	for _, np := range p.providers {
		np := np
		wg.Add(1)
		go func() {
			defer wg.Done()
			quotes, warnings, err := np.provider.GetQuotes(ctx, req)
			results <- result{provider: np.name, quotes: quotes, warnings: warnings, err: err}
		}()
	}

	go func() {
		wg.Wait()
		close(results)
	}()

	agg := make([]Quote, 0)
	warnings := make([]string, 0)
	errMsgs := make([]string, 0)
	reqID := requestIDFromContext(ctx)
	for r := range results {
		if len(r.warnings) > 0 {
			warnings = append(warnings, r.warnings...)
		}
		if r.err != nil {
			if isCancellationErr(r.err) {
				if isDebugEnabled() {
					log.Printf("multi provider canceled branch: request_id=%s provider=%s %s err=%v", reqID, r.provider, quoteRequestDebugFields(req), r.err)
				}
				continue
			}
			errMsgs = append(errMsgs, fmt.Sprintf("%s: %v", r.provider, r.err))
			warnings = append(warnings, fmt.Sprintf("%s unavailable: %v", r.provider, r.err))
			continue
		}
		agg = append(agg, r.quotes...)
	}

	if len(agg) == 0 {
		if ctxErr := ctx.Err(); ctxErr != nil {
			return nil, warnings, ctxErr
		}
		if len(errMsgs) == 0 {
			return nil, warnings, fmt.Errorf("all quote providers returned no quotes")
		}
		return nil, warnings, fmt.Errorf("all quote providers failed: %s", strings.Join(errMsgs, " | "))
	}

	sortQuotesByBestAmount(agg)
	if len(errMsgs) > 0 {
		log.Printf("multi provider partial failures: request_id=%s %s", reqID, strings.Join(errMsgs, " | "))
	}
	if len(warnings) > 0 {
		warnings = uniqueStrings(warnings)
	}
	return agg, warnings, nil
}

func isCancellationErr(err error) bool {
	return errors.Is(err, context.Canceled) || errors.Is(err, context.DeadlineExceeded)
}

func isDebugEnabled() bool {
	v := strings.ToLower(strings.TrimSpace(os.Getenv("SWAP_DEBUG")))
	switch v {
	case "1", "true", "yes", "on", "y":
		return true
	default:
		return false
	}
}

func quoteRequestDebugFields(req SwapRateRequest) string {
	return fmt.Sprintf(
		"from=%s to=%s amount_from=%s chain_id=%s network_from=%s network_to=%s",
		strings.TrimSpace(req.TickerFrom),
		strings.TrimSpace(req.TickerTo),
		strings.TrimSpace(req.AmountFrom),
		strings.TrimSpace(req.ChainID),
		strings.TrimSpace(req.NetworkFrom),
		strings.TrimSpace(req.NetworkTo),
	)
}

func sortQuotesByBestAmount(quotes []Quote) {
	sort.SliceStable(quotes, func(i, j int) bool {
		a, aok := new(big.Int).SetString(strings.TrimSpace(quotes[i].AmountTo), 10)
		b, bok := new(big.Int).SetString(strings.TrimSpace(quotes[j].AmountTo), 10)
		if aok && bok {
			return a.Cmp(b) > 0
		}
		if aok {
			return true
		}
		if bok {
			return false
		}
		// Fallback for non-integer/unknown formats.
		return strings.TrimSpace(quotes[i].AmountTo) > strings.TrimSpace(quotes[j].AmountTo)
	})
}

func uniqueStrings(values []string) []string {
	if len(values) == 0 {
		return values
	}
	out := make([]string, 0, len(values))
	seen := make(map[string]struct{}, len(values))
	for _, v := range values {
		v = strings.TrimSpace(v)
		if v == "" {
			continue
		}
		if _, ok := seen[v]; ok {
			continue
		}
		seen[v] = struct{}{}
		out = append(out, v)
	}
	return out
}
