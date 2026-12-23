package main

import (
	"context"
	"crypto/subtle"
	"log"
	"math"
	"net/http"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/lfaoro/swap/internal/apikeys"
)

type apiKeyContextKey struct{}

var apiKeyRegistry *apikeys.Registry

func newAPIKeyRegistryFromEnv(defaultRPM int) (*apikeys.Registry, error) {
	raw := strings.TrimSpace(os.Getenv("SWAP_API_KEYS"))
	keys, err := apikeys.ParseKeys(raw)
	if err != nil {
		return nil, err
	}
	usagePath := strings.TrimSpace(os.Getenv("SWAP_USAGE_FILE"))
	keysPath := strings.TrimSpace(os.Getenv("SWAP_API_KEYS_FILE"))
	if len(keys) == 0 && keysPath == "" {
		if apiKeyAuthRequired() {
			log.Printf("SWAP_API_KEY_REQUIRED is set but SWAP_API_KEYS is empty; API key auth disabled")
		}
		return nil, nil
	}
	registry, err := apikeys.NewWithOptions(keys, defaultRPM, time.Minute, usagePath, keysPath)
	if err != nil {
		log.Printf("API key store unavailable (%v); using environment keys only", err)
		if len(keys) == 0 {
			return nil, nil
		}
		registry, err = apikeys.NewWithPath(keys, defaultRPM, time.Minute, usagePath)
		if err != nil {
			log.Printf("API key usage store %q unavailable (%v); using in-memory usage", usagePath, err)
			registry = apikeys.New(keys, defaultRPM, time.Minute)
		}
		if keysPath != "" {
			log.Printf("API key management disabled until SWAP_API_KEYS_FILE is fixed")
		}
	} else {
		if keysPath != "" {
			log.Printf("API key store: %s", keysPath)
		}
		if usagePath != "" {
			log.Printf("API key usage store: %s", usagePath)
		}
	}
	log.Printf("API key auth enabled: %d keys", registry.Keys())
	return registry, nil
}

func apiKeyAuthRequired() bool {
	switch strings.ToLower(strings.TrimSpace(os.Getenv("SWAP_API_KEY_REQUIRED"))) {
	case "1", "true", "yes", "on":
		return true
	default:
		return false
	}
}

func requestAPIKey(r *http.Request) string {
	if value := strings.TrimSpace(r.Header.Get("X-API-Key")); value != "" {
		return value
	}
	auth := strings.TrimSpace(r.Header.Get("Authorization"))
	if len(auth) > 7 && strings.EqualFold(auth[:7], "Bearer ") {
		return strings.TrimSpace(auth[7:])
	}
	return ""
}

func adminAuthConfigured() bool {
	return strings.TrimSpace(os.Getenv("SWAP_ADMIN_TOKEN")) != ""
}

func isAdminPath(path string) bool {
	return path == "/v1/usage" || strings.HasPrefix(path, "/v1/admin/")
}

func isAdminRequest(r *http.Request) bool {
	expected := strings.TrimSpace(os.Getenv("SWAP_ADMIN_TOKEN"))
	if expected == "" {
		return false
	}
	provided := strings.TrimSpace(r.Header.Get("X-Admin-Token"))
	if provided == "" {
		return false
	}
	return subtle.ConstantTimeCompare([]byte(provided), []byte(expected)) == 1
}

func apiKeyFromRequest(r *http.Request) (apikeys.Key, bool) {
	key, ok := r.Context().Value(apiKeyContextKey{}).(apikeys.Key)
	return key, ok
}

func checkFailedAuthRateLimit(w http.ResponseWriter, r *http.Request) bool {
	if apiRateLimiter == nil {
		return true
	}
	allowed, remaining, retryAfter := apiRateLimiter.Allow(clientIP(r))
	w.Header().Set("X-RateLimit-Limit", strconv.Itoa(apiRateLimiter.Limit()))
	if remaining >= 0 {
		w.Header().Set("X-RateLimit-Remaining", strconv.Itoa(remaining))
	}
	if allowed {
		return true
	}
	appMetrics.IncRateLimited()
	seconds := int(math.Ceil(retryAfter.Seconds()))
	if seconds < 1 {
		seconds = 1
	}
	w.Header().Set("Retry-After", strconv.Itoa(seconds))
	writeJSONError(w, http.StatusTooManyRequests, "rate limit exceeded; retry later")
	return false
}

func withAPIKeyAuth(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodOptions {
			next(w, r)
			return
		}
		registry := apiKeyRegistry
		if registry == nil {
			next(w, r)
			return
		}
		if isAdminPath(r.URL.Path) && isAdminRequest(r) {
			next(w, r)
			return
		}
		token := requestAPIKey(r)
		if token == "" {
			if apiKeyAuthRequired() {
				if !checkFailedAuthRateLimit(w, r) {
					return
				}
				w.Header().Set("WWW-Authenticate", "Bearer")
				writeJSONError(w, http.StatusUnauthorized, "API key required; send X-API-Key or Authorization: Bearer <key>")
				return
			}
			next(w, r)
			return
		}
		key, ok := registry.Authenticate(token)
		if !ok {
			if !checkFailedAuthRateLimit(w, r) {
				return
			}
			w.Header().Set("WWW-Authenticate", "Bearer")
			writeJSONError(w, http.StatusUnauthorized, "invalid API key")
			return
		}
		recorder := &statusRecorder{ResponseWriter: w}
		next(recorder, r.WithContext(context.WithValue(r.Context(), apiKeyContextKey{}, key)))
		status := recorder.status
		if status == 0 {
			status = http.StatusOK
		}
		if err := registry.Record(key.Label, r.URL.Path, status); err != nil {
			log.Printf("api key usage persist failed: %v", err)
		}
	}
}

type apiKeyUsageResponse struct {
	Scope string          `json:"scope"`
	Month string          `json:"month,omitempty"`
	Keys  []apikeys.Usage `json:"keys"`
}

func usageHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeJSONError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}
	if apiKeyRegistry == nil {
		writeJSONError(w, http.StatusUnauthorized, "API key usage requires SWAP_API_KEYS to be configured")
		return
	}
	month := strings.TrimSpace(r.URL.Query().Get("month"))
	if month != "" {
		if _, err := time.Parse("2006-01", month); err != nil {
			writeJSONError(w, http.StatusBadRequest, "month must use YYYY-MM format")
			return
		}
	}
	if isAdminRequest(r) {
		keys := apiKeyRegistry.Usage()
		if month != "" {
			keys = apiKeyRegistry.UsageForMonth(month)
		}
		writeJSON(w, http.StatusOK, apiKeyUsageResponse{
			Scope: "admin",
			Month: month,
			Keys:  keys,
		})
		return
	}
	key, ok := apiKeyFromRequest(r)
	if !ok {
		writeJSONError(w, http.StatusUnauthorized, "valid API key or admin token required")
		return
	}
	var usage apikeys.Usage
	if month != "" {
		usage, ok = apiKeyRegistry.UsageForKeyMonth(key.Label, month)
	} else {
		usage, ok = apiKeyRegistry.UsageForKey(key.Label)
	}
	if !ok {
		writeJSONError(w, http.StatusNotFound, "usage not found for API key")
		return
	}
	writeJSON(w, http.StatusOK, apiKeyUsageResponse{
		Scope: "key",
		Keys:  []apikeys.Usage{usage},
	})
}
