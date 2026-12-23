package main

import (
	"context"
	"fmt"
	"time"

	"github.com/lfaoro/swap/internal/chains"
	"github.com/lfaoro/swap/internal/models"
	"github.com/lfaoro/swap/internal/risk"
	"github.com/lfaoro/swap/internal/tokens"
)

// fetchQuotesForRequest fans out a fully-resolved quote request to the
// configured same-chain or cross-chain providers, attaches risk assessments and
// filters blocked providers. Returned quotes are unsorted.
func fetchQuotesForRequest(ctx context.Context, req models.QuoteRequest, fromChain, toChain chains.Chain, fromToken, toToken tokens.Token) ([]models.Quote, []string, error) {
	var quotes []models.Quote
	var warnings []string
	var err error
	if fromChain.ID == toChain.ID {
		switch fromChain.Family {
		case chains.FamilySolana:
			if jupiterProvider == nil {
				return nil, nil, fmt.Errorf("no same-chain Solana quote provider configured")
			}
			start := time.Now()
			quotes, warnings, err = jupiterProvider.GetQuotes(ctx, req, fromChain, fromChain, fromToken, toToken)
			if appMetrics != nil {
				appMetrics.ObserveProvider("jupiter", "quote", time.Since(start), err)
			}
		case chains.FamilyEVM:
			if quoteProvider == nil {
				return nil, nil, fmt.Errorf("no same-chain quote provider configured")
			}
			if err := legacySupportsToken(fromChain, fromToken); err != nil {
				return nil, nil, err
			}
			if err := legacySupportsToken(fromChain, toToken); err != nil {
				return nil, nil, err
			}
			legacyReq := SwapRateRequest{
				AmountFrom:  req.Amount,
				TickerFrom:  legacyTickerForToken(fromToken),
				NetworkFrom: fromChain.LegacyNetworkName(),
				TickerTo:    legacyTickerForToken(toToken),
				NetworkTo:   fromChain.LegacyNetworkName(),
				ChainID:     fromChain.EVMChainID,
			}
			legacyQuotes, legacyWarnings, legacyErr := quoteProvider.GetQuotes(ctx, legacyReq)
			warnings = legacyWarnings
			if legacyErr != nil {
				return nil, warnings, legacyErr
			}
			now := time.Now()
			converted := make([]models.Quote, 0, len(legacyQuotes))
			for i, lq := range legacyQuotes {
				model := legacyQuoteToModel(lq, req, fromChain, fromChain, fromToken, toToken, "QUOTE", i, now)
				converted = append(converted, model)
			}
			quotes = converted
		default:
			return nil, nil, fmt.Errorf("no same-chain quote provider configured for %s", fromChain.Name)
		}
	} else {
		if crossChainAggregator == nil || !crossChainAggregator.HasProviders() {
			return nil, nil, fmt.Errorf("no cross-chain providers configured")
		}
		crossQuotes, crossWarnings, crossErr := crossChainAggregator.GetQuotes(ctx, req, fromChain, toChain, fromToken, toToken)
		warnings = crossWarnings
		if crossErr != nil {
			return nil, warnings, crossErr
		}
		quotes = crossQuotes
	}

	for i := range quotes {
		quotes[i].Risk = risk.EvaluateQuote(quotes[i], req)
	}
	quotes, blockedWarnings := filterBlockedQuotes(quotes)
	warnings = append(warnings, blockedWarnings...)
	return quotes, uniqueStrings(warnings), nil
}
