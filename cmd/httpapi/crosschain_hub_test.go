package main

import "testing"

func TestNewCrossChainAggregatorFromEnv(t *testing.T) {
	t.Run("default enables lifi", func(t *testing.T) {
		t.Setenv("SWAP_CROSSCHAIN_PROVIDERS", "")
		t.Setenv("SWAP_RANGO_API_KEY", "")
		a := newCrossChainAggregatorFromEnv()
		names := a.Providers()
		if len(names) != 1 || names[0] != "lifi" {
			t.Fatalf("providers = %v, want [lifi]", names)
		}
	})

	t.Run("rango auto-enabled when api key set", func(t *testing.T) {
		t.Setenv("SWAP_CROSSCHAIN_PROVIDERS", "")
		t.Setenv("SWAP_RANGO_API_KEY", "test-key")
		a := newCrossChainAggregatorFromEnv()
		names := a.Providers()
		if len(names) != 2 || names[0] != "lifi" || names[1] != "rango" {
			t.Fatalf("providers = %v, want [lifi rango]", names)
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
