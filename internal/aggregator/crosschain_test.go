package aggregator

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/lfaoro/swap/internal/chains"
	"github.com/lfaoro/swap/internal/models"
	"github.com/lfaoro/swap/internal/tokens"
)

type fakeCrossChainProvider struct {
	name string
	fn   func(ctx context.Context, req models.QuoteRequest, fromChain, toChain chains.Chain, fromToken, toToken tokens.Token) ([]models.Quote, []string, error)
}

func (f fakeCrossChainProvider) Name() string { return f.name }

func (f fakeCrossChainProvider) GetQuotes(ctx context.Context, req models.QuoteRequest, fromChain, toChain chains.Chain, fromToken, toToken tokens.Token) ([]models.Quote, []string, error) {
	return f.fn(ctx, req, fromChain, toChain, fromToken, toToken)
}

func TestCrossChainAggregatorWithoutProviders(t *testing.T) {
	a := NewCrossChainAggregator()
	if a.HasProviders() {
		t.Fatal("empty aggregator should not have providers")
	}
	quotes, warnings, err := a.GetQuotes(context.Background(), models.QuoteRequest{}, chains.Chain{}, chains.Chain{}, tokens.Token{}, tokens.Token{})
	if err != nil || len(quotes) != 0 || len(warnings) != 0 {
		t.Fatalf("GetQuotes = (%v, %v, %v), want empty", quotes, warnings, err)
	}

	var nilAgg *CrossChainAggregator
	if nilAgg.HasProviders() {
		t.Fatal("nil aggregator should not have providers")
	}
}

func TestCrossChainAggregatorAggregatesAndToleratesFailure(t *testing.T) {
	okProvider := fakeCrossChainProvider{
		name: "ok",
		fn: func(context.Context, models.QuoteRequest, chains.Chain, chains.Chain, tokens.Token, tokens.Token) ([]models.Quote, []string, error) {
			return []models.Quote{{Provider: "ok", AmountOut: "2"}}, []string{"ok warning"}, nil
		},
	}
	failingProvider := fakeCrossChainProvider{
		name: "bad",
		fn: func(context.Context, models.QuoteRequest, chains.Chain, chains.Chain, tokens.Token, tokens.Token) ([]models.Quote, []string, error) {
			return nil, []string{"bad warning"}, errors.New("boom")
		},
	}
	a := NewCrossChainAggregator(
		NamedProvider{Name: "ok", Provider: okProvider},
		NamedProvider{Name: "bad", Provider: failingProvider},
	)
	if !a.HasProviders() {
		t.Fatal("expected providers")
	}
	if got := a.Providers(); len(got) != 2 || got[0] != "ok" || got[1] != "bad" {
		t.Fatalf("Providers() = %v", got)
	}

	quotes, warnings, err := a.GetQuotes(context.Background(), models.QuoteRequest{}, chains.Chain{}, chains.Chain{}, tokens.Token{}, tokens.Token{})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(quotes) != 1 || quotes[0].Provider != "ok" {
		t.Fatalf("quotes = %+v", quotes)
	}
	if len(warnings) != 3 {
		t.Fatalf("warnings = %v, want 3 entries", warnings)
	}
}

func TestCrossChainAggregatorAllFail(t *testing.T) {
	bad := fakeCrossChainProvider{
		name: "bad",
		fn: func(context.Context, models.QuoteRequest, chains.Chain, chains.Chain, tokens.Token, tokens.Token) ([]models.Quote, []string, error) {
			return nil, nil, errors.New("boom")
		},
	}
	a := NewCrossChainAggregator(NamedProvider{Provider: bad})
	_, warnings, err := a.GetQuotes(context.Background(), models.QuoteRequest{}, chains.Chain{}, chains.Chain{}, tokens.Token{}, tokens.Token{})
	if err == nil {
		t.Fatal("expected error when all providers fail")
	}
	if len(warnings) == 0 {
		t.Fatal("expected warnings when all providers fail")
	}
}

func TestCrossChainAggregatorIgnoresCancellation(t *testing.T) {
	canceled := fakeCrossChainProvider{
		name: "canceled",
		fn: func(context.Context, models.QuoteRequest, chains.Chain, chains.Chain, tokens.Token, tokens.Token) ([]models.Quote, []string, error) {
			return nil, nil, context.Canceled
		},
	}
	okProvider := fakeCrossChainProvider{
		name: "ok",
		fn: func(context.Context, models.QuoteRequest, chains.Chain, chains.Chain, tokens.Token, tokens.Token) ([]models.Quote, []string, error) {
			return []models.Quote{{Provider: "ok"}}, nil, nil
		},
	}
	a := NewCrossChainAggregator(
		NamedProvider{Name: "canceled", Provider: canceled},
		NamedProvider{Name: "ok", Provider: okProvider},
	)
	quotes, _, err := a.GetQuotes(context.Background(), models.QuoteRequest{}, chains.Chain{}, chains.Chain{}, tokens.Token{}, tokens.Token{})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(quotes) != 1 {
		t.Fatalf("quotes = %+v, want 1", quotes)
	}
}

type fakeStatusProvider struct {
	fakeCrossChainProvider
	statusFn func(ctx context.Context, req models.SwapStatusRequest) (models.SwapStatusResponse, error)
}

func (f fakeStatusProvider) GetStatus(ctx context.Context, req models.SwapStatusRequest) (models.SwapStatusResponse, error) {
	return f.statusFn(ctx, req)
}

func TestCrossChainAggregatorGetStatus(t *testing.T) {
	ok := fakeStatusProvider{
		fakeCrossChainProvider: fakeCrossChainProvider{name: "lifi"},
		statusFn: func(_ context.Context, req models.SwapStatusRequest) (models.SwapStatusResponse, error) {
			return models.SwapStatusResponse{Provider: "lifi", TxHash: req.TxHash, Status: models.SwapStatusPending}, nil
		},
	}
	a := NewCrossChainAggregator(NamedProvider{Name: "lifi", Provider: ok})
	resp, err := a.GetStatus(context.Background(), "lifi", models.SwapStatusRequest{TxHash: "0xabc"})
	if err != nil || resp.Status != models.SwapStatusPending || resp.TxHash != "0xabc" {
		t.Fatalf("GetStatus = (%+v, %v)", resp, err)
	}
	if _, err := a.GetStatus(context.Background(), "unknown", models.SwapStatusRequest{}); err == nil || !strings.Contains(err.Error(), "unknown cross-chain provider") {
		t.Fatalf("unknown provider error = %v", err)
	}
	noStatus := NewCrossChainAggregator(NamedProvider{Name: "quote-only", Provider: fakeCrossChainProvider{name: "quote-only"}})
	if _, err := noStatus.GetStatus(context.Background(), "quote-only", models.SwapStatusRequest{}); err == nil || !strings.Contains(err.Error(), "does not support status tracking") {
		t.Fatalf("unsupported status error = %v", err)
	}
}

func TestCrossChainAggregatorObserver(t *testing.T) {
	provider := fakeCrossChainProvider{
		name: "lifi",
		fn: func(context.Context, models.QuoteRequest, chains.Chain, chains.Chain, tokens.Token, tokens.Token) ([]models.Quote, []string, error) {
			return []models.Quote{{Provider: "lifi"}}, nil, nil
		},
	}
	a := NewCrossChainAggregator(NamedProvider{Name: "lifi", Provider: provider})
	events := make(chan string, 1)
	a.SetObserver(func(provider, operation string, _ time.Duration, err error) {
		outcome := "ok"
		if err != nil {
			outcome = "error"
		}
		events <- provider + ":" + operation + ":" + outcome
	})
	if _, _, err := a.GetQuotes(context.Background(), models.QuoteRequest{}, chains.Chain{}, chains.Chain{}, tokens.Token{}, tokens.Token{}); err != nil {
		t.Fatalf("GetQuotes: %v", err)
	}
	select {
	case got := <-events:
		if got != "lifi:quote:ok" {
			t.Fatalf("observer event = %q", got)
		}
	case <-time.After(time.Second):
		t.Fatal("timed out waiting for observer event")
	}
}
