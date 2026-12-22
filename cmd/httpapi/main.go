package main

import (
	"log"
	"net/http"
	"time"
)

func main() {
	quoteProvider = newQuoteProvider()

	// Run startup self-check to verify provider availability
	quoteProvider = runProviderSelfCheck(quoteProvider)

	crossChainAggregator = newCrossChainAggregatorFromEnv()
	trackingService = newTrackingServiceFromEnv()

	http.HandleFunc("/", withCORS(rootHandler))
	http.HandleFunc("/healthz", withCORS(healthzHandler))
	http.HandleFunc("/v1/coins", withCORS(coinsHandler))
	http.HandleFunc("/v1/swaprate", withCORS(swapRateHandler))
	http.HandleFunc("/v1/swaptrade", withCORS(swapTradeHandler))
	http.HandleFunc("/v1/swapstatus/stream", withCORS(swapStatusStreamHandler))
	http.HandleFunc("/v1/healthz/providers", withCORS(providerHealthHandler))
	http.HandleFunc("/v1/chains", withCORS(chainsV2Handler))
	http.HandleFunc("/v1/tokens", withCORS(tokensV2Handler))
	http.HandleFunc("/v1/quotes", withCORS(quotesV2Handler))
	http.HandleFunc("/v1/swap/build", withCORS(swapBuildHandler))
	http.HandleFunc("/v1/swap/track", withCORS(swapTrackHandler))
	http.HandleFunc("/v1/swap/status", withCORS(swapStatusHandler))
	http.HandleFunc("/v1/swap/history", withCORS(swapHistoryHandler))

	addr := ":8081"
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
