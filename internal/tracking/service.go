package tracking

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/lfaoro/swap/internal/models"
)

// ErrRecordNotFound is returned when a tracking id does not exist.
var ErrRecordNotFound = errors.New("swap record not found")

// StatusFetcher fetches normalized status for a provider.
type StatusFetcher interface {
	GetStatus(ctx context.Context, providerName string, req models.SwapStatusRequest) (models.SwapStatusResponse, error)
}

// Service records broadcast swaps and refreshes their status.
type Service struct {
	fetcher StatusFetcher
	store   *Store
	now     func() time.Time
}

// NewService creates a tracking service backed by store.
func NewService(fetcher StatusFetcher, store *Store) *Service {
	if store == nil {
		store, _ = NewStore("")
	}
	return &Service{
		fetcher: fetcher,
		store:   store,
		now:     func() time.Time { return time.Now().UTC() },
	}
}

// Track stores a newly broadcast swap as pending. Repeated registrations for
// the same sender, provider and transaction hash return the existing record.
func (s *Service) Track(_ context.Context, req models.SwapTrackRequest) (models.SwapRecord, error) {
	provider := strings.ToLower(strings.TrimSpace(req.Provider))
	sender := strings.TrimSpace(req.Sender)
	txHash := strings.TrimSpace(req.TxHash)
	if existing, ok := s.store.FindBySenderTxHash(sender, txHash); ok {
		if provider == "" || existing.Provider == "" || strings.EqualFold(existing.Provider, provider) {
			return existing, nil
		}
	}

	now := s.now().UTC()
	id, err := newRecordID()
	if err != nil {
		return models.SwapRecord{}, err
	}
	rec := models.SwapRecord{
		SwapStatusResponse: models.SwapStatusResponse{
			ID:                id,
			Provider:          provider,
			TxHash:            txHash,
			ProviderRequestID: strings.TrimSpace(req.ProviderRequestID),
			Bridge:            strings.TrimSpace(req.Bridge),
			FromChainID:       strings.TrimSpace(req.FromChainID),
			ToChainID:         strings.TrimSpace(req.ToChainID),
			Status:            models.SwapStatusPending,
			UpdatedAt:         now,
		},
		ApprovalTxHash: strings.TrimSpace(req.ApprovalTxHash),
		Sender:         strings.TrimSpace(req.Sender),
		Recipient:      strings.TrimSpace(req.Recipient),
		FromToken:      tokenRefPtr(req.FromToken),
		ToToken:        tokenRefPtr(req.ToToken),
		AmountIn:       strings.TrimSpace(req.AmountIn),
		AmountOut:      strings.TrimSpace(req.AmountOut),
		AmountOutMin:   strings.TrimSpace(req.AmountOutMin),
		CreatedAt:      now,
	}
	if err := s.store.Upsert(rec); err != nil {
		return models.SwapRecord{}, err
	}
	return rec, nil
}

// AnnotateFee stores platform fee metadata on a tracked swap record. Empty
// values never overwrite existing fields so repeated calls are safe.
func (s *Service) AnnotateFee(id, amountInUSD, feeUSD string) (models.SwapRecord, error) {
	id = strings.TrimSpace(id)
	amountInUSD = strings.TrimSpace(amountInUSD)
	feeUSD = strings.TrimSpace(feeUSD)
	if id == "" || (amountInUSD == "" && feeUSD == "") {
		return models.SwapRecord{}, ErrRecordNotFound
	}
	rec, ok := s.store.Get(id)
	if !ok {
		return models.SwapRecord{}, ErrRecordNotFound
	}
	if rec.AmountInUSD == "" {
		rec.AmountInUSD = amountInUSD
	}
	if rec.PlatformFeeUSD == "" {
		rec.PlatformFeeUSD = feeUSD
	}
	if err := s.store.Upsert(rec); err != nil {
		return models.SwapRecord{}, err
	}
	return rec, nil
}

// Status fetches the latest provider status. When req.ID is set the stored
// record is refreshed and returned; otherwise a stateless record is returned.
func (s *Service) Status(ctx context.Context, req models.SwapStatusRequest) (models.SwapRecord, error) {
	if s.fetcher == nil {
		return models.SwapRecord{}, fmt.Errorf("tracking fetcher is not configured")
	}
	var rec models.SwapRecord
	id := strings.TrimSpace(req.ID)
	if id != "" {
		loaded, ok := s.store.Get(id)
		if !ok {
			return models.SwapRecord{}, ErrRecordNotFound
		}
		rec = loaded
	} else {
		rec = models.SwapRecord{
			SwapStatusResponse: models.SwapStatusResponse{
				Provider:          strings.ToLower(strings.TrimSpace(req.Provider)),
				TxHash:            strings.TrimSpace(req.TxHash),
				ProviderRequestID: strings.TrimSpace(req.ProviderRequestID),
				Bridge:            strings.TrimSpace(req.Bridge),
				FromChainID:       strings.TrimSpace(req.FromChainID),
				ToChainID:         strings.TrimSpace(req.ToChainID),
			},
		}
	}

	// Fill missing lookup fields from the status request.
	if rec.Provider == "" {
		rec.Provider = strings.ToLower(strings.TrimSpace(req.Provider))
	}
	if rec.TxHash == "" {
		rec.TxHash = strings.TrimSpace(req.TxHash)
	}
	if rec.ProviderRequestID == "" {
		rec.ProviderRequestID = strings.TrimSpace(req.ProviderRequestID)
	}
	if rec.Bridge == "" {
		rec.Bridge = strings.TrimSpace(req.Bridge)
	}
	if rec.FromChainID == "" {
		rec.FromChainID = strings.TrimSpace(req.FromChainID)
	}
	if rec.ToChainID == "" {
		rec.ToChainID = strings.TrimSpace(req.ToChainID)
	}

	statusReq := models.SwapStatusRequest{
		Provider:          rec.Provider,
		TxHash:            rec.TxHash,
		ProviderRequestID: rec.ProviderRequestID,
		Bridge:            rec.Bridge,
		FromChainID:       rec.FromChainID,
		ToChainID:         rec.ToChainID,
	}
	status, err := s.fetcher.GetStatus(ctx, rec.Provider, statusReq)
	if err != nil {
		return models.SwapRecord{}, err
	}
	s.applyStatus(&rec, status)
	if rec.ID != "" {
		if err := s.store.Upsert(rec); err != nil {
			return models.SwapRecord{}, err
		}
	}
	return rec, nil
}

// History returns recent records for a sender address.
func (s *Service) History(address string, limit int) []models.SwapRecord {
	return s.store.ListBySender(address, limit)
}

// All returns every stored swap record, newest first.
func (s *Service) All() []models.SwapRecord {
	if s == nil || s.store == nil {
		return []models.SwapRecord{}
	}
	return s.store.All()
}

// Count returns the number of stored records.
func (s *Service) Count() int {
	if s == nil || s.store == nil {
		return 0
	}
	return s.store.Len()
}

func (s *Service) applyStatus(rec *models.SwapRecord, status models.SwapStatusResponse) {
	if p := strings.TrimSpace(status.Provider); p != "" {
		rec.Provider = strings.ToLower(p)
	}
	if v := strings.TrimSpace(status.TxHash); v != "" {
		rec.TxHash = v
	}
	if v := strings.TrimSpace(status.ProviderRequestID); v != "" {
		rec.ProviderRequestID = v
	}
	if v := strings.TrimSpace(status.Bridge); v != "" {
		rec.Bridge = v
	}
	if v := strings.TrimSpace(status.FromChainID); v != "" {
		rec.FromChainID = v
	}
	if v := strings.TrimSpace(status.ToChainID); v != "" {
		rec.ToChainID = v
	}
	rec.Status = NormalizeStatus(status.Status)
	rec.Substatus = strings.TrimSpace(status.Substatus)
	rec.SubstatusMessage = strings.TrimSpace(status.SubstatusMessage)
	rec.Error = strings.TrimSpace(status.Error)
	rec.Tool = strings.TrimSpace(status.Tool)
	rec.Sending = status.Sending
	rec.Receiving = status.Receiving
	rec.ExplorerURLs = status.ExplorerURLs
	rec.DiagnosisURL = strings.TrimSpace(status.DiagnosisURL)
	rec.Output = status.Output
	rec.Raw = append(json.RawMessage(nil), status.Raw...)
	rec.UpdatedAt = status.UpdatedAt
	if rec.UpdatedAt.IsZero() {
		rec.UpdatedAt = s.now().UTC()
	}
}

// NormalizeStatus maps provider status strings to the unified lifecycle.
func NormalizeStatus(raw string) string {
	switch strings.ToLower(strings.TrimSpace(raw)) {
	case models.SwapStatusNotFound, "not found":
		return models.SwapStatusNotFound
	case models.SwapStatusPending, "running":
		return models.SwapStatusPending
	case models.SwapStatusDone, "success", "completed":
		return models.SwapStatusDone
	case models.SwapStatusFailed, "failure", "error":
		return models.SwapStatusFailed
	default:
		return models.SwapStatusUnknown
	}
}

func tokenRefPtr(ref models.TokenRef) *models.TokenRef {
	if strings.TrimSpace(ref.ChainID) == "" &&
		strings.TrimSpace(ref.Address) == "" &&
		strings.TrimSpace(ref.Symbol) == "" {
		return nil
	}
	copy := ref
	return &copy
}

func newRecordID() (string, error) {
	buf := make([]byte, 10)
	if _, err := rand.Read(buf); err != nil {
		return "", fmt.Errorf("generate tracking id: %w", err)
	}
	return "swp-" + hex.EncodeToString(buf), nil
}
