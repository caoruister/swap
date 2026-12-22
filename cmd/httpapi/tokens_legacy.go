package main

import (
	"fmt"
	"sort"
	"strconv"
	"strings"
)

func zeroXTokenAddress(chainId, symbol string) (string, error) {
	symbol = strings.ToUpper(symbol)
	switch chainId {
	case "1":
		switch symbol {
		case "ETH":
			return "0xEeeeeEeeeEeEeeEeEeEeeEEEeeeeEeeeeeeeEEeE", nil
		case "USDC":
			return "0xA0b86991c6218b36c1d19d4a2e9eb0ce3606eb48", nil
		case "DAI":
			return "0x6B175474E89094C44Da98b954EedeAC495271d0F", nil
		case "WBTC":
			return "0x2260FAC5E5542a773Aa44fBCfeDf7C193bc2C599", nil
		case "USDT":
			return "0xdAC17F958D2ee523a2206206994597C13D831ec7", nil
		case "LINK":
			return "0x514910771AF9Ca656af840dff83E8264EcF986CA", nil
		case "UNI":
			return "0x1f9840a85d5aF5bf1D1762F925BDADdC4201F984", nil
		case "AAVE":
			return "0x7Fc66500c84A76Ad7e9c93437bFc5Ac33E2DDaE9", nil
		case "MATIC", "POL":
			return "0x7D1AfA7B718fb893dB30A3aBc0Cfc608AaCfeBB0", nil
		case "OP":
			return "0x4200000000000000000000000000000000000042", nil
		case "ARB":
			return "0xB50721BCf8d664c30412Cfbc6cf7a15145234ad1", nil
		case "SHIB":
			return "0x95aD61b0a150d79219dCF64E1E6Cc01f0B64C4cE", nil
		case "CRV":
			return "0xD533a949740bb3306d119CC777fa900bA034cd52", nil
		default:
			return "", fmt.Errorf("unsupported token %s on chain %s", symbol, chainId)
		}
	case "10":
		switch symbol {
		case "ETH":
			return "0x4200000000000000000000000000000000000006", nil
		case "WBTC":
			return "0x68f180fcCe6836688e9084f035309E29Bf0A2095", nil
		case "USDC":
			return "0x0b2C639c533813f4Aa9D7837CAf62653d097Ff85", nil
		case "DAI":
			return "0xDA10009cBd5D07dd0CeCc66161FC93D7c9000da1", nil
		case "USDT":
			return "0x94b008aA00579c1307B0EF2c499aD98a8ce58e58", nil
		case "LINK":
			return "0x350a791Bfc2C21F9Ed5d10980Dad2e2638ffa7f6", nil
		case "UNI":
			return "0x6fd9d7AD17242c41f7131d257212c54A0e816691", nil
		case "OP":
			return "0x4200000000000000000000000000000000000042", nil
		default:
			return "", fmt.Errorf("unsupported token %s on chain %s", symbol, chainId)
		}
	case "137":
		switch symbol {
		case "ETH":
			// Polygon: use WETH token address for ETH swaps (not native MATIC 0x...1010).
			return "0x7ceB23fD6bC0adD59E62ac25578270cFf1b9f619", nil
		case "WBTC":
			return "0x1BFD67037B42Cf73acF2047067bd4F2C47D9BfD6", nil
		case "USDC":
			return "0x3c499c542cEF5E3811e1192ce70d8cC03d5c3359", nil
		case "DAI":
			return "0x8f3Cf7ad23Cd3CaDbD9735AFf958023239c6A063", nil
		case "USDT":
			return "0xc2132D05D31c914a87C6611C10748AEb04B58e8F", nil
		case "LINK":
			return "0x53E0bca35eC356BD5ddDFebbD1Fc0fD03FaBad39", nil
		case "UNI":
			return "0xb33EaAd8d922B1083446DC23f610c2567fB5180f", nil
		case "AAVE":
			return "0xD6DF932A45C0f255f85145f286eA0b292B21C90B", nil
		case "MATIC", "POL":
			return "0x0000000000000000000000000000000000001010", nil
		case "CRV":
			return "0x172370d5Cd63279eFa6d502DAB29171933a610AF", nil
		case "SHIB":
			return "0x6f8a06447Ff6FcF75d803135a7de15CE88C1d4ec", nil
		default:
			return "", fmt.Errorf("unsupported token %s on chain %s", symbol, chainId)
		}
	case "42161":
		switch symbol {
		case "ETH":
			return "0xEeeeeEeeeEeEeeEeEeEeeEEEeeeeEeeeeeeeEEeE", nil
		case "WBTC":
			return "0x2f2a2543B76A4166549F7aAb2e75Bef0aEfC5B0f", nil
		case "USDC":
			return "0xaf88d065e77c8cC2239327C5EDb3A432268e5831", nil
		case "DAI":
			return "0xDA10009cBd5D07dd0CeCc66161FC93D7c9000da1", nil
		case "USDT":
			return "0xFd086bC7CD5C481DCC9C85ebE478A1C0b69FCbb9", nil
		case "LINK":
			return "0xf97f4df75117a78c1A5a0DBb814Af92458539784", nil
		case "UNI":
			return "0xFa7F8980b0f1E64A2062791cc3b0871572f1F7f0", nil
		case "ARB":
			return "0x912CE59144191C1204E64559FE8253a0e49E6548", nil
		case "AAVE":
			return "0xba5DdD1f9d7F570dc94a5147940003aEa7f3F1E1", nil
		case "CRV":
			return "0x8Ee73c484A26e0A9dfD6F044E6c197dF91741572", nil
		default:
			return "", fmt.Errorf("unsupported token %s on chain %s", symbol, chainId)
		}
	case "56":
		switch symbol {
		case "ETH":
			return "0xEeeeeEeeeEeEeeEeEeEeeEEEeeeeEeeeeeeeEEeE", nil
		case "WBTC":
			return "0x7130d2A12B9BCbfae4f2634d864A1Ee1Ce3Ead9c", nil
		case "USDC":
			return "0x8ac76a51cc950d9822d68b83fe1ad97b32cd580d", nil
		case "DAI":
			return "0x1AF3F329e8BE154074D8769D1FFa4eE058B1DBc3", nil
		case "USDT":
			return "0x55d398326f99059fF775485246999027B3197955", nil
		case "LINK":
			return "0xF8A0BF9cF54Bb92F17374d9e9A321E6a111a51bD", nil
		case "UNI":
			return "0xBf5140A22578168FD562DCcF235E5D43A02ce9B1", nil
		case "AAVE":
			return "0xfb6115445Bff7b52Fe59818C9f2E7bdBbE03b327", nil
		case "SHIB":
			return "0x2859e4544C4bB03966803b044A93563Bd2D0DD4D", nil
		case "CRV":
			return "0x1E3E571D9d53F5b1B9F4a78E8b0590D9F3d4e27e", nil
		default:
			return "", fmt.Errorf("unsupported token %s on chain %s", symbol, chainId)
		}
	case "8453": // Base
		switch symbol {
		case "ETH":
			return "0xEeeeeEeeeEeEeeEeEeEeeEEEeeeeEeeeeeeeEEeE", nil
		case "WBTC":
			return "0xcbB7C0000aB88B473b1f5aFd9ef808440eed33Bf", nil
		case "USDC":
			return "0x833589fCD6eDb6E08f4c7C32D4f71b54bdA02913", nil
		case "DAI":
			return "0x50c5725949A6F0c72E6C4a641F24049A917DB0Cb", nil
		case "USDT":
			return "0xfde4C96c8593536E31F229EA8f37b2ADa2699bb2", nil
		case "LINK":
			return "0x88Fb150BDc53Df76642b3C5B501c17f6F76f16a8", nil
		case "UNI":
			return "0xc3De8306946Eac2faBBc7eE50630936a6D5d9175", nil
		case "OP":
			return "0x4200000000000000000000000000000000000042", nil
		case "CRV":
			return "0x8Ee73c484A26e0A9dfD6F044E6c197dF91741572", nil
		default:
			return "", fmt.Errorf("unsupported token %s on chain %s", symbol, chainId)
		}
	case "43114": // Avalanche C-Chain
		switch symbol {
		case "ETH":
			// Avalanche has no native ETH; use Wrapped Ether (WETH.e) bridged via Avalanche Bridge
			return "0x49D5c2BdFfac6CE2BFdB6640F4F80f226bc10bAB", nil
		case "WBTC":
			return "0x50b7545627a5162F82A992c33b87aDc75187B218", nil
		case "USDC":
			return "0xB97EF9Ef8734C71904D8002F8b6Bc66Dd9c48a6E", nil
		case "DAI":
			return "0xd586E7F844cEa2F87f50152665BCbc2C279D8d70", nil
		case "USDT":
			return "0x9702230A8Ea53601f5cD2dc00fDBc13d4dF4A8c7", nil
		case "LINK":
			return "0x5947BB275c521040051D1bf4352722356C457f96", nil
		case "UNI":
			return "0x8eBA8A9db1e8a6e6b7fCc1c87e16f3fA6ea8a4c1", nil
		case "AAVE":
			return "0x63a72806098d3D9540f05854f9c23fA2a2776CEf", nil
		case "CRV":
			return "0x6A5F3A9c4d5d7b6f2c6b4a8c9d1e3f5A7b8C9d2E", nil
		default:
			return "", fmt.Errorf("unsupported token %s on chain %s", symbol, chainId)
		}
	default:
		return "", fmt.Errorf("unsupported chain id %s", chainId)
	}
}

// wrappedETHAddress returns a common WETH contract address for chains where
// 0x may require a wrapped token address instead of the native placeholder.
func wrappedETHAddress(chainId string) (string, bool) {
	switch chainId {
	case "42161":
		// Arbitrum WETH
		return "0x82af49447d8a07e3bd95bd0d56f35241523fbab1", true
	case "56":
		// BSC: Binance-Peg Ethereum Token
		return "0x2170Ed0880ac9A755fd29B2688956BD959F933F8", true
	case "8453":
		// Base WETH
		return "0x4200000000000000000000000000000000000006", true
	case "43114":
		// Avalanche: WETH.e (bridged via Avalanche Bridge)
		return "0x49D5c2BdFfac6CE2BFdB6640F4F80f226bc10bAB", true
	default:
		return "", false
	}
}

func oneInchTokenAddress(chainId, symbol string) (string, error) {
	return zeroXTokenAddress(chainId, symbol)
}

func paraSwapTokenAddress(chainId, symbol string) (string, error) {
	return zeroXTokenAddress(chainId, symbol)
}

func supportedZeroXChainsList() []string {
	chains := make([]string, 0, len(supportedZeroXChains))
	for chain := range supportedZeroXChains {
		chains = append(chains, chain)
	}
	sort.Slice(chains, func(i, j int) bool {
		ai, aErr := strconv.Atoi(chains[i])
		bi, bErr := strconv.Atoi(chains[j])
		if aErr == nil && bErr == nil {
			return ai < bi
		}
		return chains[i] < chains[j]
	})
	return chains
}
