// Package chains provides the canonical cross-chain network registry.
package chains

import "strings"

// Family identifies the address and transaction model of a chain.
type Family string

const (
	FamilyEVM      Family = "evm"
	FamilySolana   Family = "solana"
	FamilyBitcoin  Family = "bitcoin"
	FamilyTron     Family = "tron"
	FamilyLitecoin Family = "litecoin"
	FamilyTon      Family = "ton"
)

// Chain describes a supported blockchain network.
type Chain struct {
	ID             string   `json:"id"`
	Name           string   `json:"name"`
	Family         Family   `json:"family"`
	EVMChainID     string   `json:"evm_chain_id,omitempty"`
	ShortName      string   `json:"short_name,omitempty"`
	NativeSymbol   string   `json:"native_symbol"`
	NativeDecimals int      `json:"native_decimals"`
	ExplorerURL    string   `json:"explorer_url,omitempty"`
	Confirmations  int      `json:"confirmations"`
	LogoURI        string   `json:"logo_uri,omitempty"`
	Aliases        []string `json:"-"`
}

// LegacyNetworkName returns the network label historically used by the
// terminal client and the legacy /v1/swaprate endpoint.
func (c Chain) LegacyNetworkName() string {
	switch c.ShortName {
	case "ethereum":
		return "Mainnet"
	case "arbitrum":
		return "Arbitrum One"
	case "bsc":
		return "BEP20"
	case "base":
		return "Base"
	case "polygon":
		return "Polygon"
	case "optimism":
		return "Optimism"
	case "avalanche":
		return "Avalanche"
	case "solana":
		return "Solana"
	case "bitcoin":
		return "Bitcoin"
	case "tron":
		return "TRON"
	case "litecoin":
		return "Litecoin"
	case "ton":
		return "TON"
	default:
		return c.Name
	}
}

var registry = []Chain{
	{
		ID:             "eip155:1",
		Name:           "Ethereum",
		Family:         FamilyEVM,
		EVMChainID:     "1",
		ShortName:      "ethereum",
		NativeSymbol:   "ETH",
		NativeDecimals: 18,
		ExplorerURL:    "https://etherscan.io",
		Confirmations:  12,
		Aliases:        []string{"mainnet", "ethereum", "eth", "erc20", "ethereum mainnet"},
	},
	{
		ID:             "eip155:42161",
		Name:           "Arbitrum One",
		Family:         FamilyEVM,
		EVMChainID:     "42161",
		ShortName:      "arbitrum",
		NativeSymbol:   "ETH",
		NativeDecimals: 18,
		ExplorerURL:    "https://arbiscan.io",
		Confirmations:  12,
		Aliases:        []string{"arbitrum", "arbitrum one", "arb", "arb1"},
	},
	{
		ID:             "eip155:8453",
		Name:           "Base",
		Family:         FamilyEVM,
		EVMChainID:     "8453",
		ShortName:      "base",
		NativeSymbol:   "ETH",
		NativeDecimals: 18,
		ExplorerURL:    "https://basescan.org",
		Confirmations:  12,
		Aliases:        []string{"base"},
	},
	{
		ID:             "eip155:56",
		Name:           "BNB Smart Chain",
		Family:         FamilyEVM,
		EVMChainID:     "56",
		ShortName:      "bsc",
		NativeSymbol:   "BNB",
		NativeDecimals: 18,
		ExplorerURL:    "https://bscscan.com",
		Confirmations:  15,
		Aliases:        []string{"bsc", "bep20", "binance smart chain", "bnb chain", "bnb smart chain"},
	},
	{
		ID:             "eip155:137",
		Name:           "Polygon",
		Family:         FamilyEVM,
		EVMChainID:     "137",
		ShortName:      "polygon",
		NativeSymbol:   "POL",
		NativeDecimals: 18,
		ExplorerURL:    "https://polygonscan.com",
		Confirmations:  128,
		Aliases:        []string{"polygon", "matic", "pol"},
	},
	{
		ID:             "eip155:10",
		Name:           "Optimism",
		Family:         FamilyEVM,
		EVMChainID:     "10",
		ShortName:      "optimism",
		NativeSymbol:   "ETH",
		NativeDecimals: 18,
		ExplorerURL:    "https://optimistic.etherscan.io",
		Confirmations:  12,
		Aliases:        []string{"optimism", "op"},
	},
	{
		ID:             "eip155:43114",
		Name:           "Avalanche C-Chain",
		Family:         FamilyEVM,
		EVMChainID:     "43114",
		ShortName:      "avalanche",
		NativeSymbol:   "AVAX",
		NativeDecimals: 18,
		ExplorerURL:    "https://snowtrace.io",
		Confirmations:  1,
		Aliases:        []string{"avalanche", "avalanche c-chain", "avaxc", "avax"},
	},
	{
		ID:             "solana:5eykt4UsFv8P8NJdTREpY1vzqKqZKvdp",
		Name:           "Solana",
		Family:         FamilySolana,
		ShortName:      "solana",
		NativeSymbol:   "SOL",
		NativeDecimals: 9,
		ExplorerURL:    "https://solscan.io",
		Confirmations:  1,
		Aliases:        []string{"solana", "sol"},
	},
	{
		ID:             "bip122:000000000019d6689c085ae165831e93",
		Name:           "Bitcoin",
		Family:         FamilyBitcoin,
		ShortName:      "bitcoin",
		NativeSymbol:   "BTC",
		NativeDecimals: 8,
		ExplorerURL:    "https://mempool.space",
		Confirmations:  6,
		Aliases:        []string{"bitcoin", "btc"},
	},
	{
		ID:             "tron:728126428",
		Name:           "Tron",
		Family:         FamilyTron,
		ShortName:      "tron",
		NativeSymbol:   "TRX",
		NativeDecimals: 6,
		ExplorerURL:    "https://tronscan.org",
		Confirmations:  19,
		Aliases:        []string{"tron", "trx", "trc20", "tron mainnet", "728126428", "tron:0x2b6653dc"},
	},
	{
		ID:             "litecoin:mainnet",
		Name:           "Litecoin",
		Family:         FamilyLitecoin,
		ShortName:      "litecoin",
		NativeSymbol:   "LTC",
		NativeDecimals: 8,
		ExplorerURL:    "https://blockchair.com/litecoin",
		Confirmations:  6,
		Aliases:        []string{"litecoin", "ltc"},
	},
	{
		ID:             "ton:-239",
		Name:           "TON",
		Family:         FamilyTon,
		ShortName:      "ton",
		NativeSymbol:   "TON",
		NativeDecimals: 9,
		ExplorerURL:    "https://tonviewer.com",
		Confirmations:  1,
		Aliases:        []string{"ton", "toncoin", "the open network", "-239"},
	},
}

// All returns a copy of every registered chain.
func All() []Chain {
	out := make([]Chain, len(registry))
	copy(out, registry)
	return out
}

// ByID resolves a chain by its CAIP-2 identifier (case-insensitive).
func ByID(id string) (Chain, bool) {
	id = strings.TrimSpace(id)
	if id == "" {
		return Chain{}, false
	}
	for _, c := range registry {
		if strings.EqualFold(c.ID, id) {
			return c, true
		}
	}
	return Chain{}, false
}

// ByEVMChainID resolves an EVM chain by its numeric chain id.
func ByEVMChainID(chainID string) (Chain, bool) {
	chainID = strings.TrimSpace(chainID)
	if chainID == "" {
		return Chain{}, false
	}
	for _, c := range registry {
		if c.EVMChainID != "" && c.EVMChainID == chainID {
			return c, true
		}
	}
	return Chain{}, false
}

// Resolve accepts a CAIP-2 id, numeric EVM chain id, short name or alias.
func Resolve(identifier string) (Chain, bool) {
	id := strings.TrimSpace(identifier)
	if id == "" {
		return Chain{}, false
	}
	if c, ok := ByID(id); ok {
		return c, true
	}
	if c, ok := ByEVMChainID(id); ok {
		return c, true
	}
	lower := strings.ToLower(id)
	for _, c := range registry {
		if strings.ToLower(c.ShortName) == lower {
			return c, true
		}
		for _, alias := range c.Aliases {
			if alias == lower {
				return c, true
			}
		}
	}
	return Chain{}, false
}

// IsEVM reports whether identifier resolves to an EVM chain.
func IsEVM(identifier string) bool {
	c, ok := Resolve(identifier)
	return ok && c.Family == FamilyEVM
}
