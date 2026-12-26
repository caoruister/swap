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
    related: ["usdt-to-btc", "btc-to-eth", "btc-to-usdc", "btc-to-sol"],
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
    related: ["btc-to-usdt", "eth-to-btc", "usdt-to-usdc", "usdt-to-eth"],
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
    related: ["eth-to-btc", "btc-to-usdt", "btc-to-usdc", "btc-to-sol"],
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
    related: ["btc-to-eth", "usdt-to-btc", "usdc-to-btc", "eth-to-sol"],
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
    related: ["sol-to-eth", "eth-to-usdc", "sol-to-usdc", "usdc-to-sol"],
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
    related: ["usdc-to-usdt", "usdt-to-btc", "usdt-to-sol", "sol-to-usdc"],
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
    related: ["usdc-to-eth", "eth-to-sol", "eth-to-btc", "eth-to-dai"],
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
    related: ["eth-to-sol", "eth-to-usdc", "sol-to-eth", "eth-to-usdt"],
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
    related: ["ltc-to-btc", "btc-to-usdt", "eth-to-ltc", "btc-to-eth"],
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
    related: ["btc-to-ltc", "usdt-to-btc", "ltc-to-usdt", "btc-to-usdt"],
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
  {
    slug: "usdt-to-eth",
    fromChain: "tron",
    fromToken: "USDT",
    toChain: "ethereum",
    toToken: "ETH",
    fromLabel: "USDT",
    toLabel: "ETH",
    fromChainName: "Tron",
    toChainName: "Ethereum",
    defaultAmount: "100",
    summary:
      "Compare USDT (TRC20) to Ethereum ETH conversion routes, including wallet-signed bridges and direct transfer providers, with normalized output, fees and ETA.",
    networkNotes: [
      "Tron USDT uses 6 decimals and T-prefixed Base58Check addresses; Ethereum destinations must be valid 0x addresses.",
      "TRON-source wallet signing is not available in the Web widget yet, so evaluate the routes here and continue in the direct transfer or provider flow.",
    ],
    routeNotes: [
      "Cross-chain aggregators bridge TRC20 USDT into liquidity on Ethereum before delivering ETH; direct transfer providers convert from their own inventory.",
      "Compare the ETH you actually receive, the fee and the ETA together: sending on Tron is cheap, while the Ethereum destination step still costs gas.",
    ],
    related: ["eth-to-usdt", "usdt-to-btc", "usdt-to-usdc"],
  },
  {
    slug: "eth-to-usdt",
    fromChain: "ethereum",
    fromToken: "ETH",
    toChain: "tron",
    toToken: "USDT",
    fromLabel: "ETH",
    toLabel: "USDT",
    fromChainName: "Ethereum",
    toChainName: "Tron",
    defaultAmount: "0.5",
    summary:
      "Swap Ethereum ETH to USDT (TRC20) and compare wallet-signed bridges against direct transfer providers on output amount, fees and settlement time.",
    networkNotes: [
      "Ethereum source transactions are signed in an EVM wallet; TRON destinations must be valid T-prefixed Base58Check addresses.",
      "TRC20 USDT uses 6 decimals; confirm the recipient network is Tron and not an ERC20 or BEP20 USDT address.",
    ],
    routeNotes: [
      "Bridge routes swap ETH into a stablecoin, move it across chains and deliver USDT on Tron; each step is listed in the route breakdown.",
      "Fixed-rate direct transfer quotes lock the USDT payout while the Ethereum deposit confirms.",
    ],
    related: ["usdt-to-eth", "eth-to-btc", "eth-to-sol"],
  },
  {
    slug: "usdc-to-btc",
    fromChain: "ethereum",
    fromToken: "USDC",
    toChain: "bitcoin",
    toToken: "BTC",
    fromLabel: "USDC",
    toLabel: "BTC",
    fromChainName: "Ethereum",
    toChainName: "Bitcoin",
    defaultAmount: "200",
    summary:
      "Compare Ethereum USDC to native Bitcoin conversions across bridge aggregators and direct transfer providers before you move stablecoins into BTC.",
    networkNotes: [
      "Ethereum USDC uses 6 decimals and 0x addresses; Bitcoin addresses start with 1, 3 or bc1.",
      "Bitcoin settlement needs multiple confirmations, so BTC payouts usually arrive later than the source transaction confirms.",
    ],
    routeNotes: [
      "Routes either swap USDC into a BTC-capable bridge asset or use a custodial provider that forwards native BTC.",
      "Watch the minimum received: a better headline rate with a long confirmation window can deliver less BTC after fees.",
    ],
    related: ["btc-to-usdc", "usdt-to-btc", "btc-to-eth"],
  },
  {
    slug: "btc-to-usdc",
    fromChain: "bitcoin",
    fromToken: "BTC",
    toChain: "ethereum",
    toToken: "USDC",
    fromLabel: "BTC",
    toLabel: "USDC",
    fromChainName: "Bitcoin",
    toChainName: "Ethereum",
    defaultAmount: "0.1",
    summary:
      "Swap Bitcoin to USDC on Ethereum and compare every executable route on the USDC you receive, fees, ETA and provider risk.",
    networkNotes: [
      "Bitcoin source transactions are signed in a Bitcoin wallet; Ethereum USDC destinations are 0x addresses with 6 decimals.",
      "Bridges wait for Bitcoin confirmations before releasing USDC, which dominates the ETA on this pair.",
    ],
    routeNotes: [
      "Direct transfer providers accept a BTC deposit and forward USDC; wallet-signed bridges build the destination transaction for you.",
      "Quotes are ranked by executable output, so indicative-only routes are never recommended.",
    ],
    related: ["usdc-to-btc", "btc-to-usdt", "btc-to-eth"],
  },
  {
    slug: "sol-to-btc",
    fromChain: "solana",
    fromToken: "SOL",
    toChain: "bitcoin",
    toToken: "BTC",
    fromLabel: "SOL",
    toLabel: "BTC",
    fromChainName: "Solana",
    toChainName: "Bitcoin",
    defaultAmount: "5",
    summary:
      "Compare Solana SOL to native Bitcoin routes: bridge aggregators and direct transfer providers side by side with fees, ETA and limits.",
    networkNotes: [
      "Solana addresses are base58 public keys; Bitcoin destinations start with 1, 3 or bc1.",
      "Coverage for SOL to BTC depends on the configured providers; the route panel reports which ones returned executable quotes.",
    ],
    routeNotes: [
      "Most SOL to BTC routes convert inside Solana or run through a custodial provider rather than a direct chain bridge.",
      "When no wallet-signed route is returned, the direct transfer panel is promoted as the recommended path.",
    ],
    related: ["btc-to-sol", "sol-to-usdc", "btc-to-eth"],
  },
  {
    slug: "usdc-to-sol",
    fromChain: "ethereum",
    fromToken: "USDC",
    toChain: "solana",
    toToken: "SOL",
    fromLabel: "USDC",
    toLabel: "SOL",
    fromChainName: "Ethereum",
    toChainName: "Solana",
    defaultAmount: "200",
    summary:
      "Bridge Ethereum USDC into Solana SOL and compare the SOL you receive across cross-chain aggregators, including fees and ETA.",
    networkNotes: [
      "Ethereum USDC is an ERC20 with 6 decimals; Solana destinations use base58 addresses and native SOL has 9 decimals.",
      "Solana transactions are signed in a Solana wallet; the destination address must match the connected wallet for execution.",
    ],
    routeNotes: [
      "LI.FI and Bungee routes typically swap USDC into SOL on the destination side of the bridge.",
      "Compare the final SOL amount after the bridge fee and destination swap, not the intermediate USDC amount.",
    ],
    related: ["sol-to-usdc", "eth-to-sol", "usdc-to-eth"],
  },
  {
    slug: "usdt-to-sol",
    fromChain: "tron",
    fromToken: "USDT",
    toChain: "solana",
    toToken: "SOL",
    fromLabel: "USDT",
    toLabel: "SOL",
    fromChainName: "Tron",
    toChainName: "Solana",
    defaultAmount: "100",
    summary:
      "Move USDT (TRC20) to Solana SOL and compare bridge routes with direct transfer providers on output, fees and settlement time.",
    networkNotes: [
      "Tron USDT uses 6 decimals and T-prefixed addresses; Solana destinations are base58 public keys.",
      "TRON-source wallet signing is not supported in the Web widget yet — use the comparison and the direct transfer flow.",
    ],
    routeNotes: [
      "Routes either bridge TRC20 USDT onto Solana and swap into SOL, or use a custodial provider that pays out SOL directly.",
      "Check the SOL amount and the ETA together: Tron confirms fast, while the Solana liquidity step adds its own fee.",
    ],
    related: ["sol-to-usdt", "usdt-to-usdc", "sol-to-usdc"],
  },
  {
    slug: "sol-to-usdt",
    fromChain: "solana",
    fromToken: "SOL",
    toChain: "tron",
    toToken: "USDT",
    fromLabel: "SOL",
    toLabel: "USDT",
    fromChainName: "Solana",
    toChainName: "Tron",
    defaultAmount: "5",
    summary:
      "Swap Solana SOL to USDT (TRC20) and compare bridge and direct transfer routes on the USDT you actually receive.",
    networkNotes: [
      "Solana source transactions are signed in Phantom or a WalletConnect-compatible wallet.",
      "TRON destination addresses start with T; TRC20 USDT uses 6 decimals.",
    ],
    routeNotes: [
      "Routes swap SOL into USDT on Solana, then bridge or forward the stablecoin to Tron.",
      "Direct transfer providers quote a fixed-rate USDT payout, which protects against the SOL price moving while the deposit confirms.",
    ],
    related: ["usdt-to-sol", "sol-to-usdc", "usdt-to-btc"],
  },
  {
    slug: "ltc-to-usdt",
    fromChain: "litecoin",
    fromToken: "LTC",
    toChain: "tron",
    toToken: "USDT",
    fromLabel: "LTC",
    toLabel: "USDT",
    fromChainName: "Litecoin",
    toChainName: "Tron",
    defaultAmount: "5",
    summary:
      "Convert Litecoin to USDT (TRC20) and compare direct transfer providers with any available bridge routes on payout, fees and limits.",
    networkNotes: [
      "Litecoin addresses use L, M, 3 or ltc1 prefixes; TRON destinations must be T-prefixed Base58Check addresses.",
      "Litecoin confirms faster than Bitcoin, but providers still wait for confirmations before releasing USDT.",
    ],
    routeNotes: [
      "LTC to TRON is usually served by custodial direct transfer providers rather than wallet-signed bridges.",
      "Compare the fixed-rate USDT payout, limits and KYC requirements before sending LTC.",
    ],
    related: ["usdt-to-ltc", "ltc-to-btc", "usdt-to-btc"],
  },
  {
    slug: "usdt-to-ltc",
    fromChain: "tron",
    fromToken: "USDT",
    toChain: "litecoin",
    toToken: "LTC",
    fromLabel: "USDT",
    toLabel: "LTC",
    fromChainName: "Tron",
    toChainName: "Litecoin",
    defaultAmount: "100",
    summary:
      "Swap USDT (TRC20) to native Litecoin and compare direct transfer providers on LTC payout, fees and settlement time.",
    networkNotes: [
      "Tron USDT uses 6 decimals; Litecoin destinations use L, M, 3 or ltc1 prefixes.",
      "TRON-source wallet signing is not available in the Web widget yet; the direct transfer flow covers this pair without a wallet connection.",
    ],
    routeNotes: [
      "Direct transfer providers convert TRC20 USDT and forward native LTC to your Litecoin address.",
      "Check limits, KYC and refund terms: direct orders are custodial while in progress.",
    ],
    related: ["ltc-to-usdt", "usdt-to-btc", "usdt-to-ton"],
  },
  {
    slug: "eth-to-ltc",
    fromChain: "ethereum",
    fromToken: "ETH",
    toChain: "litecoin",
    toToken: "LTC",
    fromLabel: "ETH",
    toLabel: "LTC",
    fromChainName: "Ethereum",
    toChainName: "Litecoin",
    defaultAmount: "0.5",
    summary:
      "Compare Ethereum to Litecoin conversion routes, including direct transfer providers that deliver native LTC without connecting a wallet.",
    networkNotes: [
      "Ethereum source transactions are signed in an EVM wallet; Litecoin destinations use L, M, 3 or ltc1 addresses.",
      "Ethereum gas is paid in ETH and sits on top of the provider's conversion spread.",
    ],
    routeNotes: [
      "Wallet-signed bridges rarely cover LTC directly; the direct transfer comparison is usually the executable path.",
      "Review the deposit amount, expiry and refund policy before sending ETH.",
    ],
    related: ["ltc-to-eth", "btc-to-ltc", "eth-to-btc"],
  },
  {
    slug: "ltc-to-eth",
    fromChain: "litecoin",
    fromToken: "LTC",
    toChain: "ethereum",
    toToken: "ETH",
    fromLabel: "LTC",
    toLabel: "ETH",
    fromChainName: "Litecoin",
    toChainName: "Ethereum",
    defaultAmount: "5",
    summary:
      "Swap Litecoin to Ethereum ETH and compare direct transfer providers and any available bridge routes before you send LTC.",
    networkNotes: [
      "Litecoin source addresses use L, M, 3 or ltc1 prefixes; Ethereum destinations must be valid 0x addresses.",
      "Ethereum destination settlement depends on mainnet block inclusion and can take longer than Litecoin confirmations.",
    ],
    routeNotes: [
      "Direct transfer providers convert LTC and forward ETH; quotes include the provider fee and estimated arrival.",
      "Compare executable routes by the ETH received, not the quoted rate.",
    ],
    related: ["eth-to-ltc", "ltc-to-btc", "eth-to-btc"],
  },
  {
    slug: "sol-to-ton",
    fromChain: "solana",
    fromToken: "SOL",
    toChain: "ton",
    toToken: "TON",
    fromLabel: "SOL",
    toLabel: "TON",
    fromChainName: "Solana",
    toChainName: "TON",
    defaultAmount: "5",
    summary:
      "Compare Solana SOL to TON conversion routes and see which providers return executable quotes for this cross-ecosystem pair.",
    networkNotes: [
      "Solana addresses are base58 public keys; TON destinations use EQ/UQ addresses.",
      "Cross-ecosystem SOL to TON coverage is thin, so the route panel may fall back to direct transfer providers.",
    ],
    routeNotes: [
      "When no wallet-signed route exists, the direct transfer panel is promoted and marked as recommended for the pair.",
      "Check provider limits, KYC and the TON deposit requirements before ordering.",
    ],
    related: ["ton-to-sol", "sol-to-usdc", "ton-to-usdt"],
  },
  {
    slug: "ton-to-sol",
    fromChain: "ton",
    fromToken: "TON",
    toChain: "solana",
    toToken: "SOL",
    fromLabel: "TON",
    toLabel: "SOL",
    fromChainName: "TON",
    toChainName: "Solana",
    defaultAmount: "20",
    summary:
      "Swap TON to Solana SOL and compare direct transfer providers and any wallet-signed routes with transparent fees and settlement times.",
    networkNotes: [
      "TON uses 9 decimals and EQ/UQ addresses; Solana destinations are base58 public keys.",
      "Verify whether the route requires a memo or comment on the deposit before sending TON.",
    ],
    routeNotes: [
      "Direct transfer providers convert TON and forward SOL to your Solana address without a wallet connection.",
      "Compare the SOL payout and expiry before sending; direct orders are custodial while in progress.",
    ],
    related: ["sol-to-ton", "ton-to-usdt", "sol-to-usdc"],
  },
  {
    slug: "bnb-to-usdt",
    fromChain: "bsc",
    fromToken: "BNB",
    toChain: "bsc",
    toToken: "USDT",
    fromLabel: "BNB",
    toLabel: "USDT",
    fromChainName: "BNB Smart Chain",
    toChainName: "BNB Smart Chain",
    defaultAmount: "1",
    summary:
      "Swap BNB to USDT on BNB Smart Chain and compare same-chain DEX aggregator quotes on output, gas and price impact.",
    networkNotes: [
      "Both tokens live on BNB Smart Chain (chain id 56); USDT there uses 18 decimals, unlike the 6-decimal versions on other chains.",
      "Same-chain swaps settle in one transaction, so gas is the main cost.",
    ],
    routeNotes: [
      "OKX DEX and ParaSwap quote this pair when enabled, and the best executable output is selected automatically.",
      "Confirm the USDT contract in your wallet before signing: BEP20 USDT is not the same token as ERC20 or TRC20 USDT.",
    ],
    related: ["usdt-to-usdc", "usdt-to-btc", "usdc-to-usdt"],
  },
  {
    slug: "eth-to-dai",
    fromChain: "ethereum",
    fromToken: "ETH",
    toChain: "ethereum",
    toToken: "DAI",
    fromLabel: "ETH",
    toLabel: "DAI",
    fromChainName: "Ethereum",
    toChainName: "Ethereum",
    defaultAmount: "1",
    summary:
      "Swap ETH to DAI on Ethereum and compare same-chain DEX aggregator quotes on the DAI you receive, gas and price impact.",
    networkNotes: [
      "ETH and DAI both use 18 decimals on Ethereum, so amounts are compared directly.",
      "Same-chain swaps need one signature and settle in a single transaction.",
    ],
    routeNotes: [
      "OKX DEX and ParaSwap compete on the same-chain route; SwapMesh keeps the best executable output after fees.",
      "Slippage is applied to the quoted output, so check the minimum received before signing.",
    ],
    related: ["dai-to-usdt", "eth-to-usdc", "eth-to-usdt"],
  },
  {
    slug: "dai-to-usdt",
    fromChain: "ethereum",
    fromToken: "DAI",
    toChain: "ethereum",
    toToken: "USDT",
    fromLabel: "DAI",
    toLabel: "USDT",
    fromChainName: "Ethereum",
    toChainName: "Ethereum",
    defaultAmount: "200",
    summary:
      "Swap DAI to USDT on Ethereum and compare DEX aggregator quotes on the stablecoin amount you actually receive.",
    networkNotes: [
      "DAI uses 18 decimals and USDT uses 6 on Ethereum; the backend normalizes both before comparing amounts.",
      "Selling an ERC20 such as DAI requires an approval transaction before the swap itself.",
    ],
    routeNotes: [
      "Stablecoin-to-stablecoin quotes should land close to 1:1 minus fees; a large gap usually means thin liquidity.",
      "Compare price impact and gas together, especially for small amounts on Ethereum mainnet.",
    ],
    related: ["eth-to-dai", "usdt-to-usdc", "usdc-to-usdt"],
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
