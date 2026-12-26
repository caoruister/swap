package main

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/lfaoro/swap/internal/chains"
	"github.com/lfaoro/swap/internal/models"
	"github.com/lfaoro/swap/internal/tokens"
)

// sameChainEVMQuotes collects same-chain EVM quotes from the legacy DEX
// aggregators and from cross-chain providers that also support same-chain
// swaps (LI.FI). Legacy DEX aggregator quotes are comparison-only because the
// wallet flow cannot build transactions for them; the aggregator quotes are
// wallet-executable.
func sameChainEVMQuotes(ctx context.Context, req models.QuoteRequest, chain chains.Chain, fromToken, toToken tokens.Token, requestID string) ([]models.Quote, []string, error) {
	hasSameChainProviders := crossChainAggregator != nil && crossChainAggregator.HasSameChainProviders()
	if quoteProvider == nil && !hasSameChainProviders {
		return nil, nil, fmt.Errorf("no same-chain quote provider configured")
	}

	var quotes []models.Quote
	var warnings []string
	var providerErrs []string

	if quoteProvider != nil {
		legacySupported := true
		if err := legacySupportsToken(chain, fromToken); err != nil {
			legacySupported = false
			warnings = append(warnings, err.Error())
		} else if err := legacySupportsToken(chain, toToken); err != nil {
			legacySupported = false
			warnings = append(warnings, err.Error())
		}
		if legacySupported {
			legacyReq := SwapRateRequest{
				AmountFrom:  req.Amount,
				TickerFrom:  legacyTickerForToken(fromToken),
				NetworkFrom: chain.LegacyNetworkName(),
				TickerTo:    legacyTickerForToken(toToken),
				NetworkTo:   chain.LegacyNetworkName(),
				ChainID:     chain.EVMChainID,
				Taker:       req.Taker,
				Payment:     req.Payment,
			}
			legacyQuotes, legacyWarnings, err := quoteProvider.GetQuotes(ctx, legacyReq)
			warnings = append(warnings, legacyWarnings...)
			if err != nil {
				if isCancellationErr(err) || isCancellationErr(ctx.Err()) {
					return nil, warnings, err
				}
				providerErrs = append(providerErrs, fmt.Sprintf("legacy DEX quote: %v", err))
			} else {
				now := time.Now()
				for i, lq := range legacyQuotes {
					quotes = append(quotes, legacyQuoteToModel(lq, req, chain, chain, fromToken, toToken, requestID, i, now))
				}
			}
		}
	}

	if hasSameChainProviders {
		sameChainQuotes, sameChainWarnings, err := crossChainAggregator.GetSameChainQuotes(ctx, req, chain, fromToken, toToken)
		warnings = append(warnings, sameChainWarnings...)
		if err != nil {
			if isCancellationErr(err) || isCancellationErr(ctx.Err()) {
				return nil, warnings, err
			}
			if !errors.Is(err, models.ErrNoRoute) {
				providerErrs = append(providerErrs, fmt.Sprintf("same-chain aggregator: %v", err))
			}
		} else {
			for i := range sameChainQuotes {
				// Same-chain quotes are DEX swaps even when they come from an
				// aggregator that also quotes cross-chain routes.
				sameChainQuotes[i].ProviderType = "dex"
			}
			quotes = append(quotes, sameChainQuotes...)
		}
	}

	if len(quotes) == 0 && len(providerErrs) > 0 {
		return nil, warnings, fmt.Errorf("%s", strings.Join(providerErrs, " | "))
	}
	warnings = append(warnings, providerErrs...)
	return quotes, uniqueStrings(warnings), nil
}
