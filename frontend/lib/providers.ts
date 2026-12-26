import { BRIDGE_ROUTES, bridgeRouteHref } from "@/lib/bridgeRoutes";
import { SWAP_PAIRS, swapPairHref } from "@/lib/swapPairs";
import type { QuoteComparePair } from "@/types/api";

export type ProviderKind = "crosschain" | "same_chain" | "direct";
export type ProviderSource = "wallet" | "direct";

export interface ProviderProfile {
  slug: string;
  name: string;
  kind: ProviderKind;
  source: ProviderSource;
  category: string;
  tagline: string;
  description: string;
  chains: string[];
  features: string[];
  settlement: string;
  websiteUrl: string;
  relatedSwap: string[];
  relatedBridge: string[];
}

export const PROVIDER_PROFILES: ReadonlyArray<ProviderProfile> = [
  {
    slug: "lifi",
    name: "LI.FI",
    kind: "crosschain",
    source: "wallet",
    category: "Cross-chain aggregator",
    tagline: "Route aggregation for wallet-signed swaps across EVM networks and Solana, including same-chain DEX routes.",
    description:
      "LI.FI aggregates bridges, DEXs and solvers into a single quote. SwapMesh normalizes LI.FI output, fees, ETA and route steps so you can compare it against other providers before signing in your own wallet, and uses LI.FI's same-chain DEX routes as the wallet-executable same-chain option.",
    chains: [
      "Ethereum",
      "Arbitrum",
      "Base",
      "Optimism",
      "Polygon",
      "BSC",
      "Avalanche",
      "Solana",
    ],
    features: [
      "Wallet-signed cross-chain routes",
      "Route steps, fees, ETA and risk flags",
      "EVM and Solana source flows where supported",
    ],
    settlement:
      "Non-custodial wallet flow: SwapMesh never holds funds; your wallet signs the transaction. Bridge, solver and approval steps carry their own risk signals.",
    websiteUrl: "https://li.fi",
    relatedSwap: ["eth-to-sol", "btc-to-eth", "btc-to-sol"],
    relatedBridge: ["ethereum-to-solana", "ethereum-to-arbitrum", "bitcoin-to-ethereum"],
  },
  {
    slug: "bungee",
    name: "Bungee",
    kind: "crosschain",
    source: "wallet",
    category: "Cross-chain aggregator",
    tagline: "Socket-powered bridging and cross-chain swaps for wallet-signed routes.",
    description:
      "Bungee routes cross-chain transfers through bridge liquidity and returns executable transaction data where the route supports wallet signing. SwapMesh compares its normalized output, ETA and risk signals with other providers on the same pair.",
    chains: [
      "Ethereum",
      "Arbitrum",
      "Base",
      "Optimism",
      "Polygon",
      "BSC",
      "Avalanche",
      "Solana",
    ],
    features: [
      "Cross-chain quotes with bridge route steps",
      "EVM and Solana execution where supported",
      "Provider fee and affiliate settings are configured server-side",
    ],
    settlement:
      "Non-custodial wallet flow: funds move through the selected bridge or solver route and are signed from your wallet. Check the quoted route steps and risk flags before signing.",
    websiteUrl: "https://www.bungee.exchange",
    relatedSwap: ["eth-to-sol", "btc-to-usdt", "usdt-to-usdc"],
    relatedBridge: ["ethereum-to-solana", "ethereum-to-base", "bitcoin-to-tron"],
  },
  {
    slug: "rango",
    name: "Rango",
    kind: "crosschain",
    source: "wallet",
    category: "Cross-chain aggregator",
    tagline: "Broad cross-chain routing across EVM, Solana, Bitcoin and Tron when configured.",
    description:
      "Rango aggregates cross-chain swaps across multiple bridge and DEX protocols. On SwapMesh it is enabled when a Rango API key is configured, and its routes are normalized with output, fees, ETA, steps and risk signals for side-by-side comparison.",
    chains: [
      "Ethereum",
      "Arbitrum",
      "Base",
      "BSC",
      "Polygon",
      "Optimism",
      "Solana",
      "Bitcoin",
      "Tron",
    ],
    features: [
      "Broad chain coverage including Bitcoin and Tron",
      "Server-side API key and referrer configuration",
      "Wallet-signed swap transaction construction",
    ],
    settlement:
      "Non-custodial wallet flow: SwapMesh builds the route and your wallet signs it. Review risk flags, bridge steps and destination requirements before broadcasting.",
    websiteUrl: "https://rango.exchange",
    relatedSwap: ["btc-to-usdt", "usdt-to-btc", "eth-to-sol"],
    relatedBridge: ["tron-to-bitcoin", "bitcoin-to-tron", "ethereum-to-solana"],
  },
  {
    slug: "relay",
    name: "Relay",
    kind: "crosschain",
    source: "wallet",
    category: "Cross-chain intent bridge",
    tagline: "Intent-based cross-chain routes with wallet-signed execution.",
    description:
      "Relay uses solver-filled intents to move assets across supported chains. SwapMesh requests Relay quotes when its API key is configured and compares the normalized output, fees and ETA against other cross-chain providers.",
    chains: [
      "Ethereum",
      "Arbitrum",
      "Base",
      "Optimism",
      "Polygon",
      "BSC",
      "Avalanche",
      "Solana",
    ],
    features: [
      "Solver-based cross-chain intents",
      "Wallet-signed source transactions",
      "API key authentication configured server-side",
    ],
    settlement:
      "Non-custodial wallet flow: the solver fills the destination leg after your source transaction. Check expiry, solver route details and risk flags before signing.",
    websiteUrl: "https://relay.link",
    relatedSwap: ["eth-to-sol", "eth-to-usdc", "sol-to-eth"],
    relatedBridge: ["ethereum-to-solana", "solana-to-ethereum", "ethereum-to-base"],
  },
  {
    slug: "thorchain",
    name: "THORChain",
    kind: "crosschain",
    source: "wallet",
    category: "Native cross-chain protocol",
    tagline: "Native-asset cross-chain pool pricing for supported THORChain assets.",
    description:
      "THORChain is a native cross-chain liquidity protocol. SwapMesh requests THORChain swap quotes for supported assets and shows them as comparison-only reference pricing until native inbound transfer execution is enabled.",
    chains: [
      "Bitcoin",
      "Ethereum",
      "Litecoin",
      "Solana",
      "BNB Smart Chain",
      "Base",
      "Avalanche",
    ],
    features: [
      "Native protocol pool pricing",
      "Quote-only comparison in SwapMesh today",
      "No wallet connection required to compare output",
    ],
    settlement:
      "Non-custodial native protocol: THORChain settles with liquidity pools and vaults. SwapMesh currently shows quote-only reference pricing and does not yet build or submit inbound transactions for it.",
    websiteUrl: "https://thorchain.org",
    relatedSwap: ["btc-to-eth", "eth-to-btc", "btc-to-sol", "btc-to-ltc"],
    relatedBridge: ["bitcoin-to-ethereum", "ethereum-to-solana", "bitcoin-to-litecoin"],
  },
  {
    slug: "okx",
    name: "OKX DEX",
    kind: "same_chain",
    source: "wallet",
    category: "DEX aggregator",
    tagline: "OKX Wallet's DEX aggregation engine for same-chain EVM swaps.",
    description:
      "OKX DEX aggregates EVM DEX liquidity and returns router calldata for your wallet to sign. SwapMesh compares OKX DEX quotes with LI.FI same-chain routes and indicative DEX aggregators, and builds the optional ERC20 approval and swap transactions server-side for supported EVM chains.",
    chains: [
      "Ethereum",
      "Arbitrum",
      "Base",
      "Optimism",
      "Polygon",
      "BSC",
      "Avalanche",
    ],
    features: [
      "Same-chain EVM swaps signed from your own wallet",
      "Split routes across multiple DEX protocols",
      "Server-side ERC20 approval and swap calldata",
    ],
    settlement:
      "Non-custodial wallet flow: SwapMesh never holds funds; your wallet signs the optional token approval and the OKX router swap transaction. Review slippage, minimum received and quote expiry before signing.",
    websiteUrl: "https://www.okx.com/web3/dex-swap",
    relatedSwap: ["eth-to-usdc", "usdc-to-eth", "usdc-to-usdt"],
    relatedBridge: ["ethereum-to-arbitrum", "ethereum-to-base", "ethereum-to-solana"],
  },
  {
    slug: "paraswap",
    name: "ParaSwap",
    kind: "same_chain",
    source: "wallet",
    category: "DEX aggregator",
    tagline: "ParaSwap (Velora) Market API aggregates same-chain EVM DEX liquidity for wallet-signed swaps.",
    description:
      "ParaSwap, now Velora, aggregates EVM DEX liquidity and returns router calldata for your wallet to sign. SwapMesh compares ParaSwap quotes with LI.FI, OKX DEX and other same-chain routes, and builds the optional ERC20 approval and swap transactions server-side for supported EVM chains.",
    chains: [
      "Ethereum",
      "Arbitrum",
      "Base",
      "Optimism",
      "Polygon",
      "BSC",
      "Avalanche",
    ],
    features: [
      "Same-chain EVM swaps signed from your own wallet",
      "Multi-hop routes across DEX venues",
      "Server-side ERC20 approval and swap calldata",
    ],
    settlement:
      "Non-custodial wallet flow: SwapMesh never holds funds; your wallet signs the optional token approval and the ParaSwap Augustus router swap transaction. Review slippage, minimum received and quote expiry before signing.",
    websiteUrl: "https://www.paraswap.io",
    relatedSwap: ["eth-to-usdc", "usdc-to-eth", "usdc-to-usdt"],
    relatedBridge: ["ethereum-to-arbitrum", "ethereum-to-base", "ethereum-to-solana"],
  },
  {
    slug: "jupiter",
    name: "Jupiter",
    kind: "same_chain",
    source: "wallet",
    category: "Solana DEX aggregator",
    tagline: "Same-chain Solana swaps aggregated across Solana DEX liquidity.",
    description:
      "Jupiter aggregates Solana DEX liquidity and returns a signable Solana transaction. SwapMesh compares its output and execution details with the rest of the route panel for Solana pairs, with optional platform-fee configuration.",
    chains: ["Solana"],
    features: [
      "Same-chain Solana swaps",
      "Phantom and WalletConnect signing flows",
      "Quote expiry grace period before execution",
    ],
    settlement:
      "Non-custodial wallet flow: the swap transaction is signed by your Solana wallet. Check slippage, quote expiry and the transaction preview before approving.",
    websiteUrl: "https://jup.ag",
    relatedSwap: ["eth-to-sol", "sol-to-usdc", "usdc-to-usdt"],
    relatedBridge: ["ethereum-to-solana", "solana-to-ethereum", "solana-to-base"],
  },
  {
    slug: "sideshift",
    name: "SideShift",
    kind: "direct",
    source: "direct",
    category: "Direct transfer provider",
    tagline: "Fixed and variable-rate deposit-address swaps without connecting a wallet.",
    description:
      "SideShift provides custody-address swaps for users who prefer not to connect a wallet. SwapMesh compares its fixed-rate quotes first and shows variable-rate routes when available, including limits, ETA, KYC rating and disclosures before you create an order.",
    chains: [
      "Bitcoin",
      "Ethereum",
      "Arbitrum",
      "Base",
      "Optimism",
      "Polygon",
      "BSC",
      "Avalanche",
      "Solana",
      "Tron",
      "Litecoin",
      "TON",
    ],
    features: [
      "Deposit-address order flow from hardware wallets or exchange withdrawals",
      "Fixed-rate quotes first with variable-rate fallback",
      "Order status tracking and background reconciliation",
    ],
    settlement:
      "Custodial while in progress: funds go to SideShift's temporary deposit address and are forwarded after the swap completes. Orders are non-atomic; KYC, limits and refund rules vary by route and must be reviewed before sending funds.",
    websiteUrl: "https://sideshift.ai",
    relatedSwap: ["btc-to-usdt", "usdt-to-ton", "btc-to-ltc"],
    relatedBridge: ["bitcoin-to-ton", "bitcoin-to-litecoin", "tron-to-ton"],
  },
  {
    slug: "changenow",
    name: "ChangeNOW",
    kind: "direct",
    source: "direct",
    category: "Direct transfer provider",
    tagline: "Fixed and standard-rate deposit-address swaps for cross-ecosystem routes such as TON and LTC.",
    description:
      "ChangeNOW provides direct transfer quotes and deposit-address orders without a wallet connection. SwapMesh requests fixed-rate estimates first with standard-rate fallback, and exposes TON native, TON USDT and Litecoin routes alongside other direct providers.",
    chains: [
      "Bitcoin",
      "Ethereum",
      "Arbitrum",
      "Base",
      "BSC",
      "Polygon",
      "Optimism",
      "Solana",
      "Tron",
      "Litecoin",
      "TON",
      "Avalanche",
    ],
    features: [
      "Deposit-address orders with memo instructions where required",
      "Fixed-rate and standard-rate quote comparison",
      "Quote-only public estimates remain visible when no API key is configured",
    ],
    settlement:
      "Custodial while in progress: funds go to ChangeNOW's temporary deposit address and are forwarded after the provider completes the swap. Orders are non-atomic; KYC requirements, limits and refund rules must be reviewed before sending funds.",
    websiteUrl: "https://changenow.io",
    relatedSwap: ["usdt-to-ton", "ton-to-btc", "btc-to-ltc"],
    relatedBridge: ["ethereum-to-ton", "bitcoin-to-ton", "bitcoin-to-litecoin"],
  },
];

export function providerProfileHref(slug: string): string {
  return `/providers/${slug}`;
}

export function getProviderProfile(slug: string): ProviderProfile | undefined {
  const key = slug.trim().toLowerCase();
  return PROVIDER_PROFILES.find((profile) => profile.slug === key);
}

export function providerKindLabel(kind?: string): string {
  if (kind === "crosschain") return "Cross-chain";
  if (kind === "same_chain") return "Same-chain";
  if (kind === "direct") return "Direct transfer";
  return "Provider";
}

export function buildProviderFaq(profile: ProviderProfile) {
  const custodyAnswer =
    profile.kind === "direct"
      ? "Direct transfer orders are custodial while in progress and non-atomic: funds are sent to the provider's temporary deposit address and forwarded after the provider completes the swap. KYC requirements, refund rules and limits vary by provider and route."
      : "SwapMesh does not take custody of funds for wallet routes. The provider returns a transaction or route for your wallet to sign; bridge, solver and approval steps carry their own risk signals that are shown with each quote.";
  const ratingAnswer =
    profile.kind === "direct"
      ? "Direct providers use the same six Provider Score dimensions. Expected custody and non-atomic disclosures cap the safety dimension instead of zeroing it, while provider-specific signals such as high KYC requirements or floating-rate quotes lower the score further. Ratings appear only after enough real observations exist."
      : "Cross-chain and same-chain providers are rated from observed quote risk signals, tracked swap outcomes, quoted-vs-received accuracy, refund handling, arrival speed and provider API stability. Ratings appear only after enough real observations exist.";
  return [
    {
      question: `What is ${profile.name}?`,
      answer: profile.description,
    },
    {
      question: `Is ${profile.name} custodial?`,
      answer: custodyAnswer,
    },
    {
      question: `Which chains does ${profile.name} support in SwapMesh?`,
      answer: `SwapMesh profiles ${profile.name} routes on ${profile.chains.join(", ")} where the provider supports them. Pair and amount support varies and is validated by live quotes before an order or transaction is created.`,
    },
    {
      question: `How is ${profile.name} rated?`,
      answer: ratingAnswer,
    },
    {
      question: `Where can I compare ${profile.name} quotes?`,
      answer:
        "Use the live SwapMesh swap widget or a swap/bridge route page. Quote comparison works without connecting a wallet; direct transfer providers can also be used from the direct swap page.",
    },
  ];
}

function matchesRoute(
  route: {
    fromChainName: string;
    toChainName: string;
    fromToken: string;
    toToken: string;
  },
  entry: QuoteComparePair,
): boolean {
  const fromChain = (entry.from_chain_name ?? "").trim().toLowerCase();
  const toChain = (entry.to_chain_name ?? "").trim().toLowerCase();
  return (
    route.fromChainName.toLowerCase() === fromChain &&
    route.toChainName.toLowerCase() === toChain &&
    route.fromToken.toLowerCase() === entry.from_token.toLowerCase() &&
    route.toToken.toLowerCase() === entry.to_token.toLowerCase()
  );
}

export function findProviderRouteHref(entry: QuoteComparePair): string | null {
  const swapPair = SWAP_PAIRS.find((pair) => matchesRoute(pair, entry));
  if (swapPair) return swapPairHref(swapPair.slug);
  const bridgeRoute = BRIDGE_ROUTES.find((route) => matchesRoute(route, entry));
  if (bridgeRoute) return bridgeRouteHref(bridgeRoute.slug);
  return null;
}
