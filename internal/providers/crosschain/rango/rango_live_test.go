package rango

import (
	"context"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/lfaoro/swap/internal/models"
)

// TestLiveQuote performs a real Rango request when SWAP_LIVE_SMOKE=1 and
// SWAP_RANGO_API_KEY is configured.
func TestLiveQuote(t *testing.T) {
	if os.Getenv("SWAP_LIVE_SMOKE") != "1" {
		t.Skip("set SWAP_LIVE_SMOKE=1 to run live Rango smoke test")
	}
	key := strings.TrimSpace(os.Getenv("SWAP_RANGO_API_KEY"))
	if key == "" {
		t.Skip("SWAP_RANGO_API_KEY not set")
	}
	fromChain, toChain, fromToken, toToken := testChainsAndTokens(t)
	p := New(Config{APIKey: key})
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	quotes, warnings, err := p.GetQuotes(ctx, models.QuoteRequest{Amount: "0.1", Slippage: 0.5}, fromChain, toChain, fromToken, toToken)
	if err != nil {
		t.Fatalf("live Rango GetQuotes: %v", err)
	}
	if len(quotes) == 0 {
		t.Fatalf("live Rango returned no quotes (warnings=%v)", warnings)
	}
	q := quotes[0]
	if q.Provider != "rango" || q.AmountOut == "" || len(q.Route) == 0 {
		t.Fatalf("unexpected live Rango quote: %+v", q)
	}
	t.Logf("live Rango quote: out=%s %s eta=%ds route=%s warnings=%v", q.AmountOut, q.ToToken.Symbol, q.ETA, q.Route[0].Provider, warnings)
}
