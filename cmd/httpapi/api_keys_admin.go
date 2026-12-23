package main

import (
	"encoding/json"
	"errors"
	"net/http"
	"strings"

	"github.com/lfaoro/swap/internal/apikeys"
)

type adminAPIKeysResponse struct {
	Keys []apikeys.KeyInfo `json:"keys"`
}

type adminCreateAPIKeyRequest struct {
	Label        string `json:"label"`
	RateLimitRPM int    `json:"rate_limit_rpm"`
}

type adminCreateAPIKeyResponse struct {
	APIKey  apikeys.KeyInfo `json:"api_key"`
	Key     string          `json:"key"`
	Warning string          `json:"warning"`
}

type adminDeleteAPIKeyResponse struct {
	Deleted string `json:"deleted"`
}

func adminAPIKeysHandler(w http.ResponseWriter, r *http.Request) {
	if !adminAuthConfigured() {
		writeJSONError(w, http.StatusForbidden, "admin API is disabled; set SWAP_ADMIN_TOKEN")
		return
	}
	if !isAdminRequest(r) {
		writeJSONError(w, http.StatusUnauthorized, "valid X-Admin-Token required")
		return
	}
	if apiKeyRegistry == nil {
		writeJSONError(w, http.StatusServiceUnavailable, "API key registry is not configured; set SWAP_API_KEYS or SWAP_API_KEYS_FILE")
		return
	}
	switch r.Method {
	case http.MethodGet:
		writeJSON(w, http.StatusOK, adminAPIKeysResponse{Keys: apiKeyRegistry.KeyInfos()})
	case http.MethodPost:
		r.Body = http.MaxBytesReader(w, r.Body, 4<<10)
		var req adminCreateAPIKeyRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			writeJSONError(w, http.StatusBadRequest, "invalid request body")
			return
		}
		secret, info, err := apiKeyRegistry.CreateKey(req.Label, req.RateLimitRPM)
		if err != nil {
			switch {
			case errors.Is(err, apikeys.ErrInvalidLabel), errors.Is(err, apikeys.ErrInvalidRateLimit), errors.Is(err, apikeys.ErrManagedKeysOff):
				writeJSONError(w, http.StatusBadRequest, err.Error())
			case errors.Is(err, apikeys.ErrDuplicateLabel):
				writeJSONError(w, http.StatusConflict, err.Error())
			default:
				writeJSONError(w, http.StatusInternalServerError, "failed to create API key")
			}
			return
		}
		writeJSON(w, http.StatusCreated, adminCreateAPIKeyResponse{
			APIKey:  info,
			Key:     secret,
			Warning: "Store this API key now; it will not be shown again.",
		})
	case http.MethodDelete:
		label := strings.TrimSpace(r.URL.Query().Get("label"))
		if label == "" {
			writeJSONError(w, http.StatusBadRequest, "label query parameter is required")
			return
		}
		if err := apiKeyRegistry.DeleteKey(label); err != nil {
			switch {
			case errors.Is(err, apikeys.ErrKeyNotFound):
				writeJSONError(w, http.StatusNotFound, "API key not found")
			case errors.Is(err, apikeys.ErrEnvironmentKey):
				writeJSONError(w, http.StatusForbidden, err.Error())
			case errors.Is(err, apikeys.ErrManagedKeysOff):
				writeJSONError(w, http.StatusBadRequest, err.Error())
			default:
				writeJSONError(w, http.StatusInternalServerError, "failed to delete API key")
			}
			return
		}
		writeJSON(w, http.StatusOK, adminDeleteAPIKeyResponse{Deleted: label})
	default:
		writeJSONError(w, http.StatusMethodNotAllowed, "method not allowed")
	}
}
