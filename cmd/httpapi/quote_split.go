package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strings"

	"github.com/lfaoro/swap/internal/models"
	"github.com/lfaoro/swap/internal/routeplan"
)

type splitQuoteRequest struct {
	models.QuoteRequest
	Legs int `json:"legs"`
}

type splitQuoteResponse struct {
	RequestID   string              `json:"request_id,omitempty"`
	FromChainID string              `json:"from_chain_id"`
	ToChainID   string              `json:"to_chain_id"`
	FromToken   models.TokenRef     `json:"from_token"`
	ToToken     models.TokenRef     `json:"to_token"`
	Side        models.QuoteSide    `json:"side"`
	Plan        routeplan.SplitPlan `json:"plan"`
}

// quotesSplitHandler plans a non-atomic split route: the input amount is
// divided across multiple legs, each leg gets its own best executable quote,
// and the combined output is compared with the best single direct quote.
func quotesSplitHandler(w http.ResponseWriter, r *http.Request) {
	reqID := newRequestID()
	w.Header().Set("X-Request-Id", reqID)
	ctx := withRequestID(r.Context(), reqID)

	if r.Method != http.MethodPost {
		writeJSONError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}
	r.Body = http.MaxBytesReader(w, r.Body, 64<<10)
	var input splitQuoteRequest
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		writeJSONError(w, http.StatusBadRequest, "invalid request body")
		return
	}
	resolved, ok := resolvePlanQuoteRequest(w, input.QuoteRequest)
	if !ok {
		return
	}
	legs := input.Legs
	if legs == 0 {
		legs = routeplan.DefaultLegs
	}
	if legs < routeplan.MinLegs || legs > routeplan.MaxLegs {
		writeJSONError(w, http.StatusBadRequest, fmt.Sprintf("legs must be between %d and %d", routeplan.MinLegs, routeplan.MaxLegs))
		return
	}
	fromChain, toChain := resolved.fromChain, resolved.toChain
	fromToken, toToken := resolved.fromToken, resolved.toToken
	req := resolved.req

	fetch := func(ctx context.Context, qreq models.QuoteRequest) ([]models.Quote, []string, error) {
		return fetchQuotesForRequest(ctx, qreq, fromChain, toChain, fromToken, toToken)
	}
	idPrefix := "split-" + strings.TrimPrefix(reqID, "RQ-")
	plan, err := routeplan.Plan(ctx, req, fromToken.Decimals, toToken.Decimals, routeplan.Options{
		Legs:     legs,
		Strategy: resolved.strategy,
		Scores:   resolved.scores,
		IDPrefix: idPrefix,
	}, fetch)
	if err != nil {
		if errors.Is(err, routeplan.ErrAmountTooSmall) {
			writeJSONError(w, http.StatusBadRequest, "amount is too small to split into the requested number of legs")
			return
		}
		if isCancellationErr(err) || isCancellationErr(ctx.Err()) {
			return
		}
		writeJSONError(w, http.StatusBadGateway, fmt.Sprintf("failed to plan split route: %v", err))
		return
	}

	if resolved.feeOverrideIgnored {
		plan.Warnings = uniqueStrings(append(plan.Warnings, integratorFeeOverrideWarning))
	}

	// Cache leg and direct quotes so each leg can later be bound with
	// /v1/swap/build using its quote_id.
	for i := range plan.Legs {
		if plan.Legs[i].Quote != nil {
			quoteCacheStore.Store([]models.Quote{*plan.Legs[i].Quote})
		}
	}
	if plan.Direct != nil && plan.Direct.Quote != nil {
		quoteCacheStore.Store([]models.Quote{*plan.Direct.Quote})
	}

	writeJSON(w, http.StatusOK, splitQuoteResponse{
		RequestID:   reqID,
		FromChainID: fromChain.ID,
		ToChainID:   toChain.ID,
		FromToken:   tokenRef(fromToken),
		ToToken:     tokenRef(toToken),
		Side:        resolved.side,
		Plan:        plan,
	})
}
