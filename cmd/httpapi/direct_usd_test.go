package main

import (
	"testing"
	"time"

	"github.com/lfaoro/swap/internal/directswap"
	"github.com/lfaoro/swap/internal/models"
	"github.com/lfaoro/swap/internal/quotehistory"
)

func recordUSDSnapshot(t *testing.T, store *quotehistory.Store, at time.Time, amountOut, amountOutUSD string) {
	t.Helper()
	snapshot := quotehistory.Snapshot{
		RecordedAt:  at,
		Source:      quotehistory.SourceWallet,
		FromChainID: "eip155:1",
		ToChainID:   "eip155:1",
		FromToken:   models.TokenRef{Symbol: "ETH", Decimals: 18},
		ToToken:     models.TokenRef{Symbol: "USDC", Decimals: 6},
		AmountIn:    "1",
		Quotes: []quotehistory.Observation{{
			Provider:     "okx",
			Executable:   true,
			AmountOut:    amountOut,
			AmountOutUSD: amountOutUSD,
		}},
	}
	if err := store.Record(snapshot); err != nil {
		t.Fatalf("record snapshot: %v", err)
	}
}

func TestEstimateAmountOutUSDUsesRecordedPairPrice(t *testing.T) {
	store := withQuoteHistoryStore(t)

	if got := estimateAmountOutUSD("eip155:1", "eip155:1", "ETH", "USDC", "100"); got != "" {
		t.Fatalf("estimate without recorded prices = %q, want empty", got)
	}

	recordUSDSnapshot(t, store, time.Now().UTC().Add(-2*time.Minute), "2000", "1990")
	// Older snapshot must not win over the most recent one.
	recordUSDSnapshot(t, store, time.Now().UTC().Add(-10*time.Minute), "1000", "1000")
	recordUSDSnapshot(t, store, time.Now().UTC().Add(-time.Minute), "2000", "1990")

	if got := estimateAmountOutUSD("eip155:1", "eip155:1", "ETH", "USDC", "1000"); got != "995.00" {
		t.Fatalf("estimate = %q, want 995.00", got)
	}
	if got := estimateAmountOutUSD("eip155:1", "eip155:1", "ETH", "USDC", ""); got != "" {
		t.Fatalf("empty amount estimate = %q, want empty", got)
	}
	if got := estimateAmountOutUSD("eip155:1", "eip155:1", "ETH", "DAI", "1000"); got != "" {
		t.Fatalf("unknown pair estimate = %q, want empty", got)
	}
}

func TestEstimateAmountOutUSDFallsBackToOutputTokenPrice(t *testing.T) {
	store := withQuoteHistoryStore(t)
	now := time.Now().UTC()

	// Only a different pair carrying the same output token has a recorded price.
	snapshot := quotehistory.Snapshot{
		RecordedAt:  now.Add(-time.Minute),
		Source:      quotehistory.SourceWallet,
		FromChainID: "eip155:1",
		ToChainID:   "solana:5eykt4UsFv8P8NJdTREpY1vzqKqZKvdp",
		FromToken:   models.TokenRef{Symbol: "SOL", Decimals: 9},
		ToToken:     models.TokenRef{Symbol: "USDC", Decimals: 6},
		AmountIn:    "10",
		Quotes:      []quotehistory.Observation{{Provider: "lifi", Executable: true, AmountOut: "2000", AmountOutUSD: "2000"}},
	}
	if err := store.Record(snapshot); err != nil {
		t.Fatalf("record snapshot: %v", err)
	}

	// USDC on Solana only ever traded against SOL in the history above: the
	// direct USDC(ETH) -> USDC(Solana) order still gets a dollar value.
	if got := estimateAmountOutUSD("eip155:1", "solana:5eykt4UsFv8P8NJdTREpY1vzqKqZKvdp", "USDC", "USDC", "1000"); got != "1000.00" {
		t.Fatalf("estimate via output token price = %q, want 1000.00", got)
	}
}

func TestRevenueValuatesDirectOrdersWithoutProviderUSD(t *testing.T) {
	orders := withDirectOrderStore(t)
	quotes := withQuoteHistoryStore(t)
	now := time.Now().UTC()

	recordUSDSnapshot(t, quotes, now.Add(-time.Minute), "2000", "1990")
	withTrackingRecords(t)

	if _, err := orders.Create(directswap.Order{
		ID:          "dso-estimated",
		Provider:    "changenow",
		Status:      directswap.StatusCompleted,
		FromChainID: "eip155:1",
		ToChainID:   "eip155:1",
		FromToken:   models.TokenRef{Symbol: "ETH"},
		ToToken:     models.TokenRef{Symbol: "USDC"},
		AmountIn:    "0.5",
		AmountOut:   "1000",
		CreatedAt:   now.Add(-time.Hour),
	}); err != nil {
		t.Fatalf("create order: %v", err)
	}

	resp := buildRevenueResponse(now, "24h", now.Add(-24*time.Hour))
	if len(resp.Direct) != 1 || resp.Direct[0].CompletedVolumeUSD != "995.00" {
		t.Fatalf("direct rows = %+v", resp.Direct)
	}
	if resp.Totals.DirectCompletedVolumeUSD != "995.00" {
		t.Fatalf("direct total = %q, want 995.00", resp.Totals.DirectCompletedVolumeUSD)
	}
}
