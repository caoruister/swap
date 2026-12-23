package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/lfaoro/swap/internal/aggregator"
	"github.com/lfaoro/swap/internal/metrics"
	"github.com/lfaoro/swap/internal/ratelimit"
)

func withRateLimiter(t *testing.T, limiter *ratelimit.Limiter) {
	t.Helper()
	old := apiRateLimiter
	apiRateLimiter = limiter
	t.Cleanup(func() { apiRateLimiter = old })
}

func TestWithRateLimit(t *testing.T) {
	withRateLimiter(t, ratelimit.New(2, time.Minute))
	called := 0
	h := withRateLimit(func(w http.ResponseWriter, r *http.Request) {
		called++
		w.WriteHeader(http.StatusOK)
	})

	for i, want := range []int{http.StatusOK, http.StatusOK, http.StatusTooManyRequests} {
		req := httptest.NewRequest(http.MethodPost, "/v1/quotes", nil)
		req.RemoteAddr = "203.0.113.5:4321"
		w := httptest.NewRecorder()
		h(w, req)
		if w.Code != want {
			t.Fatalf("request %d status=%d want %d body=%s", i+1, w.Code, want, w.Body.String())
		}
		if got := w.Header().Get("X-RateLimit-Limit"); got != "2" {
			t.Fatalf("X-RateLimit-Limit=%q", got)
		}
		if want == http.StatusTooManyRequests {
			if got := w.Header().Get("Retry-After"); got == "" || got == "0" {
				t.Fatalf("Retry-After=%q", got)
			}
			if !strings.Contains(w.Body.String(), "rate limit exceeded") {
				t.Fatalf("body=%s", w.Body.String())
			}
		}
	}
	if called != 2 {
		t.Fatalf("handler called %d times want 2", called)
	}

	// OPTIONS preflight bypasses the limiter and does not consume quota.
	req := httptest.NewRequest(http.MethodOptions, "/v1/quotes", nil)
	req.RemoteAddr = "203.0.113.5:4321"
	w := httptest.NewRecorder()
	h(w, req)
	if w.Code != http.StatusOK || called != 3 {
		t.Fatalf("OPTIONS status=%d called=%d", w.Code, called)
	}
}

func TestWithSecurityHeadersAndMetrics(t *testing.T) {
	oldMetrics := appMetrics
	appMetrics = metrics.New()
	t.Cleanup(func() { appMetrics = oldMetrics })

	h := withSecurityHeaders(withMetrics(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusCreated)
		_, _ = w.Write([]byte("ok"))
	}))
	req := httptest.NewRequest(http.MethodPost, "/v1/swap/build", nil)
	w := httptest.NewRecorder()
	h(w, req)
	if w.Code != http.StatusCreated {
		t.Fatalf("status=%d", w.Code)
	}
	if got := w.Header().Get("X-Content-Type-Options"); got != "nosniff" {
		t.Fatalf("X-Content-Type-Options=%q", got)
	}
	if got := w.Header().Get("X-Frame-Options"); got != "DENY" {
		t.Fatalf("X-Frame-Options=%q", got)
	}
	if got := w.Header().Get("Cache-Control"); got != "no-store" {
		t.Fatalf("Cache-Control=%q", got)
	}
	render := appMetrics.Render(0, nil)
	want := `swap_http_requests_total{method="POST",path="/v1/swap/build",status="201"} 1`
	if !strings.Contains(render, want) {
		t.Fatalf("metrics missing %q\n%s", want, render)
	}
}

func TestClientIPAndProxyTrust(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	req.RemoteAddr = "192.0.2.10:1234"
	req.Header.Set("X-Forwarded-For", "198.51.100.7, 192.0.2.10")
	if got := clientIP(req); got != "192.0.2.10" {
		t.Fatalf("clientIP without trust = %q", got)
	}
	t.Setenv("SWAP_TRUST_PROXY", "1")
	if got := clientIP(req); got != "198.51.100.7" {
		t.Fatalf("clientIP with trust = %q", got)
	}
}

func TestMetricsHandler(t *testing.T) {
	oldMetrics := appMetrics
	oldTracking := trackingService
	appMetrics = metrics.New()
	trackingService = nil
	t.Cleanup(func() {
		appMetrics = oldMetrics
		trackingService = oldTracking
	})
	withCrossChainAggregator(t, aggregator.NamedProvider{
		Name:     "lifi",
		Provider: &stubSwapProvider{name: "lifi"},
	})
	appMetrics.ObserveHTTP("GET", "/v1/chains", 200, time.Millisecond)

	req := httptest.NewRequest(http.MethodGet, "/metrics", nil)
	w := httptest.NewRecorder()
	metricsHandler(w, req)
	if w.Code != http.StatusOK {
		t.Fatalf("status=%d", w.Code)
	}
	if ct := w.Header().Get("Content-Type"); !strings.HasPrefix(ct, "text/plain") {
		t.Fatalf("content-type=%q", ct)
	}
	body := w.Body.String()
	for _, want := range []string{
		`swap_http_requests_total{method="GET",path="/v1/chains",status="200"} 1`,
		`swap_crosschain_provider_info{provider="lifi"} 1`,
		"swap_tracking_records 0",
	} {
		if !strings.Contains(body, want) {
			t.Errorf("metrics missing %q\n%s", want, body)
		}
	}

	w = httptest.NewRecorder()
	metricsHandler(w, httptest.NewRequest(http.MethodPost, "/metrics", nil))
	if w.Code != http.StatusMethodNotAllowed {
		t.Fatalf("POST status=%d want 405", w.Code)
	}

	t.Setenv("SWAP_METRICS_ENABLED", "0")
	w = httptest.NewRecorder()
	metricsHandler(w, httptest.NewRequest(http.MethodGet, "/metrics", nil))
	if w.Code != http.StatusNotFound {
		t.Fatalf("disabled metrics status=%d want 404", w.Code)
	}
}

func TestConfigHandler(t *testing.T) {
	t.Setenv("SWAP_LIFI_INTEGRATOR", "swap-test")
	t.Setenv("SWAP_LIFI_FEE_PERCENT", "0.25")
	t.Setenv("SWAP_ALLOW_INTEGRATOR_FEE_OVERRIDE", "")
	t.Setenv("SWAP_RANGO_REFERRER_CODE", "ref-code")
	withRateLimiter(t, ratelimit.New(77, time.Minute))
	withCrossChainAggregator(t, aggregator.NamedProvider{
		Name:     "lifi",
		Provider: &stubSwapProvider{name: "lifi"},
	})
	req := httptest.NewRequest(http.MethodGet, "/v1/config", nil)
	w := httptest.NewRecorder()
	configHandler(w, req)
	if w.Code != http.StatusOK {
		t.Fatalf("status=%d body=%s", w.Code, w.Body.String())
	}
	var cfg publicConfigResponse
	if err := json.Unmarshal(w.Body.Bytes(), &cfg); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if cfg.Integrator != "swap-test" || cfg.IntegratorFeePercent != 0.25 || cfg.RangoReferrerCode != "ref-code" {
		t.Fatalf("commercial config = %+v", cfg)
	}
	if cfg.IntegratorFeeOverrideAllowed {
		t.Fatalf("integrator fee override should default to locked: %+v", cfg)
	}
	if cfg.RateLimitRPM != 77 || !cfg.TrackingHistoryEnabled || !cfg.MetricsEnabled || cfg.MetricsPath != "/metrics" {
		t.Fatalf("platform config = %+v", cfg)
	}
	if len(cfg.CrossChainProviders) != 1 || cfg.CrossChainProviders[0] != "lifi" {
		t.Fatalf("providers = %v", cfg.CrossChainProviders)
	}

	t.Setenv("SWAP_ALLOW_INTEGRATOR_FEE_OVERRIDE", "1")
	w = httptest.NewRecorder()
	configHandler(w, httptest.NewRequest(http.MethodGet, "/v1/config", nil))
	if w.Code != http.StatusOK {
		t.Fatalf("override config status=%d body=%s", w.Code, w.Body.String())
	}
	if err := json.Unmarshal(w.Body.Bytes(), &cfg); err != nil {
		t.Fatalf("decode override config: %v", err)
	}
	if !cfg.IntegratorFeeOverrideAllowed {
		t.Fatalf("integrator fee override should be enabled: %+v", cfg)
	}

	w = httptest.NewRecorder()
	configHandler(w, httptest.NewRequest(http.MethodPost, "/v1/config", nil))
	if w.Code != http.StatusMethodNotAllowed {
		t.Fatalf("POST status=%d want 405", w.Code)
	}
}
