package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net/http"
	"os"
	"strconv"
	"strings"

	"github.com/lfaoro/swap/internal/chains"
	"github.com/lfaoro/swap/internal/models"
	"github.com/lfaoro/swap/internal/tracking"
)

var trackingService *tracking.Service

func newTrackingServiceFromEnv() *tracking.Service {
	path := strings.TrimSpace(os.Getenv("SWAP_TRACKING_FILE"))
	store, err := tracking.NewStore(path)
	if err != nil {
		log.Printf("tracking store %q unavailable (%v); using in-memory store", path, err)
		store, _ = tracking.NewStore("")
		path = ""
	}
	if path != "" {
		log.Printf("tracking store: %s", path)
	} else {
		log.Printf("tracking store: in-memory")
	}
	return tracking.NewService(newCombinedStatusFetcher(), store)
}

func trackingProviderConfigured(name string) bool {
	if strings.EqualFold(strings.TrimSpace(name), "jupiter") {
		return jupiterProvider != nil
	}
	if crossChainAggregator == nil {
		return false
	}
	for _, provider := range crossChainAggregator.Providers() {
		if strings.EqualFold(provider, name) {
			return true
		}
	}
	return false
}

func requiresProviderRequestID(provider string) bool {
	switch strings.ToLower(strings.TrimSpace(provider)) {
	case "rango", "bungee", "relay":
		return true
	default:
		return false
	}
}

func swapTrackHandler(w http.ResponseWriter, r *http.Request) {
	reqID := newRequestID()
	w.Header().Set("X-Request-Id", reqID)
	ctx := withRequestID(r.Context(), reqID)

	if r.Method != http.MethodPost {
		writeJSONError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}
	r.Body = http.MaxBytesReader(w, r.Body, 64<<10)
	var req models.SwapTrackRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSONError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	provider := strings.ToLower(strings.TrimSpace(req.Provider))
	if provider == "" {
		writeJSONError(w, http.StatusBadRequest, "provider is required")
		return
	}
	if !trackingProviderConfigured(provider) {
		writeJSONError(w, http.StatusBadRequest, fmt.Sprintf("provider %q is not configured", provider))
		return
	}
	req.Provider = provider

	req.TxHash = strings.TrimSpace(req.TxHash)
	if req.TxHash == "" {
		writeJSONError(w, http.StatusBadRequest, "tx_hash is required")
		return
	}

	fromChain, ok := chains.Resolve(req.FromChainID)
	if !ok {
		writeJSONError(w, http.StatusBadRequest, "missing or unsupported from_chain_id")
		return
	}
	toChain, ok := chains.Resolve(req.ToChainID)
	if !ok {
		writeJSONError(w, http.StatusBadRequest, "missing or unsupported to_chain_id")
		return
	}
	req.FromChainID = fromChain.ID
	req.ToChainID = toChain.ID

	req.Sender = strings.TrimSpace(req.Sender)
	if req.Sender == "" {
		writeJSONError(w, http.StatusBadRequest, "sender is required for swap history")
		return
	}
	if !validAddressForFamily(fromChain.Family, req.Sender) {
		writeJSONError(w, http.StatusBadRequest, fmt.Sprintf("sender must be a valid %s address", fromChain.Family))
		return
	}
	req.Recipient = strings.TrimSpace(req.Recipient)
	if req.Recipient != "" && !validAddressForFamily(toChain.Family, req.Recipient) {
		writeJSONError(w, http.StatusBadRequest, fmt.Sprintf("recipient must be a valid %s address", toChain.Family))
		return
	}
	if requiresProviderRequestID(provider) && strings.TrimSpace(req.ProviderRequestID) == "" {
		writeJSONError(w, http.StatusBadRequest, fmt.Sprintf("provider_request_id is required for %s status tracking", provider))
		return
	}
	if trackingService == nil {
		writeJSONError(w, http.StatusInternalServerError, "tracking service is not configured")
		return
	}

	rec, err := trackingService.Track(ctx, req)
	if err != nil {
		writeJSONError(w, http.StatusInternalServerError, fmt.Sprintf("failed to track swap: %v", err))
		return
	}
	if rec.PlatformFeeUSD == "" && rec.AmountInUSD == "" {
		if snapshot, ok := lookupBuiltSwapFee(
			provider,
			req.Sender,
			req.FromChainID,
			req.ToChainID,
			req.FromToken.Symbol,
			req.ToToken.Symbol,
			req.AmountIn,
		); ok {
			if annotated, annotateErr := trackingService.AnnotateFee(rec.ID, snapshot.AmountInUSD, snapshot.FeeUSD); annotateErr == nil {
				rec = annotated
			} else {
				log.Printf("swap track fee annotation failed: %v", annotateErr)
			}
		}
	}
	writeJSON(w, http.StatusCreated, rec)
}

func swapStatusHandler(w http.ResponseWriter, r *http.Request) {
	reqID := newRequestID()
	w.Header().Set("X-Request-Id", reqID)
	ctx := withRequestID(r.Context(), reqID)

	if r.Method != http.MethodGet {
		writeJSONError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}
	q := r.URL.Query()
	req := models.SwapStatusRequest{
		ID:                strings.TrimSpace(q.Get("id")),
		Provider:          strings.ToLower(strings.TrimSpace(q.Get("provider"))),
		TxHash:            strings.TrimSpace(q.Get("tx_hash")),
		ProviderRequestID: strings.TrimSpace(q.Get("provider_request_id")),
		Bridge:            strings.TrimSpace(q.Get("bridge")),
		FromChainID:       strings.TrimSpace(q.Get("from_chain_id")),
		ToChainID:         strings.TrimSpace(q.Get("to_chain_id")),
	}
	if c, ok := chains.Resolve(req.FromChainID); ok {
		req.FromChainID = c.ID
	}
	if c, ok := chains.Resolve(req.ToChainID); ok {
		req.ToChainID = c.ID
	}

	if req.ID == "" {
		if req.Provider == "" {
			writeJSONError(w, http.StatusBadRequest, "id or provider is required")
			return
		}
		if !trackingProviderConfigured(req.Provider) {
			writeJSONError(w, http.StatusBadRequest, fmt.Sprintf("provider %q is not configured", req.Provider))
			return
		}
		if req.TxHash == "" {
			writeJSONError(w, http.StatusBadRequest, "tx_hash is required")
			return
		}
		if requiresProviderRequestID(req.Provider) && req.ProviderRequestID == "" {
			writeJSONError(w, http.StatusBadRequest, fmt.Sprintf("provider_request_id is required for %s status tracking", req.Provider))
			return
		}
	} else if req.Provider != "" && !trackingProviderConfigured(req.Provider) {
		writeJSONError(w, http.StatusBadRequest, fmt.Sprintf("provider %q is not configured", req.Provider))
		return
	}
	if trackingService == nil {
		writeJSONError(w, http.StatusInternalServerError, "tracking service is not configured")
		return
	}

	rec, err := trackingService.Status(ctx, req)
	if err != nil {
		if errors.Is(err, tracking.ErrRecordNotFound) {
			writeJSONError(w, http.StatusNotFound, "swap record not found")
			return
		}
		if isCancellationErr(err) || isCancellationErr(ctx.Err()) {
			return
		}
		writeJSONError(w, http.StatusBadGateway, fmt.Sprintf("failed to fetch swap status: %v", err))
		return
	}
	writeJSON(w, http.StatusOK, rec)
}

func swapHistoryHandler(w http.ResponseWriter, r *http.Request) {
	reqID := newRequestID()
	w.Header().Set("X-Request-Id", reqID)

	if r.Method != http.MethodGet {
		writeJSONError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}
	q := r.URL.Query()
	address := strings.TrimSpace(q.Get("address"))
	if address == "" {
		writeJSONError(w, http.StatusBadRequest, "address is required")
		return
	}
	limit := 20
	if raw := strings.TrimSpace(q.Get("limit")); raw != "" {
		parsed, err := strconv.Atoi(raw)
		if err != nil || parsed <= 0 || parsed > 100 {
			writeJSONError(w, http.StatusBadRequest, "limit must be between 1 and 100")
			return
		}
		limit = parsed
	}
	if trackingService == nil {
		writeJSONError(w, http.StatusInternalServerError, "tracking service is not configured")
		return
	}
	swaps := trackingService.History(address, limit)
	if swaps == nil {
		swaps = []models.SwapRecord{}
	}
	writeJSON(w, http.StatusOK, map[string]any{"swaps": swaps})
}
