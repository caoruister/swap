package main

import (
	"context"
	"fmt"
	"log"
	"net"
	"net/http"
	"net/url"
	"os"
	"strconv"
	"strings"
	"time"
)

func newQuoteProvider() QuoteProvider {
	raw := strings.TrimSpace(os.Getenv("SWAP_QUOTE_PROVIDER"))
	names := parseProviderList(raw)
	if len(names) == 0 {
		return MockQuoteProvider{}
	}

	resolved := make([]namedQuoteProvider, 0, len(names))
	for _, name := range names {
		p, ok := buildProviderByName(name)
		if !ok {
			log.Printf("provider entry %q in SWAP_QUOTE_PROVIDER=%q could not be resolved; skipping", name, raw)
			continue
		}
		resolved = append(resolved, namedQuoteProvider{name: name, provider: p})
	}

	if len(resolved) == 0 {
		log.Printf("no valid provider in SWAP_QUOTE_PROVIDER=%q; using mock provider", raw)
		return MockQuoteProvider{}
	}
	if len(resolved) == 1 {
		return resolved[0].provider
	}

	log.Printf("using multi provider aggregation: %v", names)
	return &MultiQuoteProvider{providers: resolved}
}

func parseProviderList(raw string) []string {
	raw = strings.ToLower(strings.TrimSpace(raw))
	if raw == "" || raw == "none" || raw == "mock" {
		return []string{"mock"}
	}
	parts := strings.FieldsFunc(raw, func(r rune) bool {
		switch r {
		case ',', '+', ';', ' ':
			return true
		default:
			return false
		}
	})
	if len(parts) == 0 {
		return nil
	}

	out := make([]string, 0, len(parts))
	seen := make(map[string]struct{}, len(parts))
	for _, p := range parts {
		p = strings.TrimSpace(p)
		if p == "" {
			continue
		}
		if _, ok := seen[p]; ok {
			continue
		}
		seen[p] = struct{}{}
		out = append(out, p)
	}
	return out
}

func buildProviderByName(name string) (QuoteProvider, bool) {
	if strings.HasPrefix(name, "external:") {
		alias := strings.TrimSpace(strings.TrimPrefix(name, "external:"))
		return newNamedExternalQuoteProvider(alias)
	}

	switch name {
	case "1inch", "oneinch", "1inch_public", "1inch-public":
		return newOneInchQuoteProvider(), true
	case "openocean", "open-ocean", "oo":
		return newOpenOceanQuoteProvider(), true
	case "odos", "odos_public", "odos-public":
		return newOdosQuoteProvider(), true
	case "paraswap", "paraswap_public", "paraswap-public", "para", "ps":
		return newParaSwapQuoteProvider(), true
	case "0x", "zerox", "0x_public", "0x-public":
		return newZeroXQuoteProvider(), true
	case "external", "generic", "simple":
		return newExternalQuoteProvider(), true
	case "mock", "none":
		return MockQuoteProvider{}, true
	default:
		return nil, false
	}
}

func externalAliasEnvSuffix(alias string) (string, bool) {
	alias = strings.TrimSpace(alias)
	if alias == "" {
		return "", false
	}

	b := strings.Builder{}
	b.Grow(len(alias))
	for _, r := range alias {
		switch {
		case r >= 'a' && r <= 'z':
			b.WriteRune(r - ('a' - 'A'))
		case r >= 'A' && r <= 'Z':
			b.WriteRune(r)
		case r >= '0' && r <= '9':
			b.WriteRune(r)
		case r == '_' || r == '-':
			b.WriteRune('_')
		}
	}

	suffix := strings.Trim(strings.ReplaceAll(b.String(), "__", "_"), "_")
	if suffix == "" {
		return "", false
	}
	return suffix, true
}

func newNamedExternalQuoteProvider(alias string) (QuoteProvider, bool) {
	suffix, ok := externalAliasEnvSuffix(alias)
	if !ok {
		log.Printf("invalid external provider alias %q", alias)
		return nil, false
	}

	urlKey := "SWAP_QUOTE_URL_" + suffix
	apiKeyKey := "SWAP_QUOTE_API_KEY_" + suffix
	pathKey := "SWAP_QUOTE_PATH_" + suffix
	timeoutKey := "SWAP_QUOTE_TIMEOUT_MS_" + suffix

	quoteURL := strings.TrimSpace(os.Getenv(urlKey))
	if quoteURL == "" {
		log.Printf("%s not set for external provider alias %q", urlKey, alias)
		return nil, false
	}
	if _, err := url.ParseRequestURI(quoteURL); err != nil {
		log.Printf("invalid %s %q for external provider alias %q: %v", urlKey, quoteURL, alias, err)
		return nil, false
	}

	apiKey := strings.TrimSpace(os.Getenv(apiKeyKey))
	quotePath := strings.TrimSpace(os.Getenv(pathKey))
	if quotePath == "" {
		quotePath = strings.TrimSpace(os.Getenv("SWAP_QUOTE_PATH"))
	}
	quotePath = normalizeExternalQuotePath(quotePath)
	timeout := externalHTTPTimeout(timeoutKey)
	cbFails, cbTTL := externalCircuitConfig(suffix)

	return &ExternalQuoteProvider{
		client:  &http.Client{Timeout: timeout},
		baseURL: quoteURL,
		apiKey:  apiKey,
		path:    quotePath,
		cKey:    "external:" + strings.TrimSpace(alias),
		cbFails: cbFails,
		cbTTL:   cbTTL,
	}, true
}

func newExternalQuoteProvider() QuoteProvider {
	quoteURL := strings.TrimSpace(os.Getenv("SWAP_QUOTE_URL"))
	if quoteURL == "" {
		log.Printf("SWAP_QUOTE_URL not set; using mock provider")
		return MockQuoteProvider{}
	}

	if _, err := url.ParseRequestURI(quoteURL); err != nil {
		log.Printf("invalid SWAP_QUOTE_URL %q: %v; using mock provider", quoteURL, err)
		return MockQuoteProvider{}
	}

	apiKey := strings.TrimSpace(os.Getenv("SWAP_QUOTE_API_KEY"))
	quotePath := normalizeExternalQuotePath(strings.TrimSpace(os.Getenv("SWAP_QUOTE_PATH")))
	timeout := externalHTTPTimeout("")
	cbFails, cbTTL := externalCircuitConfig("")
	return &ExternalQuoteProvider{
		client:  &http.Client{Timeout: timeout},
		baseURL: quoteURL,
		apiKey:  apiKey,
		path:    quotePath,
		cKey:    "external:default",
		cbFails: cbFails,
		cbTTL:   cbTTL,
	}
}

func externalHTTPTimeout(aliasTimeoutKey string) time.Duration {
	const defaultTimeout = 15 * time.Second
	keys := make([]string, 0, 2)
	if strings.TrimSpace(aliasTimeoutKey) != "" {
		keys = append(keys, aliasTimeoutKey)
	}
	keys = append(keys, "SWAP_QUOTE_TIMEOUT_MS")

	for _, key := range keys {
		raw := strings.TrimSpace(os.Getenv(key))
		if raw == "" {
			continue
		}
		ms, err := strconv.Atoi(raw)
		if err != nil || ms <= 0 {
			log.Printf("invalid %s=%q; expected positive integer milliseconds", key, raw)
			continue
		}
		return time.Duration(ms) * time.Millisecond
	}

	return defaultTimeout
}

func externalCircuitConfig(aliasSuffix string) (int, time.Duration) {
	const defaultFails = 3
	const defaultCooldown = 30 * time.Second

	failsKeys := make([]string, 0, 2)
	cooldownKeys := make([]string, 0, 2)
	if strings.TrimSpace(aliasSuffix) != "" {
		failsKeys = append(failsKeys, "SWAP_QUOTE_CIRCUIT_FAILS_"+aliasSuffix)
		cooldownKeys = append(cooldownKeys, "SWAP_QUOTE_CIRCUIT_COOLDOWN_MS_"+aliasSuffix)
	}
	failsKeys = append(failsKeys, "SWAP_QUOTE_CIRCUIT_FAILS")
	cooldownKeys = append(cooldownKeys, "SWAP_QUOTE_CIRCUIT_COOLDOWN_MS")

	fails := firstPositiveIntFromEnv(failsKeys, defaultFails)
	cooldownMS := firstPositiveIntFromEnv(cooldownKeys, int(defaultCooldown/time.Millisecond))
	return fails, time.Duration(cooldownMS) * time.Millisecond
}

func firstPositiveIntFromEnv(keys []string, fallback int) int {
	for _, key := range keys {
		raw := strings.TrimSpace(os.Getenv(key))
		if raw == "" {
			continue
		}
		v, err := strconv.Atoi(raw)
		if err != nil || v <= 0 {
			log.Printf("invalid %s=%q; expected positive integer", key, raw)
			continue
		}
		return v
	}
	return fallback
}

func normalizeExternalQuotePath(path string) string {
	path = strings.TrimSpace(path)
	if path == "" {
		return "/quote"
	}
	if strings.HasPrefix(path, "/") {
		return path
	}
	return "/" + path
}

func newOneInchQuoteProvider() QuoteProvider {
	quoteURL := os.Getenv("SWAP_QUOTE_URL")
	if quoteURL == "" {
		quoteURL = "https://api.1inch.dev/swap/v6.0"
	}
	apiKey := strings.TrimSpace(os.Getenv("SWAP_1INCH_API_KEY"))
	return &OneInchQuoteProvider{
		client:  &http.Client{Timeout: 15 * time.Second},
		baseURL: quoteURL,
		apiKey:  apiKey,
	}
}

func newOpenOceanQuoteProvider() QuoteProvider {
	quoteURL := strings.TrimSpace(os.Getenv("SWAP_OPENOCEAN_URL"))
	if quoteURL == "" {
		quoteURL = "https://open-api.openocean.finance/v4"
	}
	chainID := strings.TrimSpace(os.Getenv("SWAP_OPENOCEAN_CHAIN_ID"))
	if chainID == "" {
		chainID = "1"
	}
	apiKey := strings.TrimSpace(os.Getenv("SWAP_OPENOCEAN_API_KEY"))
	return &OpenOceanQuoteProvider{
		client:  &http.Client{Timeout: openOceanHTTPTimeout()},
		baseURL: quoteURL,
		chainID: chainID,
		apiKey:  apiKey,
	}
}

func newOdosQuoteProvider() QuoteProvider {
	quoteURL := strings.TrimSpace(os.Getenv("SWAP_ODOS_URL"))
	if quoteURL == "" {
		quoteURL = "https://api.odos.xyz"
	}
	chainID := strings.TrimSpace(os.Getenv("SWAP_ODOS_CHAIN_ID"))
	if chainID == "" {
		chainID = "1"
	}
	apiKey := strings.TrimSpace(os.Getenv("SWAP_ODOS_API_KEY"))
	// Use IPv4-only dialer to avoid IPv6 connectivity issues (e.g. api.odos.xyz
	// has broken IPv6 routes on some networks).
	ipv4Transport := &http.Transport{
		DialContext: func(ctx context.Context, network, addr string) (net.Conn, error) {
			d := net.Dialer{Timeout: 30 * time.Second}
			return d.DialContext(ctx, "tcp4", addr)
		},
	}
	return &OdosQuoteProvider{
		client:  &http.Client{Timeout: odosHTTPTimeout(), Transport: ipv4Transport},
		baseURL: quoteURL,
		chainID: chainID,
		apiKey:  apiKey,
	}
}

func newParaSwapQuoteProvider() QuoteProvider {
	quoteURL := strings.TrimSpace(os.Getenv("SWAP_PARASWAP_URL"))
	if quoteURL == "" {
		quoteURL = "https://api.paraswap.io"
	}
	return &ParaSwapQuoteProvider{
		client:  &http.Client{Timeout: 15 * time.Second},
		baseURL: quoteURL,
	}
}

func openOceanHTTPTimeout() time.Duration {
	const defaultTimeout = 15 * time.Second
	raw := strings.TrimSpace(os.Getenv("SWAP_OPENOCEAN_TIMEOUT_MS"))
	if raw == "" {
		return defaultTimeout
	}
	ms, err := strconv.Atoi(raw)
	if err != nil || ms <= 0 {
		log.Printf("invalid SWAP_OPENOCEAN_TIMEOUT_MS=%q; expected positive integer milliseconds", raw)
		return defaultTimeout
	}
	return time.Duration(ms) * time.Millisecond
}

func openOceanChainSlug(chainID string) (string, error) {
	switch strings.TrimSpace(chainID) {
	case "1":
		return "eth", nil
	case "10":
		return "optimism", nil
	case "137":
		return "polygon", nil
	case "42161":
		return "arbitrum", nil
	case "56":
		return "bsc", nil
	case "8453":
		return "base", nil
	case "43114":
		return "avax", nil
	default:
		return "", fmt.Errorf("unsupported chain id %s", chainID)
	}
}

func odosHTTPTimeout() time.Duration {
	const defaultTimeout = 15 * time.Second
	raw := strings.TrimSpace(os.Getenv("SWAP_ODOS_TIMEOUT_MS"))
	if raw == "" {
		return defaultTimeout
	}
	ms, err := strconv.Atoi(raw)
	if err != nil || ms <= 0 {
		log.Printf("invalid SWAP_ODOS_TIMEOUT_MS=%q; expected positive integer milliseconds", raw)
		return defaultTimeout
	}
	return time.Duration(ms) * time.Millisecond
}

func odosChainID(chainID string) (int, error) {
	id, err := strconv.Atoi(strings.TrimSpace(chainID))
	if err != nil || id < 0 {
		return 0, fmt.Errorf("invalid chain id for odos: %s", chainID)
	}
	return id, nil
}

func newZeroXQuoteProvider() QuoteProvider {
	quoteURL := os.Getenv("SWAP_QUOTE_URL")
	if quoteURL == "" {
		quoteURL = "https://api.0x.org"
	}
	apiKey := strings.TrimSpace(os.Getenv("SWAP_0X_API_KEY"))
	if apiKey == "" {
		log.Printf("SWAP_0X_API_KEY not set; 0x provider will fail until configured")
	}

	chainID := strings.TrimSpace(os.Getenv("SWAP_0X_CHAIN_ID"))
	if chainID == "" {
		chainID = defaultZeroXChainID
		log.Printf("SWAP_0X_CHAIN_ID not set; defaulting to %s", chainID)
	} else if _, ok := supportedZeroXChains[chainID]; !ok {
		log.Printf("SWAP_0X_CHAIN_ID %q configured; supported values are %v; defaulting to %s", chainID, supportedZeroXChainsList(), defaultZeroXChainID)
		chainID = defaultZeroXChainID
	}

	taker := strings.TrimSpace(os.Getenv("SWAP_0X_TAKER"))
	if taker == "" {
		taker = defaultZeroXTaker
		log.Printf("SWAP_0X_TAKER not set; defaulting to %s", taker)
	} else if !isValidEthAddress(taker) {
		log.Printf("SWAP_0X_TAKER %q is invalid; defaulting to %s", taker, defaultZeroXTaker)
		taker = defaultZeroXTaker
	}

	return &ZeroXQuoteProvider{
		client:  &http.Client{Timeout: 15 * time.Second},
		baseURL: quoteURL,
		apiKey:  apiKey,
		chainID: chainID,
		taker:   taker,
	}
}
