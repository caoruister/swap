package main

import (
	"fmt"
	"strings"

	"github.com/lfaoro/swap/internal/chains"
	"github.com/lfaoro/swap/internal/models"
)

// walletExecutionProvider reports whether the named provider has a
// wallet-signed build path for any source chain.
func walletExecutionProvider(provider string) bool {
	switch strings.ToLower(strings.TrimSpace(provider)) {
	case "lifi", "rango", "bungee", "relay", "jupiter", "okx", "paraswap":
		return true
	default:
		return false
	}
}

// walletExecutionConfigured reports whether a same-chain-only DEX provider is
// configured for swap building. Legacy comparison quotes can carry the same
// provider name without a build path, so they must stay indicative until the
// aggregator can actually build the route.
func walletExecutionConfigured(provider string) bool {
	switch strings.ToLower(strings.TrimSpace(provider)) {
	case "okx", "paraswap":
		return crossChainAggregator != nil && crossChainAggregator.HasProvider(provider)
	default:
		return true
	}
}

// walletExecutionSupported mirrors the source-chain and provider rules enforced
// by the swap build handler so a quote is never recommended as executable when
// the build step would reject it.
func walletExecutionSupported(provider string, fromChain, toChain chains.Chain) bool {
	name := strings.ToLower(strings.TrimSpace(provider))
	switch fromChain.Family {
	case chains.FamilyEVM:
		switch name {
		case "lifi", "rango", "bungee", "relay":
			return true
		case "okx", "paraswap":
			return fromChain.ID == toChain.ID && walletExecutionConfigured(name)
		}
	case chains.FamilySolana:
		if fromChain.ID == toChain.ID {
			return name == "jupiter"
		}
		return name == "lifi" || name == "bungee"
	}
	return false
}

// classifyQuoteExecution downgrades quotes that the wallet flow cannot build
// to indicative and records the execution mode on every quote. Downgraded
// quotes never rank or surface as the best executable route. The returned
// warnings explain the downgrade.
func classifyQuoteExecution(quotes []models.Quote, fromChain, toChain chains.Chain) []string {
	var warnings []string
	for i := range quotes {
		q := &quotes[i]
		if q.Executable && !walletExecutionSupported(q.Provider, fromChain, toChain) {
			provider := strings.ToLower(strings.TrimSpace(q.Provider))
			q.Executable = false
			warning := fmt.Sprintf("%s: indicative quote only; wallet-signed execution is not available for this route", provider)
			if !walletExecutionProvider(provider) || !walletExecutionConfigured(provider) {
				warning = fmt.Sprintf("%s: indicative quote only; wallet-signed execution is not available for this provider", provider)
			} else if fromChain.Family != chains.FamilyEVM && fromChain.Family != chains.FamilySolana {
				warning = fmt.Sprintf("%s: indicative quote only; wallet-signed execution does not support %s source chains", provider, fromChain.Name)
			}
			q.Warnings = append(q.Warnings, warning)
			warnings = append(warnings, warning)
		}
		if q.Executable {
			q.ExecutionMode = models.ExecutionModeWallet
		} else {
			q.ExecutionMode = models.ExecutionModeIndicative
		}
	}
	return warnings
}
