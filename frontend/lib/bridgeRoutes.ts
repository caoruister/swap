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
