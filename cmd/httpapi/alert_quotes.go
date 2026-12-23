package main

import (
	"context"
	"fmt"

	"github.com/lfaoro/swap/internal/alerts"
	"github.com/lfaoro/swap/internal/models"
	"github.com/lfaoro/swap/internal/routing"
	"github.com/lfaoro/swap/internal/tokens"
)

// fetchBestQuoteForAlert retrieves the current quotes for an alert route and
// returns the best executable quote under the alert's routing strategy.
func fetchBestQuoteForAlert(ctx context.Context, alert alerts.Alert) (models.Quote, []string, error) {
	fromChain, toChain, err := alertChains(alert)
	if err != nil {
		return models.Quote{}, nil, err
	}
	fromToken, ok := tokens.FindByAddress(fromChain.ID, alert.FromToken.Address)
	if !ok {
		fromToken, ok = tokens.Find(fromChain.ID, alert.FromToken.Symbol)
	}
	if !ok {
		return models.Quote{}, nil, fmt.Errorf("from token %q on chain %s is no longer supported", alert.FromToken.Symbol, fromChain.ID)
	}
	toToken, ok := tokens.FindByAddress(toChain.ID, alert.ToToken.Address)
	if !ok {
		toToken, ok = tokens.Find(toChain.ID, alert.ToToken.Symbol)
	}
	if !ok {
		return models.Quote{}, nil, fmt.Errorf("to token %q on chain %s is no longer supported", alert.ToToken.Symbol, toChain.ID)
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
