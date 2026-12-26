package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net/http"
	"os"
	"strconv"
	"strings"
	"sync"
	"time"
	"unicode"

	"github.com/lfaoro/swap/internal/directswap"
	"github.com/lfaoro/swap/internal/metrics"
	"github.com/lfaoro/swap/internal/models"
	"github.com/lfaoro/swap/internal/pricing"
	"github.com/lfaoro/swap/internal/quotehistory"
	"github.com/lfaoro/swap/internal/tokens"
)

var (
	directSwapRegistry *directswap.Registry
	directOrderStore   *directswap.Store
)

func directEnvKey(name string) string {
	var b strings.Builder
	for _, r := range strings.ToUpper(strings.TrimSpace(name)) {
		if unicode.IsLetter(r) || unicode.IsDigit(r) {
			b.WriteRune(r)
		} else {
			b.WriteByte('_')
		}
	}
	return b.String()
}

func validDirectProviderName(name string) bool {
	if name == "" || len(name) > 32 {
		return false
	}
	for i, r := range name {
		switch {
		case r >= 'a' && r <= 'z', r >= '0' && r <= '9':
			continue
		case (r == '-' || r == '_') && i > 0:
			continue
		default:
			return false
		}
	}
	return true
}

func parseDirectProviderNames(raw string) []string {
	parts := strings.FieldsFunc(strings.ToLower(strings.TrimSpace(raw)), func(r rune) bool {
		switch r {
		case ',', ';', ' ', '\t', '\n':
			return true
		default:
			return false
		}
	})
	out := make([]string, 0, len(parts))
	seen := map[string]bool{}
	for _, part := range parts {
		name := strings.TrimSpace(part)
		if name == "" || seen[name] {
			continue
		}
		if !validDirectProviderName(name) {
			log.Printf("direct provider %q skipped: invalid name", name)
			continue
		}
		seen[name] = true
		out = append(out, name)
	}
	return out
}

func directProviderTimeoutFromEnv() time.Duration {
	raw := strings.TrimSpace(os.Getenv("SWAP_DIRECT_TIMEOUT_SECONDS"))
	if raw == "" {
		return 15 * time.Second
	}
	seconds, err := strconv.Atoi(raw)
	if err != nil || seconds <= 0 || seconds > 120 {
		return 15 * time.Second
	}
	return time.Duration(seconds) * time.Second
}

func newDirectSwapRegistryFromEnv() *directswap.Registry {
	names := parseDirectProviderNames(os.Getenv("SWAP_DIRECT_PROVIDERS"))
	timeout := directProviderTimeoutFromEnv()
	providers := make([]directswap.Provider, 0, len(names))
	for _, name := range names {
		if name == "sideshift" {
			provider, err := directswap.NewSideShiftProvider(directswap.SideShiftConfig{
				BaseURL:     strings.TrimSpace(os.Getenv("SWAP_SIDESHIFT_BASE_URL")),
				AffiliateID: strings.TrimSpace(os.Getenv("SWAP_SIDESHIFT_AFFILIATE_ID")),
				SecretKey:   strings.TrimSpace(os.Getenv("SWAP_SIDESHIFT_SECRET_KEY")),
				Timeout:     timeout,
			})
			if err != nil {
				log.Printf("direct provider %s skipped: %v", name, err)
				continue
			}
			providers = append(providers, provider)
			continue
		}
		if name == "changenow" {
			provider, err := directswap.NewChangeNOWProvider(directswap.ChangeNOWConfig{
				BaseURL: strings.TrimSpace(os.Getenv("SWAP_CHANGENOW_BASE_URL")),
				APIKey:  strings.TrimSpace(os.Getenv("SWAP_CHANGENOW_API_KEY")),
				Timeout: timeout,
			})
			if err != nil {
				log.Printf("direct provider %s skipped: %v", name, err)
				continue
			}
			providers = append(providers, provider)
			continue
		}
		key := directEnvKey(name)
		baseURL := strings.TrimSpace(os.Getenv("SWAP_DIRECT_URL_" + key))
		if baseURL == "" {
			log.Printf("direct provider %s skipped: SWAP_DIRECT_URL_%s is empty", name, key)
			continue
		}
		provider, err := directswap.NewHTTPProvider(directswap.HTTPProviderConfig{
			Name:    name,
			BaseURL: baseURL,
			APIKey:  strings.TrimSpace(os.Getenv("SWAP_DIRECT_API_KEY_" + key)),
			Timeout: timeout,
		})
		if err != nil {
			log.Printf("direct provider %s skipped: %v", name, err)
			continue
		}
		providers = append(providers, provider)
	}
	registry := directswap.NewRegistry(providers...)
	if len(providers) == 0 {
		log.Printf("direct transfer providers: none configured (set SWAP_DIRECT_PROVIDERS and SWAP_DIRECT_URL_<NAME>)")
	} else {
		log.Printf("direct transfer providers: %v", registry.Names())
	}
	return registry
}

func newDirectOrderStoreFromEnv() *directswap.Store {
	opts := directswap.StoreOptions{
		Path: strings.TrimSpace(os.Getenv("SWAP_DIRECT_ORDERS_FILE")),
		Max:  directswap.DefaultMaxOrders,
		TTL:  directswap.DefaultOrderTTL,
	}
	if raw := strings.TrimSpace(os.Getenv("SWAP_DIRECT_ORDERS_MAX")); raw != "" {
		if v, err := strconv.Atoi(raw); err == nil && v > 0 {
			opts.Max = v
		}
	}
	if raw := strings.TrimSpace(os.Getenv("SWAP_DIRECT_ORDER_TTL_HOURS")); raw != "" {
		if v, err := strconv.Atoi(raw); err == nil && v > 0 {
			opts.TTL = time.Duration(v) * time.Hour
		}
	}
	store, err := directswap.NewStore(opts)
	if err != nil {
		log.Printf("direct order store %q unavailable (%v); using in-memory store", opts.Path, err)
		opts.Path = ""
		store, _ = directswap.NewStore(opts)
	}
	if opts.Path != "" {
		log.Printf("direct order store: %s (max=%d)", opts.Path, opts.Max)
	} else {
		log.Printf("direct order store: in-memory (max=%d)", opts.Max)
	}
	return store
}

type directProviderInfo struct {
	Name           string `json:"name"`
	Status         string `json:"status"`
	Custodial      bool   `json:"custodial"`
	DirectTransfer bool   `json:"direct_transfer"`
}

type directProvidersResponse struct {
	Providers   []directProviderInfo `json:"providers"`
	Disclosures []string             `json:"disclosures"`
}

func directProvidersHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeJSONError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}
	providers := []directProviderInfo{}
	if directSwapRegistry != nil {
		for _, name := range directSwapRegistry.Names() {
			status := "active"
			if isProviderBlocked(name) {
				status = "disabled"
			}
			providers = append(providers, directProviderInfo{
				Name:           name,
				Status:         status,
				Custodial:      true,
				DirectTransfer: true,
			})
		}
	}
	writeJSON(w, http.StatusOK, directProvidersResponse{
		Providers:   providers,
		Disclosures: directswap.Disclosures(),
	})
}

type directSwapRequest struct {
	FromChainID    string `json:"from_chain_id"`
	ToChainID      string `json:"to_chain_id"`
	FromToken      string `json:"from_token"`
	ToToken        string `json:"to_token"`
	Amount         string `json:"amount"`
	Recipient      string `json:"recipient,omitempty"`
	RefundTo       string `json:"refund_to,omitempty"`
	Provider       string `json:"provider,omitempty"`
	IdempotencyKey string `json:"idempotency_key,omitempty"`
}

type directQuotesResponse struct {
	RequestID    string             `json:"request_id,omitempty"`
	FromChainID  string             `json:"from_chain_id"`
	ToChainID    string             `json:"to_chain_id"`
	FromToken    models.TokenRef    `json:"from_token"`
	ToToken      models.TokenRef    `json:"to_token"`
	Amount       string             `json:"amount"`
	Quotes       []directswap.Quote `json:"quotes"`
	BestProvider string             `json:"best_provider,omitempty"`
	Disclosures  []string           `json:"disclosures"`
	Warnings     []string           `json:"warnings,omitempty"`
}

type directOrderResponse struct {
	RequestID   string           `json:"request_id,omitempty"`
	Order       directswap.Order `json:"order"`
	Disclosures []string         `json:"disclosures"`
	Warnings    []string         `json:"warnings,omitempty"`
	Replayed    bool             `json:"replayed,omitempty"`
}

// directOrderIdempotencyLocks serializes in-flight order creation per
// idempotency key.
var directOrderIdempotencyLocks = struct {
	sync.Mutex
	locks map[string]*directOrderIdempotencyLock
}{locks: map[string]*directOrderIdempotencyLock{}}

type directOrderIdempotencyLock struct {
	mu   sync.Mutex
	refs int
}

func lockIdempotencyKey(key string) func() {
	key = strings.TrimSpace(key)
	if key == "" {
		return func() {}
	}
	group := &directOrderIdempotencyLocks
	group.Lock()
	lock := group.locks[key]
	if lock == nil {
		lock = &directOrderIdempotencyLock{}
		group.locks[key] = lock
	}
	lock.refs++
	group.Unlock()

	lock.mu.Lock()
	return func() {
		lock.mu.Unlock()
		group.Lock()
		lock.refs--
		if lock.refs == 0 {
			delete(group.locks, key)
		}
		group.Unlock()
	}
}

// normalizeIdempotencyKey trims and validates a client idempotency key. An
// empty key disables idempotent replay and returns ("", true).
func normalizeIdempotencyKey(raw string) (string, bool) {
	key := strings.TrimSpace(raw)
	if key == "" {
		return "", true
	}
	if len(key) > 128 {
		return "", false
	}
	for _, r := range key {
		switch {
		case r >= 'a' && r <= 'z', r >= 'A' && r <= 'Z', r >= '0' && r <= '9':
		case r == '.', r == '_', r == ':', r == '-':
		default:
			return "", false
		}
	}
	return key, true
}

// directOrderMatchesRequest reports whether a stored order represents the
// same request as resolved (same route, amount, recipient and refund address).
func directOrderMatchesRequest(order directswap.Order, resolved directswap.ResolvedRequest, provider string) bool {
	if order.FromChainID != resolved.FromChain.ID || order.ToChainID != resolved.ToChain.ID {
		return false
	}
	if !strings.EqualFold(strings.TrimSpace(order.FromToken.Address), strings.TrimSpace(resolved.FromToken.Address)) {
		return false
	}
	if !strings.EqualFold(strings.TrimSpace(order.ToToken.Address), strings.TrimSpace(resolved.ToToken.Address)) {
		return false
	}
	if !strings.EqualFold(strings.TrimSpace(order.Recipient), strings.TrimSpace(resolved.Recipient)) {
		return false
	}
	if !strings.EqualFold(strings.TrimSpace(order.RefundTo), strings.TrimSpace(resolved.RefundTo)) {
		return false
	}
	if p := strings.ToLower(strings.TrimSpace(provider)); p != "" && !strings.EqualFold(order.Provider, p) {
		return false
	}
	cmp, err := pricing.Compare(order.AmountIn, resolved.Amount)
	if err != nil || cmp != 0 {
		return false
	}
	return true
}

func resolveDirectRequest(w http.ResponseWriter, input directSwapRequest, requireRecipient bool) (directswap.ResolvedRequest, bool) {
	fromChain, ok := resolveRequestChain(input.FromChainID, "", "")
	if !ok {
		writeJSONError(w, http.StatusBadRequest, "missing or unsupported from_chain_id (e.g. eip155:1, solana, tron:728126428, bip122:000000000019d6689c085ae165831e93)")
		return directswap.ResolvedRequest{}, false
	}
	toChain := fromChain
	if toInput := strings.TrimSpace(input.ToChainID); toInput != "" {
		resolved, ok := resolveRequestChain(toInput, "", "")
		if !ok {
			writeJSONError(w, http.StatusBadRequest, fmt.Sprintf("unsupported to_chain_id %q", toInput))
			return directswap.ResolvedRequest{}, false
		}
		toChain = resolved
	}

	fromTokenID := strings.TrimSpace(input.FromToken)
	toTokenID := strings.TrimSpace(input.ToToken)
	if fromTokenID == "" || toTokenID == "" {
		writeJSONError(w, http.StatusBadRequest, "from_token and to_token are required")
		return directswap.ResolvedRequest{}, false
	}
	fromToken, ok := tokens.Find(fromChain.ID, fromTokenID)
	if !ok {
		writeJSONError(w, http.StatusBadRequest, fmt.Sprintf("unsupported from_token %q on chain %s", fromTokenID, fromChain.ID))
		return directswap.ResolvedRequest{}, false
	}
	toToken, ok := tokens.Find(toChain.ID, toTokenID)
	if !ok {
		writeJSONError(w, http.StatusBadRequest, fmt.Sprintf("unsupported to_token %q on chain %s", toTokenID, toChain.ID))
		return directswap.ResolvedRequest{}, false
	}
	if fromChain.ID == toChain.ID && strings.EqualFold(fromToken.Address, toToken.Address) {
		writeJSONError(w, http.StatusBadRequest, "from_token and to_token must differ")
		return directswap.ResolvedRequest{}, false
	}

	amount, err := pricing.ValidatePositive(input.Amount)
	if err != nil {
		writeJSONError(w, http.StatusBadRequest, "amount must be a positive decimal number")
		return directswap.ResolvedRequest{}, false
	}

	recipient := strings.TrimSpace(input.Recipient)
	if recipient == "" {
		if requireRecipient {
			writeJSONError(w, http.StatusBadRequest, "recipient is required for direct transfer orders")
			return directswap.ResolvedRequest{}, false
		}
	} else if !validAddressForFamily(toChain.Family, recipient) {
		writeJSONError(w, http.StatusBadRequest, fmt.Sprintf("recipient must be a valid %s address", toChain.Family))
		return directswap.ResolvedRequest{}, false
	}

	refundTo := strings.TrimSpace(input.RefundTo)
	if refundTo != "" && !validAddressForFamily(fromChain.Family, refundTo) {
		writeJSONError(w, http.StatusBadRequest, fmt.Sprintf("refund_to must be a valid %s address", fromChain.Family))
		return directswap.ResolvedRequest{}, false
	}

	return directswap.ResolvedRequest{
		FromChain: fromChain,
		ToChain:   toChain,
		FromToken: fromToken,
		ToToken:   toToken,
		Amount:    amount,
		Recipient: recipient,
		RefundTo:  refundTo,
	}, true
}

func directAllowedProviders() ([]directswap.Provider, []string) {
	if directSwapRegistry == nil {
		return nil, nil
	}
	providers := make([]directswap.Provider, 0, len(directSwapRegistry.Names()))
	var warnings []string
	for _, provider := range directSwapRegistry.List() {
		name := strings.ToLower(strings.TrimSpace(provider.Name()))
		if isProviderBlocked(name) {
			warnings = append(warnings, fmt.Sprintf("direct provider %s is disabled and was excluded from quotes", name))
			continue
		}
		providers = append(providers, provider)
	}
	return providers, warnings
}

type observedDirectProvider struct {
	directswap.Provider
}

func (p observedDirectProvider) Quote(ctx context.Context, req directswap.QuoteRequest) (directswap.ProviderQuote, error) {
	start := time.Now()
	quote, err := p.Provider.Quote(ctx, req)
	observeDirectProviderCall(p.Name(), "quote", start, err)
	return quote, err
}

// directProviderOutcome separates request-level rejections (amount limits,
// unsupported pairs) from availability errors in provider health metrics.
func directProviderOutcome(err error) string {
	switch {
	case err == nil:
		return metrics.ProviderOutcomeOK
	case directswap.IsBusinessError(err):
		return metrics.ProviderOutcomeBusiness
	default:
		return metrics.ProviderOutcomeError
	}
}

func observeDirectProviderCall(provider, operation string, start time.Time, err error) {
	if appMetrics == nil {
		return
	}
	appMetrics.ObserveProviderOutcome(provider, operation, time.Since(start), directProviderOutcome(err))
}

func observedDirectProviders(providers []directswap.Provider) []directswap.Provider {
	if appMetrics == nil || len(providers) == 0 {
		return providers
	}
	wrapped := make([]directswap.Provider, 0, len(providers))
	for _, provider := range providers {
		if provider == nil {
			continue
		}
		wrapped = append(wrapped, observedDirectProvider{Provider: provider})
	}
	return wrapped
}

func recordDirectQuoteSnapshot(reqID string, resolved directswap.ResolvedRequest, quotes []directswap.Quote, recordedAt time.Time) {
	store := quoteHistoryStore
	if store == nil || len(quotes) == 0 {
		return
	}
	observations := make([]quotehistory.Observation, 0, len(quotes))
	for _, quote := range quotes {
		var riskFlags []string
		if len(quote.Risk.Flags) > 0 {
			riskFlags = append([]string(nil), quote.Risk.Flags...)
		}
		observations = append(observations, quotehistory.Observation{
			Provider:     quote.Provider,
			ProviderType: quote.ProviderType,
			Executable:   quote.Executable,
			Fixed:        quote.Fixed,
			KycRating:    quote.KycRating,
			AmountOut:    quote.AmountOut,
			AmountOutUSD: quote.AmountOutUSD,
			ETA:          quote.ETA,
			RiskLevel:    quote.Risk.Level,
			RiskFlags:    riskFlags,
		})
	}
	snapshot := quotehistory.NewSnapshot(quotehistory.Snapshot{
		ID:          "DS-" + strings.TrimPrefix(reqID, "RQ-"),
		RecordedAt:  recordedAt,
		Source:      quotehistory.SourceDirect,
		FromChainID: resolved.FromChain.ID,
		ToChainID:   resolved.ToChain.ID,
		FromToken:   tokenRef(resolved.FromToken),
		ToToken:     tokenRef(resolved.ToToken),
		AmountIn:    resolved.Amount,
		Quotes:      observations,
	})
	if err := store.Record(snapshot); err != nil {
		log.Printf("direct quote history: record failed: %v", err)
	}
}

func directQuotesHandler(w http.ResponseWriter, r *http.Request) {
	reqID := newRequestID()
	w.Header().Set("X-Request-Id", reqID)
	ctx := directswap.WithUserIP(withRequestID(r.Context(), reqID), clientIP(r))

	if r.Method != http.MethodPost {
		writeJSONError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}
	r.Body = http.MaxBytesReader(w, r.Body, 16<<10)
	var input directSwapRequest
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		writeJSONError(w, http.StatusBadRequest, "invalid request body")
		return
	}
	resolved, ok := resolveDirectRequest(w, input, false)
	if !ok {
		return
	}

	providers, warnings := directAllowedProviders()
	quotes := []directswap.Quote{}
	if len(providers) == 0 {
		warnings = append(warnings, "no direct transfer providers are configured")
	} else {
		fetched, quoteWarnings := directswap.FetchQuotes(ctx, observedDirectProviders(providers), resolved)
		if fetched != nil {
			quotes = fetched
		}
		warnings = append(warnings, quoteWarnings...)
	}
	for i := range quotes {
		if strings.TrimSpace(quotes[i].AmountOutUSD) == "" {
			quotes[i].AmountOutUSD = estimateAmountOutUSD(
				resolved.FromChain.ID,
				resolved.ToChain.ID,
				resolved.FromToken.Symbol,
				resolved.ToToken.Symbol,
				quotes[i].AmountOut,
			)
		}
	}
	recordDirectQuoteSnapshot(reqID, resolved, quotes, time.Now().UTC())
	bestProvider := ""
	if best := directswap.BestQuote(quotes); best != nil {
		bestProvider = best.Provider
	}

	writeJSON(w, http.StatusOK, directQuotesResponse{
		RequestID:    reqID,
		FromChainID:  resolved.FromChain.ID,
		ToChainID:    resolved.ToChain.ID,
		FromToken:    tokenRef(resolved.FromToken),
		ToToken:      tokenRef(resolved.ToToken),
		Amount:       resolved.Amount,
		Quotes:       quotes,
		BestProvider: bestProvider,
		Disclosures:  directswap.Disclosures(),
		Warnings:     uniqueStrings(warnings),
	})
}

func directOrdersHandler(w http.ResponseWriter, r *http.Request) {
	reqID := newRequestID()
	w.Header().Set("X-Request-Id", reqID)
	ctx := directswap.WithUserIP(withRequestID(r.Context(), reqID), clientIP(r))

	switch r.Method {
	case http.MethodPost:
		directOrderCreateHandler(w, r, ctx, reqID)
	case http.MethodGet:
		directOrderGetHandler(w, r, ctx, reqID)
	default:
		writeJSONError(w, http.StatusMethodNotAllowed, "method not allowed")
	}
}

func directOrderCreateHandler(w http.ResponseWriter, r *http.Request, ctx context.Context, reqID string) {
	r.Body = http.MaxBytesReader(w, r.Body, 16<<10)
	var input directSwapRequest
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		writeJSONError(w, http.StatusBadRequest, "invalid request body")
		return
	}
	idempotencyKey, ok := normalizeIdempotencyKey(firstNonEmpty(r.Header.Get("Idempotency-Key"), input.IdempotencyKey))
	if !ok {
		writeJSONError(w, http.StatusBadRequest, "idempotency key must be 1-128 characters of letters, digits, dot, underscore, colon or dash")
		return
	}
	resolved, ok := resolveDirectRequest(w, input, true)
	if !ok {
		return
	}
	// Serialize concurrent requests that share an idempotency key so a retry
	// or double submit cannot create two provider orders.
	unlock := lockIdempotencyKey(idempotencyKey)
	defer unlock()
	if idempotencyKey != "" && directOrderStore != nil {
		if existing, found := directOrderStore.FindByIdempotencyKey(idempotencyKey); found {
			if !directOrderMatchesRequest(existing, resolved, input.Provider) {
				writeJSONError(w, http.StatusConflict, "idempotency key was already used for a different direct transfer order; use a new key for a new order")
				return
			}
			writeJSON(w, http.StatusOK, directOrderResponse{
				RequestID:   reqID,
				Order:       existing,
				Disclosures: directswap.Disclosures(),
				Replayed:    true,
			})
			return
		}
	}
	if directSwapRegistry == nil || !directSwapRegistry.HasProviders() {
		writeJSONError(w, http.StatusServiceUnavailable, "direct transfer providers are not configured")
		return
	}

	providers, warnings := directAllowedProviders()
	selectedName := strings.ToLower(strings.TrimSpace(input.Provider))
	if selectedName != "" {
		if isProviderBlocked(selectedName) {
			writeJSONError(w, http.StatusBadRequest, fmt.Sprintf("direct provider %q is disabled", selectedName))
			return
		}
		filtered := make([]directswap.Provider, 0, 1)
		for _, provider := range providers {
			if strings.ToLower(strings.TrimSpace(provider.Name())) == selectedName {
				filtered = append(filtered, provider)
			}
		}
		if len(filtered) == 0 {
			writeJSONError(w, http.StatusBadRequest, fmt.Sprintf("unknown direct provider %q", input.Provider))
			return
		}
		providers = filtered
	}
	if len(providers) == 0 {
		writeJSONError(w, http.StatusServiceUnavailable, "no direct transfer providers are available")
		return
	}

	quotes, quoteWarnings := directswap.FetchQuotes(ctx, providers, resolved)
	warnings = append(warnings, quoteWarnings...)
	if ctx.Err() != nil {
		return
	}
	var selected *directswap.Quote
	if selectedName != "" {
		if len(quotes) > 0 && quotes[0].Executable {
			quote := quotes[0]
			selected = &quote
		}
	} else {
		selected = directswap.BestQuote(quotes)
	}
	if selected == nil {
		writeJSONError(w, http.StatusBadGateway, "no executable direct transfer quote is available")
		return
	}
	if err := directswap.ValidateAmount(*selected, resolved.Amount, resolved.FromToken.Symbol); err != nil {
		writeJSONError(w, http.StatusBadRequest, err.Error())
		return
	}

	provider, ok := directSwapRegistry.Get(selected.Provider)
	if !ok {
		writeJSONError(w, http.StatusBadGateway, fmt.Sprintf("direct provider %s is not configured", selected.Provider))
		return
	}
	orderStart := time.Now()
	providerOrder, err := provider.CreateOrder(ctx, directswap.ProviderOrderRequest{
		QuoteID:     selected.QuoteID,
		FromChainID: resolved.FromChain.ID,
		ToChainID:   resolved.ToChain.ID,
		FromToken:   resolved.FromToken.Address,
		ToToken:     resolved.ToToken.Address,
		FromSymbol:  resolved.FromToken.Symbol,
		ToSymbol:    resolved.ToToken.Symbol,
		FromNetwork: resolved.FromChain.ShortName,
		ToNetwork:   resolved.ToChain.ShortName,
		Amount:      resolved.Amount,
		Recipient:   resolved.Recipient,
		RefundTo:    resolved.RefundTo,
	})
	observeDirectProviderCall(selected.Provider, "order", orderStart, err)
	if err != nil {
		if isCancellationErr(err) || isCancellationErr(ctx.Err()) {
			return
		}
		writeJSONError(w, http.StatusBadGateway, fmt.Sprintf("failed to create direct transfer order with %s: %v", selected.Provider, err))
		return
	}
	warnings = append(warnings, providerOrder.Warnings...)

	order, err := directswap.BuildOrder(resolved, *selected, providerOrder, time.Now().UTC())
	if err != nil {
		writeJSONError(w, http.StatusBadGateway, err.Error())
		return
	}
	order.IdempotencyKey = idempotencyKey
	if strings.TrimSpace(order.AmountOutUSD) == "" {
		order.AmountOutUSD = estimateAmountOutUSD(
			order.FromChainID,
			order.ToChainID,
			order.FromToken.Symbol,
			order.ToToken.Symbol,
			order.AmountOut,
		)
	}
	if directOrderStore == nil {
		writeJSONError(w, http.StatusServiceUnavailable, "direct order store is not configured")
		return
	}
	created, err := directOrderStore.Create(order)
	if err != nil {
		if errors.Is(err, directswap.ErrOrderLimitReached) {
			writeJSONError(w, http.StatusServiceUnavailable, "direct order limit reached; try again later")
			return
		}
		log.Printf("direct order store create failed: %v", err)
		writeJSONError(w, http.StatusInternalServerError, "failed to store direct transfer order")
		return
	}

	writeJSON(w, http.StatusCreated, directOrderResponse{
		RequestID:   reqID,
		Order:       created,
		Disclosures: directswap.Disclosures(),
		Warnings:    uniqueStrings(warnings),
	})
}

func directOrderGetHandler(w http.ResponseWriter, r *http.Request, ctx context.Context, reqID string) {
	ctx = directswap.WithUserIP(ctx, clientIP(r))
	id := strings.TrimSpace(r.URL.Query().Get("id"))
	if id == "" {
		writeJSONError(w, http.StatusBadRequest, "id query parameter is required")
		return
	}
	if directOrderStore == nil {
		writeJSONError(w, http.StatusServiceUnavailable, "direct order store is not configured")
		return
	}
	order, ok := directOrderStore.Get(id)
	if !ok {
		writeJSONError(w, http.StatusNotFound, "direct order not found")
		return
	}

	now := time.Now().UTC()
	warnings := make([]string, 0, 2)
	changed := false
	if !directswap.IsTerminal(order.Status) {
		provider, found := directswap.Provider(nil), false
		if directSwapRegistry != nil {
			provider, found = directSwapRegistry.Get(order.Provider)
		}
		switch {
		case directSwapRegistry == nil:
			// No provider registry: rely on local expiry only.
		case !found:
			warnings = append(warnings, fmt.Sprintf("direct provider %s is not configured; showing last known order status", order.Provider))
		case isProviderBlocked(order.Provider):
			warnings = append(warnings, fmt.Sprintf("direct provider %s is disabled; showing last known order status", order.Provider))
		default:
			statusStart := time.Now()
			status, err := provider.OrderStatus(ctx, order.ProviderOrderID)
			observeDirectProviderCall(order.Provider, "status", statusStart, err)
			checked := now
			order.LastCheckedAt = &checked
			changed = true
			if err != nil {
				order.LastError = err.Error()
				warnings = append(warnings, fmt.Sprintf("failed to refresh order status: %v", err))
			} else {
				order.LastError = ""
				directswap.ApplyProviderStatus(&order, status, now)
				warnings = append(warnings, status.Warnings...)
			}
		}
		previousStatus := order.Status
		directswap.ApplyExpiry(&order, now)
		if order.Status != previousStatus {
			changed = true
		}
		if changed {
			if err := directOrderStore.Update(order); err != nil {
				log.Printf("direct order update failed for %s: %v", order.ID, err)
				warnings = append(warnings, "failed to persist order status update")
			}
		}
	}
	if len(warnings) == 0 && order.LastError != "" {
		warnings = append(warnings, "last status refresh failed: "+order.LastError)
	}

	writeJSON(w, http.StatusOK, directOrderResponse{
		RequestID:   reqID,
		Order:       order,
		Disclosures: directswap.Disclosures(),
		Warnings:    uniqueStrings(warnings),
	})
}
