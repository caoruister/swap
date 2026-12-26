package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"math/big"
	"net/http"
	"strings"
	"time"

	"github.com/lfaoro/swap/internal/chains"
	"github.com/lfaoro/swap/internal/funnel"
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
		if providerName != "lifi" && providerName != "bungee" {
			writeJSONError(w, http.StatusBadRequest, "Solana cross-chain swaps support provider \"lifi\" or \"bungee\"")
			return
		}
	} else if fromChain.Family != chains.FamilyEVM {
		writeJSONError(w, http.StatusBadRequest, "wallet execution currently supports EVM and Solana source chains")
		return
	} else if !isWalletExecutionProvider(providerName) {
		writeJSONError(w, http.StatusBadRequest, fmt.Sprintf("wallet execution is not available for provider %q", req.Provider))
		return
	}
	if providerName == "okx" {
		if toChain.ID != fromChain.ID {
			writeJSONError(w, http.StatusBadRequest, "OKX swaps support EVM same-chain routes only")
			return
		}
		if crossChainAggregator == nil || !crossChainAggregator.HasProvider("okx") {
			writeJSONError(w, http.StatusBadRequest, "provider \"okx\" is not configured")
			return
		}
	}
	if providerName == "paraswap" {
		if toChain.ID != fromChain.ID {
			writeJSONError(w, http.StatusBadRequest, "ParaSwap swaps support EVM same-chain routes only")
			return
		}
		if crossChainAggregator == nil || !crossChainAggregator.HasProvider("paraswap") {
			writeJSONError(w, http.StatusBadRequest, "provider \"paraswap\" is not configured")
			return
		}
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
	feeOverrideIgnored := applyIntegratorFeePolicy(&req.QuoteRequest)

	var selectedQuote *models.Quote
	if quoteID := strings.TrimSpace(req.QuoteID); quoteID != "" {
		cached, ok := quoteCacheStore.Get(quoteID)
		if !ok {
			writeJSONError(w, http.StatusBadRequest, "quote_id is unknown or expired; refresh quotes and try again")
			return
		}
		if !strings.EqualFold(cached.Provider, providerName) {
			writeJSONError(w, http.StatusBadRequest, "provider does not match the selected quote")
			return
		}
		if cached.FromChainID != fromChain.ID || cached.ToChainID != toChain.ID {
			writeJSONError(w, http.StatusBadRequest, "quote does not match the requested chains")
			return
		}
		if !strings.EqualFold(cached.FromToken.Address, fromToken.Address) || !strings.EqualFold(cached.ToToken.Address, toToken.Address) {
			writeJSONError(w, http.StatusBadRequest, "quote does not match the requested tokens")
			return
		}
		selectedQuote = &cached
	}

	var resp models.SwapBuildResponse
	var warnings []string
	if useJupiter {
		start := time.Now()
		resp, warnings, err = jupiterProvider.BuildSwap(ctx, req, fromChain, toChain, fromToken, toToken)
		appMetrics.ObserveProvider("jupiter", "build", time.Since(start), err)
	} else {
		resp, warnings, err = crossChainAggregator.BuildSwap(ctx, providerName, req, fromChain, toChain, fromToken, toToken)
	}
	if feeOverrideIgnored {
		warnings = append(warnings, integratorFeeOverrideWarning)
	}
	if err != nil {
		if isCancellationErr(err) || isCancellationErr(ctx.Err()) {
			return
		}
		if isProviderRateLimited(err) {
			writeJSONError(w, http.StatusTooManyRequests, fmt.Sprintf("provider rate limited the build request; try again shortly: %v", err))
			return
		}
		if isProviderInsufficientBalance(err) {
			writeJSONError(w, http.StatusBadRequest, fmt.Sprintf("source wallet does not have enough balance for this swap: %v", err))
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
	if !strings.EqualFold(resp.Provider, providerName) {
		writeJSON(w, http.StatusBadGateway, models.ErrorResponse{
			Error:    fmt.Sprintf("provider response mismatch: requested %s but got %s", providerName, resp.Provider),
			Warnings: uniqueStrings(warnings),
		})
		return
	}
	if selectedQuote != nil {
		if resp.FromChainID != selectedQuote.FromChainID || resp.ToChainID != selectedQuote.ToChainID {
			writeJSON(w, http.StatusBadGateway, models.ErrorResponse{
				Error:    "provider returned a transaction for a different route than the selected quote",
				Warnings: uniqueStrings(warnings),
			})
			return
		}
		if selectedMin := strings.TrimSpace(selectedQuote.AmountOutMin); selectedMin != "" {
			builtMin := strings.TrimSpace(resp.AmountOutMin)
			if builtMin == "" {
				writeJSONError(w, http.StatusConflict, "re-quoted route did not return a minimum output; refresh quotes and try again")
				return
			}
			cmp, err := pricing.Compare(builtMin, selectedMin)
			if err != nil || cmp < 0 {
				// Fresh quotes can drift slightly between the quote and build
				// calls. Accept the re-quoted route when its expected output
				// still meets the minimum shown to the user and surface the
				// drift instead of failing every build on market noise.
				builtOut := strings.TrimSpace(resp.AmountOut)
				acceptable := false
				if err == nil && builtOut != "" {
					if outCmp, outErr := pricing.Compare(builtOut, selectedMin); outErr == nil && outCmp >= 0 {
						acceptable = true
					}
				}
				if !acceptable {
					writeJSONError(w, http.StatusConflict, fmt.Sprintf("re-quoted route is worse than the selected quote (min %s < %s); refresh quotes and try again", builtMin, selectedMin))
					return
				}
				warnings = append(warnings, fmt.Sprintf("quote drifted during build: re-quoted minimum %s is slightly below the displayed minimum %s; expected output %s still meets the displayed minimum", builtMin, selectedMin, builtOut))
			}
		}
	}
	resp.Risk = risk.EvaluateBuild(resp, req)
	resp.RequestID = reqID
	resp.Warnings = uniqueStrings(append(resp.Warnings, warnings...))
	if selectedQuote != nil {
		recordBuiltSwapFee(
			providerName,
			sender,
			fromChain.ID,
			toChain.ID,
			fromToken.Symbol,
			toToken.Symbol,
			firstNonEmpty(strings.TrimSpace(resp.AmountIn), amount),
			*selectedQuote,
		)
	}
	recordFunnelEvent(funnel.StageBuild, funnel.SourceWallet)
	writeJSON(w, http.StatusOK, resp)
}

// isWalletExecutionProvider reports whether the named provider is supported by
// the wallet-signed execution flow (cross-chain providers build EVM
// transactions; Jupiter handles Solana same-chain swaps).
func isWalletExecutionProvider(name string) bool {
	switch strings.ToLower(strings.TrimSpace(name)) {
	case "lifi", "rango", "bungee", "relay", "okx", "paraswap":
		return true
	default:
		return false
	}
}

func isProviderRateLimited(err error) bool {
	if err == nil {
		return false
	}
	if errors.Is(err, models.ErrRateLimited) {
		return true
	}
	message := strings.ToLower(err.Error())
	return strings.Contains(message, "rate limited") || strings.Contains(message, "too many requests")
}

// isProviderInsufficientBalance reports provider build rejections caused by a
// source wallet balance that cannot cover the swap (client error, not a
// provider outage).
func isProviderInsufficientBalance(err error) bool {
	if err == nil {
		return false
	}
	message := strings.ToLower(err.Error())
	if strings.Contains(message, "insufficient balance") || strings.Contains(message, "insufficient funds") {
		return true
	}
	return strings.Contains(message, "not enough") && strings.Contains(message, "balance")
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
	case chains.FamilyTron:
		return isValidTronAddress(address)
	case chains.FamilyLitecoin:
		return isValidLitecoinAddress(address)
	case chains.FamilyTon:
		return isValidTonAddress(address)
	default:
		return true
	}
}

func isValidLitecoinAddress(address string) bool {
	address = strings.TrimSpace(address)
	if address == "" {
		return false
	}
	if strings.HasPrefix(strings.ToLower(address), "ltc1") {
		if len(address) != 43 && len(address) != 63 {
			return false
		}
		for _, r := range address[4:] {
			if !((r >= '0' && r <= '9') || (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z')) {
				return false
			}
		}
		return true
	}
	if len(address) != 34 || (address[0] != 'L' && address[0] != 'M' && address[0] != '3') {
		return false
	}
	decoded, ok := base58Decode(address)
	if !ok || len(decoded) != 25 {
		return false
	}
	payload := decoded[:21]
	checksum := decoded[21:]
	sum1 := sha256.Sum256(payload)
	sum2 := sha256.Sum256(sum1[:])
	return bytes.Equal(checksum, sum2[:4])
}

func isValidTonAddress(address string) bool {
	address = strings.TrimSpace(address)
	if address == "" {
		return false
	}
	if idx := strings.IndexByte(address, ':'); idx > 0 {
		workchain := address[:idx]
		if workchain != "0" && workchain != "-1" {
			return false
		}
		raw := address[idx+1:]
		if len(raw) != 64 {
			return false
		}
		_, err := hex.DecodeString(raw)
		return err == nil
	}
	if len(address) != 48 {
		return false
	}
	for _, r := range address {
		switch {
		case r >= 'A' && r <= 'Z', r >= 'a' && r <= 'z', r >= '0' && r <= '9', r == '_', r == '-':
			continue
		default:
			return false
		}
	}
	return true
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

// isValidTronAddress validates a Base58Check Tron address (0x41 + 20-byte
// payload + 4-byte double-SHA256 checksum, 34 base58 characters, leading "T").
func isValidTronAddress(address string) bool {
	address = strings.TrimSpace(address)
	if len(address) != 34 || !strings.HasPrefix(address, "T") {
		return false
	}
	decoded, ok := base58Decode(address)
	if !ok || len(decoded) != 25 || decoded[0] != 0x41 {
		return false
	}
	payload := decoded[:21]
	checksum := decoded[21:]
	sum1 := sha256.Sum256(payload)
	sum2 := sha256.Sum256(sum1[:])
	return bytes.Equal(checksum, sum2[:4])
}

func base58Decode(value string) ([]byte, bool) {
	const alphabet = "123456789ABCDEFGHJKLMNPQRSTUVWXYZabcdefghijkmnopqrstuvwxyz"
	n := new(big.Int)
	for _, r := range value {
		index := strings.IndexRune(alphabet, r)
		if index < 0 {
			return nil, false
		}
		n.Mul(n, big.NewInt(58))
		n.Add(n, big.NewInt(int64(index)))
	}
	decoded := n.Bytes()
	leading := 0
	for leading < len(value) && value[leading] == '1' {
		leading++
	}
	out := make([]byte, leading+len(decoded))
	copy(out[leading:], decoded)
	return out, true
}
