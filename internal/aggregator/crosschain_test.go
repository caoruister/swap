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

func TestCrossChainAggregatorReportsNoRoute(t *testing.T) {
	unsupported := fakeCrossChainProvider{
		name: "lifi",
		fn: func(context.Context, models.QuoteRequest, chains.Chain, chains.Chain, tokens.Token, tokens.Token) ([]models.Quote, []string, error) {
			return nil, nil, models.NoRoute(errors.New("lifi: chain TON (ton:-239) is not supported"))
		},
	}
	silent := fakeCrossChainProvider{
		name: "bungee",
		fn: func(context.Context, models.QuoteRequest, chains.Chain, chains.Chain, tokens.Token, tokens.Token) ([]models.Quote, []string, error) {
			return nil, nil, nil
		},
	}
	a := NewCrossChainAggregator(
		NamedProvider{Name: "lifi", Provider: unsupported},
		NamedProvider{Name: "bungee", Provider: silent},
	)
	quotes, warnings, err := a.GetQuotes(context.Background(), models.QuoteRequest{}, chains.Chain{}, chains.Chain{}, tokens.Token{}, tokens.Token{})
	if len(quotes) != 0 {
		t.Fatalf("quotes = %+v, want none", quotes)
	}
	if !errors.Is(err, models.ErrNoRoute) {
		t.Fatalf("err = %v, want models.ErrNoRoute", err)
	}
	if strings.Contains(err.Error(), "all cross-chain providers failed") {
		t.Fatalf("routing gap should not be reported as provider failure: %v", err)
	}
	joined := strings.Join(warnings, " ")
	if !strings.Contains(joined, "lifi unavailable") || !strings.Contains(joined, "chain TON") {
		t.Fatalf("warnings = %v, want provider routing detail", warnings)
	}
}

func TestCrossChainAggregatorKeepsProviderFailureWhenNoRouteExists(t *testing.T) {
	unsupported := fakeCrossChainProvider{
		name: "lifi",
		fn: func(context.Context, models.QuoteRequest, chains.Chain, chains.Chain, tokens.Token, tokens.Token) ([]models.Quote, []string, error) {
			return nil, nil, models.NoRoute(errors.New("lifi: no route found"))
		},
	}
	failing := fakeCrossChainProvider{
		name: "bungee",
		fn: func(context.Context, models.QuoteRequest, chains.Chain, chains.Chain, tokens.Token, tokens.Token) ([]models.Quote, []string, error) {
			return nil, nil, errors.New("bungee: quote status 500")
		},
	}
	a := NewCrossChainAggregator(
		NamedProvider{Name: "lifi", Provider: unsupported},
		NamedProvider{Name: "bungee", Provider: failing},
	)
	_, _, err := a.GetQuotes(context.Background(), models.QuoteRequest{}, chains.Chain{}, chains.Chain{}, tokens.Token{}, tokens.Token{})
	if err == nil {
		t.Fatal("expected error when a provider fails")
	}
	if errors.Is(err, models.ErrNoRoute) {
		t.Fatalf("err = %v, want provider failure rather than ErrNoRoute", err)
	}
	if !strings.Contains(err.Error(), "all cross-chain providers failed") {
		t.Fatalf("err = %v, want aggregated failure", err)
	}
}

func TestCrossChainAggregatorRecordsNoRouteAsSuccessfulCall(t *testing.T) {
	unsupported := fakeCrossChainProvider{
		name: "lifi",
		fn: func(context.Context, models.QuoteRequest, chains.Chain, chains.Chain, tokens.Token, tokens.Token) ([]models.Quote, []string, error) {
			return nil, nil, models.NoRoute(errors.New("lifi: chain TON (ton:-239) is not supported"))
		},
	}
	a := NewCrossChainAggregator(NamedProvider{Name: "LiFi", Provider: unsupported})
	var gotProvider, gotOperation string
	var gotErr error = errors.New("unset")
	a.SetObserver(func(provider, operation string, _ time.Duration, err error) {
		gotProvider = provider
		gotOperation = operation
		gotErr = err
	})
	if _, _, err := a.GetQuotes(context.Background(), models.QuoteRequest{}, chains.Chain{}, chains.Chain{}, tokens.Token{}, tokens.Token{}); !errors.Is(err, models.ErrNoRoute) {
		t.Fatalf("err = %v, want ErrNoRoute", err)
	}
	if gotProvider != "lifi" || gotOperation != "quote" {
		t.Fatalf("observer got %q/%q, want lifi/quote", gotProvider, gotOperation)
	}
	if gotErr != nil {
		t.Fatalf("observer err = %v, want nil for no-route responses", gotErr)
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

type fakeSameChainOnlyProvider struct {
	fakeCrossChainProvider
}

func (f fakeSameChainOnlyProvider) QuotesSameChain() bool { return true }
func (f fakeSameChainOnlyProvider) SameChainOnly() bool   { return true }

func TestCrossChainAggregatorSkipsSameChainOnlyProviderForCrossChain(t *testing.T) {
	sameOnlyCalls := 0
	sameOnly := fakeSameChainOnlyProvider{fakeCrossChainProvider{
		name: "okx",
		fn: func(context.Context, models.QuoteRequest, chains.Chain, chains.Chain, tokens.Token, tokens.Token) ([]models.Quote, []string, error) {
			sameOnlyCalls++
			return []models.Quote{{Provider: "okx", AmountOut: "2"}}, nil, nil
		},
	}}
	lifi := fakeCrossChainProvider{
		name: "lifi",
		fn: func(context.Context, models.QuoteRequest, chains.Chain, chains.Chain, tokens.Token, tokens.Token) ([]models.Quote, []string, error) {
			return []models.Quote{{Provider: "lifi", AmountOut: "1"}}, nil, nil
		},
	}
	a := NewCrossChainAggregator(
		NamedProvider{Name: "lifi", Provider: lifi},
		NamedProvider{Name: "okx", Provider: sameOnly},
	)

	if got := a.CrossChainProviders(); len(got) != 1 || got[0] != "lifi" {
		t.Fatalf("CrossChainProviders() = %v", got)
	}
	if got := a.SameChainOnlyProviders(); len(got) != 1 || got[0] != "okx" {
		t.Fatalf("SameChainOnlyProviders() = %v", got)
	}
	if got := a.SameChainProviders(); len(got) != 1 || got[0] != "okx" {
		t.Fatalf("SameChainProviders() = %v", got)
	}
	if !a.HasProvider("okx") || a.HasProvider("missing") {
		t.Fatal("HasProvider mismatch")
	}

	quotes, _, err := a.GetQuotes(context.Background(), models.QuoteRequest{}, chains.Chain{}, chains.Chain{}, tokens.Token{}, tokens.Token{})
	if err != nil || len(quotes) != 1 || quotes[0].Provider != "lifi" {
		t.Fatalf("cross-chain GetQuotes = (%+v, %v)", quotes, err)
	}
	if sameOnlyCalls != 0 {
		t.Fatalf("same-chain-only provider called %d times for cross-chain request", sameOnlyCalls)
	}

	quotes, _, err = a.GetSameChainQuotes(context.Background(), models.QuoteRequest{}, chains.Chain{}, tokens.Token{}, tokens.Token{})
	if err != nil || len(quotes) != 1 || quotes[0].Provider != "okx" {
		t.Fatalf("GetSameChainQuotes = (%+v, %v)", quotes, err)
	}
	if sameOnlyCalls != 1 {
		t.Fatalf("same-chain-only provider calls = %d, want 1", sameOnlyCalls)
	}
}
