package main

import (
	"context"
	"fmt"

	"github.com/lfaoro/swap/internal/alerts"
	"github.com/lfaoro/swap/internal/chains"
	"github.com/lfaoro/swap/internal/directswap"
	"github.com/lfaoro/swap/internal/models"
	"github.com/lfaoro/swap/internal/routing"
	"github.com/lfaoro/swap/internal/tokens"
)

func resolveAlertTokens(alert alerts.Alert) (chains.Chain, chains.Chain, tokens.Token, tokens.Token, error) {
	fromChain, toChain, err := alertChains(alert)
	if err != nil {
		return chains.Chain{}, chains.Chain{}, tokens.Token{}, tokens.Token{}, err
	}
	fromToken, ok := tokens.FindByAddress(fromChain.ID, alert.FromToken.Address)
	if !ok {
		fromToken, ok = tokens.Find(fromChain.ID, alert.FromToken.Symbol)
	}
	if !ok {
		return chains.Chain{}, chains.Chain{}, tokens.Token{}, tokens.Token{}, fmt.Errorf("from token %q on chain %s is no longer supported", alert.FromToken.Symbol, fromChain.ID)
	}
	toToken, ok := tokens.FindByAddress(toChain.ID, alert.ToToken.Address)
	if !ok {
		toToken, ok = tokens.Find(toChain.ID, alert.ToToken.Symbol)
	}
	if !ok {
		return chains.Chain{}, chains.Chain{}, tokens.Token{}, tokens.Token{}, fmt.Errorf("to token %q on chain %s is no longer supported", alert.ToToken.Symbol, toChain.ID)
	}
	return fromChain, toChain, fromToken, toToken, nil
}

// fetchBestQuoteForAlert retrieves the current quotes for an alert route and
// returns the best executable quote under the alert's routing strategy.
func fetchBestQuoteForAlert(ctx context.Context, alert alerts.Alert) (models.Quote, []string, error) {
	if alerts.EffectiveSource(alert.Source) == alerts.SourceDirect {
		return fetchBestDirectQuoteForAlert(ctx, alert)
	}
	fromChain, toChain, fromToken, toToken, err := resolveAlertTokens(alert)
	if err != nil {
		return models.Quote{}, nil, err
	}

	req := models.QuoteRequest{
		FromChainID: fromChain.ID,
		ToChainID:   toChain.ID,
		FromToken:   fromToken.Address,
		ToToken:     toToken.Address,
		Amount:      alert.Amount,
		Side:        models.SideExactIn,
		Slippage:    alertDefaultSlippage,
		Strategy:    alert.Strategy,
	}

	quotes, warnings, err := fetchQuotesForRequest(ctx, req, fromChain, toChain, fromToken, toToken)
	if err != nil {
		return models.Quote{}, warnings, err
	}
	strategy, ok := routing.Parse(alert.Strategy)
	if !ok {
		strategy = routing.BestOutput
	}
	var scores map[string]float64
	if strategy == routing.LowestRisk {
		scores = currentProviderScoreMap()
	}
	routing.Sort(quotes, strategy, scores)
	for _, quote := range quotes {
		if quote.Executable {
			return quote, warnings, nil
		}
	}
	return models.Quote{}, warnings, fmt.Errorf("no executable quote available")
}

func fetchBestDirectQuoteForAlert(ctx context.Context, alert alerts.Alert) (models.Quote, []string, error) {
	fromChain, toChain, fromToken, toToken, err := resolveAlertTokens(alert)
	if err != nil {
		return models.Quote{}, nil, err
	}
	providers, warnings := directAllowedProviders()
	if len(providers) == 0 {
		return models.Quote{}, warnings, fmt.Errorf("no direct transfer providers are configured")
	}
	resolved := directswap.ResolvedRequest{
		FromChain: fromChain,
		ToChain:   toChain,
		FromToken: fromToken,
		ToToken:   toToken,
		Amount:    alert.Amount,
	}
	directQuotes, quoteWarnings := directswap.FetchQuotes(ctx, observedDirectProviders(providers), resolved)
	warnings = append(warnings, quoteWarnings...)
	if len(directQuotes) == 0 {
		return models.Quote{}, warnings, fmt.Errorf("no direct transfer quote available")
	}

	quotes := make([]models.Quote, 0, len(directQuotes))
	for _, quote := range directQuotes {
		quotes = append(quotes, models.Quote{
			ID:           quote.QuoteID,
			Provider:     quote.Provider,
			ProviderType: quote.ProviderType,
			Executable:   quote.Executable,
			Fixed:        quote.Fixed,
			KycRating:    quote.KycRating,
			FromChainID:  quote.FromChainID,
			ToChainID:    quote.ToChainID,
			FromToken:    quote.FromToken,
			ToToken:      quote.ToToken,
			AmountIn:     quote.AmountIn,
			AmountOut:    quote.AmountOut,
			AmountOutUSD: quote.AmountOutUSD,
			ETA:          quote.ETA,
			Risk:         quote.Risk,
			Warnings:     quote.Warnings,
			ExpiresAt:    quote.ExpiresAt,
		})
	}
	strategy, ok := routing.Parse(alert.Strategy)
	if !ok {
		strategy = routing.BestOutput
	}
	var scores map[string]float64
	if strategy == routing.LowestRisk {
		scores = currentProviderScoreMap()
	}
	routing.Sort(quotes, strategy, scores)
	for _, quote := range quotes {
		if quote.Executable {
			return quote, warnings, nil
		}
	}
	return models.Quote{}, warnings, fmt.Errorf("no executable direct transfer quote available")
}
