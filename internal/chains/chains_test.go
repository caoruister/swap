package chains

import "testing"

func TestAllChainsHaveUniqueIDs(t *testing.T) {
	all := All()
	if len(all) < 9 {
		t.Fatalf("expected at least 9 chains, got %d", len(all))
	}
	seen := make(map[string]struct{}, len(all))
	for _, c := range all {
		if c.ID == "" || c.Name == "" || c.NativeSymbol == "" {
			t.Errorf("incomplete chain entry: %+v", c)
		}
		if _, ok := seen[c.ID]; ok {
			t.Errorf("duplicate chain ID %q", c.ID)
		}
		seen[c.ID] = struct{}{}
		if c.Family == FamilyEVM && c.EVMChainID == "" {
			t.Errorf("EVM chain %s missing EVMChainID", c.ID)
		}
	}
}

func TestResolveAliases(t *testing.T) {
	cases := []struct {
		in   string
		want string
	}{
		{"eip155:1", "eip155:1"},
		{"Mainnet", "eip155:1"},
		{"arbitrum one", "eip155:42161"},
		{"42161", "eip155:42161"},
		{"Base", "eip155:8453"},
		{"BEP20", "eip155:56"},
		{"matic", "eip155:137"},
		{"OP", "eip155:10"},
		{"Avalanche C-Chain", "eip155:43114"},
		{"sol", "solana:5eykt4UsFv8P8NJdTREpY1vzqKqZKvdp"},
		{"btc", "bip122:000000000019d6689c085ae165831e93"},
		{"tron", "tron:728126428"},
		{"TRC20", "tron:728126428"},
		{"trx", "tron:728126428"},
		{"728126428", "tron:728126428"},
		{"tron:0x2b6653dc", "tron:728126428"},
		{"ltc", "litecoin:mainnet"},
		{"Litecoin", "litecoin:mainnet"},
		{"ton", "ton:-239"},
		{"Toncoin", "ton:-239"},
	}
	for _, tc := range cases {
		c, ok := Resolve(tc.in)
		if !ok {
			t.Errorf("Resolve(%q) failed", tc.in)
			continue
		}
		if c.ID != tc.want {
			t.Errorf("Resolve(%q) = %q, want %q", tc.in, c.ID, tc.want)
		}
	}
	if _, ok := Resolve("unknown-chain"); ok {
		t.Error("Resolve(unknown-chain) should fail")
	}
}

func TestByEVMChainID(t *testing.T) {
	c, ok := ByEVMChainID("42161")
	if !ok || c.ShortName != "arbitrum" {
		t.Fatalf("ByEVMChainID(42161) = (%+v, %v)", c, ok)
	}
	if _, ok := ByEVMChainID("999999"); ok {
		t.Error("ByEVMChainID(999999) should fail")
	}
}

func TestLegacyNetworkName(t *testing.T) {
	c, _ := ByID("eip155:1")
	if got := c.LegacyNetworkName(); got != "Mainnet" {
		t.Errorf("Ethereum legacy network = %q, want Mainnet", got)
	}
	c, _ = ByID("eip155:42161")
	if got := c.LegacyNetworkName(); got != "Arbitrum One" {
		t.Errorf("Arbitrum legacy network = %q, want Arbitrum One", got)
	}
	c, _ = ByID("eip155:56")
	if got := c.LegacyNetworkName(); got != "BEP20" {
		t.Errorf("BSC legacy network = %q, want BEP20", got)
	}
	c, ok := ByID("tron:728126428")
	if !ok {
		t.Fatal("ByID(tron:728126428) failed")
	}
	if c.Family != FamilyTron || c.EVMChainID != "" || c.NativeSymbol != "TRX" || c.NativeDecimals != 6 {
		t.Errorf("tron chain = %+v", c)
	}
	ltc, ok := ByID("litecoin:mainnet")
	if !ok || ltc.Family != FamilyLitecoin || ltc.NativeSymbol != "LTC" || ltc.NativeDecimals != 8 || ltc.ShortName != "litecoin" {
		t.Errorf("litecoin chain = (%+v, %v)", ltc, ok)
	}
	ton, ok := ByID("ton:-239")
	if !ok || ton.Family != FamilyTon || ton.NativeSymbol != "TON" || ton.NativeDecimals != 9 || ton.ShortName != "ton" {
		t.Errorf("ton chain = (%+v, %v)", ton, ok)
	}
}

func TestIsEVM(t *testing.T) {
	if !IsEVM("base") {
		t.Error("base should be EVM")
	}
	if IsEVM("solana") || IsEVM("bitcoin") || IsEVM("tron") || IsEVM("litecoin") || IsEVM("ton") {
		t.Error("solana/bitcoin/tron/litecoin/ton should not be EVM")
	}
	if IsEVM("nope") {
		t.Error("unknown chain should not be EVM")
	}
}
