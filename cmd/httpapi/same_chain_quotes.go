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
// wallet-executable, and legacy quotes for a provider the aggregator can build
// are dropped so the wallet-executable quote is the only one shown.
func sameChainEVMQuotes(ctx context.Context, req models.QuoteRequest, chain chains.Chain, fromToken, toToken tokens.Token, requestID string) ([]models.Quote, []string, error) {
	hasSameChainProviders := crossChainAggregator != nil && crossChainAggregator.HasSameChainProviders()
	if quoteProvider == nil && !hasSameChainProviders {
		return nil, nil, fmt.Errorf("no same-chain quote provider configured")
	}

	walletSameChain := map[string]struct{}{}
	if hasSameChainProviders {
		for _, name := range crossChainAggregator.SameChainProviders() {
			if key := strings.ToLower(strings.TrimSpace(name)); key != "" {
				walletSameChain[key] = struct{}{}
			}
		}
	}

	var quotes []models.Quote
	var warnings []string
	var providerErrs []string

	if quoteProvider != nil && !legacyProvidersCoveredByWallet(quoteProvider, walletSameChain) {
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
					if _, ok := walletSameChain[strings.ToLower(strings.TrimSpace(lq.Provider))]; ok {
						continue
					}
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

// legacyProvidersCoveredByWallet reports whether every provider configured in
// the legacy comparison quote path is also served by a wallet-executable
// same-chain aggregator provider.
func legacyProvidersCoveredByWallet(p QuoteProvider, walletSameChain map[string]struct{}) bool {
	if len(walletSameChain) == 0 {
		return false
	}
	names := legacyQuoteProviderNames(p)
	if len(names) == 0 {
		return false
	}
	for _, name := range names {
		if _, ok := walletSameChain[name]; !ok {
			return false
		}
	}
	return true
}

// legacyQuoteProviderNames returns the canonical provider names served by a
// legacy comparison QuoteProvider.
func legacyQuoteProviderNames(p QuoteProvider) []string {
	switch v := p.(type) {
	case *MultiQuoteProvider:
		names := make([]string, 0, len(v.providers))
		for _, np := range v.providers {
			names = append(names, canonicalLegacyProviderName(np.name))
		}
		return names
	case *ParaSwapQuoteProvider:
		return []string{"paraswap"}
	case *OneInchQuoteProvider:
		return []string{"1inch"}
	case *OpenOceanQuoteProvider:
		return []string{"openocean"}
	case *OdosQuoteProvider:
		return []string{"odos"}
	case *ZeroXQuoteProvider:
		return []string{"0x"}
	default:
		return nil
	}
}

func canonicalLegacyProviderName(name string) string {
	switch strings.ToLower(strings.TrimSpace(name)) {
	case "paraswap", "paraswap_public", "paraswap-public", "para", "ps":
		return "paraswap"
	case "1inch", "oneinch", "1inch_public", "1inch-public":
		return "1inch"
	case "openocean", "open-ocean", "oo":
		return "openocean"
	case "odos", "odos_public", "odos-public":
		return "odos"
	case "0x", "zerox", "0x_public", "0x-public":
		return "0x"
	default:
		return strings.ToLower(strings.TrimSpace(name))
	}
}
