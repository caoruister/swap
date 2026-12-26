package main

import (
	"log"
	"os"
	"strings"
	"time"

	"github.com/lfaoro/swap/internal/aggregator"
	"github.com/lfaoro/swap/internal/providers/crosschain/bungee"
	"github.com/lfaoro/swap/internal/providers/crosschain/lifi"
	"github.com/lfaoro/swap/internal/providers/crosschain/rango"
	"github.com/lfaoro/swap/internal/providers/crosschain/relay"
	"github.com/lfaoro/swap/internal/providers/crosschain/thorchain"
	"github.com/lfaoro/swap/internal/providers/dex/okx"
	"github.com/lfaoro/swap/internal/providers/dex/paraswap"
)

const (
	defaultCrossChainQuoteCacheTTL   = 8 * time.Second
	maxCrossChainQuoteCacheTTL       = 60 * time.Second
	defaultProviderRateLimitCooldown = 60 * time.Second
	maxProviderRateLimitCooldown     = 30 * time.Minute
)

// crossChainQuoteCacheTTLFromEnv parses SWAP_QUOTE_CACHE_TTL. Values such as "0" or
// "off" disable the cache; invalid or oversized values fall back to the default.
func crossChainQuoteCacheTTLFromEnv() time.Duration {
	raw := strings.ToLower(strings.TrimSpace(os.Getenv("SWAP_QUOTE_CACHE_TTL")))
	switch raw {
	case "":
		return defaultCrossChainQuoteCacheTTL
	case "off", "none", "false", "0", "0s":
		return 0
	}
	ttl, err := time.ParseDuration(raw)
	if err != nil || ttl < 0 {
		log.Printf("invalid SWAP_QUOTE_CACHE_TTL %q; using default %s", raw, defaultCrossChainQuoteCacheTTL)
		return defaultCrossChainQuoteCacheTTL
	}
	if ttl > maxCrossChainQuoteCacheTTL {
		log.Printf("SWAP_QUOTE_CACHE_TTL %s capped at %s", ttl, maxCrossChainQuoteCacheTTL)
		ttl = maxCrossChainQuoteCacheTTL
	}
	return ttl
}

// providerRateLimitCooldownFromEnv parses SWAP_PROVIDER_RATELIMIT_COOLDOWN, the
// pause applied to a provider after it answers with HTTP 429. "0"/"off"
// disables the pause; invalid or oversized values fall back to the default.
func providerRateLimitCooldownFromEnv() time.Duration {
	raw := strings.ToLower(strings.TrimSpace(os.Getenv("SWAP_PROVIDER_RATELIMIT_COOLDOWN")))
	switch raw {
	case "":
		return defaultProviderRateLimitCooldown
	case "off", "none", "false", "0", "0s":
		return 0
	}
	cooldown, err := time.ParseDuration(raw)
	if err != nil || cooldown < 0 {
		log.Printf("invalid SWAP_PROVIDER_RATELIMIT_COOLDOWN %q; using default %s", raw, defaultProviderRateLimitCooldown)
		return defaultProviderRateLimitCooldown
	}
	if cooldown > maxProviderRateLimitCooldown {
		log.Printf("SWAP_PROVIDER_RATELIMIT_COOLDOWN %s capped at %s", cooldown, maxProviderRateLimitCooldown)
		cooldown = maxProviderRateLimitCooldown
	}
	return cooldown
}

// newCrossChainAggregatorFromEnv builds the configured cross-chain provider set.
// LI.FI is enabled by default; Rango, Bungee, Relay, OKX (same-chain EVM DEX)
// and ParaSwap (same-chain EVM DEX, auto-enabled once SWAP_PARASWAP_PARTNER is
// set) are added automatically when they are configured. Set
// SWAP_CROSSCHAIN_PROVIDERS=none to disable all providers or provide a
// comma-separated list
// (supported: lifi, rango, bungee, relay, thorchain, okx, paraswap).
func newCrossChainAggregatorFromEnv() *aggregator.CrossChainAggregator {
	agg := buildCrossChainAggregatorFromEnv()
	if ttl := crossChainQuoteCacheTTLFromEnv(); ttl > 0 {
		agg.SetQuoteCacheTTL(ttl)
		log.Printf("cross-chain quote cache: %s", ttl)
	}
	if cooldown := providerRateLimitCooldownFromEnv(); cooldown > 0 {
		agg.SetProviderRateLimitCooldown(cooldown)
		log.Printf("provider rate-limit cooldown: %s", cooldown)
	}
	return agg
}

func buildCrossChainAggregatorFromEnv() *aggregator.CrossChainAggregator {
	raw := strings.ToLower(strings.TrimSpace(os.Getenv("SWAP_CROSSCHAIN_PROVIDERS")))
	switch raw {
	case "none", "mock", "off", "false", "0":
		log.Printf("cross-chain providers disabled")
		return aggregator.NewCrossChainAggregator()
	}

	names := []string{"lifi"}
	if raw != "" {
		names = parseProviderList(raw)
	} else {
		if strings.TrimSpace(os.Getenv("SWAP_RANGO_API_KEY")) != "" {
			names = append(names, "rango")
		}
		if strings.TrimSpace(os.Getenv("SWAP_BUNGEE_API_KEY")) != "" || strings.TrimSpace(os.Getenv("SWAP_BUNGEE_AFFILIATE")) != "" {
			names = append(names, "bungee")
		}
		if strings.TrimSpace(os.Getenv("SWAP_RELAY_API_KEY")) != "" {
			names = append(names, "relay")
		}
		if okxCfg := okx.ConfigFromEnv(); okxCfg.APIKey != "" && okxCfg.SecretKey != "" && okxCfg.Passphrase != "" {
			names = append(names, "okx")
		}
		if paraswapCfg := paraswap.ConfigFromEnv(); paraswapCfg.Partner != "" {
			names = append(names, "paraswap")
		}
	}
	providers := make([]aggregator.NamedProvider, 0, len(names))
	for _, name := range names {
		if isProviderBlocked(name) {
			log.Printf("cross-chain provider %s is blocklisted; skipping", name)
			continue
		}
		switch name {
		case "lifi":
			providers = append(providers, aggregator.NamedProvider{
				Name:     "lifi",
				Provider: lifi.New(lifi.ConfigFromEnv()),
			})
		case "rango":
			providers = append(providers, aggregator.NamedProvider{
				Name:     "rango",
				Provider: rango.New(rango.ConfigFromEnv()),
			})
		case "bungee":
			providers = append(providers, aggregator.NamedProvider{
				Name:     "bungee",
				Provider: bungee.New(bungee.ConfigFromEnv()),
			})
		case "relay":
			cfg := relay.ConfigFromEnv()
			if strings.TrimSpace(cfg.APIKey) == "" {
				log.Printf("relay requires SWAP_RELAY_API_KEY; skipping")
				continue
			}
			providers = append(providers, aggregator.NamedProvider{
				Name:     "relay",
				Provider: relay.New(cfg),
			})
		case "thorchain":
			providers = append(providers, aggregator.NamedProvider{
				Name:     "thorchain",
				Provider: thorchain.New(thorchain.ConfigFromEnv()),
			})
		case "okx":
			cfg := okx.ConfigFromEnv()
			if cfg.APIKey == "" || cfg.SecretKey == "" || cfg.Passphrase == "" {
				log.Printf("okx requires OKX_API_KEY, OKX_SECRET_KEY and OKX_PASSPHRASE; skipping")
				continue
			}
			providers = append(providers, aggregator.NamedProvider{
				Name:     "okx",
				Provider: okx.New(cfg),
			})
		case "paraswap":
			providers = append(providers, aggregator.NamedProvider{
				Name:     "paraswap",
				Provider: paraswap.New(paraswap.ConfigFromEnv()),
			})
		default:
			log.Printf("unknown cross-chain provider %q; skipping", name)
		}
	}
	if len(providers) == 0 {
		return aggregator.NewCrossChainAggregator()
	}
	namesOut := make([]string, 0, len(providers))
	for _, p := range providers {
		namesOut = append(namesOut, p.Name)
	}
	log.Printf("using cross-chain providers: %v", namesOut)
	return aggregator.NewCrossChainAggregator(providers...)
}
