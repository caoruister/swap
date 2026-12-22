// Package tokens provides the curated cross-chain token registry.
package tokens

import (
	"strings"

	"github.com/lfaoro/swap/internal/chains"
)

// NativeAddress is the sentinel address used for a chain's native asset.
const NativeAddress = "native"

// Token describes an asset deployed on a specific chain.
type Token struct {
	ChainID     string   `json:"chain_id"`
	Address     string   `json:"address"`
	Symbol      string   `json:"symbol"`
	Name        string   `json:"name"`
	Decimals    int      `json:"decimals"`
	CoingeckoID string   `json:"coingecko_id,omitempty"`
	LogoURI     string   `json:"logo_uri,omitempty"`
	Verified    bool     `json:"verified"`
	Tags        []string `json:"tags,omitempty"`
}

// IsNative reports whether the token is the chain's native asset.
func (t Token) IsNative() bool {
	return strings.EqualFold(t.Address, NativeAddress)
}

// All returns a copy of every registered token.
func All() []Token {
	out := make([]Token, len(registry))
	copy(out, registry)
	return out
}

// ByChain returns all tokens registered on the given chain identifier.
func ByChain(chainIdentifier string) []Token {
	c, ok := chains.Resolve(chainIdentifier)
	if !ok {
		return nil
	}
	out := make([]Token, 0, 16)
	for _, t := range registry {
		if t.ChainID == c.ID {
			out = append(out, t)
		}
	}
	return out
}

// Find resolves a token on a chain by symbol or contract address.
// Matching is case-insensitive.
func Find(chainIdentifier, identifier string) (Token, bool) {
	c, ok := chains.Resolve(chainIdentifier)
	if !ok {
		return Token{}, false
	}
	id := strings.TrimSpace(identifier)
	if id == "" {
		return Token{}, false
	}
	lower := strings.ToLower(id)
	for _, t := range registry {
		if t.ChainID != c.ID {
			continue
		}
		if strings.ToLower(t.Symbol) == lower || strings.ToLower(t.Address) == lower {
			return t, true
		}
	}
	return Token{}, false
}

// FindByAddress resolves a token by its contract address on a chain.
func FindByAddress(chainIdentifier, address string) (Token, bool) {
	c, ok := chains.Resolve(chainIdentifier)
	if !ok {
		return Token{}, false
	}
	addr := strings.TrimSpace(address)
	if addr == "" {
		return Token{}, false
	}
	for _, t := range registry {
		if t.ChainID == c.ID && strings.EqualFold(t.Address, addr) {
			return t, true
		}
	}
	return Token{}, false
}

// Search filters tokens by symbol, name or address. An empty chain identifier
// searches every registered chain.
func Search(chainIdentifier, query string) []Token {
	query = strings.ToLower(strings.TrimSpace(query))
	source := registry
	if strings.TrimSpace(chainIdentifier) != "" {
		c, ok := chains.Resolve(chainIdentifier)
		if !ok {
			return nil
		}
		source = make([]Token, 0, 16)
		for _, t := range registry {
			if t.ChainID == c.ID {
				source = append(source, t)
			}
		}
	}
	if query == "" {
		out := make([]Token, len(source))
		copy(out, source)
		return out
	}
	out := make([]Token, 0, len(source))
	for _, t := range source {
		if strings.Contains(strings.ToLower(t.Symbol), query) ||
			strings.Contains(strings.ToLower(t.Name), query) ||
			strings.Contains(strings.ToLower(t.Address), query) {
			out = append(out, t)
		}
	}
	return out
}
