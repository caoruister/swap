package tokens

const (
	ethereumChainID  = "eip155:1"
	arbitrumChainID  = "eip155:42161"
	baseChainID      = "eip155:8453"
	bscChainID       = "eip155:56"
	polygonChainID   = "eip155:137"
	optimismChainID  = "eip155:10"
	avalancheChainID = "eip155:43114"
	solanaChainID    = "solana:5eykt4UsFv8P8NJdTREpY1vzqKqZKvdp"
	bitcoinChainID   = "bip122:000000000019d6689c085ae165831e93"
	tronChainID      = "tron:728126428"
	litecoinChainID  = "litecoin:mainnet"
	tonChainID       = "ton:-239"
)

func tok(chainID, address, symbol, name string, decimals int, coingeckoID string, tags ...string) Token {
	return Token{
		ChainID:     chainID,
		Address:     address,
		Symbol:      symbol,
		Name:        name,
		Decimals:    decimals,
		CoingeckoID: coingeckoID,
		Verified:    true,
		Tags:        tags,
	}
}

var registry = []Token{
	// Ethereum
	tok(ethereumChainID, NativeAddress, "ETH", "Ether", 18, "ethereum"),
	tok(ethereumChainID, "0xA0b86991c6218b36c1d19D4a2e9Eb0cE3606eB48", "USDC", "USD Coin", 6, "usd-coin"),
	tok(ethereumChainID, "0xdAC17F958D2ee523a2206206994597C13D831ec7", "USDT", "Tether", 6, "tether"),
	tok(ethereumChainID, "0x6B175474E89094C44Da98b954EedeAC495271d0F", "DAI", "Dai Stablecoin", 18, "dai"),
	tok(ethereumChainID, "0x2260FAC5E5542a773Aa44fBCfeDf7C193bc2C599", "WBTC", "Wrapped Bitcoin", 8, "bitcoin"),
	tok(ethereumChainID, "0x514910771AF9Ca656af840dff83E8264EcF986CA", "LINK", "Chainlink", 18, "chainlink"),
	tok(ethereumChainID, "0x1f9840a85d5aF5bf1D1762F925BDADdC4201F984", "UNI", "Uniswap", 18, "uniswap"),
	tok(ethereumChainID, "0x7Fc66500c84A76Ad7e9c93437bFc5Ac33E2DDaE9", "AAVE", "Aave", 18, "aave"),

	// Arbitrum One
	tok(arbitrumChainID, NativeAddress, "ETH", "Ether", 18, "ethereum"),
	tok(arbitrumChainID, "0xaf88d065e77c8cC2239327C5EDb3A432268e5831", "USDC", "USD Coin", 6, "usd-coin"),
	tok(arbitrumChainID, "0xFF970A61A04b1cA14834A43f5dE4533eBDDB5CC8", "USDC.e", "Bridged USD Coin", 6, "usd-coin", "bridged"),
	tok(arbitrumChainID, "0xFd086bC7CD5C481DCC9C85ebE478A1C0b69FCbb9", "USDT", "Tether", 6, "tether"),
	tok(arbitrumChainID, "0xDA10009cBd5D07dd0CeCc66161FC93D7c9000da1", "DAI", "Dai Stablecoin", 18, "dai"),
	tok(arbitrumChainID, "0x2f2a2543B76A4166549F7aAb2e75Bef0aEfC5B0f", "WBTC", "Wrapped Bitcoin", 8, "bitcoin"),
	tok(arbitrumChainID, "0x912CE59144191C1204E64559FE8253a0e49E6548", "ARB", "Arbitrum", 18, "arbitrum"),
	tok(arbitrumChainID, "0xf97f4df75117a78c1A5a0DBb814Af92458539784", "LINK", "Chainlink", 18, "chainlink"),
	tok(arbitrumChainID, "0xFa7F8980b0f1E64A2062791cc3b0871572f1F7f0", "UNI", "Uniswap", 18, "uniswap"),

	// Base
	tok(baseChainID, NativeAddress, "ETH", "Ether", 18, "ethereum"),
	tok(baseChainID, "0x833589fCD6eDb6E08f4c7C32D4f71b54bdA02913", "USDC", "USD Coin", 6, "usd-coin"),
	tok(baseChainID, "0xcbB7C0000aB88B473b1f5aFd9ef808440eed33Bf", "cbBTC", "Coinbase Wrapped BTC", 8, "coinbase-wrapped-btc"),
	tok(baseChainID, "0x50c5725949A6F0c72E6C4a641F24049A917DB0Cb", "DAI", "Dai Stablecoin", 18, "dai"),
	tok(baseChainID, "0xfde4C96c8593536E31F229EA8f37b2ADa2699bb2", "USDT", "Tether", 6, "tether"),
	tok(baseChainID, "0x88Fb150BDc53Df76642b3C5B501c17f6F76f16a8", "LINK", "Chainlink", 18, "chainlink"),
	tok(baseChainID, "0x940181a94A35A4569E4529A3CDfB74e38FD98631", "AERO", "Aerodrome Finance", 18, "aerodrome-finance"),

	// BNB Smart Chain
	tok(bscChainID, NativeAddress, "BNB", "BNB", 18, "binancecoin"),
	tok(bscChainID, "0x2170Ed0880ac9A755fd29B2688956BD959F933F8", "ETH", "Binance-Peg Ethereum", 18, "ethereum", "bridged"),
	tok(bscChainID, "0x8AC76a51cc950d9822D68b83fE1Ad97B32Cd580d", "USDC", "USD Coin", 18, "usd-coin"),
	tok(bscChainID, "0x55d398326f99059fF775485246999027B3197955", "USDT", "Tether", 18, "tether"),
	tok(bscChainID, "0x1AF3F329e8BE154074D8769D1FFa4eE058B1DBc3", "DAI", "Dai Stablecoin", 18, "dai"),
	tok(bscChainID, "0x7130d2A12B9BCbfae4f2634d864A1Ee1Ce3Ead9c", "BTCB", "Bitcoin BEP2", 18, "binance-bitcoin"),
	tok(bscChainID, "0xF8A0BF9cF54Bb92F17374d9e9A321E6a111a51bD", "LINK", "Chainlink", 18, "chainlink"),
	tok(bscChainID, "0x0E09FaBB73Bd3Ade0a17ECC321fD13a19e81cE82", "CAKE", "PancakeSwap", 18, "pancakeswap-token"),

	// Polygon
	tok(polygonChainID, NativeAddress, "POL", "Polygon Ecosystem Token", 18, "polygon-ecosystem-token"),
	tok(polygonChainID, "0x7ceB23fD6bC0adD59E62ac25578270cFf1b9f619", "ETH", "Wrapped Ether", 18, "ethereum", "bridged"),
	tok(polygonChainID, "0x3c499c542cEF5E3811e1192ce70d8cC03d5c3359", "USDC", "USD Coin", 6, "usd-coin"),
	tok(polygonChainID, "0x2791Bca1f2de4661ED88A30C99A7a9449Aa84174", "USDC.e", "Bridged USD Coin", 6, "usd-coin", "bridged"),
	tok(polygonChainID, "0xc2132D05D31c914a87C6611C10748AEb04B58e8F", "USDT", "Tether", 6, "tether"),
	tok(polygonChainID, "0x8f3Cf7ad23Cd3CaDbD9735AFf958023239c6A063", "DAI", "Dai Stablecoin", 18, "dai"),
	tok(polygonChainID, "0x1BFD67037B42Cf73acF2047067bd4F2C47D9BfD6", "WBTC", "Wrapped Bitcoin", 8, "bitcoin"),
	tok(polygonChainID, "0x53E0bca35eC356BD5ddDFebbD1Fc0fD03FaBad39", "LINK", "Chainlink", 18, "chainlink"),

	// Optimism
	tok(optimismChainID, NativeAddress, "ETH", "Ether", 18, "ethereum"),
	tok(optimismChainID, "0x0b2C639c533813f4Aa9D7837CAf62653d097Ff85", "USDC", "USD Coin", 6, "usd-coin"),
	tok(optimismChainID, "0x7F5c764cBc14f9669B88837ca1490cCa17c31607", "USDC.e", "Bridged USD Coin", 6, "usd-coin", "bridged"),
	tok(optimismChainID, "0x94b008aA00579c1307B0EF2c499aD98a8ce58e58", "USDT", "Tether", 6, "tether"),
	tok(optimismChainID, "0xDA10009cBd5D07dd0CeCc66161FC93D7c9000da1", "DAI", "Dai Stablecoin", 18, "dai"),
	tok(optimismChainID, "0x68f180fcCe6836688e9084f035309E29Bf0A2095", "WBTC", "Wrapped Bitcoin", 8, "bitcoin"),
	tok(optimismChainID, "0x4200000000000000000000000000000000000042", "OP", "Optimism", 18, "optimism"),
	tok(optimismChainID, "0x350a791Bfc2C21F9Ed5d10980Dad2e2638ffa7f6", "LINK", "Chainlink", 18, "chainlink"),
	tok(optimismChainID, "0x6fd9d7AD17242c41f7131d257212c54A0e816691", "UNI", "Uniswap", 18, "uniswap"),

	// Avalanche C-Chain
	tok(avalancheChainID, NativeAddress, "AVAX", "Avalanche", 18, "avalanche-2"),
	tok(avalancheChainID, "0x49D5c2BdFfac6CE2BFdB6640F4F80f226bc10bAB", "ETH", "Wrapped Ether", 18, "ethereum", "bridged"),
	tok(avalancheChainID, "0xB97EF9Ef8734C71904D8002F8b6Bc66Dd9c48a6E", "USDC", "USD Coin", 6, "usd-coin"),
	tok(avalancheChainID, "0x9702230A8Ea53601f5cD2dc00fDBc13d4dF4A8c7", "USDT", "Tether", 6, "tether"),
	tok(avalancheChainID, "0xd586E7F844cEa2F87f50152665BCbc2C279D8d70", "DAI", "Dai Stablecoin", 18, "dai"),
	tok(avalancheChainID, "0x50b7545627a5162F82A992c33b87aDc75187B218", "WBTC", "Wrapped Bitcoin", 8, "bitcoin"),
	tok(avalancheChainID, "0x5947BB275c521040051D1bf4352722356C457f96", "LINK", "Chainlink", 18, "chainlink"),
	tok(avalancheChainID, "0x63a72806098d3D9540f05854f9c23fA2a2776CEf", "AAVE", "Aave", 18, "aave"),

	// Solana
	tok(solanaChainID, NativeAddress, "SOL", "Solana", 9, "solana"),
	tok(solanaChainID, "EPjFWdd5AufqSSqeM2qN1xzybapC8G4wEGGkZwyTDt1v", "USDC", "USD Coin", 6, "usd-coin"),
	tok(solanaChainID, "Es9vMFrzaCERmJfrF4H2FYD4KCoNkY11McCe8BenwNYB", "USDT", "Tether", 6, "tether"),
	tok(solanaChainID, "JUPyiwrYJFskUPiHa7hkeR8VUtAeFoSYbKedZNsDvCN", "JUP", "Jupiter", 6, "jupiter-exchange-solana"),
	tok(solanaChainID, "4k3Dyjzvzp8eMZWUXbBCjEvwSkkk59S5iCNLY3QrkX6R", "RAY", "Raydium", 6, "raydium"),
	tok(solanaChainID, "DezXAZ8z7PnrnRJjz3wXBoRgixCa6xjnB7YaB1pPB263", "BONK", "Bonk", 5, "bonk"),

	// Bitcoin
	tok(bitcoinChainID, NativeAddress, "BTC", "Bitcoin", 8, "bitcoin"),

	// Tron
	tok(tronChainID, NativeAddress, "TRX", "TRON", 6, "tron"),
	tok(tronChainID, "TR7NHqjeKQxGTCi8q8ZY4pL8otSzgjLj6t", "USDT", "Tether USD (TRC20)", 6, "tether"),

	// Litecoin
	tok(litecoinChainID, NativeAddress, "LTC", "Litecoin", 8, "litecoin"),

	// TON
	tok(tonChainID, NativeAddress, "TON", "Toncoin", 9, "the-open-network"),
	tok(tonChainID, "EQCxE6mUtQJKFnGfaROTKOt1lZbDiiX1kCixRv7Nw2Id_sDs", "USDT", "Tether USD (TON)", 6, "tether"),
}
