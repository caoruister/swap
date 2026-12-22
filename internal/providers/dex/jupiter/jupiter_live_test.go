package jupiter

import (
	"context"
	"os"
	"testing"
	"time"

	"github.com/lfaoro/swap/internal/models"
)

// TestLiveQuote performs a real Jupiter request when SWAP_LIVE_SMOKE=1.
func TestLiveQuote(t *testing.T) {
	if os.Getenv("SWAP_LIVE_SMOKE") != "1" {
		t.Skip("set SWAP_LIVE_SMOKE=1 to run live Jupiter smoke test")
	}
	chain, fromToken, toToken := solanaContext(t)
	provider := New(ConfigFromEnv())
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	quotes, warnings, err := provider.GetQuotes(ctx, models.QuoteRequest{
		Amount:   "0.1",
		Slippage: 0.5,
	}, chain, chain, fromToken, toToken)
	if err != nil {
		t.Fatalf("live Jupiter GetQuotes: %v", err)
	}
	if len(quotes) == 0 {
		t.Fatalf("live Jupiter returned no quotes (warnings=%v)", warnings)
	}
	q := quotes[0]
	if q.Provider != "jupiter" || q.AmountOut == "" || q.AmountOutMin == "" {
		t.Fatalf("unexpected live quote: %+v", q)
	}
	if os.Getenv("SWAP_JUPITER_FEE_ACCOUNT") != "" && q.Fees.IntegratorFeeUSD == "" {
		t.Fatalf("expected platform fee in live quote: %+v", q.Fees)
	}
	t.Logf("live Jupiter quote: in=%s SOL out=%s %s impact=%s route=%d warnings=%v",
		q.AmountIn, q.AmountOut, q.ToToken.Symbol, q.PriceImpact, len(q.Route), warnings)
}
