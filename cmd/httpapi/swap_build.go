package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strings"

	"github.com/lfaoro/swap/internal/chains"
	"github.com/lfaoro/swap/internal/models"
	"github.com/lfaoro/swap/internal/pricing"
	"github.com/lfaoro/swap/internal/risk"
	"github.com/lfaoro/swap/internal/tokens"
	"github.com/lfaoro/swap/internal/transaction"
)

func swapBuildHandler(w http.ResponseWriter, r *http.Request) {
	reqID := newRequestID()
	w.Header().Set("X-Request-Id", reqID)
	ctx := withRequestID(r.Context(), reqID)

	if r.Method != http.MethodPost {
		writeJSONError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}

	r.Body = http.MaxBytesReader(w, r.Body, 64<<10)
	var req models.SwapBuildRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSONError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	providerName := strings.ToLower(strings.TrimSpace(req.Provider))
	if providerName == "" {
		writeJSONError(w, http.StatusBadRequest, "provider is required")
		return
	}
	req.Provider = providerName

	fromChain, ok := resolveRequestChain(req.FromChainID, req.NetworkFrom, req.ChainID)
	if !ok {
		writeJSONError(w, http.StatusBadRequest, "missing or unsupported from_chain_id")
		return
	}
	toChain := fromChain
	if toInput := strings.TrimSpace(req.ToChainID); toInput != "" {
		c, ok := resolveRequestChain(toInput, req.NetworkTo, "")
		if !ok {
			writeJSONError(w, http.StatusBadRequest, fmt.Sprintf("unsupported to_chain_id %q", toInput))
			return
		}
		toChain = c
	} else if toNetwork := strings.TrimSpace(req.NetworkTo); toNetwork != "" {
		c, ok := resolveRequestChain("", toNetwork, "")
		if !ok {
			writeJSONError(w, http.StatusBadRequest, fmt.Sprintf("unsupported network_to %q", toNetwork))
			return
		}
		toChain = c
	}

	fromTokenID := firstNonEmpty(req.FromToken, req.TickerFrom)
	toTokenID := firstNonEmpty(req.ToToken, req.TickerTo)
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
	req.Amount = amount

	sender := strings.TrimSpace(req.Sender)
	if !validAddressForFamily(fromChain.Family, sender) {
		writeJSONError(w, http.StatusBadRequest, fmt.Sprintf("sender must be a valid %s address", fromChain.Family))
		return
	}
	req.Sender = sender

	isSolanaSource := fromChain.Family == chains.FamilySolana
	useJupiter := isSolanaSource && providerName == "jupiter"
	if useJupiter {
		if toChain.ID != fromChain.ID {
			writeJSONError(w, http.StatusBadRequest, "Jupiter swaps support Solana same-chain routes only")
			return
		}
		if jupiterProvider == nil {
			writeJSONError(w, http.StatusBadRequest, "provider \"jupiter\" is not configured")
			return
		}
	} else if isSolanaSource {
		if toChain.ID == fromChain.ID {
			writeJSONError(w, http.StatusBadRequest, "Solana same-chain swaps use provider \"jupiter\"")
			return
		}
		if providerName != "lifi" {
			writeJSONError(w, http.StatusBadRequest, "Solana cross-chain swaps currently support provider \"lifi\" only")
			return
		}
	} else if fromChain.Family != chains.FamilyEVM {
		writeJSONError(w, http.StatusBadRequest, "wallet execution currently supports EVM and Solana source chains")
		return
	}

	recipient := strings.TrimSpace(req.Recipient)
	if useJupiter && recipient == "" {
		recipient = sender
	}
	if !validAddressForFamily(toChain.Family, recipient) {
		writeJSONError(w, http.StatusBadRequest, fmt.Sprintf("recipient must be a valid %s address", toChain.Family))
		return
	}
	req.Recipient = recipient

	if req.Side != "" && req.Side != models.SideExactIn {
		writeJSONError(w, http.StatusBadRequest, "only side=exact_in is supported")
		return
	}
	if req.Slippage < 0 || req.Slippage > 50 {
		writeJSONError(w, http.StatusBadRequest, "slippage must be between 0 and 50 percent")
		return
	}
	if req.IntegratorFee < 0 || req.IntegratorFee > 10 {
		writeJSONError(w, http.StatusBadRequest, "integrator_fee must be between 0 and 10 percent")
		return
	}

	var resp models.SwapBuildResponse
	var warnings []string
	if useJupiter {
		resp, warnings, err = jupiterProvider.BuildSwap(ctx, req, fromChain, toChain, fromToken, toToken)
	} else {
		resp, warnings, err = crossChainAggregator.BuildSwap(ctx, providerName, req, fromChain, toChain, fromToken, toToken)
	}
	if err != nil {
		if isCancellationErr(err) || isCancellationErr(ctx.Err()) {
			return
		}
		writeJSON(w, http.StatusBadGateway, models.ErrorResponse{
			Error:    fmt.Sprintf("failed to build swap: %v", err),
			Warnings: uniqueStrings(warnings),
		})
		return
	}
	if isSolanaSource {
		if err := transaction.ValidateSolanaTransaction(resp.Transaction, fromChain.ID); err != nil {
			writeJSON(w, http.StatusBadGateway, models.ErrorResponse{
				Error:    fmt.Sprintf("provider returned an invalid transaction: %v", err),
				Warnings: uniqueStrings(warnings),
			})
			return
		}
	} else if err := transaction.ValidateBuildResponse(resp, fromChain.EVMChainID); err != nil {
		writeJSON(w, http.StatusBadGateway, models.ErrorResponse{
			Error:    fmt.Sprintf("provider returned an invalid transaction: %v", err),
			Warnings: uniqueStrings(warnings),
		})
		return
	}
	resp.Risk = risk.EvaluateBuild(resp, req)
	resp.RequestID = reqID
	resp.Warnings = uniqueStrings(append(resp.Warnings, warnings...))
	writeJSON(w, http.StatusOK, resp)
}

func validAddressForFamily(family chains.Family, address string) bool {
	address = strings.TrimSpace(address)
	if address == "" {
		return false
	}
	switch family {
	case chains.FamilyEVM:
		return isValidEthAddress(address)
	case chains.FamilySolana:
		return isLikelySolanaAddress(address)
	case chains.FamilyBitcoin:
		return len(address) >= 14 && len(address) <= 90
	default:
		return true
	}
}

func isLikelySolanaAddress(address string) bool {
	address = strings.TrimSpace(address)
	if len(address) < 32 || len(address) > 44 {
		return false
	}
	const base58Alphabet = "123456789ABCDEFGHJKLMNPQRSTUVWXYZabcdefghijkmnopqrstuvwxyz"
	for _, r := range address {
		if !strings.ContainsRune(base58Alphabet, r) {
			return false
		}
	}
	return true
}
