package main

import (
	"log"
	"net/http"
	"os"
	"strings"
	"time"
)

func main() {
	quoteProvider = newQuoteProvider()

	// Run startup self-check to verify provider availability
	quoteProvider = runProviderSelfCheck(quoteProvider)

	crossChainAggregator = newCrossChainAggregatorFromEnv()
	crossChainAggregator.SetObserver(appMetrics.ObserveProvider)
	jupiterProvider = newJupiterProviderFromEnv()
	trackingService = newTrackingServiceFromEnv()
	quoteHistoryStore = newQuoteHistoryStoreFromEnv()
	apiRateLimiter = newRateLimiterFromEnv()
	defaultRPM := 0
	if apiRateLimiter != nil {
		defaultRPM = apiRateLimiter.Limit()
	}
	registry, err := newAPIKeyRegistryFromEnv(defaultRPM)
	if err != nil {
		log.Fatalf("invalid SWAP_API_KEYS: %v", err)
	}
	apiKeyRegistry = registry

	api := func(handler http.HandlerFunc) http.HandlerFunc {
		return withSecurityHeaders(withCORS(withMetrics(withAPIKeyAuth(withRateLimit(handler)))))
	}

	http.HandleFunc("/", withSecurityHeaders(withCORS(withMetrics(rootHandler))))
	http.HandleFunc("/healthz", withSecurityHeaders(withCORS(healthzHandler)))
	http.HandleFunc("/metrics", withSecurityHeaders(metricsHandler))
	http.HandleFunc("/v1/coins", api(coinsHandler))
	http.HandleFunc("/v1/swaprate", api(swapRateHandler))
	http.HandleFunc("/v1/swaptrade", api(swapTradeHandler))
	http.HandleFunc("/v1/swapstatus/stream", api(swapStatusStreamHandler))
	http.HandleFunc("/v1/healthz/providers", api(providerHealthHandler))
	http.HandleFunc("/v1/chains", api(chainsV2Handler))
	http.HandleFunc("/v1/tokens", api(tokensV2Handler))
	http.HandleFunc("/v1/quotes", api(quotesV2Handler))
	http.HandleFunc("/v1/quotes/history", api(quoteHistoryHandler))
	http.HandleFunc("/v1/quotes/stats", api(quoteStatsHandler))
	http.HandleFunc("/v1/swap/build", api(swapBuildHandler))
	http.HandleFunc("/v1/swap/track", api(swapTrackHandler))
	http.HandleFunc("/v1/swap/status", api(swapStatusHandler))
	http.HandleFunc("/v1/swap/history", api(swapHistoryHandler))
	http.HandleFunc("/v1/config", api(configHandler))
	http.HandleFunc("/v1/providers/health", api(providerHealthV2Handler))
	http.HandleFunc("/v1/usage", api(usageHandler))
	http.HandleFunc("/v1/admin/api-keys", api(adminAPIKeysHandler))

	addr := listenAddrFromEnv()
	srv := &http.Server{
		Addr:         addr,
		Handler:      nil,
		ReadTimeout:  10 * time.Second,
		WriteTimeout: 20 * time.Second,
		IdleTimeout:  60 * time.Second,
	}
	log.Printf("http backend listening on %s using quote provider %T", addr, quoteProvider)
	log.Fatal(srv.ListenAndServe())
}

func listenAddrFromEnv() string {
	if addr := strings.TrimSpace(os.Getenv("SWAP_LISTEN_ADDR")); addr != "" {
		return addr
	}
	return ":8081"
}
