package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strings"

	"github.com/lfaoro/swap/internal/chains"
	"github.com/lfaoro/swap/internal/models"
	"github.com/lfaoro/swap/internal/routeplan"
	"github.com/lfaoro/swap/internal/tokens"
)

type multiHopQuoteRequest struct {
	models.QuoteRequest
	Via           []routeplan.Hub `json:"via"`
	MaxCandidates int             `json:"max_candidates"`
}

type multiHopQuoteResponse struct {
	RequestID   string                 `json:"request_id,omitempty"`
	FromChainID string                 `json:"from_chain_id"`
	ToChainID   string                 `json:"to_chain_id"`
	FromToken   models.TokenRef        `json:"from_token"`
	ToToken     models.TokenRef        `json:"to_token"`
	Side        models.QuoteSide       `json:"side"`
	Plan        routeplan.MultiHopPlan `json:"plan"`
}

// quotesMultiHopHandler plans non-atomic multi-hop routes: it compares the best
// direct quote against paths that hop through intermediate hub assets, either
// selected automatically or listed explicitly in via.
func quotesMultiHopHandler(w http.ResponseWriter, r *http.Request) {
	reqID := newRequestID()
	w.Header().Set("X-Request-Id", reqID)
	ctx := withRequestID(r.Context(), reqID)

	if r.Method != http.MethodPost {
		writeJSONError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}
	r.Body = http.MaxBytesReader(w, r.Body, 64<<10)
	var input multiHopQuoteRequest
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		writeJSONError(w, http.StatusBadRequest, "invalid request body")
		return
	}
	resolved, ok := resolvePlanQuoteRequest(w, input.QuoteRequest)
	if !ok {
		return
	}

	fetch := func(ctx context.Context, qreq models.QuoteRequest) ([]models.Quote, []string, error) {
		fromChain, ok := chains.ByID(qreq.FromChainID)
		if !ok {
			return nil, nil, fmt.Errorf("unsupported chain %q", qreq.FromChainID)
		}
		toChain, ok := chains.ByID(qreq.ToChainID)
		if !ok {
			return nil, nil, fmt.Errorf("unsupported chain %q", qreq.ToChainID)
		}
		fromToken, ok := tokens.Find(fromChain.ID, qreq.FromToken)
		if !ok {
			return nil, nil, fmt.Errorf("unsupported token %q on chain %s", qreq.FromToken, fromChain.ID)
		}
		toToken, ok := tokens.Find(toChain.ID, qreq.ToToken)
		if !ok {
			return nil, nil, fmt.Errorf("unsupported token %q on chain %s", qreq.ToToken, toChain.ID)
		}
		return fetchQuotesForRequest(ctx, qreq, fromChain, toChain, fromToken, toToken)
	}

	idPrefix := "mh-" + strings.TrimPrefix(reqID, "RQ-")
	plan, err := routeplan.PlanMultiHop(ctx, routeplan.MultiHopInput{
		Request:   resolved.req,
		FromChain: resolved.fromChain,
		ToChain:   resolved.toChain,
		FromToken: resolved.fromToken,
		ToToken:   resolved.toToken,
	}, routeplan.MultiHopOptions{
		Via:           input.Via,
		MaxCandidates: input.MaxCandidates,
		Strategy:      resolved.strategy,
		Scores:        resolved.scores,
		IDPrefix:      idPrefix,
	}, fetch)
	if err != nil {
		switch {
		case errors.Is(err, routeplan.ErrTooManyHubs),
			errors.Is(err, routeplan.ErrInvalidHub),
			errors.Is(err, routeplan.ErrInvalidMaxCandidates):
			writeJSONError(w, http.StatusBadRequest, err.Error())
		case isCancellationErr(err) || isCancellationErr(ctx.Err()):
			return
		default:
			writeJSONError(w, http.StatusBadGateway, fmt.Sprintf("failed to plan multi-hop route: %v", err))
		}
		return
	}

	if resolved.feeOverrideIgnored {
		plan.Warnings = uniqueStrings(append(plan.Warnings, integratorFeeOverrideWarning))
	}

	// Cache hop and direct quotes so each hop can later be bound with
	// /v1/swap/build using its quote_id.
	if plan.Direct != nil && plan.Direct.Quote != nil {
		quoteCacheStore.Store([]models.Quote{*plan.Direct.Quote})
	}
	for i := range plan.Paths {
		if !plan.Paths[i].Feasible {
			continue
		}
		for j := range plan.Paths[i].Hops {
			if quote := plan.Paths[i].Hops[j].Quote; quote != nil {
				quoteCacheStore.Store([]models.Quote{*quote})
			}
		}
	}

	writeJSON(w, http.StatusOK, multiHopQuoteResponse{
		RequestID:   reqID,
		FromChainID: resolved.fromChain.ID,
		ToChainID:   resolved.toChain.ID,
		FromToken:   tokenRef(resolved.fromToken),
		ToToken:     tokenRef(resolved.toToken),
		Side:        resolved.side,
		Plan:        plan,
	})
}
