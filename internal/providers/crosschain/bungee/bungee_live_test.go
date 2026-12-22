package bungee

import (
	"context"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/lfaoro/swap/internal/models"
)

// TestLiveQuote performs a real Socket/Bungee request when SWAP_LIVE_SMOKE=1.
func TestLiveQuote(t *testing.T) {
	if os.Getenv("SWAP_LIVE_SMOKE") != "1" {
		t.Skip("set SWAP_LIVE_SMOKE=1 to run live Bungee smoke test")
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
		if strings.Contains(err.Error(), "rate limited") {
			t.Skipf("Socket public endpoint rate limited: %v", err)
		}
		t.Fatalf("live Bungee GetQuotes: %v", err)
	}
	if len(quotes) == 0 {
		t.Fatalf("live Bungee returned no quotes (warnings=%v)", warnings)
	}
	q := quotes[0]
	if q.Provider != "bungee" || q.AmountOut == "" || q.AmountOutMin == "" {
		t.Fatalf("unexpected live quote: %+v", q)
	}
	t.Logf("live Bungee quote: out=%s %s eta=%ds fees=%+v route=%s warnings=%v",
		q.AmountOut, q.ToToken.Symbol, q.ETA, q.Fees, q.Route[0].Provider, warnings)
}
