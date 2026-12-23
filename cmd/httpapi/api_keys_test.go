package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/lfaoro/swap/internal/apikeys"
	"github.com/lfaoro/swap/internal/metrics"
	"github.com/lfaoro/swap/internal/ratelimit"
)

func withAPIKeyRegistry(t *testing.T, registry *apikeys.Registry) {
	t.Helper()
	old := apiKeyRegistry
	apiKeyRegistry = registry
	t.Cleanup(func() { apiKeyRegistry = old })
}

func TestAPIKeyAuthRequiredQuotaAndUsage(t *testing.T) {
	keys, err := apikeys.ParseKeys("partner-key-123:partner:2,backup-key-456:backup:5")
	if err != nil {
		t.Fatalf("ParseKeys: %v", err)
	}
	withAPIKeyRegistry(t, apikeys.New(keys, 10, time.Minute))
	withRateLimiter(t, ratelimit.New(10, time.Minute))
	t.Setenv("SWAP_API_KEY_REQUIRED", "1")

	called := 0
	h := withAPIKeyAuth(withRateLimit(func(w http.ResponseWriter, r *http.Request) {
		called++
		if key, ok := apiKeyFromRequest(r); ok {
			w.Header().Set("X-Test-Key-Label", key.Label)
		}
		w.WriteHeader(http.StatusOK)
	}))

	run := func(method, path string, headers map[string]string) *httptest.ResponseRecorder {
		req := httptest.NewRequest(method, path, nil)
		req.RemoteAddr = "203.0.113.9:1234"
		for k, v := range headers {
			req.Header.Set(k, v)
		}
		w := httptest.NewRecorder()
		h(w, req)
		return w
	}

	if w := run(http.MethodGet, "/v1/chains", nil); w.Code != http.StatusUnauthorized {
		t.Fatalf("missing key status=%d body=%s", w.Code, w.Body.String())
	}
	if w := run(http.MethodGet, "/v1/chains", map[string]string{"X-API-Key": "wrong"}); w.Code != http.StatusUnauthorized {
		t.Fatalf("invalid key status=%d body=%s", w.Code, w.Body.String())
	}
	w := run(http.MethodGet, "/v1/quotes", map[string]string{"X-API-Key": "partner-key-123"})
	if w.Code != http.StatusOK || w.Header().Get("X-Test-Key-Label") != "partner" {
		t.Fatalf("partner key status=%d label=%q", w.Code, w.Header().Get("X-Test-Key-Label"))
	}
	w = run(http.MethodGet, "/v1/quotes", map[string]string{"Authorization": "Bearer partner-key-123"})
	if w.Code != http.StatusOK {
		t.Fatalf("bearer partner status=%d body=%s", w.Code, w.Body.String())
	}
	w = run(http.MethodPost, "/v1/swap/build", map[string]string{"X-API-Key": "partner-key-123"})
	if w.Code != http.StatusTooManyRequests {
		t.Fatalf("partner third request status=%d body=%s", w.Code, w.Body.String())
	}
	if got := w.Header().Get("X-RateLimit-Limit"); got != "2" {
		t.Fatalf("X-RateLimit-Limit=%q", got)
	}
	if called != 2 {
		t.Fatalf("handler called %d times want 2", called)
	}
	w = run(http.MethodGet, "/v1/chains", map[string]string{"X-API-Key": "backup-key-456"})
	if w.Code != http.StatusOK {
		t.Fatalf("backup key status=%d body=%s", w.Code, w.Body.String())
	}

	partnerUsage, ok := apiKeyRegistry.UsageForKey("partner")
	if !ok {
		t.Fatal("missing partner usage")
	}
	if partnerUsage.Requests != 3 || partnerUsage.Errors != 1 || partnerUsage.Quotes != 2 || partnerUsage.Builds != 1 {
		t.Fatalf("partner usage = %+v", partnerUsage)
	}
	backupUsage, _ := apiKeyRegistry.UsageForKey("backup")
	if backupUsage.Requests != 1 || backupUsage.Errors != 0 {
		t.Fatalf("backup usage = %+v", backupUsage)
	}

	usageAPI := withAPIKeyAuth(withRateLimit(usageHandler))
	req := httptest.NewRequest(http.MethodGet, "/v1/usage", nil)
	req.Header.Set("X-API-Key", "backup-key-456")
	uw := httptest.NewRecorder()
	usageAPI(uw, req)
	if uw.Code != http.StatusOK {
		t.Fatalf("usage key status=%d body=%s", uw.Code, uw.Body.String())
	}
	var usageResp apiKeyUsageResponse
	if err := json.Unmarshal(uw.Body.Bytes(), &usageResp); err != nil {
		t.Fatalf("decode usage: %v", err)
	}
	if usageResp.Scope != "key" || len(usageResp.Keys) != 1 || usageResp.Keys[0].Label != "backup" {
		t.Fatalf("usage response = %+v", usageResp)
	}

	t.Setenv("SWAP_ADMIN_TOKEN", "admin-secret-token")
	adminReq := httptest.NewRequest(http.MethodGet, "/v1/usage", nil)
	adminReq.Header.Set("X-Admin-Token", "admin-secret-token")
	aw := httptest.NewRecorder()
	usageAPI(aw, adminReq)
	if aw.Code != http.StatusOK {
		t.Fatalf("usage admin status=%d body=%s", aw.Code, aw.Body.String())
	}
	var adminResp apiKeyUsageResponse
	if err := json.Unmarshal(aw.Body.Bytes(), &adminResp); err != nil {
		t.Fatalf("decode admin usage: %v", err)
	}
	if adminResp.Scope != "admin" || len(adminResp.Keys) != 2 {
		t.Fatalf("admin usage = %+v", adminResp)
	}

	// Monthly usage query validates the month and filters counters.
	badMonth := httptest.NewRequest(http.MethodGet, "/v1/usage?month=2026", nil)
	badMonth.Header.Set("X-Admin-Token", "admin-secret-token")
	bmw := httptest.NewRecorder()
	usageAPI(bmw, badMonth)
	if bmw.Code != http.StatusBadRequest {
		t.Fatalf("bad month status=%d body=%s", bmw.Code, bmw.Body.String())
	}
	month := time.Now().UTC().Format("2006-01")
	monthReq := httptest.NewRequest(http.MethodGet, "/v1/usage?month="+month, nil)
	monthReq.Header.Set("X-Admin-Token", "admin-secret-token")
	mw := httptest.NewRecorder()
	usageAPI(mw, monthReq)
	if mw.Code != http.StatusOK {
		t.Fatalf("month usage status=%d body=%s", mw.Code, mw.Body.String())
	}
	var monthResp apiKeyUsageResponse
	if err := json.Unmarshal(mw.Body.Bytes(), &monthResp); err != nil {
		t.Fatalf("decode month usage: %v", err)
	}
	if monthResp.Month != month || len(monthResp.Keys) != 2 || monthResp.Keys[1].Label != "partner" || monthResp.Keys[1].Quotes == 0 {
		t.Fatalf("month usage response = %+v", monthResp)
	}

	// Anonymous requests remain allowed when the key is optional.
	t.Setenv("SWAP_API_KEY_REQUIRED", "0")
	h2 := withAPIKeyAuth(withRateLimit(func(w http.ResponseWriter, r *http.Request) {
		called++
		w.WriteHeader(http.StatusOK)
	}))
	anon := httptest.NewRequest(http.MethodGet, "/v1/chains", nil)
	anon.RemoteAddr = "198.51.100.20:1111"
	anonW := httptest.NewRecorder()
	h2(anonW, anon)
	if anonW.Code != http.StatusOK {
		t.Fatalf("anonymous status=%d body=%s", anonW.Code, anonW.Body.String())
	}
}

func TestUsageHandlerErrorsAndConfig(t *testing.T) {
	withAPIKeyRegistry(t, nil)
	w := httptest.NewRecorder()
	usageHandler(w, httptest.NewRequest(http.MethodGet, "/v1/usage", nil))
	if w.Code != http.StatusUnauthorized {
		t.Fatalf("usage without registry status=%d", w.Code)
	}

	keys, _ := apikeys.ParseKeys("partner-key-123:partner:2")
	withAPIKeyRegistry(t, apikeys.New(keys, 10, time.Minute))
	w = httptest.NewRecorder()
	usageHandler(w, httptest.NewRequest(http.MethodPost, "/v1/usage", nil))
	if w.Code != http.StatusMethodNotAllowed {
		t.Fatalf("POST usage status=%d", w.Code)
	}
	w = httptest.NewRecorder()
	usageHandler(w, httptest.NewRequest(http.MethodGet, "/v1/usage", nil))
	if w.Code != http.StatusUnauthorized {
		t.Fatalf("usage without key context status=%d", w.Code)
	}

	t.Setenv("SWAP_API_KEY_REQUIRED", "1")
	configW := httptest.NewRecorder()
	configHandler(configW, httptest.NewRequest(http.MethodGet, "/v1/config", nil))
	var cfg publicConfigResponse
	if err := json.Unmarshal(configW.Body.Bytes(), &cfg); err != nil {
		t.Fatalf("decode config: %v", err)
	}
	if !cfg.APIKeysEnabled || !cfg.APIKeyRequired || cfg.APIUsagePersistenceEnabled {
		t.Fatalf("config API key flags = %+v", cfg)
	}
}

func TestParseAPIKeysEnv(t *testing.T) {
	t.Setenv("SWAP_API_KEYS", "partner-key-123:partner:30")
	usagePath := filepath.Join(t.TempDir(), "usage.json")
	t.Setenv("SWAP_USAGE_FILE", usagePath)
	reg, err := newAPIKeyRegistryFromEnv(120)
	if err != nil {
		t.Fatalf("newAPIKeyRegistryFromEnv: %v", err)
	}
	if reg == nil || reg.Keys() != 1 || !reg.Persistent() {
		t.Fatalf("registry = %+v persistent=%v", reg, reg != nil && reg.Persistent())
	}
	if err := reg.Record("partner", "/v1/quotes", 200); err != nil {
		t.Fatalf("Record: %v", err)
	}
	if _, err := os.Stat(usagePath); err != nil {
		t.Fatalf("usage file not created: %v", err)
	}
	t.Setenv("SWAP_API_KEYS", "bad")
	if _, err := newAPIKeyRegistryFromEnv(120); err == nil || !strings.Contains(err.Error(), "at least 8") {
		t.Fatalf("short key error = %v", err)
	}

	t.Setenv("SWAP_API_KEYS", "")
	keysPath := filepath.Join(t.TempDir(), "api-keys.json")
	t.Setenv("SWAP_API_KEYS_FILE", keysPath)
	managedReg, err := newAPIKeyRegistryFromEnv(120)
	if err != nil {
		t.Fatalf("newAPIKeyRegistryFromEnv managed: %v", err)
	}
	if managedReg == nil || !managedReg.CanManageKeys() {
		t.Fatalf("managed registry = %+v", managedReg)
	}
	if _, _, err := managedReg.CreateKey("managed", 10); err != nil {
		t.Fatalf("CreateKey: %v", err)
	}
	if _, err := os.Stat(keysPath); err != nil {
		t.Fatalf("managed key file not created: %v", err)
	}
}

func TestMetricsIncludesAPIKeyUsage(t *testing.T) {
	oldMetrics := appMetrics
	appMetrics = metrics.New()
	t.Cleanup(func() { appMetrics = oldMetrics })
	t.Setenv("SWAP_METRICS_ENABLED", "1")

	keys, _ := apikeys.ParseKeys("partner-key-123:partner:30")
	registry := apikeys.New(keys, 10, time.Minute)
	withAPIKeyRegistry(t, registry)
	registry.Record("partner", "/v1/quotes", 200)
	registry.Record("partner", "/v1/swap/build", 200)

	w := httptest.NewRecorder()
	metricsHandler(w, httptest.NewRequest(http.MethodGet, "/metrics", nil))
	if w.Code != http.StatusOK {
		t.Fatalf("status=%d", w.Code)
	}
	body := w.Body.String()
	for _, want := range []string{
		`swap_api_key_requests_total{label="partner",outcome="ok"} 2`,
		`swap_api_key_quotes_total{label="partner"} 1`,
		`swap_api_key_builds_total{label="partner"} 1`,
	} {
		if !strings.Contains(body, want) {
			t.Errorf("metrics missing %q\n%s", want, body)
		}
	}
}

func TestAdminAPIKeysLifecycle(t *testing.T) {
	dir := t.TempDir()
	envKeys, _ := apikeys.ParseKeys("env-key-12345:envkey:10")
	registry, err := apikeys.NewWithOptions(envKeys, 20, time.Minute, filepath.Join(dir, "usage.json"), filepath.Join(dir, "api-keys.json"))
	if err != nil {
		t.Fatalf("NewWithOptions: %v", err)
	}
	withAPIKeyRegistry(t, registry)
	t.Setenv("SWAP_ADMIN_TOKEN", "admin-secret-token")

	call := func(method, path, body, token string) *httptest.ResponseRecorder {
		req := httptest.NewRequest(method, path, strings.NewReader(body))
		if token != "" {
			req.Header.Set("X-Admin-Token", token)
		}
		w := httptest.NewRecorder()
		adminAPIKeysHandler(w, req)
		return w
	}

	if w := call(http.MethodGet, "/v1/admin/api-keys", "", ""); w.Code != http.StatusUnauthorized {
		t.Fatalf("missing admin token status=%d body=%s", w.Code, w.Body.String())
	}
	w := call(http.MethodGet, "/v1/admin/api-keys", "", "admin-secret-token")
	if w.Code != http.StatusOK {
		t.Fatalf("list status=%d body=%s", w.Code, w.Body.String())
	}
	var list adminAPIKeysResponse
	if err := json.Unmarshal(w.Body.Bytes(), &list); err != nil || len(list.Keys) != 1 || list.Keys[0].Label != "envkey" || list.Keys[0].Source != "env" {
		t.Fatalf("list = %+v err=%v", list, err)
	}

	w = call(http.MethodPost, "/v1/admin/api-keys", `{"label":"partner","rate_limit_rpm":15}`, "admin-secret-token")
	if w.Code != http.StatusCreated {
		t.Fatalf("create status=%d body=%s", w.Code, w.Body.String())
	}
	var created adminCreateAPIKeyResponse
	if err := json.Unmarshal(w.Body.Bytes(), &created); err != nil {
		t.Fatalf("decode create: %v", err)
	}
	if !strings.HasPrefix(created.Key, "swp_") || created.APIKey.Label != "partner" || created.APIKey.RateLimitRPM != 15 || created.APIKey.Source != "managed" {
		t.Fatalf("created = %+v", created)
	}
	if w := call(http.MethodPost, "/v1/admin/api-keys", `{"label":"partner"}`, "admin-secret-token"); w.Code != http.StatusConflict {
		t.Fatalf("duplicate status=%d body=%s", w.Code, w.Body.String())
	}
	if w := call(http.MethodPost, "/v1/admin/api-keys", `{"label":"bad label"}`, "admin-secret-token"); w.Code != http.StatusBadRequest {
		t.Fatalf("bad label status=%d body=%s", w.Code, w.Body.String())
	}
	if w := call(http.MethodPost, "/v1/admin/api-keys", `{"label":"x","rate_limit_rpm":-1}`, "admin-secret-token"); w.Code != http.StatusBadRequest {
		t.Fatalf("bad rpm status=%d body=%s", w.Code, w.Body.String())
	}
	if w := call(http.MethodPost, "/v1/admin/api-keys", `{`, "admin-secret-token"); w.Code != http.StatusBadRequest {
		t.Fatalf("bad json status=%d", w.Code)
	}

	// The created key authenticates through the normal API middleware.
	h := withAPIKeyAuth(withRateLimit(func(w http.ResponseWriter, r *http.Request) {
		key, _ := apiKeyFromRequest(r)
		w.Header().Set("X-Test-Key-Label", key.Label)
		w.WriteHeader(http.StatusOK)
	}))
	req := httptest.NewRequest(http.MethodGet, "/v1/quotes", nil)
	req.Header.Set("X-API-Key", created.Key)
	w = httptest.NewRecorder()
	h(w, req)
	if w.Code != http.StatusOK || w.Header().Get("X-Test-Key-Label") != "partner" {
		t.Fatalf("created key auth status=%d label=%q", w.Code, w.Header().Get("X-Test-Key-Label"))
	}

	if w := call(http.MethodDelete, "/v1/admin/api-keys", "", "admin-secret-token"); w.Code != http.StatusBadRequest {
		t.Fatalf("delete missing label status=%d", w.Code)
	}
	if w := call(http.MethodDelete, "/v1/admin/api-keys?label=envkey", "", "admin-secret-token"); w.Code != http.StatusForbidden {
		t.Fatalf("delete env key status=%d body=%s", w.Code, w.Body.String())
	}
	w = call(http.MethodDelete, "/v1/admin/api-keys?label=partner", "", "admin-secret-token")
	if w.Code != http.StatusOK {
		t.Fatalf("delete managed status=%d body=%s", w.Code, w.Body.String())
	}
	if w := call(http.MethodDelete, "/v1/admin/api-keys?label=partner", "", "admin-secret-token"); w.Code != http.StatusNotFound {
		t.Fatalf("delete again status=%d", w.Code)
	}
	if w := call(http.MethodPut, "/v1/admin/api-keys", "", "admin-secret-token"); w.Code != http.StatusMethodNotAllowed {
		t.Fatalf("PUT status=%d", w.Code)
	}

	t.Setenv("SWAP_ADMIN_TOKEN", "")
	if w := call(http.MethodGet, "/v1/admin/api-keys", "", "admin-secret-token"); w.Code != http.StatusForbidden {
		t.Fatalf("admin disabled status=%d", w.Code)
	}
}

func TestAdminAPIKeysRegistryUnavailable(t *testing.T) {
	withAPIKeyRegistry(t, nil)
	t.Setenv("SWAP_ADMIN_TOKEN", "admin-secret-token")
	req := httptest.NewRequest(http.MethodGet, "/v1/admin/api-keys", nil)
	req.Header.Set("X-Admin-Token", "admin-secret-token")
	w := httptest.NewRecorder()
	adminAPIKeysHandler(w, req)
	if w.Code != http.StatusServiceUnavailable {
		t.Fatalf("status=%d body=%s", w.Code, w.Body.String())
	}
}
