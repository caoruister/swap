package relay

import (
	"context"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/lfaoro/swap/internal/models"
)

// TestLiveQuote performs a real Relay request when SWAP_LIVE_SMOKE=1 and
// SWAP_RELAY_API_KEY is configured.
func TestLiveQuote(t *testing.T) {
	if os.Getenv("SWAP_LIVE_SMOKE") != "1" {
		t.Skip("set SWAP_LIVE_SMOKE=1 to run live Relay smoke test")
	}
	if strings.TrimSpace(os.Getenv("SWAP_RELAY_API_KEY")) == "" {
		t.Skip("SWAP_RELAY_API_KEY not set")
	}
	fromChain, toChain, fromToken, toToken := testChainsAndTokens(t)
	provider := New(ConfigFromEnv())
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	quotes, warnings, err := provider.GetQuotes(ctx, models.QuoteRequest{
		Amount:    "1",
		Slippage:  0.5,
		Sender:    testSender,
		Recipient: testRecipient,
	}, fromChain, toChain, fromToken, toToken)
	if err != nil {
		t.Fatalf("live Relay GetQuotes: %v", err)
	}
	if len(quotes) == 0 {
		t.Fatalf("live Relay returned no quotes (warnings=%v)", warnings)
	}
	q := quotes[0]
	if q.Provider != "relay" || q.AmountOut == "" || q.AmountOutMin == "" {
		t.Fatalf("unexpected live quote: %+v", q)
	}
	t.Logf("live Relay quote: out=%s %s eta=%ds executable=%v warnings=%v",
		q.AmountOut, q.ToToken.Symbol, q.ETA, q.Executable, warnings)
}
