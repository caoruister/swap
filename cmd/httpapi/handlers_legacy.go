package main

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"log"
	"math"
	"net/http"
	"os"
	"strconv"
	"strings"
	"sync"
	"time"
)

func rootHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	_, _ = w.Write([]byte("Swap HTTP backend is running.\n" +
		"Use /v1/coins, /v1/swaprate, /v1/swaptrade, /v1/swapstatus/stream.\n" +
		"Unified cross-chain API: /v1/chains, /v1/tokens, POST /v1/quotes.\n" +
		"Optional 0x provider environment variables:\n" +
		"  SWAP_QUOTE_PROVIDER=0x\n" +
		"    or multi-provider mode: SWAP_QUOTE_PROVIDER=0x,paraswap (also supports commas/pluses)\n" +
		"    external aliases are supported: SWAP_QUOTE_PROVIDER=0x,external:foo,external:bar\n" +
		"    built-in OpenOcean provider: SWAP_QUOTE_PROVIDER=openocean\n" +
		"      SWAP_QUOTE_URL_FOO=https://example-foo/quote-api  SWAP_QUOTE_API_KEY_FOO=<optional>\n" +
		"      SWAP_QUOTE_URL_BAR=https://example-bar/quote-api  SWAP_QUOTE_API_KEY_BAR=<optional>\n" +
		"      SWAP_QUOTE_PATH_FOO=/quote (optional, default /quote or SWAP_QUOTE_PATH)\n" +
		"      SWAP_QUOTE_PATH_BAR=/quote (optional, default /quote or SWAP_QUOTE_PATH)\n" +
		"      SWAP_QUOTE_TIMEOUT_MS_FOO=15000 (optional, alias timeout in ms)\n" +
		"      SWAP_QUOTE_TIMEOUT_MS_BAR=15000 (optional, alias timeout in ms)\n" +
		"      SWAP_QUOTE_TIMEOUT_MS=15000 (optional global external timeout in ms)\n" +
		"      SWAP_QUOTE_CIRCUIT_FAILS_FOO=3 (optional, consecutive fails before open)\n" +
		"      SWAP_QUOTE_CIRCUIT_COOLDOWN_MS_FOO=30000 (optional, open duration ms)\n" +
		"      SWAP_QUOTE_CIRCUIT_FAILS=3 (optional global default)\n" +
		"      SWAP_QUOTE_CIRCUIT_COOLDOWN_MS=30000 (optional global default)\n" +
		"  SWAP_0X_API_KEY=<your-0x-api-key>\n" +
		"  SWAP_0X_CHAIN_ID=1|10|137|42161|56|8453|43114 (default is 1)\n" +
		"    1=Ethereum  10=Optimism  137=Polygon  42161=Arbitrum\n" +
		"    56=BSC  8453=Base  43114=Avalanche\n" +
		"  SWAP_0X_TAKER=0x0000000000000000000000000000000000010000 (default valid Permit2 taker)\n" +
		"Optional ParaSwap provider environment variables:\n" +
		"  SWAP_PARASWAP_CHAIN_ID=1|10|137|42161|56|8453|43114 (default is 1)\n" +
		"Request body fields (override per-request):\n" +
		"  chain_id — chain override for /v1/swaprate when using 0x.\n" +
		"  taker   — Permit2 taker address override.\n" +
		"/v1/coins dynamic source variables:\n" +
		"  SWAP_COINS_SOURCE=coingecko|static (default coingecko)\n" +
		"  SWAP_COINS_LIMIT=1..250 (default 100)\n" +
		"  SWAP_COINS_CACHE_TTL=<duration> (default 10m)\n" +
		"Supported tokens: ETH, USDC, DAI, WBTC, USDT, LINK, UNI, AAVE, MATIC/POL, OP, ARB, SHIB, CRV (chain-specific mapping)"))
}

func healthzHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	_, _ = w.Write([]byte("ok"))
}

// providerHealthHandler probes each active provider with a lightweight quote request
// and returns per-provider status (ok/error/unknown) plus latency.
func providerHealthHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	ctx, cancel := context.WithTimeout(r.Context(), 8*time.Second)
	defer cancel()

	type providerStatus struct {
		Status    string `json:"status"`
		Error     string `json:"error,omitempty"`
		LatencyMs int64  `json:"latency_ms,omitempty"`
	}

	result := make(map[string]providerStatus)
	okCount := 0
	total := 0

	// Resolve the current active providers
	providers := resolveActiveProviders()

	var mu sync.Mutex
	var wg sync.WaitGroup
	probeReq := SwapRateRequest{
		TickerFrom: "ETH",
		TickerTo:   "USDC",
		AmountFrom: "0.000001",
	}

	for _, np := range providers {
		np := np
		total++
		wg.Add(1)
		go func() {
			defer wg.Done()
			start := time.Now()
			_, _, err := np.provider.GetQuotes(ctx, probeReq)
			elapsed := time.Since(start).Milliseconds()

			mu.Lock()
			defer mu.Unlock()

			ps := providerStatus{}
			if err != nil {
				if isCancellationErr(err) {
					ps.Status = "timeout"
					ps.Error = firstLine(err.Error(), 200)
				} else {
					ps.Status = "error"
					ps.Error = firstLine(err.Error(), 200)
				}
			} else {
				ps.Status = "ok"
				ps.LatencyMs = elapsed
				okCount++
			}
			result[np.name] = ps
		}()
	}

	wg.Wait()

	// Fill "unknown" for any missing names
	for _, np := range providers {
		if _, exists := result[np.name]; !exists {
			result[np.name] = providerStatus{Status: "unknown", Error: "no response received"}
		}
	}

	out := map[string]any{
		"providers": result,
		"ok":        okCount,
		"total":     total,
	}

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(out)
}

// resolveActiveProviders returns the currently configured named providers.
func resolveActiveProviders() []namedQuoteProvider {
	switch p := quoteProvider.(type) {
	case *MultiQuoteProvider:
		out := make([]namedQuoteProvider, len(p.providers))
		copy(out, p.providers)
		return out
	default:
		raw := strings.TrimSpace(os.Getenv("SWAP_QUOTE_PROVIDER"))
		names := parseProviderList(raw)
		for _, name := range names {
			return []namedQuoteProvider{{name: name, provider: p}}
		}
		return nil
	}
}

func firstLine(s string, maxLen int) string {
	if idx := strings.IndexAny(s, "\r\n"); idx >= 0 {
		s = s[:idx]
	}
	s = strings.TrimSpace(s)
	if len(s) > maxLen {
		return s[:maxLen-3] + "..."
	}
	return s
}

func swapRateHandler(w http.ResponseWriter, r *http.Request) {
	reqID := newRequestID()
	w.Header().Set("X-Request-Id", reqID)
	ctx := withRequestID(r.Context(), reqID)

	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	r.Body = http.MaxBytesReader(w, r.Body, 64<<10)
	var req SwapRateRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "invalid request", http.StatusBadRequest)
		return
	}
	req.TickerFrom = strings.TrimSpace(req.TickerFrom)
	req.TickerTo = strings.TrimSpace(req.TickerTo)
	req.AmountFrom = strings.TrimSpace(req.AmountFrom)

	if req.TickerFrom == "" || req.TickerTo == "" {
		http.Error(w, "missing ticker_from or ticker_to", http.StatusBadRequest)
		return
	}
	if strings.EqualFold(req.TickerFrom, req.TickerTo) {
		http.Error(w, "ticker_from and ticker_to must differ", http.StatusBadRequest)
		return
	}
	if req.AmountFrom == "" {
		http.Error(w, "amount_from is required", http.StatusBadRequest)
		return
	}
	req.ChainID = strings.TrimSpace(req.ChainID)
	if req.ChainID != "" {
		if _, ok := supportedZeroXChains[req.ChainID]; !ok {
			http.Error(w, fmt.Sprintf("unsupported chain_id; supported values are %s", strings.Join(supportedZeroXChainsList(), ", ")), http.StatusBadRequest)
			return
		}
	}
	if _, err := parsePositiveAmount(req.AmountFrom); err != nil {
		http.Error(w, "amount_from must be a positive number", http.StatusBadRequest)
		return
	}

	quotes, warnings, err := quoteProvider.GetQuotes(ctx, req)
	if err != nil {
		if isCancellationErr(err) || isCancellationErr(ctx.Err()) {
			if isDebugEnabled() {
				log.Printf("swaprate: request_id=%s request canceled: %s err=%v ctx=%v", reqID, quoteRequestDebugFields(req), err, ctx.Err())
			}
			return
		}
		log.Printf("swaprate: request_id=%s provider error: %v", reqID, err)
		http.Error(w, fmt.Sprintf("failed to retrieve quote: %v", err), http.StatusBadGateway)
		return
	}

	out := SwapRateResponse{
		TickerFrom: req.TickerFrom,
		TickerTo:   req.TickerTo,
		Quotes:     quotes,
		Warnings:   warnings,
	}
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(out)
}

func swapTradeHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	r.Body = http.MaxBytesReader(w, r.Body, 64<<10)
	var req SwapTradeRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "invalid request", http.StatusBadRequest)
		return
	}

	tradeID := req.ID
	if tradeID == "" {
		tradeID = newTradeID()
	}
	if req.Provider == "" {
		req.Provider = "MockHTTP"
	}

	trades.Lock()
	trades.data[tradeID] = &tradeRecord{
		request:     req,
		createdAt:   time.Now(),
		status:      "waiting",
		addressTo:   req.Address,
		addressUser: req.Address,
	}
	trades.Unlock()

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(SwapTradeResponse{Status: "ok", TradeId: tradeID})
}

func swapStatusStreamHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	tradeID := r.URL.Query().Get("tradeid")
	if tradeID == "" {
		http.Error(w, "tradeid required", http.StatusBadRequest)
		return
	}

	trades.Lock()
	trade, ok := trades.data[tradeID]
	trades.Unlock()
	if !ok {
		http.Error(w, "trade not found", http.StatusNotFound)
		return
	}

	flusher, ok := w.(http.Flusher)
	if !ok {
		http.Error(w, "streaming unsupported", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-cache")

	statuses := []string{"waiting", "confirming", "sending", "finished"}
	for i, status := range statuses {
		trade.status = status
		event := SwapStatusEvent{
			Status:          status,
			TradeId:         tradeID,
			Date:            time.Now().Format(time.RFC3339),
			Provider:        trade.request.Provider,
			Fixed:           status != "waiting",
			Payment:         trade.request.Payment,
			TickerFrom:      trade.request.TickerFrom,
			TickerTo:        trade.request.TickerTo,
			CoinFrom:        coinName(trade.request.TickerFrom),
			CoinTo:          coinName(trade.request.TickerTo),
			NetworkFrom:     trade.request.NetworkFrom,
			NetworkTo:       trade.request.NetworkTo,
			AmountFrom:      parseAmount(trade.request.AmountFrom),
			AmountTo:        parseAmount(trade.request.AmountTo),
			AddressProvider: trade.addressTo,
			AddressUser:     trade.addressUser,
		}
		_ = json.NewEncoder(w).Encode(event)
		flusher.Flush()
		if i == len(statuses)-1 {
			return
		}
		time.Sleep(2 * time.Second)
	}
}

func buildQuote(req SwapRateRequest) Quote {
	amountFrom := parseAmount(req.AmountFrom)
	amountTo := parseAmount(req.AmountTo)
	if amountTo == 0 {
		amountTo = amountFrom * 50000
	}
	if amountFrom == 0 {
		amountFrom = 0.0001
		if req.Payment {
			amountTo = 1
		}
	}

	return Quote{
		Provider:      "MockHTTP",
		AmountTo:      fmt.Sprintf("%.6f", amountTo),
		AmountToUSD:   fmt.Sprintf("%.2f", amountTo*20000),
		AmountFrom:    fmt.Sprintf("%.8f", amountFrom),
		AmountFromUSD: fmt.Sprintf("%.2f", amountFrom*20000),
		Fixed:         "True",
		Kycrating:     "A",
		Eta:           5,
		Waste:         "0.5",
	}
}

func newTradeID() string {
	buf := make([]byte, 6)
	_, _ = rand.Read(buf)
	return fmt.Sprintf("TR-%s", hex.EncodeToString(buf))
}

func newRequestID() string {
	buf := make([]byte, 6)
	_, _ = rand.Read(buf)
	return fmt.Sprintf("RQ-%s", hex.EncodeToString(buf))
}

func withRequestID(ctx context.Context, reqID string) context.Context {
	if strings.TrimSpace(reqID) == "" {
		return ctx
	}
	return context.WithValue(ctx, requestIDContextKey{}, reqID)
}

func requestIDFromContext(ctx context.Context) string {
	if ctx == nil {
		return ""
	}
	v := ctx.Value(requestIDContextKey{})
	id, _ := v.(string)
	return strings.TrimSpace(id)
}

func coinName(ticker string) string {
	for _, c := range coins {
		if c.Ticker == ticker {
			return c.Name
		}
	}
	return ticker
}

func parseAmount(value string) float64 {
	if value == "" {
		return 0
	}
	f, err := strconv.ParseFloat(value, 64)
	if err != nil {
		return 0
	}
	return math.Round(f*1e8) / 1e8
}

func parsePositiveAmount(value string) (float64, error) {
	if value == "" {
		return 0, fmt.Errorf("empty amount")
	}
	amt, err := strconv.ParseFloat(value, 64)
	if err != nil || amt <= 0 {
		return 0, fmt.Errorf("invalid positive amount")
	}
	return amt, nil
}

func isValidEthAddress(value string) bool {
	if !strings.HasPrefix(value, "0x") {
		return false
	}
	if len(value) != 42 {
		return false
	}
	_, err := hex.DecodeString(value[2:])
	return err == nil
}
