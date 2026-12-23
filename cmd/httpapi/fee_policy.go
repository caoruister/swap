package main

import (
	"os"
	"strings"

	"github.com/lfaoro/swap/internal/models"
)

const integratorFeeOverrideWarning = "integrator_fee override is disabled; using server fee configuration"

// integratorFeeOverrideAllowed reports whether quote/build clients may override
// the server-configured provider integrator fee with request integrator_fee.
// It is disabled by default so public callers cannot lower platform fees.
func integratorFeeOverrideAllowed() bool {
	switch strings.ToLower(strings.TrimSpace(os.Getenv("SWAP_ALLOW_INTEGRATOR_FEE_OVERRIDE"))) {
	case "1", "true", "yes", "on":
		return true
	default:
		return false
	}
}

// applyIntegratorFeePolicy clears client-supplied integrator fees when
// overrides are disabled. It returns true when a non-zero override was ignored.
func applyIntegratorFeePolicy(req *models.QuoteRequest) bool {
	if req == nil || integratorFeeOverrideAllowed() {
		return false
	}
	ignored := req.IntegratorFee > 0
	req.IntegratorFee = 0
	return ignored
}
