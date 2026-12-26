import { directSwapHref } from "@/lib/directSwap";

export interface SwapPair {
  slug: string;
  fromChain: string;
  fromToken: string;
  toChain: string;
  toToken: string;
  fromLabel: string;
  toLabel: string;
  fromChainName: string;
  toChainName: string;
  defaultAmount: string;
  summary: string;
  networkNotes: string[];
  routeNotes: string[];
  related: string[];
}

export const SWAP_PAIRS: ReadonlyArray<SwapPair> = [
  {
    slug: "btc-to-usdt",
    fromChain: "bitcoin",
    fromToken: "BTC",
    toChain: "tron",
    toToken: "USDT",
    fromLabel: "BTC",
    toLabel: "USDT",
    fromChainName: "Bitcoin",
    toChainName: "Tron",
    defaultAmount: "0.1",
    summary:
      "Compare BTC to USDT (TRC20) quotes across cross-chain aggregators and TRON routes before you move funds out of Bitcoin.",
    networkNotes: [
      "Bitcoin confirmations are slower than EVM or TRON blocks, so cross-chain BTC routes usually take longer than same-chain swaps.",
      "USDT on TRON uses 6 decimals and TRC20 addresses start with T. Always verify the TRON recipient address before signing.",
    ],
    routeNotes: [
      "Quotes are aggregated from configured cross-chain providers such as LI.FI and Rango when available, and ranked by executable output.",
      "BTC to TRON coverage depends on live provider routes; add Rango with SWAP_RANGO_API_KEY when you need broader TRON bridge coverage.",
    ],
    related: ["usdt-to-btc", "btc-to-eth", "btc-to-sol"],
  },
  {
    slug: "usdt-to-btc",
    fromChain: "tron",
    fromToken: "USDT",
    toChain: "bitcoin",
    toToken: "BTC",
    fromLabel: "USDT",
    toLabel: "BTC",
    fromChainName: "Tron",
    toChainName: "Bitcoin",
    defaultAmount: "100",
    summary:
      "Move USDT (TRC20) from Tron into native Bitcoin and compare the fee, ETA and operator risk of each available route.",
    networkNotes: [
      "Tron addresses are Base58Check strings starting with T (34 characters); the backend validates the checksum before quoting.",
      "Bitcoin settlement requires multiple confirmations before funds are final on the destination chain.",
    ],
    routeNotes: [
      "Compare fixed-output and floating routes when available, and check the risk flags attached to bridge or solver steps.",
      "TRON-source wallet execution is not available in the Web widget yet; use the quote comparison to evaluate routes and follow the provider flow for execution.",
    ],
    related: ["btc-to-usdt", "eth-to-btc", "usdt-to-usdc"],
  },
  {
    slug: "btc-to-eth",
    fromChain: "bitcoin",
    fromToken: "BTC",
    toChain: "ethereum",
    toToken: "ETH",
    fromLabel: "BTC",
    toLabel: "ETH",
    fromChainName: "Bitcoin",
    toChainName: "Ethereum",
    defaultAmount: "0.1",
    summary:
      "Compare native Bitcoin to Ethereum ETH quotes across bridges and aggregators, with normalized output and fee breakdowns.",
    networkNotes: [
      "Ethereum settlement time depends on block inclusion and the bridge or solver used in the route.",
      "Keep ERC20 approvals scoped to the selected route; approvals are returned as a separate transaction before the swap.",
    ],
    routeNotes: [
      "Routes are normalized into decimal and base-unit amounts so different provider formats remain comparable.",
      "Slow or placeholder-quoted routes carry explicit risk flags and are never selected as the best executable quote.",
    ],
    related: ["eth-to-btc", "btc-to-usdt", "btc-to-sol"],
  },
  {
    slug: "eth-to-btc",
    fromChain: "ethereum",
    fromToken: "ETH",
    toChain: "bitcoin",
    toToken: "BTC",
    fromLabel: "ETH",
    toLabel: "BTC",
    fromChainName: "Ethereum",
    toChainName: "Bitcoin",
    defaultAmount: "1",
    summary:
      "Send Ethereum ETH to native Bitcoin and compare bridge routes, ETA and the amount you actually receive.",
    networkNotes: [
      "EVM source transactions require a connected wallet that can switch to Ethereum mainnet before signing.",
      "Bitcoin destination addresses are validated by length; double-check the address format before broadcasting.",
    ],
    routeNotes: [
      "EVM-source cross-chain routes are supported for LI.FI, Rango, Bungee and Relay when configured.",
      "Quote history records provider output and spread so you can review which provider wins for this pair over time.",
    ],
    related: ["btc-to-eth", "usdt-to-btc", "eth-to-sol"],
  },
  {
    slug: "eth-to-sol",
    fromChain: "ethereum",
    fromToken: "ETH",
    toChain: "solana",
    toToken: "SOL",
    fromLabel: "ETH",
    toLabel: "SOL",
    fromChainName: "Ethereum",
    toChainName: "Solana",
    defaultAmount: "1",
    summary:
      "Compare Ethereum ETH to Solana SOL routes, including fees, ETA and destination wallet requirements.",
    networkNotes: [
      "Solana addresses are base58 strings between 32 and 44 characters; Phantom and other Solana wallets can sign directly.",
      "Destination SOL arrives natively on Solana; no wrapped SOL is required for the end user.",
    ],
    routeNotes: [
      "Cross-chain routes from EVM to Solana are quoted across configured aggregators and ranked by executable output.",
      "Review price impact, minimum received and ETA before selecting a route.",
    ],
    related: ["sol-to-eth", "eth-to-usdc", "sol-to-usdc"],
  },
  {
    slug: "sol-to-eth",
    fromChain: "solana",
    fromToken: "SOL",
    toChain: "ethereum",
    toToken: "ETH",
    fromLabel: "SOL",
    toLabel: "ETH",
    fromChainName: "Solana",
    toChainName: "Ethereum",
    defaultAmount: "10",
    summary:
      "Swap Solana SOL to Ethereum ETH with route comparison, transparent fees and live execution support through Solana wallets.",
    networkNotes: [
      "Solana-source routes can be built for LI.FI and Bungee when configured, and signed with an injected Solana wallet or WalletConnect.",
      "Ethereum destinations default to the connected EVM wallet address when available.",
    ],
    routeNotes: [
      "Provider quotes are normalized to 6-decimal ETH amounts so output comparisons stay exact.",
      "Wallet rejections or failed confirmations return the widget to an executable state without creating a pending history record.",
    ],
    related: ["eth-to-sol", "sol-to-usdc", "usdt-to-usdc"],
  },
  {
    slug: "usdt-to-usdc",
    fromChain: "tron",
    fromToken: "USDT",
    toChain: "solana",
    toToken: "USDC",
    fromLabel: "USDT",
    toLabel: "USDC",
    fromChainName: "Tron",
    toChainName: "Solana",
    defaultAmount: "100",
    summary:
      "Compare USDT (TRC20) to Solana USDC quotes across TRON and Solana liquidity routes.",
    networkNotes: [
      "USDT on TRON uses 6 decimals; Solana USDC uses 6 decimals with a base58 mint address.",
      "TRON and Solana use different address formats, so the recipient must be a valid Solana address.",
    ],
    routeNotes: [
      "Quotes include fee breakdowns, ETA and risk assessment before execution.",
      "Use the swap benchmark script to track how provider output and spread change over time for this pair.",
    ],
    related: ["usdc-to-usdt", "usdt-to-btc", "sol-to-usdc"],
  },
  {
    slug: "usdc-to-usdt",
    fromChain: "base",
    fromToken: "USDC",
    toChain: "tron",
    toToken: "USDT",
    fromLabel: "USDC",
    toLabel: "USDT",
    fromChainName: "Base",
    toChainName: "Tron",
    defaultAmount: "100",
    summary:
      "Move Base USDC to USDT (TRC20) and compare cross-ecosystem routes, fees and arrival times.",
    networkNotes: [
      "Base uses 6-decimal USDC; Tron USDT uses 6 decimals and T-prefixed Base58Check addresses.",
      "Base is an EVM chain, so the source wallet can switch networks and sign without extra setup.",
    ],
    routeNotes: [
      "EVM-to-TRON quoting is mapped through supported providers such as LI.FI.",
      "Check whether the route uses a bridge or solver and read the risk flags before execution.",
    ],
    related: ["usdt-to-usdc", "btc-to-usdt", "eth-to-usdc"],
  },
  {
    slug: "eth-to-usdc",
    fromChain: "ethereum",
    fromToken: "ETH",
    toChain: "ethereum",
    toToken: "USDC",
    fromLabel: "ETH",
    toLabel: "USDC",
    fromChainName: "Ethereum",
    toChainName: "Ethereum",
    defaultAmount: "1",
    summary:
      "Compare ETH to USDC quotes on Ethereum across DEX aggregators, with normalized output, gas and price impact.",
    networkNotes: [
      "Same-chain Ethereum swaps require an ERC20 approval transaction when selling a non-native token, and the UI confirms it first.",
      "Gas costs on Ethereum vary with network demand; the quote shows the estimated gas in USD.",
    ],
    routeNotes: [
      "Same-chain EVM quotes compare configured DEX aggregators with wallet-executable LI.FI, OKX DEX and ParaSwap same-chain routes and rank executable routes first.",
      "Indicative quotes (including legacy DEX aggregator estimates that cannot be built in the wallet flow) are flagged and excluded from the best-quote selection.",
    ],
    related: ["usdc-to-eth", "eth-to-sol", "eth-to-btc"],
  },
  {
    slug: "usdc-to-eth",
    fromChain: "ethereum",
    fromToken: "USDC",
    toChain: "ethereum",
    toToken: "ETH",
    fromLabel: "USDC",
    toLabel: "ETH",
    fromChainName: "Ethereum",
    toChainName: "Ethereum",
    defaultAmount: "1000",
    summary:
      "Swap Ethereum USDC to ETH and compare DEX aggregator quotes with fees, ETA and minimum received.",
    networkNotes: [
      "USDC on Ethereum uses 6 decimals; the selected quote binds to a minimum output before build.",
      "Approval and swap transactions are returned separately and signed in the user's wallet.",
    ],
    routeNotes: [
      "Quotes expire quickly; refresh before executing to avoid stale pricing.",
      "Historical quote stats show provider win rates and average output for this pair once snapshots accumulate.",
    ],
    related: ["eth-to-usdc", "usdc-to-usdt", "sol-to-usdc"],
  },
  {
    slug: "sol-to-usdc",
    fromChain: "solana",
    fromToken: "SOL",
    toChain: "ethereum",
    toToken: "USDC",
    fromLabel: "SOL",
    toLabel: "USDC",
    fromChainName: "Solana",
    toChainName: "Ethereum",
    defaultAmount: "10",
    summary:
      "Compare Solana SOL to Ethereum USDC cross-chain routes with live quotes and transparent fees.",
    networkNotes: [
      "Solana-source cross-chain transactions can be signed with Phantom or WalletConnect when configured.",
      "Ethereum USDC uses 6 decimals; confirm the destination address belongs to the intended network.",
    ],
    routeNotes: [
      "Cross-chain providers are queried concurrently and partial provider failures are reported as warnings.",
      "Review bridge, solver and protocol steps in the route breakdown before signing.",
    ],
    related: ["eth-to-sol", "eth-to-usdc", "sol-to-eth"],
  },
  {
    slug: "btc-to-sol",
    fromChain: "bitcoin",
    fromToken: "BTC",
    toChain: "solana",
    toToken: "SOL",
    fromLabel: "BTC",
    toLabel: "SOL",
    fromChainName: "Bitcoin",
    toChainName: "Solana",
    defaultAmount: "0.1",
    summary:
      "Move Bitcoin to Solana SOL and compare available bridge routes, fees and settlement times.",
    networkNotes: [
      "Bitcoin source transactions are broadcast from a Bitcoin wallet; the quote flow itself does not require a wallet connection.",
      "Solana destination addresses are base58 encoded and must match the selected destination chain.",
    ],
    routeNotes: [
      "BTC to Solana route availability depends on the live providers configured on the deployment.",
      "If no provider returns a route, the response contains an explanatory warning instead of a fabricated quote.",
    ],
    related: ["btc-to-usdt", "btc-to-eth", "sol-to-eth"],
  },
  {
    slug: "btc-to-ltc",
    fromChain: "bitcoin",
    fromToken: "BTC",
    toChain: "litecoin",
    toToken: "LTC",
    fromLabel: "BTC",
    toLabel: "LTC",
    fromChainName: "Bitcoin",
    toChainName: "Litecoin",
    defaultAmount: "0.1",
    summary:
      "Compare Bitcoin to Litecoin conversion routes, including direct transfer providers that accept BTC and deliver LTC to your Litecoin address without connecting a wallet.",
    networkNotes: [
      "Bitcoin and Litecoin use different address formats: Bitcoin addresses start with 1, 3 or bc1, while Litecoin addresses start with L, M, 3 or ltc1.",
      "Litecoin produces blocks faster than Bitcoin, but providers often wait for multiple confirmations before settling.",
    ],
    routeNotes: [
      "Wallet-signed cross-chain aggregators may not cover BTC to LTC; compare live routes and use the direct swap option when a provider supports this pair.",
      "Direct transfer orders are custodial while in progress; review the provider refund policy and exact deposit amount before sending funds.",
    ],
    related: ["ltc-to-btc", "btc-to-usdt", "btc-to-eth"],
  },
  {
    slug: "ltc-to-btc",
    fromChain: "litecoin",
    fromToken: "LTC",
    toChain: "bitcoin",
    toToken: "BTC",
    fromLabel: "LTC",
    toLabel: "BTC",
    fromChainName: "Litecoin",
    toChainName: "Bitcoin",
    defaultAmount: "10",
    summary:
      "Swap Litecoin to native Bitcoin and compare available routes, or use a direct transfer provider when wallet signing is not practical.",
    networkNotes: [
      "Litecoin addresses use L, M or 3 base58 prefixes or ltc1 bech32 prefixes; verify the source address before creating an order.",
      "Bitcoin destination addresses start with 1, 3 or bc1 and usually require multiple confirmations for final settlement.",
    ],
    routeNotes: [
      "Compare direct transfer provider output, limits and refund terms; direct orders are non-atomic and custodial while in progress.",
      "Wallet-signed routing for LTC to BTC depends on configured cross-chain providers; use the direct swap link when no wallet route is available.",
    ],
    related: ["btc-to-ltc", "usdt-to-btc", "btc-to-usdt"],
  },
  {
    slug: "btc-to-ton",
    fromChain: "bitcoin",
    fromToken: "BTC",
    toChain: "ton",
    toToken: "TON",
    fromLabel: "BTC",
    toLabel: "TON",
    fromChainName: "Bitcoin",
    toChainName: "TON",
    defaultAmount: "0.1",
    summary:
      "Compare Bitcoin to TON conversions, including direct transfer providers that accept BTC and deliver native TON to your TON wallet without connecting a wallet.",
    networkNotes: [
      "TON wallets use 48-character EQ/UQ addresses; always verify the TON recipient address before creating an order.",
      "Bitcoin confirmations and TON settlement both add time; providers may require multiple Bitcoin confirmations before releasing TON.",
    ],
    routeNotes: [
      "BTC to TON is covered primarily by direct transfer providers such as ChangeNOW when wallet-signed bridges are unavailable.",
      "Direct transfer orders are custodial while in progress and non-atomic; review limits, KYC and refund policy before sending BTC.",
    ],
    related: ["ton-to-btc", "btc-to-usdt", "btc-to-ltc"],
  },
  {
    slug: "ton-to-btc",
    fromChain: "ton",
    fromToken: "TON",
    toChain: "bitcoin",
    toToken: "BTC",
    fromLabel: "TON",
    toLabel: "BTC",
    fromChainName: "TON",
    toChainName: "Bitcoin",
    defaultAmount: "10",
    summary:
      "Swap TON to native Bitcoin and compare available routes or a custodial direct transfer provider with transparent output, limits and refund terms.",
    networkNotes: [
      "TON native TON uses 9 decimals; make sure the source wallet or exchange withdrawal supports the TON network.",
      "Bitcoin destination addresses start with 1, 3 or bc1 and usually require multiple confirmations for final settlement.",
    ],
    routeNotes: [
      "Direct transfer providers convert TON and forward BTC directly to your Bitcoin address; no wallet connection is required for quoting.",
      "Check provider KYC requirements, minimum/maximum limits and exact deposit instructions before sending funds.",
    ],
    related: ["btc-to-ton", "usdt-to-ton", "ton-to-eth"],
  },
  {
    slug: "usdt-to-ton",
    fromChain: "tron",
    fromToken: "USDT",
    toChain: "ton",
    toToken: "TON",
    fromLabel: "USDT",
    toLabel: "TON",
    fromChainName: "Tron",
    toChainName: "TON",
    defaultAmount: "100",
    summary:
      "Move USDT (TRC20) to native TON and compare direct transfer quotes, fees, limits and settlement times across providers.",
    networkNotes: [
      "Tron USDT uses 6 decimals and T-prefixed Base58Check addresses; TON addresses use EQ/UQ prefixes.",
      "Check whether the provider requires a memo/tag for the deposit and send only the exact asset and network shown in the deposit instructions.",
    ],
    routeNotes: [
      "TRON to TON cross-ecosystem wallet routes are limited; the direct transfer comparison shows executable ChangeNOW or SideShift quotes when available.",
      "Direct transfer providers may hold funds temporarily and require KYC for some amounts; review the disclosures before ordering.",
    ],
    related: ["ton-to-usdt", "usdt-to-btc", "btc-to-ton"],
  },
  {
    slug: "ton-to-usdt",
    fromChain: "ton",
    fromToken: "TON",
    toChain: "tron",
    toToken: "USDT",
    fromLabel: "TON",
    toLabel: "USDT",
    fromChainName: "TON",
    toChainName: "Tron",
    defaultAmount: "10",
    summary:
      "Convert native TON to USDT (TRC20) and compare direct transfer quotes with real output, limits and TRON recipient validation.",
    networkNotes: [
      "Tron USDT destinations must be valid T-prefixed Base58Check addresses; confirm the address before creating an order.",
      "TON uses 9 decimals while TRC20 USDT uses 6, so quote amounts are normalized before comparison.",
    ],
    routeNotes: [
      "Direct transfer providers such as ChangeNOW support TON to TRON USDT and return deposit instructions plus expiry.",
      "Compare provider output and fees before selecting a route; direct orders are custodial while in progress.",
    ],
    related: ["usdt-to-ton", "ton-to-btc", "ton-to-eth"],
  },
  {
    slug: "eth-to-ton",
    fromChain: "ethereum",
    fromToken: "ETH",
    toChain: "ton",
    toToken: "TON",
    fromLabel: "ETH",
    toLabel: "TON",
    fromChainName: "Ethereum",
    toChainName: "TON",
    defaultAmount: "0.5",
    summary:
      "Compare Ethereum ETH to TON conversion routes, including direct transfer providers that deliver native TON without a wallet connection.",
    networkNotes: [
      "Ethereum ETH uses 18 decimals and an EVM 0x address; TON destinations use EQ/UQ wallet addresses.",
      "Ethereum gas and confirmation time are separate from the provider's conversion and TON settlement time.",
    ],
    routeNotes: [
      "Use the direct transfer comparison when no wallet-signed EVM to TON bridge is available for the amount.",
      "Direct orders send ETH to a provider deposit address and are custodial until TON is released to the recipient.",
    ],
    related: ["ton-to-eth", "eth-to-sol", "btc-to-ton"],
  },
  {
    slug: "ton-to-eth",
    fromChain: "ton",
    fromToken: "TON",
    toChain: "ethereum",
    toToken: "ETH",
    fromLabel: "TON",
    toLabel: "ETH",
    fromChainName: "TON",
    toChainName: "Ethereum",
    defaultAmount: "10",
    summary:
      "Swap TON to Ethereum ETH and compare available routes, provider fees, ETA, KYC and refund terms before sending funds.",
    networkNotes: [
      "Ethereum destination addresses must be valid 0x EVM addresses; TON source addresses use EQ/UQ format.",
      "Ethereum settlement and bridge or provider conversion times vary; review the estimated arrival before ordering.",
    ],
    routeNotes: [
      "Direct transfer providers may support TON to ETH when wallet-signed cross-chain routes do not cover the pair.",
      "Quotes are normalized and risk-flagged; compare executable output rather than headline rates.",
    ],
    related: ["eth-to-ton", "ton-to-btc", "ton-to-usdt"],
  },
];

const PAIR_BY_SLUG = new Map(SWAP_PAIRS.map((pair) => [pair.slug, pair]));

export function getSwapPair(slug: string): SwapPair | undefined {
  return PAIR_BY_SLUG.get(slug);
}

export function getSwapPairOrThrow(slug: string): SwapPair {
  const pair = PAIR_BY_SLUG.get(slug);
  if (!pair) {
    throw new Error(`Unknown swap pair: ${slug}`);
  }
  return pair;
}

export function swapPairHref(slug: string): string {
  return `/swap/${slug}`;
}

export function swapPairTitle(pair: SwapPair): string {
  return `Swap ${pair.fromLabel} to ${pair.toLabel} (${pair.fromChainName} to ${pair.toChainName})`;
}

export function directSwapPairHref(pair: SwapPair): string {
  return directSwapHref({
    fromChain: pair.fromChain,
    toChain: pair.toChain,
    fromToken: pair.fromToken,
    toToken: pair.toToken,
    amount: pair.defaultAmount,
  });
}
