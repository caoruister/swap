package main

import (
	"net/http"
	"os"
	"strings"
)

// withCORS adds optional CORS headers when SWAP_CORS_ORIGINS is configured
// with a comma-separated allowlist (or "*"). Without configuration it is a
// pass-through wrapper.
func withCORS(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		origin := strings.TrimSpace(r.Header.Get("Origin"))
		allowed := strings.TrimSpace(os.Getenv("SWAP_CORS_ORIGINS"))
		if origin != "" && allowed != "" && corsOriginAllowed(origin, allowed) {
			w.Header().Set("Access-Control-Allow-Origin", origin)
			w.Header().Set("Vary", "Origin")
			w.Header().Set("Access-Control-Allow-Methods", "GET, POST, OPTIONS")
			w.Header().Set("Access-Control-Allow-Headers", "Content-Type, X-Request-Id, Authorization, X-API-Key, X-Admin-Token")
			w.Header().Set("Access-Control-Expose-Headers", "X-Request-Id, X-RateLimit-Limit, X-RateLimit-Remaining, Retry-After")
			w.Header().Set("Access-Control-Max-Age", "600")
		}
		if r.Method == http.MethodOptions && origin != "" {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		next(w, r)
	}
}

func corsOriginAllowed(origin, allowed string) bool {
	for _, item := range strings.Split(allowed, ",") {
		item = strings.TrimSpace(item)
		if item == "" {
			continue
		}
		if item == "*" || strings.EqualFold(item, origin) {
			return true
		}
	}
	return false
}

// setQuoteHeaders sets common HTTP headers on outbound quote requests to
// reduce the chance of being blocked by Cloudflare or similar WAFs.
func setQuoteHeaders(req *http.Request) {
	req.Header.Set("User-Agent", quoteUserAgent)
	req.Header.Set("Accept-Language", "en-US,en;q=0.9")
}
