package paraswap

import (
	"context"
	"os"
	"testing"
	"time"

	"github.com/lfaoro/swap/internal/chains"
	"github.com/lfaoro/swap/internal/models"
	"github.com/lfaoro/swap/internal/tokens"
)

// TestLiveQuote performs a real Velora (ParaSwap) Market API request when
// SWAP_LIVE_SMOKE=1.
func TestLiveQuote(t *testing.T) {
	if os.Getenv("SWAP_LIVE_SMOKE") != "1" {
		t.Skip("set SWAP_LIVE_SMOKE=1 to run live ParaSwap smoke test")
	}
	chain, ok := chains.Resolve("eip155:1")
	if !ok {
		t.Fatal("ethereum chain missing")
	}
	eth, ok := tokens.Find("eip155:1", "ETH")
	if !ok {
		t.Fatal("ETH token missing")
	}
	usdc, ok := tokens.Find("eip155:1", "USDC")
	if !ok {
		t.Fatal("USDC token missing")
	}
	provider := New(ConfigFromEnv())
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	quotes, warnings, err := provider.GetQuotes(ctx, models.QuoteRequest{
		Amount:   "1",
		Slippage: 0.5,
	}, chain, chain, eth, usdc)
	if err != nil {
		t.Fatalf("live ParaSwap GetQuotes: %v", err)
	}
	if len(quotes) == 0 {
		t.Fatalf("live ParaSwap returned no quotes (warnings=%v)", warnings)
	}
	q := quotes[0]
	if q.Provider != "paraswap" || q.AmountOut == "" || q.AmountOutMin == "" {
		t.Fatalf("unexpected live quote: %+v", q)
	}
	t.Logf("live ParaSwap quote: in=%s ETH out=%s %s route=%d warnings=%v",
		q.AmountIn, q.AmountOut, q.ToToken.Symbol, len(q.Route), warnings)
}
