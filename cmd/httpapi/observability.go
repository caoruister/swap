package main

import (
	"io"
	"log"
	"math"
	"net"
	"net/http"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/lfaoro/swap/internal/metrics"
	"github.com/lfaoro/swap/internal/ratelimit"
)

var (
	appMetrics     = metrics.New()
	apiRateLimiter *ratelimit.Limiter
)

func newRateLimiterFromEnv() *ratelimit.Limiter {
	raw := strings.TrimSpace(os.Getenv("SWAP_RATE_LIMIT_RPM"))
	if raw == "" {
		raw = "120"
	}
	limit, err := strconv.Atoi(raw)
	if err != nil || limit < 0 {
		log.Printf("invalid SWAP_RATE_LIMIT_RPM %q; using 120", raw)
		limit = 120
	}
	if limit == 0 {
		log.Printf("rate limit disabled")
		return nil
	}
	log.Printf("rate limit: %d requests/minute per client", limit)
	return ratelimit.New(limit, time.Minute)
}

func trustProxyHeaders() bool {
	switch strings.ToLower(strings.TrimSpace(os.Getenv("SWAP_TRUST_PROXY"))) {
	case "1", "true", "yes", "on":
		return true
	default:
		return false
	}
}

func clientIP(r *http.Request) string {
	if trustProxyHeaders() {
		if xff := strings.TrimSpace(r.Header.Get("X-Forwarded-For")); xff != "" {
			if first := strings.TrimSpace(strings.Split(xff, ",")[0]); first != "" {
				return first
			}
		}
		if realIP := strings.TrimSpace(r.Header.Get("X-Real-IP")); realIP != "" {
			return realIP
		}
	}
	host, _, err := net.SplitHostPort(strings.TrimSpace(r.RemoteAddr))
	if err == nil && host != "" {
		return host
	}
	return strings.TrimSpace(r.RemoteAddr)
}

func metricPath(path string) string {
	switch path {
	case "/", "/healthz", "/metrics", "/v1/config",
		"/v1/coins", "/v1/swaprate", "/v1/swaptrade", "/v1/swapstatus/stream",
		"/v1/healthz/providers", "/v1/chains", "/v1/tokens", "/v1/quotes",
		"/v1/swap/build", "/v1/swap/track", "/v1/swap/status", "/v1/swap/history",
		"/v1/providers/health", "/v1/usage", "/v1/admin/api-keys":
		return path
	default:
		return "other"
	}
}

type statusRecorder struct {
	http.ResponseWriter
	status int
}

func (s *statusRecorder) WriteHeader(status int) {
	if s.status == 0 {
		s.status = status
	}
	s.ResponseWriter.WriteHeader(status)
}

func (s *statusRecorder) Write(p []byte) (int, error) {
	if s.status == 0 {
		s.status = http.StatusOK
	}
	return s.ResponseWriter.Write(p)
}

func (s *statusRecorder) Flush() {
	if flusher, ok := s.ResponseWriter.(http.Flusher); ok {
		flusher.Flush()
	}
}

func (s *statusRecorder) Unwrap() http.ResponseWriter {
	return s.ResponseWriter
}

func withSecurityHeaders(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		headers := w.Header()
		headers.Set("X-Content-Type-Options", "nosniff")
		headers.Set("X-Frame-Options", "DENY")
		headers.Set("Referrer-Policy", "no-referrer")
		headers.Set("Permissions-Policy", "geolocation=(), microphone=(), camera=()")
		headers.Set("Cross-Origin-Resource-Policy", "same-site")
		if strings.HasPrefix(r.URL.Path, "/v1/") || r.URL.Path == "/metrics" {
			headers.Set("Cache-Control", "no-store")
		}
		next(w, r)
	}
}

func accessLogEnabled() bool {
	switch strings.ToLower(strings.TrimSpace(os.Getenv("SWAP_ACCESS_LOG"))) {
	case "1", "true", "yes", "on":
		return true
	default:
		return false
	}
}

func withMetrics(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		recorder := &statusRecorder{ResponseWriter: w}
		next(recorder, r)
		status := recorder.status
		if status == 0 {
			status = http.StatusOK
		}
		duration := time.Since(start)
		appMetrics.ObserveHTTP(r.Method, metricPath(r.URL.Path), status, duration)
		if accessLogEnabled() {
			log.Printf("access method=%s path=%q status=%d duration_ms=%d client_ip=%q request_id=%s",
				r.Method, r.URL.Path, status, duration.Milliseconds(), clientIP(r), recorder.Header().Get("X-Request-Id"))
		}
	}
}

func withRateLimit(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodOptions {
			next(w, r)
			return
		}
		var (
			limit      int
			allowed    bool
			remaining  int
			retryAfter time.Duration
		)
		if key, ok := apiKeyFromRequest(r); ok && apiKeyRegistry != nil {
			limit = apiKeyRegistry.Limit(key)
			allowed, remaining, retryAfter = apiKeyRegistry.Allow(key)
		} else {
			if apiRateLimiter == nil {
				next(w, r)
				return
			}
			limit = apiRateLimiter.Limit()
			allowed, remaining, retryAfter = apiRateLimiter.Allow(clientIP(r))
		}
		if limit > 0 {
			w.Header().Set("X-RateLimit-Limit", strconv.Itoa(limit))
		}
		if remaining >= 0 {
			w.Header().Set("X-RateLimit-Remaining", strconv.Itoa(remaining))
		}
		if !allowed {
			appMetrics.IncRateLimited()
			seconds := int(math.Ceil(retryAfter.Seconds()))
			if seconds < 1 {
				seconds = 1
			}
			w.Header().Set("Retry-After", strconv.Itoa(seconds))
			writeJSONError(w, http.StatusTooManyRequests, "rate limit exceeded; retry later")
			return
		}
		next(w, r)
	}
}

func metricsEnabled() bool {
	switch strings.ToLower(strings.TrimSpace(os.Getenv("SWAP_METRICS_ENABLED"))) {
	case "0", "false", "no", "off":
		return false
	default:
		return true
	}
}

func metricsHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeJSONError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}
	if !metricsEnabled() {
		writeJSONError(w, http.StatusNotFound, "not found")
		return
	}
	trackingRecords := 0
	if trackingService != nil {
		trackingRecords = trackingService.Count()
	}
	var providers []string
	if crossChainAggregator != nil {
		providers = crossChainAggregator.Providers()
	}
	w.Header().Set("Content-Type", "text/plain; version=0.0.4; charset=utf-8")
	w.WriteHeader(http.StatusOK)
	render := appMetrics.Render(trackingRecords, providers)
	if apiKeyRegistry != nil {
		render += apiKeyRegistry.PrometheusMetrics()
	}
	_, _ = io.WriteString(w, render)
}
