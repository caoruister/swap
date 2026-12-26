package main

import (
	"strings"

	"github.com/lfaoro/swap/internal/feerecord"
	"github.com/lfaoro/swap/internal/models"
)

// feeLedger remembers the fee quoted when a wallet swap is built. The tracking
// call arrives after the user signs and broadcasts, so the quote cache entry
// has usually expired by then; the route tuple identifies the build instead.
var feeLedger = feerecord.NewLedger(feerecord.Options{})

func feeLedgerKey(provider, sender, fromChainID, toChainID, fromSymbol, toSymbol, amountIn string) string {
	return feerecord.Key(provider, sender, fromChainID, toChainID, fromSymbol, toSymbol, amountIn)
}

// recordBuiltSwapFee stores the quoted fee of a successfully built wallet swap
// so the tracked execution can carry it.
func recordBuiltSwapFee(provider, sender, fromChainID, toChainID, fromSymbol, toSymbol, amountIn string, quote models.Quote) {
	feeUSD := strings.TrimSpace(quote.Fees.IntegratorFeeUSD)
	amountInUSD := strings.TrimSpace(quote.AmountInUSD)
	if feeUSD == "" && amountInUSD == "" {
		return
	}
	key := feeLedgerKey(provider, sender, fromChainID, toChainID, fromSymbol, toSymbol, amountIn)
	feeLedger.Record(key, feerecord.Snapshot{
		Provider:    provider,
		AmountIn:    strings.TrimSpace(amountIn),
		AmountInUSD: amountInUSD,
		FeeUSD:      feeUSD,
	})
}

func lookupBuiltSwapFee(provider, sender, fromChainID, toChainID, fromSymbol, toSymbol, amountIn string) (feerecord.Snapshot, bool) {
	key := feeLedgerKey(provider, sender, fromChainID, toChainID, fromSymbol, toSymbol, amountIn)
	return feeLedger.Lookup(key)
}
