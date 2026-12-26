package main

import (
	"net/http"
	"os"
	"strconv"
	"strings"
)

type publicConfigResponse struct {
	Integrator                   string   `json:"integrator,omitempty"`
	IntegratorFeePercent         float64  `json:"integrator_fee_percent"`
	IntegratorFeeOverrideAllowed bool     `json:"integrator_fee_override_allowed"`
	RangoReferrerCode            string   `json:"rango_referrer_code,omitempty"`
	CrossChainProviders          []string `json:"cross_chain_providers"`
	SameChainProviders           []string `json:"same_chain_providers"`
	BlockedProviders             []string `json:"blocked_providers"`
	JupiterFeeBps                int      `json:"jupiter_fee_bps"`
	JupiterFeeAccountConfigured  bool     `json:"jupiter_fee_account_configured"`
	RateLimitRPM                 int      `json:"rate_limit_rpm"`
	TrackingHistoryEnabled       bool     `json:"tracking_history_enabled"`
	MetricsEnabled               bool     `json:"metrics_enabled"`
	MetricsPath                  string   `json:"metrics_path"`
	DefaultSlippagePercent       float64  `json:"default_slippage_percent"`
	EVMExecutionEnabled          bool     `json:"evm_execution_enabled"`
	SolanaExecutionEnabled       bool     `json:"solana_execution_enabled"`
	StatusTrackingEnabled        bool     `json:"status_tracking_enabled"`
	MaxRequestSlippagePercent    float64  `json:"max_request_slippage_percent"`
	APIKeysEnabled               bool     `json:"api_keys_enabled"`
	APIKeyRequired               bool     `json:"api_key_required"`
	APIUsagePersistenceEnabled   bool     `json:"api_usage_persistence_enabled"`
	DirectTransferProviders      []string `json:"direct_transfer_providers"`
	DirectTransferEnabled        bool     `json:"direct_transfer_enabled"`
}

func configHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeJSONError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}
	providers := []string{}
	if crossChainAggregator != nil {
		providers = append(providers, crossChainAggregator.CrossChainProviders()...)
	}
	feePercent, err := strconv.ParseFloat(strings.TrimSpace(os.Getenv("SWAP_LIFI_FEE_PERCENT")), 64)
	if err != nil || feePercent < 0 {
		feePercent = 0
	}
	rateLimitRPM := 0
	if apiRateLimiter != nil {
		rateLimitRPM = apiRateLimiter.Limit()
	}
	jupiterFeeBps := 0
	if raw := strings.TrimSpace(os.Getenv("SWAP_JUPITER_FEE_BPS")); raw != "" {
		if bps, err := strconv.Atoi(raw); err == nil && bps >= 0 && bps <= 10000 {
			jupiterFeeBps = bps
		}
	}
	directProviders := []string{}
	if directSwapRegistry != nil {
		directProviders = directSwapRegistry.Names()
	}
	writeJSON(w, http.StatusOK, publicConfigResponse{
		Integrator:                   strings.TrimSpace(os.Getenv("SWAP_LIFI_INTEGRATOR")),
		IntegratorFeePercent:         feePercent,
		IntegratorFeeOverrideAllowed: integratorFeeOverrideAllowed(),
		RangoReferrerCode:            strings.TrimSpace(os.Getenv("SWAP_RANGO_REFERRER_CODE")),
		CrossChainProviders:          providers,
		SameChainProviders:           sameChainProviders(),
		BlockedProviders:             blockedProviderNames(),
		JupiterFeeBps:                jupiterFeeBps,
		JupiterFeeAccountConfigured:  strings.TrimSpace(os.Getenv("SWAP_JUPITER_FEE_ACCOUNT")) != "",
		RateLimitRPM:                 rateLimitRPM,
		TrackingHistoryEnabled:       true,
		MetricsEnabled:               metricsEnabled(),
		MetricsPath:                  "/metrics",
		DefaultSlippagePercent:       0.5,
		EVMExecutionEnabled:          true,
		SolanaExecutionEnabled:       jupiterProvider != nil,
		StatusTrackingEnabled:        true,
		MaxRequestSlippagePercent:    50,
		APIKeysEnabled:               apiKeyRegistry != nil,
		APIKeyRequired:               apiKeyRegistry != nil && apiKeyAuthRequired(),
		APIUsagePersistenceEnabled:   apiKeyRegistry != nil && apiKeyRegistry.Persistent(),
		DirectTransferProviders:      directProviders,
		DirectTransferEnabled:        len(directProviders) > 0,
	})
}
