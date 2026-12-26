export interface BridgeRoute {
  slug: string;
  fromChain: string;
  toChain: string;
  fromToken: string;
  toToken: string;
  fromChainName: string;
  toChainName: string;
  fromLabel: string;
  toLabel: string;
  defaultAmount: string;
  summary: string;
  networkNotes: string[];
  relatedSwap: string[];
}

export const BRIDGE_ROUTES: ReadonlyArray<BridgeRoute> = [
  {
    slug: "ethereum-to-solana",
    fromChain: "ethereum",
    toChain: "solana",
    fromToken: "ETH",
    toToken: "USDC",
    fromChainName: "Ethereum",
    toChainName: "Solana",
    fromLabel: "ETH",
    toLabel: "USDC",
    defaultAmount: "0.1",
    summary:
      "Compare Ethereum to Solana bridge routes across LI.FI, Rango, Bungee and Relay-compatible flows before you move value between the two ecosystems.",
    networkNotes: [
      "Ethereum source transactions can require an ERC20 approval before the bridge transaction is submitted.",
      "Solana destinations use base58 addresses; the Web widget can default to a connected Solana wallet.",
    ],
    relatedSwap: ["eth-to-sol", "sol-to-eth", "eth-to-usdc"],
  },
  {
    slug: "solana-to-ethereum",
    fromChain: "solana",
    toChain: "ethereum",
    fromToken: "SOL",
    toToken: "USDC",
    fromChainName: "Solana",
    toChainName: "Ethereum",
    fromLabel: "SOL",
    toLabel: "USDC",
    defaultAmount: "10",
    summary:
      "Bridge SOL from Solana to USDC on Ethereum and compare route steps, bridge fees, ETA and risk signals.",
    networkNotes: [
      "Solana-source routes can be built for LI.FI and Bungee when configured and signed with Phantom or WalletConnect.",
      "Ethereum USDC uses 6 decimals; verify the destination address belongs to Ethereum mainnet.",
    ],
    relatedSwap: ["sol-to-eth", "sol-to-usdc", "eth-to-sol"],
  },
  {
    slug: "ethereum-to-tron",
    fromChain: "ethereum",
    toChain: "tron",
    fromToken: "USDC",
    toToken: "USDT",
    fromChainName: "Ethereum",
    toChainName: "Tron",
    fromLabel: "USDC",
    toLabel: "USDT",
    defaultAmount: "100",
    summary:
      "Compare ERC20 to TRC20 bridge routes from Ethereum USDC to Tron USDT with normalized output, fees and ETA.",
    networkNotes: [
      "Tron destinations use Base58Check addresses starting with T (34 characters).",
      "Tron TRC20 USDT uses 6 decimals; check the route risk flags and bridge provider terms.",
    ],
    relatedSwap: ["usdc-to-usdt", "usdt-to-usdc", "eth-to-usdc"],
  },
  {
    slug: "tron-to-ethereum",
    fromChain: "tron",
    toChain: "ethereum",
    fromToken: "USDT",
    toToken: "USDT",
    fromChainName: "Tron",
    toChainName: "Ethereum",
    fromLabel: "USDT",
    toLabel: "USDT",
    defaultAmount: "100",
    summary:
      "Bridge TRC20 USDT from Tron to ERC20 USDT on Ethereum and compare the amount you actually receive.",
    networkNotes: [
      "Tron source addresses are validated as Base58Check T-addresses before quoting.",
      "Ethereum ERC20 settlement depends on block inclusion and the bridge or solver used by the route.",
    ],
    relatedSwap: ["usdt-to-usdc", "usdc-to-usdt", "usdt-to-btc"],
  },
  {
    slug: "ethereum-to-arbitrum",
    fromChain: "ethereum",
    toChain: "arbitrum",
    fromToken: "ETH",
    toToken: "USDC",
    fromChainName: "Ethereum",
    toChainName: "Arbitrum One",
    fromLabel: "ETH",
    toLabel: "USDC",
    defaultAmount: "0.5",
    summary:
      "Compare Ethereum to Arbitrum bridge routes for moving ETH into USDC on Arbitrum with transparent fees and arrival estimates.",
    networkNotes: [
      "Ethereum and Arbitrum are both EVM chains, so the connected EVM wallet can switch networks before signing.",
      "Bridge routes may include a source swap, bridge transfer and destination liquidity step.",
    ],
    relatedSwap: ["eth-to-usdc", "eth-to-sol", "usdc-to-usdt"],
  },
  {
    slug: "arbitrum-to-ethereum",
    fromChain: "arbitrum",
    toChain: "ethereum",
    fromToken: "ETH",
    toToken: "ETH",
    fromChainName: "Arbitrum One",
    toChainName: "Ethereum",
    fromLabel: "ETH",
    toLabel: "ETH",
    defaultAmount: "0.5",
    summary:
      "Compare Arbitrum to Ethereum bridge routes for bringing ETH back to Ethereum mainnet.",
    networkNotes: [
      "Arbitrum gas is usually lower than Ethereum mainnet, but destination settlement still uses Ethereum blocks.",
      "Check the minimum received amount and bridge risk flags before signing.",
    ],
    relatedSwap: ["eth-to-usdc", "eth-to-btc", "btc-to-eth"],
  },
  {
    slug: "ethereum-to-base",
    fromChain: "ethereum",
    toChain: "base",
    fromToken: "ETH",
    toToken: "USDC",
    fromChainName: "Ethereum",
    toChainName: "Base",
    fromLabel: "ETH",
    toLabel: "USDC",
    defaultAmount: "0.5",
    summary:
      "Bridge ETH from Ethereum to USDC on Base and compare route fees, ETA and minimum received.",
    networkNotes: [
      "Base is an EVM L2; the widget can switch the connected EVM wallet to Ethereum and Base.",
      "Destination USDC on Base uses 6 decimals.",
    ],
    relatedSwap: ["eth-to-usdc", "usdc-to-usdt", "usdc-to-eth"],
  },
  {
    slug: "base-to-ethereum",
    fromChain: "base",
    toChain: "ethereum",
    fromToken: "USDC",
    toToken: "USDC",
    fromChainName: "Base",
    toChainName: "Ethereum",
    fromLabel: "USDC",
    toLabel: "USDC",
    defaultAmount: "100",
    summary:
      "Compare Base to Ethereum bridge routes for moving Base USDC back to Ethereum mainnet.",
    networkNotes: [
      "Base USDC and Ethereum USDC both use 6 decimals but live on different networks.",
      "Review the bridge fee, ETA and provider risk flags before broadcasting.",
    ],
    relatedSwap: ["usdc-to-eth", "usdc-to-usdt", "eth-to-usdc"],
  },
  {
    slug: "tron-to-bitcoin",
    fromChain: "tron",
    toChain: "bitcoin",
    fromToken: "USDT",
    toToken: "BTC",
    fromChainName: "Tron",
    toChainName: "Bitcoin",
    fromLabel: "USDT",
    toLabel: "BTC",
    defaultAmount: "100",
    summary:
      "Compare TRC20 USDT to native Bitcoin bridge routes and see the real BTC amount, fees and ETA before choosing a provider.",
    networkNotes: [
      "Bitcoin settlement requires multiple confirmations; native BTC routes usually take longer than TRON transfers.",
      "Tron source signing is not available in the Web widget yet; use the comparison to evaluate routes and follow the provider flow.",
    ],
    relatedSwap: ["usdt-to-btc", "btc-to-usdt", "btc-to-eth"],
  },
  {
    slug: "bitcoin-to-tron",
    fromChain: "bitcoin",
    toChain: "tron",
    fromToken: "BTC",
    toToken: "USDT",
    fromChainName: "Bitcoin",
    toChainName: "Tron",
    fromLabel: "BTC",
    toLabel: "USDT",
    defaultAmount: "0.1",
    summary:
      "Compare Bitcoin to Tron USDT bridge routes, including provider fees, ETA and settlement risk.",
    networkNotes: [
      "Bitcoin source transactions are signed in a Bitcoin wallet; quote comparison works without connecting a wallet.",
      "Tron USDT destinations must be valid T-prefixed Base58Check addresses.",
    ],
    relatedSwap: ["btc-to-usdt", "usdt-to-btc", "btc-to-sol"],
  },
  {
    slug: "bitcoin-to-ethereum",
    fromChain: "bitcoin",
    toChain: "ethereum",
    fromToken: "BTC",
    toToken: "ETH",
    fromChainName: "Bitcoin",
    toChainName: "Ethereum",
    fromLabel: "BTC",
    toLabel: "ETH",
    defaultAmount: "0.1",
    summary:
      "Bridge Bitcoin to Ethereum ETH and compare available cross-chain routes, fees and estimated arrival.",
    networkNotes: [
      "Bitcoin and Ethereum have different address formats and confirmation models.",
      "Check bridge risk flags, minimum received and ETA before signing the source transaction.",
    ],
    relatedSwap: ["btc-to-eth", "eth-to-btc", "btc-to-usdt"],
  },
  {
    slug: "solana-to-base",
    fromChain: "solana",
    toChain: "base",
    fromToken: "SOL",
    toToken: "USDC",
    fromChainName: "Solana",
    toChainName: "Base",
    fromLabel: "SOL",
    toLabel: "USDC",
    defaultAmount: "10",
    summary:
      "Compare Solana to Base bridge routes for moving SOL into USDC on Base with transparent fees and ETA.",
    networkNotes: [
      "Solana source routes can use Phantom or WalletConnect when configured.",
      "Base destination USDC uses 6 decimals and an EVM 0x address.",
    ],
    relatedSwap: ["sol-to-usdc", "eth-to-sol", "usdc-to-usdt"],
  },
  {
    slug: "tron-to-ton",
    fromChain: "tron",
    toChain: "ton",
    fromToken: "USDT",
    toToken: "TON",
    fromChainName: "Tron",
    toChainName: "TON",
    fromLabel: "USDT",
    toLabel: "TON",
    defaultAmount: "100",
    summary:
      "Compare TRC20 USDT to TON bridge and direct transfer routes with normalized output, fees and ETA.",
    networkNotes: [
      "Tron USDT uses 6 decimals and T-prefixed addresses; TON destinations use EQ/UQ addresses.",
      "Verify whether the route uses a direct transfer provider with a memo/tag or a wallet-signed bridge.",
    ],
    relatedSwap: ["usdt-to-ton", "ton-to-usdt", "tron-to-ethereum"],
  },
  {
    slug: "ton-to-tron",
    fromChain: "ton",
    toChain: "tron",
    fromToken: "TON",
    toToken: "USDT",
    fromChainName: "TON",
    toChainName: "Tron",
    fromLabel: "TON",
    toLabel: "USDT",
    defaultAmount: "10",
    summary:
      "Compare TON to TRON USDT bridge and direct transfer routes and see the actual USDT amount after fees.",
    networkNotes: [
      "Tron destination addresses must start with T and pass Base58Check validation.",
      "Direct transfer providers are custodial while in progress; check limits, KYC and refund rules.",
    ],
    relatedSwap: ["ton-to-usdt", "usdt-to-ton", "ton-to-ethereum"],
  },
  {
    slug: "ethereum-to-ton",
    fromChain: "ethereum",
    toChain: "ton",
    fromToken: "ETH",
    toToken: "TON",
    fromChainName: "Ethereum",
    toChainName: "TON",
    fromLabel: "ETH",
    toLabel: "TON",
    defaultAmount: "0.5",
    summary:
      "Check Ethereum to TON bridge and direct transfer routes for ETH to TON with fees, ETA and settlement risk.",
    networkNotes: [
      "Ethereum source transactions require an EVM wallet or exchange withdrawal; TON recipients use EQ/UQ addresses.",
      "Bridge availability varies; compare direct transfer provider output when wallet routes are unavailable.",
    ],
    relatedSwap: ["eth-to-ton", "ton-to-eth", "eth-to-sol"],
  },
  {
    slug: "ton-to-ethereum",
    fromChain: "ton",
    toChain: "ethereum",
    fromToken: "TON",
    toToken: "ETH",
    fromChainName: "TON",
    toChainName: "Ethereum",
    fromLabel: "TON",
    toLabel: "ETH",
    defaultAmount: "10",
    summary:
      "Compare TON to Ethereum bridge and direct transfer routes for moving TON into native ETH.",
    networkNotes: [
      "Ethereum destinations require a valid 0x address; TON source addresses use EQ/UQ format.",
      "Review provider KYC, refund policy and minimum received before sending funds.",
    ],
    relatedSwap: ["ton-to-eth", "eth-to-ton", "ton-to-btc"],
  },
  {
    slug: "bitcoin-to-ton",
    fromChain: "bitcoin",
    toChain: "ton",
    fromToken: "BTC",
    toToken: "TON",
    fromChainName: "Bitcoin",
    toChainName: "TON",
    fromLabel: "BTC",
    toLabel: "TON",
    defaultAmount: "0.1",
    summary:
      "Compare Bitcoin to TON bridge and direct transfer routes with real output, fees and settlement estimates.",
    networkNotes: [
      "Bitcoin settlement requires confirmations; TON wallets use 48-character EQ/UQ addresses.",
      "Direct transfer providers accept BTC at a temporary deposit address and release TON to the recipient.",
    ],
    relatedSwap: ["btc-to-ton", "ton-to-btc", "bitcoin-to-ethereum"],
  },
  {
    slug: "ton-to-bitcoin",
    fromChain: "ton",
    toChain: "bitcoin",
    fromToken: "TON",
    toToken: "BTC",
    fromChainName: "TON",
    toChainName: "Bitcoin",
    fromLabel: "TON",
    toLabel: "BTC",
    defaultAmount: "10",
    summary:
      "Compare TON to Bitcoin bridge and direct transfer routes and compare actual BTC received after fees.",
    networkNotes: [
      "Bitcoin destinations start with 1, 3 or bc1; TON source addresses use EQ/UQ format.",
      "Direct transfer orders are non-atomic and custodial while the provider converts and settles BTC.",
    ],
    relatedSwap: ["ton-to-btc", "btc-to-ton", "ton-to-usdt"],
  },
  {
    slug: "bitcoin-to-litecoin",
    fromChain: "bitcoin",
    toChain: "litecoin",
    fromToken: "BTC",
    toToken: "LTC",
    fromChainName: "Bitcoin",
    toChainName: "Litecoin",
    fromLabel: "BTC",
    toLabel: "LTC",
    defaultAmount: "0.1",
    summary:
      "Compare Bitcoin to Litecoin bridge and direct transfer routes with fees, limits and ETA.",
    networkNotes: [
      "Bitcoin and Litecoin use different address formats; verify the Litecoin destination starts with L, M, 3 or ltc1.",
      "Litecoin blocks are faster than Bitcoin blocks, but providers may wait for multiple confirmations before settling.",
    ],
    relatedSwap: ["btc-to-ltc", "ltc-to-btc", "bitcoin-to-ton"],
  },
  {
    slug: "litecoin-to-bitcoin",
    fromChain: "litecoin",
    toChain: "bitcoin",
    fromToken: "LTC",
    toToken: "BTC",
    fromChainName: "Litecoin",
    toChainName: "Bitcoin",
    fromLabel: "LTC",
    toLabel: "BTC",
    defaultAmount: "10",
    summary:
      "Compare Litecoin to Bitcoin bridge and direct transfer routes before moving LTC into native BTC.",
    networkNotes: [
      "Litecoin source addresses use L, M, 3 or ltc1 prefixes; Bitcoin destinations start with 1, 3 or bc1.",
      "Compare provider limits, fees and refund policy before sending an LTC deposit.",
    ],
    relatedSwap: ["ltc-to-btc", "btc-to-ltc", "bitcoin-to-litecoin"],
  },
  {
    slug: "ethereum-to-bsc",
    fromChain: "ethereum",
    toChain: "bsc",
    fromToken: "ETH",
    toToken: "USDT",
    fromChainName: "Ethereum",
    toChainName: "BNB Smart Chain",
    fromLabel: "ETH",
    toLabel: "USDT",
    defaultAmount: "0.5",
    summary:
      "Compare Ethereum to BNB Smart Chain bridge routes for moving ETH into USDT on BSC with transparent fees and arrival estimates.",
    networkNotes: [
      "Both chains are EVM-compatible, so the connected wallet can switch networks before signing.",
      "USDT on BNB Smart Chain uses 18 decimals and a BSC 0x destination address.",
    ],
    relatedSwap: ["eth-to-usdt", "usdt-to-usdc", "bnb-to-usdt"],
  },
  {
    slug: "bsc-to-ethereum",
    fromChain: "bsc",
    toChain: "ethereum",
    fromToken: "USDT",
    toToken: "USDT",
    fromChainName: "BNB Smart Chain",
    toChainName: "Ethereum",
    fromLabel: "USDT",
    toLabel: "USDT",
    defaultAmount: "200",
    summary:
      "Compare BNB Smart Chain to Ethereum bridge routes for moving BSC USDT back to Ethereum mainnet.",
    networkNotes: [
      "BSC USDT uses 18 decimals while Ethereum USDT uses 6; quotes normalize both before comparing.",
      "Ethereum destination settlement depends on mainnet block inclusion and gas conditions.",
    ],
    relatedSwap: ["usdt-to-usdc", "usdc-to-usdt", "bnb-to-usdt"],
  },
  {
    slug: "ethereum-to-polygon",
    fromChain: "ethereum",
    toChain: "polygon",
    fromToken: "ETH",
    toToken: "USDC",
    fromChainName: "Ethereum",
    toChainName: "Polygon",
    fromLabel: "ETH",
    toLabel: "USDC",
    defaultAmount: "0.5",
    summary:
      "Bridge ETH from Ethereum to USDC on Polygon and compare route fees, ETA and minimum received.",
    networkNotes: [
      "Polygon's native gas token is POL; keep a small balance for the destination or later transactions.",
      "Polygon also has a bridged USDC.e token — check which contract your recipient expects.",
    ],
    relatedSwap: ["eth-to-usdc", "usdc-to-usdt", "eth-to-sol"],
  },
  {
    slug: "polygon-to-ethereum",
    fromChain: "polygon",
    toChain: "ethereum",
    fromToken: "USDC",
    toToken: "USDC",
    fromChainName: "Polygon",
    toChainName: "Ethereum",
    fromLabel: "USDC",
    toLabel: "USDC",
    defaultAmount: "200",
    summary:
      "Compare Polygon to Ethereum bridge routes for moving USDC back to Ethereum mainnet.",
    networkNotes: [
      "Polygon USDC uses 6 decimals like Ethereum USDC, but they are different contracts on different chains.",
      "Review bridge fee, ETA and risk flags before broadcasting the source transaction.",
    ],
    relatedSwap: ["usdc-to-eth", "eth-to-usdc", "usdc-to-usdt"],
  },
  {
    slug: "ethereum-to-optimism",
    fromChain: "ethereum",
    toChain: "optimism",
    fromToken: "ETH",
    toToken: "USDC",
    fromChainName: "Ethereum",
    toChainName: "Optimism",
    fromLabel: "ETH",
    toLabel: "USDC",
    defaultAmount: "0.5",
    summary:
      "Compare Ethereum to Optimism bridge routes for moving ETH into USDC on Optimism with transparent fees and arrival estimates.",
    networkNotes: [
      "Optimism is an EVM rollup; the widget can switch the connected wallet between Ethereum and Optimism.",
      "Destination USDC on Optimism uses 6 decimals, and a bridged USDC.e variant also exists.",
    ],
    relatedSwap: ["eth-to-usdc", "usdc-to-eth", "usdc-to-usdt"],
  },
  {
    slug: "optimism-to-ethereum",
    fromChain: "optimism",
    toChain: "ethereum",
    fromToken: "USDC",
    toToken: "USDC",
    fromChainName: "Optimism",
    toChainName: "Ethereum",
    fromLabel: "USDC",
    toLabel: "USDC",
    defaultAmount: "200",
    summary:
      "Compare Optimism to Ethereum bridge routes for bringing USDC back to Ethereum mainnet.",
    networkNotes: [
      "Some Optimism bridge types include a challenge period; check the ETA reported for each route.",
      "Ethereum destination transactions need mainnet gas; the bridge fee is shown separately when the provider reports it.",
    ],
    relatedSwap: ["usdc-to-eth", "eth-to-usdc", "eth-to-btc"],
  },
  {
    slug: "ethereum-to-avalanche",
    fromChain: "ethereum",
    toChain: "avalanche",
    fromToken: "ETH",
    toToken: "USDC",
    fromChainName: "Ethereum",
    toChainName: "Avalanche C-Chain",
    fromLabel: "ETH",
    toLabel: "USDC",
    defaultAmount: "0.5",
    summary:
      "Compare Ethereum to Avalanche bridge routes for moving ETH into USDC on Avalanche C-Chain.",
    networkNotes: [
      "Avalanche C-Chain is EVM-compatible; AVAX is needed for gas on the destination chain.",
      "Avalanche USDC uses 6 decimals and an EVM 0x address.",
    ],
    relatedSwap: ["eth-to-usdc", "usdc-to-usdt", "eth-to-sol"],
  },
  {
    slug: "avalanche-to-ethereum",
    fromChain: "avalanche",
    toChain: "ethereum",
    fromToken: "USDC",
    toToken: "USDC",
    fromChainName: "Avalanche C-Chain",
    toChainName: "Ethereum",
    fromLabel: "USDC",
    toLabel: "USDC",
    defaultAmount: "200",
    summary:
      "Compare Avalanche to Ethereum bridge routes for moving USDC back to Ethereum mainnet.",
    networkNotes: [
      "Avalanche C-Chain and Ethereum share the same address format but are different networks; confirm the network in your wallet.",
      "Compare fees and ETA per route instead of the headline rate.",
    ],
    relatedSwap: ["usdc-to-eth", "eth-to-usdc", "usdc-to-sol"],
  },
  {
    slug: "arbitrum-to-solana",
    fromChain: "arbitrum",
    toChain: "solana",
    fromToken: "USDC",
    toToken: "USDC",
    fromChainName: "Arbitrum One",
    toChainName: "Solana",
    fromLabel: "USDC",
    toLabel: "USDC",
    defaultAmount: "200",
    summary:
      "Compare Arbitrum to Solana bridge routes for moving USDC between the two ecosystems with fees, ETA and risk flags.",
    networkNotes: [
      "Arbitrum USDC uses 6 decimals and an EVM 0x address; Solana destinations use base58 public keys.",
      "Solana destination transactions are built by the bridge; sign them in your Solana wallet when prompted.",
    ],
    relatedSwap: ["usdc-to-sol", "sol-to-usdc", "usdc-to-usdt"],
  },
  {
    slug: "solana-to-arbitrum",
    fromChain: "solana",
    toChain: "arbitrum",
    fromToken: "USDC",
    toToken: "USDC",
    fromChainName: "Solana",
    toChainName: "Arbitrum One",
    fromLabel: "USDC",
    toLabel: "USDC",
    defaultAmount: "200",
    summary:
      "Bridge USDC from Solana to Arbitrum One and compare route fees, ETA and minimum received.",
    networkNotes: [
      "Solana source routes can use Phantom or WalletConnect when configured.",
      "Arbitrum destination USDC uses 6 decimals and an EVM 0x address.",
    ],
    relatedSwap: ["sol-to-usdc", "usdc-to-sol", "sol-to-eth"],
  },
];


const BRIDGE_BY_SLUG = new Map(BRIDGE_ROUTES.map((route) => [route.slug, route]));

export function getBridgeRoute(slug: string): BridgeRoute | undefined {
  return BRIDGE_BY_SLUG.get(slug);
}

export function bridgeRouteHref(slug: string): string {
  return `/bridge/${slug}`;
}

export function bridgeRouteTitle(route: BridgeRoute): string {
  return `${route.fromChainName} to ${route.toChainName} Bridge (${route.fromLabel} to ${route.toLabel})`;
}
