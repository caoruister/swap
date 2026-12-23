package main

import (
	"fmt"
	"net/http"
	"strings"

	"github.com/lfaoro/swap/internal/chains"
	"github.com/lfaoro/swap/internal/models"
	"github.com/lfaoro/swap/internal/pricing"
	"github.com/lfaoro/swap/internal/routing"
	"github.com/lfaoro/swap/internal/tokens"
)

// resolvedPlanRequest holds the validated inputs shared by route planners.
type resolvedPlanRequest struct {
	req                models.QuoteRequest
	fromChain          chains.Chain
	toChain            chains.Chain
	fromToken          tokens.Token
	toToken            tokens.Token
	side               models.QuoteSide
	strategy           routing.Strategy
	scores             map[string]float64
	feeOverrideIgnored bool
}

// resolvePlanQuoteRequest validates the fields shared by /v1/quotes/split and
// /v1/quotes/multihop. On failure it writes a JSON error response and returns
// ok=false.
func resolvePlanQuoteRequest(w http.ResponseWriter, req models.QuoteRequest) (resolvedPlanRequest, bool) {
	fromChain, ok := resolveRequestChain(req.FromChainID, req.NetworkFrom, req.ChainID)
	if !ok {
		writeJSONError(w, http.StatusBadRequest, "missing or unsupported from_chain_id (e.g. eip155:1, eip155:42161, solana)")
		return resolvedPlanRequest{}, false
	}
	toChain := fromChain
	if toInput := strings.TrimSpace(req.ToChainID); toInput != "" {
		c, ok := resolveRequestChain(toInput, req.NetworkTo, "")
		if !ok {
			writeJSONError(w, http.StatusBadRequest, fmt.Sprintf("unsupported to_chain_id %q", toInput))
			return resolvedPlanRequest{}, false
		}
		toChain = c
	} else if toNetwork := strings.TrimSpace(req.NetworkTo); toNetwork != "" {
		c, ok := resolveRequestChain("", toNetwork, "")
		if !ok {
			writeJSONError(w, http.StatusBadRequest, fmt.Sprintf("unsupported network_to %q", toNetwork))
			return resolvedPlanRequest{}, false
		}
		toChain = c
	}

	fromTokenID := firstNonEmpty(req.FromToken, req.TickerFrom)
	toTokenID := firstNonEmpty(req.ToToken, req.TickerTo)
	if fromTokenID == "" || toTokenID == "" {
		writeJSONError(w, http.StatusBadRequest, "from_token and to_token are required")
		return resolvedPlanRequest{}, false
	}
	fromToken, ok := tokens.Find(fromChain.ID, fromTokenID)
	if !ok {
		writeJSONError(w, http.StatusBadRequest, fmt.Sprintf("unsupported from_token %q on chain %s", fromTokenID, fromChain.ID))
		return resolvedPlanRequest{}, false
	}
	toToken, ok := tokens.Find(toChain.ID, toTokenID)
	if !ok {
		writeJSONError(w, http.StatusBadRequest, fmt.Sprintf("unsupported to_token %q on chain %s", toTokenID, toChain.ID))
		return resolvedPlanRequest{}, false
	}
	if fromChain.ID == toChain.ID && strings.EqualFold(fromToken.Address, toToken.Address) {
		writeJSONError(w, http.StatusBadRequest, "from_token and to_token must differ")
		return resolvedPlanRequest{}, false
	}

	side := models.QuoteSide(strings.ToLower(strings.TrimSpace(string(req.Side))))
	switch side {
	case "", "exact_in", "exactin":
		side = models.SideExactIn
	default:
		writeJSONError(w, http.StatusBadRequest, fmt.Sprintf("unsupported side %q; only exact_in is supported", req.Side))
		return resolvedPlanRequest{}, false
	}
	if req.Slippage < 0 || req.Slippage > 50 {
		writeJSONError(w, http.StatusBadRequest, "slippage must be between 0 and 50 percent")
		return resolvedPlanRequest{}, false
	}
	if req.IntegratorFee < 0 || req.IntegratorFee > 10 {
		writeJSONError(w, http.StatusBadRequest, "integrator_fee must be between 0 and 10 percent")
		return resolvedPlanRequest{}, false
	}
	feeOverrideIgnored := applyIntegratorFeePolicy(&req)
	strategy, ok := routing.Parse(req.Strategy)
	if !ok {
		writeJSONError(w, http.StatusBadRequest, fmt.Sprintf("unsupported strategy %q; use best_output, fastest, lowest_risk, fewest_steps or fixed_rate", req.Strategy))
		return resolvedPlanRequest{}, false
	}

	amount, err := pricing.ValidatePositive(req.Amount)
	if err != nil {
		writeJSONError(w, http.StatusBadRequest, "amount must be a positive decimal number")
		return resolvedPlanRequest{}, false
	}
	if sender := strings.TrimSpace(req.Sender); sender != "" {
		if !validAddressForFamily(fromChain.Family, sender) {
			writeJSONError(w, http.StatusBadRequest, fmt.Sprintf("sender must be a valid %s address", fromChain.Family))
			return resolvedPlanRequest{}, false
		}
		req.Sender = sender
	}
	if recipient := strings.TrimSpace(req.Recipient); recipient != "" {
		if !validAddressForFamily(toChain.Family, recipient) {
			writeJSONError(w, http.StatusBadRequest, fmt.Sprintf("recipient must be a valid %s address", toChain.Family))
			return resolvedPlanRequest{}, false
		}
		req.Recipient = recipient
	}

	req.Amount = amount
	req.Side = side
	req.Strategy = strategy.String()

	var scores map[string]float64
	if strategy == routing.LowestRisk {
		scores = currentProviderScoreMap()
	}
	return resolvedPlanRequest{
		req:                req,
		fromChain:          fromChain,
		toChain:            toChain,
		fromToken:          fromToken,
		toToken:            toToken,
		side:               side,
		strategy:           strategy,
		scores:             scores,
		feeOverrideIgnored: feeOverrideIgnored,
	}, true
}
