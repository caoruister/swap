package tracking

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/lfaoro/swap/internal/models"
)

type fakeFetcher struct {
	fn      func(ctx context.Context, provider string, req models.SwapStatusRequest) (models.SwapStatusResponse, error)
	lastReq models.SwapStatusRequest
}

func (f *fakeFetcher) GetStatus(ctx context.Context, provider string, req models.SwapStatusRequest) (models.SwapStatusResponse, error) {
	f.lastReq = req
	return f.fn(ctx, provider, req)
}

func TestServiceTrackAndRefreshStatus(t *testing.T) {
	now := time.Date(2026, 2, 3, 4, 5, 6, 0, time.UTC)
	fetcher := &fakeFetcher{}
	svc := NewService(fetcher, nil)
	svc.now = func() time.Time { return now }

	rec, err := svc.Track(context.Background(), models.SwapTrackRequest{
		Provider:          "RANGO",
		TxHash:            "0xswap",
		ApprovalTxHash:    "0xapprove",
		ProviderRequestID: "req-1",
		Bridge:            "mayan",
		Sender:            "0xSender",
		Recipient:         "0xRecipient",
		FromChainID:       "eip155:42161",
		ToChainID:         "eip155:8453",
		FromToken:         models.TokenRef{ChainID: "eip155:42161", Address: "0xusdc", Symbol: "USDC", Decimals: 6},
		ToToken:           models.TokenRef{ChainID: "eip155:8453", Address: "native", Symbol: "ETH", Decimals: 18},
		AmountIn:          "20",
		AmountOut:         "0.0135",
		AmountOutMin:      "0.0134",
	})
	if err != nil {
		t.Fatalf("Track: %v", err)
	}
	if rec.ID == "" || rec.Provider != "rango" || rec.Status != models.SwapStatusPending {
		t.Fatalf("record = %+v", rec)
	}
	if rec.FromToken == nil || rec.FromToken.Symbol != "USDC" || rec.Sender != "0xSender" {
		t.Fatalf("metadata = %+v", rec)
	}

	fetcher.fn = func(_ context.Context, provider string, req models.SwapStatusRequest) (models.SwapStatusResponse, error) {
		if provider != "rango" || req.ProviderRequestID != "req-1" || req.TxHash != "0xswap" {
			t.Fatalf("fetcher got provider=%q req=%+v", provider, req)
		}
		return models.SwapStatusResponse{
			Provider:  "rango",
			Status:    models.SwapStatusDone,
			Tool:      "rango",
			Output:    &models.OutputStatus{Amount: "0.0135", TokenSymbol: "ETH"},
			UpdatedAt: now.Add(time.Minute),
		}, nil
	}
	updated, err := svc.Status(context.Background(), models.SwapStatusRequest{ID: rec.ID})
	if err != nil {
		t.Fatalf("Status: %v", err)
	}
	if updated.Status != models.SwapStatusDone || updated.Output == nil || updated.Output.Amount != "0.0135" {
		t.Fatalf("updated = %+v", updated)
	}
	if updated.Sender != "0xSender" || updated.FromToken == nil || updated.AmountIn != "20" || updated.ApprovalTxHash != "0xapprove" {
		t.Fatalf("metadata lost: %+v", updated)
	}
	if !updated.UpdatedAt.Equal(now.Add(time.Minute)) {
		t.Fatalf("UpdatedAt = %v", updated.UpdatedAt)
	}

	history := svc.History("0xsender", 10)
	if len(history) != 1 || history[0].ID != rec.ID || history[0].Status != models.SwapStatusDone {
		t.Fatalf("history = %+v", history)
	}
}

func TestServiceStatelessStatusAndErrors(t *testing.T) {
	fetcher := &fakeFetcher{}
	svc := NewService(fetcher, nil)

	t.Run("stateless status", func(t *testing.T) {
		fetcher.fn = func(_ context.Context, provider string, req models.SwapStatusRequest) (models.SwapStatusResponse, error) {
			if provider != "lifi" || req.TxHash != "0xabc" || req.FromChainID != "eip155:1" {
				t.Fatalf("unexpected status request: %q %+v", provider, req)
			}
			return models.SwapStatusResponse{Provider: "lifi", Status: "success"}, nil
		}
		rec, err := svc.Status(context.Background(), models.SwapStatusRequest{
			Provider:    "LIFI",
			TxHash:      "0xabc",
			FromChainID: "eip155:1",
		})
		if err != nil {
			t.Fatalf("Status: %v", err)
		}
		if rec.Status != models.SwapStatusDone || rec.Provider != "lifi" || rec.TxHash != "0xabc" {
			t.Fatalf("rec = %+v", rec)
		}
		if rec.ID != "" {
			t.Fatalf("stateless id = %q", rec.ID)
		}
	})

	t.Run("missing id", func(t *testing.T) {
		_, err := svc.Status(context.Background(), models.SwapStatusRequest{ID: "swp-missing"})
		if !errors.Is(err, ErrRecordNotFound) {
			t.Fatalf("error = %v want ErrRecordNotFound", err)
		}
	})

	t.Run("provider error", func(t *testing.T) {
		fetcher.fn = func(context.Context, string, models.SwapStatusRequest) (models.SwapStatusResponse, error) {
			return models.SwapStatusResponse{}, errors.New("upstream down")
		}
		_, err := svc.Status(context.Background(), models.SwapStatusRequest{Provider: "lifi", TxHash: "0xabc"})
		if err == nil || err.Error() != "upstream down" {
			t.Fatalf("error = %v", err)
		}
	})

	t.Run("status normalization", func(t *testing.T) {
		cases := map[string]string{
			"running":   models.SwapStatusPending,
			"success":   models.SwapStatusDone,
			"failed":    models.SwapStatusFailed,
			"NOT_FOUND": models.SwapStatusNotFound,
			"weird":     models.SwapStatusUnknown,
		}
		for input, want := range cases {
			if got := NormalizeStatus(input); got != want {
				t.Errorf("NormalizeStatus(%q) = %q want %q", input, got, want)
			}
		}
	})
}

func TestServiceTrackIsIdempotentForSameSenderAndTxHash(t *testing.T) {
	svc := NewService(&fakeFetcher{}, nil)
	req := models.SwapTrackRequest{
		Provider:    "LIFI",
		TxHash:      "0xduplicate",
		Sender:      "0xAbC",
		Recipient:   "0xRecipient",
		FromChainID: "eip155:1",
		ToChainID:   "eip155:42161",
	}

	first, err := svc.Track(context.Background(), req)
	if err != nil {
		t.Fatalf("first Track: %v", err)
	}
	req.Sender = "0xabc"
	req.Provider = "lifi"
	second, err := svc.Track(context.Background(), req)
	if err != nil {
		t.Fatalf("second Track: %v", err)
	}
	if second.ID != first.ID {
		t.Fatalf("second ID = %q want %q", second.ID, first.ID)
	}
	if svc.Count() != 1 {
		t.Fatalf("record count = %d want 1", svc.Count())
	}

	req.TxHash = "0xother"
	third, err := svc.Track(context.Background(), req)
	if err != nil {
		t.Fatalf("third Track: %v", err)
	}
	if third.ID == first.ID {
		t.Fatalf("third ID unexpectedly reused %q", third.ID)
	}
	if svc.Count() != 2 {
		t.Fatalf("record count = %d want 2", svc.Count())
	}
}
