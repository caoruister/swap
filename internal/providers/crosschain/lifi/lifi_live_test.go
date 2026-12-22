package lifi

import (
	"context"
	"os"
	"testing"
	"time"

	"github.com/lfaoro/swap/internal/models"
)

// TestLiveQuote performs a real LI.FI request when SWAP_LIVE_SMOKE=1.
func TestLiveQuote(t *testing.T) {
	if os.Getenv("SWAP_LIVE_SMOKE") != "1" {
		t.Skip("set SWAP_LIVE_SMOKE=1 to run live LI.FI smoke test")
	}
	fromChain, toChain, fromToken, toToken := testChainsAndTokens(t)
	p := New(Config{})
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	quotes, warnings, err := p.GetQuotes(ctx, models.QuoteRequest{Amount: "0.1", Slippage: 0.5}, fromChain, toChain, fromToken, toToken)
	if err != nil {
		t.Fatalf("live LI.FI GetQuotes: %v", err)
	}
	if len(quotes) == 0 {
		t.Fatalf("live LI.FI returned no quotes (warnings=%v)", warnings)
	}
	q := quotes[0]
	if q.Provider != "lifi" || q.AmountOut == "" || q.TX == nil {
		t.Fatalf("unexpected live quote: %+v", q)
	}
	t.Logf("live LI.FI quote: tool=%s out=%s %s eta=%ds warnings=%v", q.Provider, q.AmountOut, q.ToToken.Symbol, q.ETA, warnings)
}
