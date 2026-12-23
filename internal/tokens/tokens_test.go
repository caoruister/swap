package tokens

import (
	"strings"
	"testing"

	"github.com/lfaoro/swap/internal/chains"
)

func TestFindBySymbolAndAddress(t *testing.T) {
	tok, ok := Find("eip155:42161", "usdc")
	if !ok {
		t.Fatal("Find USDC on Arbitrum failed")
	}
	if tok.Address != "0xaf88d065e77c8cC2239327C5EDb3A432268e5831" || tok.Decimals != 6 {
		t.Fatalf("unexpected Arbitrum USDC token: %+v", tok)
	}

	tok, ok = Find("42161", strings.ToLower("0xaf88d065e77c8cC2239327C5EDb3A432268e5831"))
	if !ok || tok.Symbol != "USDC" {
		t.Fatalf("Find USDC by address = (%+v, %v)", tok, ok)
	}

	tok, ok = Find("42161", "USDC.e")
	if !ok || tok.Symbol != "USDC.e" {
		t.Fatalf("Find USDC.e = (%+v, %v)", tok, ok)
	}
	if !containsTag(tok.Tags, "bridged") {
		t.Errorf("USDC.e should be tagged bridged, got %v", tok.Tags)
	}
}

func TestFindNativeTokens(t *testing.T) {
	tok, ok := Find("eip155:1", "ETH")
	if !ok || !tok.IsNative() || tok.Decimals != 18 {
		t.Fatalf("Ethereum ETH = (%+v, %v)", tok, ok)
	}
	tok, ok = Find("solana", "SOL")
	if !ok || !tok.IsNative() || tok.Decimals != 9 {
		t.Fatalf("Solana SOL = (%+v, %v)", tok, ok)
	}
	tok, ok = Find("bitcoin", "BTC")
	if !ok || !tok.IsNative() || tok.Decimals != 8 {
		t.Fatalf("Bitcoin BTC = (%+v, %v)", tok, ok)
	}
	tok, ok = Find("bsc", "BNB")
	if !ok || !tok.IsNative() || tok.Decimals != 18 {
		t.Fatalf("BSC BNB = (%+v, %v)", tok, ok)
	}
	tok, ok = Find("tron", "TRX")
	if !ok || !tok.IsNative() || tok.Decimals != 6 {
		t.Fatalf("Tron TRX = (%+v, %v)", tok, ok)
	}
	tok, ok = Find("tron:728126428", "USDT")
	if !ok || tok.Address != "TR7NHqjeKQxGTCi8q8ZY4pL8otSzgjLj6t" || tok.Decimals != 6 {
		t.Fatalf("Tron USDT = (%+v, %v)", tok, ok)
	}
	tok, ok = Find("litecoin", "LTC")
	if !ok || !tok.IsNative() || tok.Decimals != 8 {
		t.Fatalf("Litecoin LTC = (%+v, %v)", tok, ok)
	}
	tok, ok = Find("ton", "TON")
	if !ok || !tok.IsNative() || tok.Decimals != 9 {
		t.Fatalf("TON TON = (%+v, %v)", tok, ok)
	}
	tok, ok = Find("ton:-239", "USDT")
	if !ok || tok.Address != "EQCxE6mUtQJKFnGfaROTKOt1lZbDiiX1kCixRv7Nw2Id_sDs" || tok.Decimals != 6 {
		t.Fatalf("TON USDT = (%+v, %v)", tok, ok)
	}
}

func TestFindRejectsUnknown(t *testing.T) {
	if _, ok := Find("eip155:42161", "NOTATOKEN"); ok {
		t.Error("expected unknown symbol to fail")
	}
	if _, ok := Find("unknown-chain", "USDC"); ok {
		t.Error("expected unknown chain to fail")
	}
	if _, ok := Find("eip155:1", ""); ok {
		t.Error("expected empty identifier to fail")
	}
}

func TestRegistryIntegrity(t *testing.T) {
	seen := make(map[string]struct{})
	for _, tok := range All() {
		if _, ok := chains.Resolve(tok.ChainID); !ok {
			t.Errorf("token %s references unknown chain %s", tok.Symbol, tok.ChainID)
		}
		if tok.Symbol == "" || tok.Name == "" {
			t.Errorf("token missing symbol/name: %+v", tok)
		}
		if tok.Decimals < 0 || tok.Decimals > 36 {
			t.Errorf("token %s on %s has suspicious decimals %d", tok.Symbol, tok.ChainID, tok.Decimals)
		}
		if !tok.IsNative() && !strings.HasPrefix(tok.Address, "0x") &&
			tok.ChainID != "solana:5eykt4UsFv8P8NJdTREpY1vzqKqZKvdp" &&
			!(tok.ChainID == "tron:728126428" && strings.HasPrefix(tok.Address, "T")) &&
			!(tok.ChainID == "ton:-239" && len(tok.Address) == 48) {
			t.Errorf("token %s on %s has unexpected address %q", tok.Symbol, tok.ChainID, tok.Address)
		}
		key := tok.ChainID + "|" + strings.ToLower(tok.Symbol)
		if _, ok := seen[key]; ok {
			t.Errorf("duplicate token symbol %s on %s", tok.Symbol, tok.ChainID)
		}
		seen[key] = struct{}{}
	}
}

func TestByChainAndSearch(t *testing.T) {
	list := ByChain("eip155:42161")
	if len(list) == 0 {
		t.Fatal("expected Arbitrum tokens")
	}
	for _, tok := range list {
		if tok.ChainID != "eip155:42161" {
			t.Errorf("ByChain returned token on %s", tok.ChainID)
		}
	}

	found := Search("eip155:42161", "usdc")
	if len(found) != 2 {
		t.Fatalf("Search(arbitrum, usdc) returned %d tokens, want 2", len(found))
	}
	if len(Search("eip155:42161", "zzz")) != 0 {
		t.Error("expected no search results for zzz")
	}
	if len(Search("", "USDC")) == 0 {
		t.Error("expected global search results")
	}
	if ByChain("unknown") != nil {
		t.Error("expected nil tokens for unknown chain")
	}
}

func TestFindByAddress(t *testing.T) {
	tok, ok := FindByAddress("base", "0x833589fcd6edb6e08f4c7c32d4f71b54bda02913")
	if !ok || tok.Symbol != "USDC" {
		t.Fatalf("FindByAddress(base, USDC) = (%+v, %v)", tok, ok)
	}
	if _, ok := FindByAddress("base", "0x0000000000000000000000000000000000000000"); ok {
		t.Error("expected zero address lookup to fail")
	}
}

func containsTag(tags []string, want string) bool {
	for _, tag := range tags {
		if tag == want {
			return true
		}
	}
	return false
}
