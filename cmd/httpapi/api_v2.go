package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/lfaoro/swap/internal/aggregator"
	"github.com/lfaoro/swap/internal/chains"
	"github.com/lfaoro/swap/internal/models"
	"github.com/lfaoro/swap/internal/pricing"
	"github.com/lfaoro/swap/internal/risk"
	"github.com/lfaoro/swap/internal/routing"
	"github.com/lfaoro/swap/internal/tokens"
)

// crossChainAggregator is populated as cross-chain providers are registered.
// It intentionally starts empty in V0.1 until LI.FI/Rango are wired in.
var crossChainAggregator = aggregator.NewCrossChainAggregator()

func chainsV2Handler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeJSONError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"chains": chains.All()})
}

func tokensV2Handler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeJSONError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}
	chainFilter := strings.TrimSpace(r.URL.Query().Get("chain_id"))
	if chainFilter == "" {
		chainFilter = strings.TrimSpace(r.URL.Query().Get("chain"))
	}
	if chainFilter != "" {
		if _, ok := chains.Resolve(chainFilter); !ok {
			writeJSONError(w, http.StatusBadRequest, fmt.Sprintf("unsupported chain %q", chainFilter))
			return
		}
	}
	query := strings.TrimSpace(r.URL.Query().Get("q"))
	if query == "" {
		query = strings.TrimSpace(r.URL.Query().Get("search"))
	}
	if symbol := strings.TrimSpace(r.URL.Query().Get("symbol")); symbol != "" && chainFilter != "" {
		if t, ok := tokens.Find(chainFilter, symbol); ok {
			writeJSON(w, http.StatusOK, map[string]any{"tokens": []tokens.Token{t}})
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{"tokens": []tokens.Token{}})
		return
	}
	list := tokens.Search(chainFilter, query)
	if list == nil {
		list = []tokens.Token{}
	}
	writeJSON(w, http.StatusOK, map[string]any{"tokens": list})
}

func quotesV2Handler(w http.ResponseWriter, r *http.Request) {
	reqID := newRequestID()
	w.Header().Set("X-Request-Id", reqID)
	ctx := withRequestID(r.Context(), reqID)

	if r.Method != http.MethodPost {
		writeJSONError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}

	r.Body = http.MaxBytesReader(w, r.Body, 64<<10)
	var req models.QuoteRequest
	dec := json.NewDecoder(r.Body)
	if err := dec.Decode(&req); err != nil {
		writeJSONError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	fromChain, ok := resolveRequestChain(req.FromChainID, req.NetworkFrom, req.ChainID)
	if !ok {
		writeJSONError(w, http.StatusBadRequest, "missing or unsupported from_chain_id (e.g. eip155:1, eip155:42161, solana)")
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

	side := models.QuoteSide(strings.ToLower(strings.TrimSpace(string(req.Side))))
	switch side {
	case "", "exact_in", "exactin":
		side = models.SideExactIn
	default:
		writeJSONError(w, http.StatusBadRequest, fmt.Sprintf("unsupported side %q; only exact_in is supported", req.Side))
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
	feeOverrideIgnored := applyIntegratorFeePolicy(&req)
	strategy, ok := routing.Parse(req.Strategy)
	if !ok {
		writeJSONError(w, http.StatusBadRequest, fmt.Sprintf("unsupported strategy %q; use best_output, fastest, lowest_risk, fewest_steps or fixed_rate", req.Strategy))
		return
	}
	req.Strategy = string(strategy)

	amount, err := pricing.ValidatePositive(req.Amount)
	if err != nil {
		writeJSONError(w, http.StatusBadRequest, "amount must be a positive decimal number")
		return
	}
	if sender := strings.TrimSpace(req.Sender); sender != "" {
		if !validAddressForFamily(fromChain.Family, sender) {
			writeJSONError(w, http.StatusBadRequest, fmt.Sprintf("sender must be a valid %s address", fromChain.Family))
			return
		}
		req.Sender = sender
	}
	if recipient := strings.TrimSpace(req.Recipient); recipient != "" {
		if !validAddressForFamily(toChain.Family, recipient) {
			writeJSONError(w, http.StatusBadRequest, fmt.Sprintf("recipient must be a valid %s address", toChain.Family))
			return
		}
		req.Recipient = recipient
	}

	resp := models.QuoteResponse{
		RequestID:   reqID,
		FromChainID: fromChain.ID,
		ToChainID:   toChain.ID,
		FromToken:   tokenRef(fromToken),
		ToToken:     tokenRef(toToken),
		Side:        side,
		Quotes:      []models.Quote{},
		Strategy:    strategy.String(),
	}
	if feeOverrideIgnored {
		resp.Warnings = append(resp.Warnings, integratorFeeOverrideWarning)
	}
	req.Amount = amount

	if fromChain.ID == toChain.ID {
		handleSameChainQuotes(ctx, w, req, fromChain, fromToken, toToken, resp)
		return
	}
	handleCrossChainQuotes(ctx, w, req, fromChain, toChain, fromToken, toToken, resp)
}

func handleSameChainQuotes(ctx context.Context, w http.ResponseWriter, req models.QuoteRequest, chain chains.Chain, fromToken, toToken tokens.Token, resp models.QuoteResponse) {
	if chain.Family == chains.FamilySolana {
		handleSolanaSameChainQuotes(ctx, w, req, chain, fromToken, toToken, resp)
		return
	}
	if chain.Family != chains.FamilyEVM {
		resp.Warnings = append(resp.Warnings, fmt.Sprintf("no same-chain quote provider configured for %s yet", chain.Name))
		writeJSON(w, http.StatusOK, resp)
		return
	}
	if err := legacySupportsToken(chain, fromToken); err != nil {
		resp.Warnings = append(resp.Warnings, err.Error())
		writeJSON(w, http.StatusOK, resp)
		return
	}
	if err := legacySupportsToken(chain, toToken); err != nil {
		resp.Warnings = append(resp.Warnings, err.Error())
		writeJSON(w, http.StatusOK, resp)
		return
	}

	legacyReq := SwapRateRequest{
		AmountFrom:  req.Amount,
		TickerFrom:  legacyTickerForToken(fromToken),
		NetworkFrom: chain.LegacyNetworkName(),
		TickerTo:    legacyTickerForToken(toToken),
		NetworkTo:   chain.LegacyNetworkName(),
		ChainID:     chain.EVMChainID,
		Taker:       req.Taker,
		Payment:     req.Payment,
	}

	legacyQuotes, warnings, err := quoteProvider.GetQuotes(ctx, legacyReq)
	if err != nil {
		if isCancellationErr(err) || isCancellationErr(ctx.Err()) {
			return
		}
		writeJSON(w, http.StatusBadGateway, models.ErrorResponse{
			Error:    fmt.Sprintf("failed to retrieve quote: %v", err),
			Warnings: uniqueStrings(warnings),
		})
		return
	}

	now := time.Now()
	converted := make([]models.Quote, 0, len(legacyQuotes))
	for i, lq := range legacyQuotes {
		model := legacyQuoteToModel(lq, req, chain, chain, fromToken, toToken, resp.RequestID, i, now)
		model.Risk = risk.EvaluateQuote(model, req)
		converted = append(converted, model)
	}
	converted, blockedWarnings := filterBlockedQuotes(converted)
	warnings = append(warnings, blockedWarnings...)
	converted = applyRoutingStrategy(converted, req, &resp)
	resp.Quotes = converted
	quoteCacheStore.Store(resp.Quotes)
	resp.Warnings = uniqueStrings(append(resp.Warnings, warnings...))
	resp.BestQuoteID = bestExecutableQuoteID(converted)
	recordQuoteSnapshot(req, &resp)
	writeJSON(w, http.StatusOK, resp)
}

func handleSolanaSameChainQuotes(ctx context.Context, w http.ResponseWriter, req models.QuoteRequest, chain chains.Chain, fromToken, toToken tokens.Token, resp models.QuoteResponse) {
	if jupiterProvider == nil {
		resp.Warnings = append(resp.Warnings, "no same-chain Solana quote provider configured")
		writeJSON(w, http.StatusOK, resp)
		return
	}
	start := time.Now()
	quotes, warnings, err := jupiterProvider.GetQuotes(ctx, req, chain, chain, fromToken, toToken)
	appMetrics.ObserveProvider("jupiter", "quote", time.Since(start), err)
	if err != nil {
		if isCancellationErr(err) || isCancellationErr(ctx.Err()) {
			return
		}
		writeJSON(w, http.StatusBadGateway, models.ErrorResponse{
			Error:    fmt.Sprintf("failed to retrieve quote: %v", err),
			Warnings: uniqueStrings(warnings),
		})
		return
	}
	quotes, blockedWarnings := filterBlockedQuotes(quotes)
	warnings = append(warnings, blockedWarnings...)
	for i := range quotes {
		quotes[i].Risk = risk.EvaluateQuote(quotes[i], req)
	}
	quotes = applyRoutingStrategy(quotes, req, &resp)
	resp.Quotes = quotes
	if resp.Quotes == nil {
		resp.Quotes = []models.Quote{}
	}
	quoteCacheStore.Store(resp.Quotes)
	resp.Warnings = uniqueStrings(append(resp.Warnings, warnings...))
	resp.BestQuoteID = bestExecutableQuoteID(resp.Quotes)
	recordQuoteSnapshot(req, &resp)
	writeJSON(w, http.StatusOK, resp)
}

func handleCrossChainQuotes(ctx context.Context, w http.ResponseWriter, req models.QuoteRequest, fromChain, toChain chains.Chain, fromToken, toToken tokens.Token, resp models.QuoteResponse) {
	if !crossChainAggregator.HasProviders() {
		resp.Warnings = append(resp.Warnings, "no cross-chain providers configured yet")
		writeJSON(w, http.StatusOK, resp)
		return
	}
	quotes, warnings, err := crossChainAggregator.GetQuotes(ctx, req, fromChain, toChain, fromToken, toToken)
	if err != nil {
		if isCancellationErr(err) || isCancellationErr(ctx.Err()) {
			return
		}
		if errors.Is(err, models.ErrNoRoute) {
			// Routing gaps are a normal answer for unsupported pairs: return an
			// empty quote list with provider notices instead of a 502 that
			// proxies and CDNs replace with an opaque error page.
			resp.Warnings = uniqueStrings(append(resp.Warnings, warnings...))
			if len(resp.Warnings) == 0 {
				resp.Warnings = append(resp.Warnings, "no cross-chain route is available for this pair with the configured providers")
			}
			writeJSON(w, http.StatusOK, resp)
			return
		}
		writeJSON(w, http.StatusBadGateway, models.ErrorResponse{
			Error:    fmt.Sprintf("failed to retrieve cross-chain quote: %v", err),
			Warnings: uniqueStrings(warnings),
		})
		return
	}
	quotes, blockedWarnings := filterBlockedQuotes(quotes)
	warnings = append(warnings, blockedWarnings...)
	for i := range quotes {
		quotes[i].Risk = risk.EvaluateQuote(quotes[i], req)
	}
	quotes = applyRoutingStrategy(quotes, req, &resp)
	resp.Quotes = quotes
	if resp.Quotes == nil {
		resp.Quotes = []models.Quote{}
	}
	quoteCacheStore.Store(resp.Quotes)
	resp.Warnings = uniqueStrings(append(resp.Warnings, warnings...))
	resp.BestQuoteID = bestExecutableQuoteID(resp.Quotes)
	recordQuoteSnapshot(req, &resp)
	writeJSON(w, http.StatusOK, resp)
}

func resolveRequestChain(chainID, network, legacyChainID string) (chains.Chain, bool) {
	for _, candidate := range []string{chainID, network, legacyChainID} {
		candidate = strings.TrimSpace(candidate)
		if candidate == "" {
			continue
		}
		if c, ok := chains.Resolve(candidate); ok {
			return c, true
		}
	}
	if network = strings.TrimSpace(network); network != "" {
		if id, ok := chainIDFromNetwork(network); ok {
			if c, ok := chains.ByEVMChainID(id); ok {
				return c, true
			}
		}
	}
	return chains.Chain{}, false
}

func legacyTickerForToken(t tokens.Token) string {
	sym := strings.ToUpper(strings.TrimSpace(t.Symbol))
	if sym == "CBBTC" {
		return "WBTC"
	}
	return sym
}

func legacySupportsToken(chain chains.Chain, t tokens.Token) error {
	if chain.Family != chains.FamilyEVM {
		return fmt.Errorf("token %s on %s is not supported by EVM DEX providers", t.Symbol, chain.Name)
	}
	sym := legacyTickerForToken(t)
	norm := normalizeQuoteSymbol(sym)
	if t.IsNative() && norm != "ETH" {
		return fmt.Errorf("native token %s on %s is not supported by legacy DEX providers yet", t.Symbol, chain.Name)
	}
	if _, err := zeroXTokenAddress(chain.EVMChainID, norm); err != nil {
		return fmt.Errorf("token %s on %s is not supported by legacy DEX providers yet", t.Symbol, chain.Name)
	}
	if t.Decimals != tokenDecimalsForChain(chain.EVMChainID, norm) {
		return fmt.Errorf("token %s on %s has %d decimals but legacy provider mapping expects %d", t.Symbol, chain.Name, t.Decimals, tokenDecimalsForChain(chain.EVMChainID, norm))
	}
	return nil
}

func legacyQuoteToModel(lq Quote, req models.QuoteRequest, fromChain, toChain chains.Chain, fromToken, toToken tokens.Token, requestID string, index int, now time.Time) models.Quote {
	provider := strings.TrimSpace(lq.Provider)
	if provider == "" {
		provider = "unknown"
	}
	providerType := "dex"
	executable := true
	var quoteWarnings []string
	risk := models.RiskAssessment{Level: "low"}
	if strings.EqualFold(provider, "MockHTTP") || strings.EqualFold(provider, "mock") {
		providerType = "mock"
		executable = false
		risk = models.RiskAssessment{Level: "high", Flags: []string{"mock_provider"}}
		quoteWarnings = append(quoteWarnings, "mock quote is not executable")
	}

	amountIn := normalizeLegacyAmount(lq.AmountFrom, fromToken.Decimals, req.Amount)
	amountOut := normalizeLegacyAmount(lq.AmountTo, toToken.Decimals, "")
	amountInBase := legacyBaseUnits(lq.AmountFrom, amountIn, fromToken.Decimals)
	amountOutBase := legacyBaseUnits(lq.AmountTo, amountOut, toToken.Decimals)

	fees := models.FeeBreakdown{GasRaw: strings.TrimSpace(lq.Waste)}
	if strings.EqualFold(provider, "paraswap") {
		if _, err := pricing.Compare(fees.GasRaw, "0"); err == nil {
			fees.GasUSD = fees.GasRaw
		}
	}

	fixed := strings.EqualFold(strings.TrimSpace(lq.Fixed), "true")
	etaSeconds := int(lq.Eta * 60)
	if etaSeconds < 0 {
		etaSeconds = 0
	}

	expires := now.Add(30 * time.Second)
	q := models.Quote{
		ID:                 fmt.Sprintf("Q-%s-%d", strings.TrimPrefix(requestID, "RQ-"), index),
		Provider:           provider,
		ProviderType:       providerType,
		Executable:         executable,
		Fixed:              fixed,
		KycRating:          strings.TrimSpace(lq.Kycrating),
		FromChainID:        fromChain.ID,
		ToChainID:          toChain.ID,
		FromToken:          tokenRef(fromToken),
		ToToken:            tokenRef(toToken),
		AmountIn:           amountIn,
		AmountInBaseUnits:  amountInBase,
		AmountOut:          amountOut,
		AmountOutBaseUnits: amountOutBase,
		AmountInUSD:        strings.TrimSpace(lq.AmountFromUSD),
		AmountOutUSD:       strings.TrimSpace(lq.AmountToUSD),
		NetAmountOutUSD:    strings.TrimSpace(lq.AmountToUSD),
		Fees:               fees,
		ETA:                etaSeconds,
		Route: []models.RouteStep{{
			Type:        "swap",
			Provider:    provider,
			FromChainID: fromChain.ID,
			ToChainID:   toChain.ID,
			FromToken:   fromToken.Symbol,
			ToToken:     toToken.Symbol,
			AmountIn:    amountIn,
			AmountOut:   amountOut,
			ETA:         etaSeconds,
		}},
		Risk:      risk,
		Warnings:  quoteWarnings,
		ExpiresAt: &expires,
	}
	if raw, err := json.Marshal(lq); err == nil {
		q.Raw = raw
	}
	_ = req
	return q
}

func normalizeLegacyAmount(raw string, decimals int, fallback string) string {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return strings.TrimSpace(fallback)
	}
	if pricing.IsBaseUnits(raw) {
		if s, err := pricing.BaseUnitsToDecimal(raw, decimals); err == nil {
			return s
		}
		return raw
	}
	if s, err := pricing.NormalizeDecimalString(raw); err == nil {
		return s
	}
	return raw
}

func legacyBaseUnits(raw, normalized string, decimals int) string {
	raw = strings.TrimSpace(raw)
	if pricing.IsBaseUnits(raw) {
		return raw
	}
	if normalized == "" {
		return ""
	}
	if s, err := pricing.DecimalToBaseUnits(normalized, decimals); err == nil {
		return s
	}
	return ""
}

// applyRoutingStrategy ranks quotes according to the requested strategy and
// records the effective strategy and recommendation reason on the response.
func applyRoutingStrategy(quotes []models.Quote, req models.QuoteRequest, resp *models.QuoteResponse) []models.Quote {
	strategy, ok := routing.Parse(req.Strategy)
	if !ok {
		strategy = routing.BestOutput
	}
	var scores map[string]float64
	if strategy == routing.LowestRisk {
		scores = currentProviderScoreMap()
	}
	reason := routing.Sort(quotes, strategy, scores)
	if resp != nil {
		resp.Strategy = strategy.String()
		resp.StrategyReason = reason
	}
	return quotes
}

func bestExecutableQuoteID(quotes []models.Quote) string {
	for _, q := range quotes {
		if q.Executable {
			return q.ID
		}
	}
	return ""
}

func tokenRef(t tokens.Token) models.TokenRef {
	return models.TokenRef{
		ChainID:  t.ChainID,
		Address:  t.Address,
		Symbol:   t.Symbol,
		Name:     t.Name,
		Decimals: t.Decimals,
	}
}

func firstNonEmpty(values ...string) string {
	for _, v := range values {
		if s := strings.TrimSpace(v); s != "" {
			return s
		}
	}
	return ""
}

func writeJSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(payload)
}

func writeJSONError(w http.ResponseWriter, status int, message string) {
	writeJSON(w, status, models.ErrorResponse{Error: message})
}
