package main

import (
	"testing"
	"time"
)

func TestNewCrossChainAggregatorFromEnv(t *testing.T) {
	t.Run("default enables lifi", func(t *testing.T) {
		t.Setenv("SWAP_CROSSCHAIN_PROVIDERS", "")
		t.Setenv("SWAP_RANGO_API_KEY", "")
		t.Setenv("SWAP_BUNGEE_API_KEY", "")
		t.Setenv("SWAP_BUNGEE_AFFILIATE", "")
		t.Setenv("SWAP_RELAY_API_KEY", "")
		t.Setenv("SWAP_PARASWAP_PARTNER", "")
		a := newCrossChainAggregatorFromEnv()
		names := a.Providers()
		if len(names) != 1 || names[0] != "lifi" {
			t.Fatalf("providers = %v, want [lifi]", names)
		}
	})

	t.Run("rango auto-enabled when api key set", func(t *testing.T) {
		t.Setenv("SWAP_CROSSCHAIN_PROVIDERS", "")
		t.Setenv("SWAP_RANGO_API_KEY", "test-key")
		t.Setenv("SWAP_BUNGEE_API_KEY", "")
		t.Setenv("SWAP_BUNGEE_AFFILIATE", "")
		t.Setenv("SWAP_RELAY_API_KEY", "")
		t.Setenv("SWAP_PARASWAP_PARTNER", "")
		a := newCrossChainAggregatorFromEnv()
		names := a.Providers()
		if len(names) != 2 || names[0] != "lifi" || names[1] != "rango" {
			t.Fatalf("providers = %v, want [lifi rango]", names)
		}
	})

	t.Run("bungee and relay auto-enabled with credentials", func(t *testing.T) {
		t.Setenv("SWAP_CROSSCHAIN_PROVIDERS", "")
		t.Setenv("SWAP_RANGO_API_KEY", "")
		t.Setenv("SWAP_BUNGEE_AFFILIATE", "swap-test")
		t.Setenv("SWAP_RELAY_API_KEY", "relay-key")
		t.Setenv("SWAP_PARASWAP_PARTNER", "")
		a := newCrossChainAggregatorFromEnv()
		names := a.Providers()
		if len(names) != 3 || names[0] != "lifi" || names[1] != "bungee" || names[2] != "relay" {
			t.Fatalf("providers = %v, want [lifi bungee relay]", names)
		}
	})

	t.Run("explicit all providers", func(t *testing.T) {
		t.Setenv("SWAP_CROSSCHAIN_PROVIDERS", "lifi,rango,bungee,relay")
		t.Setenv("SWAP_RELAY_API_KEY", "relay-key")
		a := newCrossChainAggregatorFromEnv()
		names := a.Providers()
		if len(names) != 4 || names[0] != "lifi" || names[1] != "rango" || names[2] != "bungee" || names[3] != "relay" {
			t.Fatalf("providers = %v, want [lifi rango bungee relay]", names)
		}
	})

	t.Run("relay skipped without api key", func(t *testing.T) {
		t.Setenv("SWAP_CROSSCHAIN_PROVIDERS", "lifi,relay")
		t.Setenv("SWAP_RELAY_API_KEY", "")
		a := newCrossChainAggregatorFromEnv()
		names := a.Providers()
		if len(names) != 1 || names[0] != "lifi" {
			t.Fatalf("providers = %v, want [lifi]", names)
		}
	})

	t.Run("explicit lifi and rango", func(t *testing.T) {
		t.Setenv("SWAP_CROSSCHAIN_PROVIDERS", "lifi,rango")
		a := newCrossChainAggregatorFromEnv()
		names := a.Providers()
		if len(names) != 2 || names[0] != "lifi" || names[1] != "rango" {
			t.Fatalf("providers = %v, want [lifi rango]", names)
		}
	})

	t.Run("explicit thorchain quote provider", func(t *testing.T) {
		t.Setenv("SWAP_CROSSCHAIN_PROVIDERS", "lifi,thorchain")
		a := newCrossChainAggregatorFromEnv()
		names := a.Providers()
		if len(names) != 2 || names[0] != "lifi" || names[1] != "thorchain" {
			t.Fatalf("providers = %v, want [lifi thorchain]", names)
		}
	})

	t.Run("paraswap auto-enabled when partner set", func(t *testing.T) {
		t.Setenv("SWAP_CROSSCHAIN_PROVIDERS", "")
		t.Setenv("SWAP_RANGO_API_KEY", "")
		t.Setenv("SWAP_BUNGEE_API_KEY", "")
		t.Setenv("SWAP_BUNGEE_AFFILIATE", "")
		t.Setenv("SWAP_RELAY_API_KEY", "")
		t.Setenv("SWAP_PARASWAP_PARTNER", "swapmesh")
		a := newCrossChainAggregatorFromEnv()
		names := a.Providers()
		if len(names) != 2 || names[0] != "lifi" || names[1] != "paraswap" {
			t.Fatalf("providers = %v, want [lifi paraswap]", names)
		}
		if sameChain := a.SameChainProviders(); len(sameChain) != 2 || sameChain[0] != "lifi" || sameChain[1] != "paraswap" {
			t.Fatalf("same-chain providers = %v, want [lifi paraswap]", sameChain)
		}
		if crossChain := a.CrossChainProviders(); len(crossChain) != 1 || crossChain[0] != "lifi" {
			t.Fatalf("cross-chain providers = %v, want [lifi]", crossChain)
		}
	})

	t.Run("explicit paraswap provider", func(t *testing.T) {
		t.Setenv("SWAP_CROSSCHAIN_PROVIDERS", "lifi,paraswap")
		t.Setenv("SWAP_PARASWAP_PARTNER", "")
		a := newCrossChainAggregatorFromEnv()
		names := a.Providers()
		if len(names) != 2 || names[0] != "lifi" || names[1] != "paraswap" {
			t.Fatalf("providers = %v, want [lifi paraswap]", names)
		}
	})

	t.Run("disabled", func(t *testing.T) {
		t.Setenv("SWAP_CROSSCHAIN_PROVIDERS", "none")
		a := newCrossChainAggregatorFromEnv()
		if len(a.Providers()) != 0 {
			t.Fatalf("providers = %v, want none", a.Providers())
		}
	})

	t.Run("unknown entries are skipped", func(t *testing.T) {
		t.Setenv("SWAP_CROSSCHAIN_PROVIDERS", "lifi,unknown")
		a := newCrossChainAggregatorFromEnv()
		names := a.Providers()
		if len(names) != 1 || names[0] != "lifi" {
			t.Fatalf("providers = %v, want [lifi]", names)
		}
	})

	t.Run("only unknown entries", func(t *testing.T) {
		t.Setenv("SWAP_CROSSCHAIN_PROVIDERS", "unknown")
		a := newCrossChainAggregatorFromEnv()
		if len(a.Providers()) != 0 {
			t.Fatalf("providers = %v, want none", a.Providers())
		}
	})
}

func TestCrossChainQuoteCacheTTLFromEnv(t *testing.T) {
	cases := []struct {
		name string
		raw  string
		want time.Duration
	}{
		{"default", "", defaultCrossChainQuoteCacheTTL},
		{"explicit duration", "15s", 15 * time.Second},
		{"disabled zero", "0", 0},
		{"disabled word", "off", 0},
		{"invalid falls back", "soon", defaultCrossChainQuoteCacheTTL},
		{"capped", "5m", maxCrossChainQuoteCacheTTL},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Setenv("SWAP_QUOTE_CACHE_TTL", tc.raw)
			if got := crossChainQuoteCacheTTLFromEnv(); got != tc.want {
				t.Fatalf("ttl = %s, want %s", got, tc.want)
			}
		})
	}
}

func TestProviderRateLimitCooldownFromEnv(t *testing.T) {
	cases := []struct {
		name string
		raw  string
		want time.Duration
	}{
		{"default", "", defaultProviderRateLimitCooldown},
		{"explicit duration", "45s", 45 * time.Second},
		{"disabled zero", "0", 0},
		{"disabled word", "off", 0},
		{"invalid falls back", "later", defaultProviderRateLimitCooldown},
		{"capped", "2h", maxProviderRateLimitCooldown},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Setenv("SWAP_PROVIDER_RATELIMIT_COOLDOWN", tc.raw)
			if got := providerRateLimitCooldownFromEnv(); got != tc.want {
				t.Fatalf("cooldown = %s, want %s", got, tc.want)
			}
		})
	}
}
