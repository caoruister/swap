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

	"github.com/lfaoro/swap/internal/alerts"
	"github.com/lfaoro/swap/internal/chains"
	"github.com/lfaoro/swap/internal/models"
	"github.com/lfaoro/swap/internal/pricing"
	"github.com/lfaoro/swap/internal/routing"
	"github.com/lfaoro/swap/internal/tokens"
)

const (
	alertMaxIDsPerRequest = 20
	alertDefaultSlippage  = 0.5
)

var alertStore *alerts.Store

func newAlertStoreFromEnv() *alerts.Store {
	opts := alerts.Options{
		Path: strings.TrimSpace(os.Getenv("SWAP_ALERTS_FILE")),
		Max:  alerts.DefaultMaxAlerts,
	}
	if raw := strings.TrimSpace(os.Getenv("SWAP_ALERTS_MAX")); raw != "" {
		if v, err := strconv.Atoi(raw); err == nil && v > 0 {
			opts.Max = v
		}
	}
	store, err := alerts.NewStore(opts)
	if err != nil {
		log.Printf("alert store %q unavailable (%v); using in-memory store", opts.Path, err)
		opts.Path = ""
		store, _ = alerts.NewStore(opts)
	}
	if opts.Path != "" {
		log.Printf("alert store: %s (max=%d)", opts.Path, opts.Max)
	} else {
		log.Printf("alert store: in-memory (max=%d)", opts.Max)
	}
	return store
}

type createAlertRequest struct {
	FromChainID string            `json:"from_chain_id"`
	ToChainID   string            `json:"to_chain_id"`
	FromToken   string            `json:"from_token"`
	ToToken     string            `json:"to_token"`
	Amount      string            `json:"amount"`
	Source      string            `json:"source,omitempty"`
	Strategy    string            `json:"strategy,omitempty"`
	Conditions  alerts.Conditions `json:"conditions"`
}

type alertResponse struct {
	Alert alerts.Alert `json:"alert"`
}

type alertListResponse struct {
	Alerts []alerts.Alert `json:"alerts"`
}

type alertCheckRequest struct {
	ID  string   `json:"id,omitempty"`
	IDs []string `json:"ids,omitempty"`
}

type alertCheckResponse struct {
	Alerts  []alerts.Alert `json:"alerts"`
	Checked int            `json:"checked"`
}

type alertRearmRequest struct {
	ID string `json:"id"`
}

func alertsHandler(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		alertListHandler(w, r)
	case http.MethodPost:
		alertCreateHandler(w, r)
	case http.MethodDelete:
		alertDeleteHandler(w, r)
	default:
		writeJSONError(w, http.StatusMethodNotAllowed, "method not allowed")
	}
}

func alertCreateHandler(w http.ResponseWriter, r *http.Request) {
	if alertStore == nil {
		writeJSONError(w, http.StatusServiceUnavailable, "alert store is not configured")
		return
	}
	r.Body = http.MaxBytesReader(w, r.Body, 64<<10)
	var req createAlertRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSONError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	fromChain, ok := resolveRequestChain(req.FromChainID, "", "")
	if !ok {
		writeJSONError(w, http.StatusBadRequest, "missing or unsupported from_chain_id")
		return
	}
	toChain := fromChain
	if raw := strings.TrimSpace(req.ToChainID); raw != "" {
		c, ok := resolveRequestChain(raw, "", "")
		if !ok {
			writeJSONError(w, http.StatusBadRequest, fmt.Sprintf("unsupported to_chain_id %q", raw))
			return
		}
		toChain = c
	}

	fromTokenID := strings.TrimSpace(req.FromToken)
	toTokenID := strings.TrimSpace(req.ToToken)
	if fromTokenID == "" || toTokenID == "" {
		writeJSONError(w, http.StatusBadRequest, "from_token and to_token are required")
		return
	}
	fromToken, ok := tokens.Find(fromChain.ID, fromTokenID)
	if !ok {
		writeJSONError(w, http.StatusBadRequest, fmt.Sprintf("unsupported from_token %q on chain %s", fromTokenID, fromChain.ID))
		return
	}
	toToken, ok := tokens.Find(toChain.ID, toTokenID)
	if !ok {
		writeJSONError(w, http.StatusBadRequest, fmt.Sprintf("unsupported to_token %q on chain %s", toTokenID, toChain.ID))
		return
	}
	if fromChain.ID == toChain.ID && strings.EqualFold(fromToken.Address, toToken.Address) {
		writeJSONError(w, http.StatusBadRequest, "from_token and to_token must differ")
		return
	}

	amount, err := pricing.ValidatePositive(req.Amount)
	if err != nil {
		writeJSONError(w, http.StatusBadRequest, "amount must be a positive decimal number")
		return
	}
	strategy, ok := routing.Parse(req.Strategy)
	if !ok {
		writeJSONError(w, http.StatusBadRequest, fmt.Sprintf("unsupported strategy %q; use best_output, fastest, lowest_risk, fewest_steps or fixed_rate", req.Strategy))
		return
	}
	source, err := alerts.NormalizeSource(req.Source)
	if err != nil {
		writeJSONError(w, http.StatusBadRequest, err.Error())
		return
	}
	conditions, err := alerts.NormalizeConditions(req.Conditions)
	if err != nil {
		writeJSONError(w, http.StatusBadRequest, err.Error())
		return
	}
	if source == alerts.SourceDirect {
		if strings.TrimSpace(conditions.MaxFeeUSD) != "" {
			writeJSONError(w, http.StatusBadRequest, "max_fee_usd is only supported for wallet route alerts; direct providers do not expose fee data")
			return
		}
		if providers, _ := directAllowedProviders(); len(providers) == 0 {
			writeJSONError(w, http.StatusServiceUnavailable, "direct transfer providers are not configured")
			return
		}
	}

	alert, err := alertStore.Create(alerts.Alert{
		FromChainID: fromChain.ID,
		ToChainID:   toChain.ID,
		FromToken:   tokenRef(fromToken),
		ToToken:     tokenRef(toToken),
		Amount:      amount,
		Source:      source,
		Strategy:    strategy.String(),
		Conditions:  conditions,
	})
	if errors.Is(err, alerts.ErrLimitReached) {
		writeJSONError(w, http.StatusTooManyRequests, "alert limit reached; remove old alerts and try again")
		return
	}
	if err != nil {
		writeJSONError(w, http.StatusInternalServerError, "failed to create alert")
		return
	}
	writeJSON(w, http.StatusCreated, alertResponse{Alert: alert})
}

func alertListHandler(w http.ResponseWriter, r *http.Request) {
	if alertStore == nil {
		writeJSONError(w, http.StatusServiceUnavailable, "alert store is not configured")
		return
	}
	ids, err := alertIDsFromRequest(r, true)
	if err != nil {
		writeJSONError(w, http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, alertListResponse{Alerts: alertStore.List(ids)})
}

func alertDeleteHandler(w http.ResponseWriter, r *http.Request) {
	if alertStore == nil {
		writeJSONError(w, http.StatusServiceUnavailable, "alert store is not configured")
		return
	}
	id := strings.TrimSpace(r.URL.Query().Get("id"))
	if id == "" {
		writeJSONError(w, http.StatusBadRequest, "id is required")
		return
	}
	deleted, err := alertStore.Delete(id)
	if err != nil {
		writeJSONError(w, http.StatusInternalServerError, "failed to delete alert")
		return
	}
	if !deleted {
		writeJSONError(w, http.StatusNotFound, "alert not found")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"id": id, "deleted": true})
}

func alertCheckHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeJSONError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}
	if alertStore == nil {
		writeJSONError(w, http.StatusServiceUnavailable, "alert store is not configured")
		return
	}
	r.Body = http.MaxBytesReader(w, r.Body, 16<<10)
	var req alertCheckRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSONError(w, http.StatusBadRequest, "invalid request body")
		return
	}
	ids := req.IDs
	if single := strings.TrimSpace(req.ID); single != "" {
		ids = append([]string{single}, ids...)
	}
	ids = normalizeAlertIDs(ids)
	if len(ids) == 0 {
		writeJSONError(w, http.StatusBadRequest, "id or ids is required")
		return
	}
	if len(ids) > alertMaxIDsPerRequest {
		writeJSONError(w, http.StatusBadRequest, fmt.Sprintf("at most %d alert ids per request", alertMaxIDsPerRequest))
		return
	}
	results, checked := checkAlertsByIDs(r.Context(), ids)
	writeJSON(w, http.StatusOK, alertCheckResponse{Alerts: results, Checked: checked})
}

func alertRearmHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeJSONError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}
	if alertStore == nil {
		writeJSONError(w, http.StatusServiceUnavailable, "alert store is not configured")
		return
	}
	r.Body = http.MaxBytesReader(w, r.Body, 8<<10)
	var req alertRearmRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSONError(w, http.StatusBadRequest, "invalid request body")
		return
	}
	id := strings.TrimSpace(req.ID)
	if id == "" {
		writeJSONError(w, http.StatusBadRequest, "id is required")
		return
	}
	alert, err := alertStore.Rearm(id)
	if errors.Is(err, alerts.ErrNotFound) {
		writeJSONError(w, http.StatusNotFound, "alert not found")
		return
	}
	if err != nil {
		writeJSONError(w, http.StatusInternalServerError, "failed to rearm alert")
		return
	}
	writeJSON(w, http.StatusOK, alertResponse{Alert: alert})
}

func alertIDsFromRequest(r *http.Request, require bool) ([]string, error) {
	query := r.URL.Query()
	var raw []string
	if single := strings.TrimSpace(query.Get("id")); single != "" {
		raw = append(raw, single)
	}
	if list := strings.TrimSpace(query.Get("ids")); list != "" {
		raw = append(raw, strings.Split(list, ",")...)
	}
	ids := normalizeAlertIDs(raw)
	if len(ids) == 0 && require {
		return nil, fmt.Errorf("id or ids is required")
	}
	if len(ids) > alertMaxIDsPerRequest {
		return nil, fmt.Errorf("at most %d alert ids per request", alertMaxIDsPerRequest)
	}
	return ids, nil
}

func normalizeAlertIDs(values []string) []string {
	out := make([]string, 0, len(values))
	seen := make(map[string]struct{}, len(values))
	for _, value := range values {
		id := strings.TrimSpace(value)
		if id == "" {
			continue
		}
		if _, dup := seen[id]; dup {
			continue
		}
		seen[id] = struct{}{}
		out = append(out, id)
	}
	return out
}

// alertQuoteRequest builds the quote request used to evaluate an alert.
func alertQuoteRequest(alert alerts.Alert) models.QuoteRequest {
	return models.QuoteRequest{
		FromChainID: alert.FromChainID,
		ToChainID:   alert.ToChainID,
		FromToken:   alert.FromToken.Symbol,
		ToToken:     alert.ToToken.Symbol,
		Amount:      alert.Amount,
		Side:        models.SideExactIn,
		Slippage:    alertDefaultSlippage,
		Strategy:    alert.Strategy,
	}
}

func alertChains(alert alerts.Alert) (chains.Chain, chains.Chain, error) {
	fromChain, ok := chains.ByID(alert.FromChainID)
	if !ok {
		return chains.Chain{}, chains.Chain{}, fmt.Errorf("from chain %q is not supported", alert.FromChainID)
	}
	toChain, ok := chains.ByID(alert.ToChainID)
	if !ok {
		return chains.Chain{}, chains.Chain{}, fmt.Errorf("to chain %q is not supported", alert.ToChainID)
	}
	return fromChain, toChain, nil
}
