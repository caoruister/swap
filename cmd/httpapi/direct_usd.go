package main

import (
	"math/big"
	"strings"

	"github.com/lfaoro/swap/internal/quotehistory"
)

func parseDecimalRat(value string) (*big.Rat, bool) {
	value = strings.TrimSpace(value)
	if value == "" {
		return nil, false
	}
	parsed, ok := new(big.Rat).SetString(value)
	if !ok {
		return nil, false
	}
	return parsed, true
}

// pairOutputUSDPerUnit derives the USD value of one output-token unit from the
// most recent recorded snapshot that carries provider-reported USD amounts.
// Direct-transfer providers do not report USD values, so their quotes and
// orders are valued with the recorded route price for the same pair.
func pairOutputUSDPerUnit(fromChainID, toChainID, fromSymbol, toSymbol string) (*big.Rat, bool) {
	store := quoteHistoryStore
	if store == nil {
		return nil, false
	}
	snapshots := store.List(quotehistory.Filter{
		FromChainID: fromChainID,
		ToChainID:   toChainID,
		FromToken:   fromSymbol,
		ToToken:     toSymbol,
	}, 25)
	for _, snapshot := range snapshots {
		for _, observation := range snapshot.Quotes {
			out, okOut := parseDecimalRat(observation.AmountOut)
			usd, okUSD := parseDecimalRat(observation.AmountOutUSD)
			if !okOut || !okUSD || out.Sign() <= 0 || usd.Sign() <= 0 {
				continue
			}
			return new(big.Rat).Quo(usd, out), true
		}
	}
	return nil, false
}

// estimateAmountOutUSD converts an output amount to USD with the recorded pair
// price, returning an empty string when no USD price is known.
func estimateAmountOutUSD(fromChainID, toChainID, fromSymbol, toSymbol, amountOut string) string {
	amount, ok := parseDecimalRat(amountOut)
	if !ok || amount.Sign() <= 0 {
		return ""
	}
	unit, ok := pairOutputUSDPerUnit(fromChainID, toChainID, fromSymbol, toSymbol)
	if !ok {
		return ""
	}
	return formatDecimal(new(big.Rat).Mul(unit, amount))
}
