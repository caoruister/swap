import { BRIDGE_ROUTES, bridgeRouteHref, type BridgeRoute } from "@/lib/bridgeRoutes";
import { SWAP_PAIRS, swapPairHref, type SwapPair } from "@/lib/swapPairs";
import type { Locale } from "@/lib/i18n";

export interface CoinChain {
  name: string;
  note: string;
}

export interface CoinFaqItem {
  question: string;
  answer: string;
}

export interface CoinPage {
  slug: string;
  symbol: string;
  name: string;
  title: string;
  summary: string;
  intro: string;
  chains: CoinChain[];
  highlights: string[];
  faq: CoinFaqItem[];
  related: string[];
}

export const COIN_PAGES: ReadonlyArray<CoinPage> = [
  {
    slug: "btc",
    symbol: "BTC",
    name: "Bitcoin",
    title: "Swap Bitcoin (BTC) across chains",
    summary:
      "Compare BTC swap and bridge routes to USDT, ETH, SOL, TON and LTC. Live output amounts, fees, ETA and executable routes from cross-chain aggregators and direct-transfer providers.",
    intro:
      "Bitcoin only moves natively on the Bitcoin network, so every BTC swap is a cross-chain route: aggregators bridge or wrap BTC into the destination chain, while direct-transfer providers accept a BTC deposit and pay out on the target chain. SwapMesh compares both side by side without asking you to connect a wallet.",
    chains: [
      {
        name: "Bitcoin",
        note: "Native BTC with 8 decimals. Blocks are mined roughly every ten minutes, so cross-chain BTC routes settle in minutes rather than seconds.",
      },
    ],
    highlights: [
      "Every BTC route leaves the Bitcoin network, so each quote includes a bridge or a custodial exchange step.",
      "Direct-transfer providers show the exact BTC deposit amount, address and expiry before you send anything.",
      "Compare fixed-rate and floating-rate quotes: fixed-rate routes lock the payout while your deposit confirms.",
    ],
    faq: [
      {
        question: "Can I swap BTC without connecting a wallet?",
        answer:
          "Yes. Direct-transfer providers such as ChangeNOW and SideShift create a deposit order with a temporary BTC address, so you can send from a hardware wallet or an exchange withdrawal. Wallet-signed execution covers the destination EVM route once the bridge builds a transaction.",
      },
      {
        question: "Why do BTC routes take longer than other swaps?",
        answer:
          "Bitcoin blocks are mined about every ten minutes and bridges wait for confirmations before releasing the destination asset. The ETA on each route already includes that confirmation window where the provider reports it.",
      },
      {
        question: "Which BTC routes does SwapMesh compare?",
        answer:
          "The listed BTC pages cover BTC to USDT, ETH, SOL, TON and LTC plus the reverse routes, and each page shows the providers that returned executable quotes for that pair.",
      },
    ],
    related: ["usdt", "eth", "sol", "ton", "ltc"],
  },
  {
    slug: "eth",
    symbol: "ETH",
    name: "Ethereum",
    title: "Swap Ethereum (ETH) across chains",
    summary:
      "Compare ETH swap and bridge quotes across Ethereum, Arbitrum, Base, Optimism, Solana and TON: live output amounts, gas, provider fees, ETA and risk before you sign.",
    intro:
      "ETH exists natively on Ethereum and on its rollups (Arbitrum, Base, Optimism), which makes it the most connected asset in the comparison. SwapMesh separates same-chain ETH swaps from cross-chain bridges so you can see when a rollup route or bridge actually beats moving funds on one network.",
    chains: [
      {
        name: "Ethereum",
        note: "Native ETH with 18 decimals. Mainnet gas is the largest variable cost on small swaps, so every quote reports gas separately when the provider supplies it.",
      },
      {
        name: "Arbitrum, Base, Optimism",
        note: "Canonical ETH on each rollup; moving ETH between rollups is a bridge route, and the destination chain must match in your wallet.",
      },
      {
        name: "BNB Chain, Polygon, Avalanche",
        note: "Bridged ETH variants. Check the token contract on the destination chain before sending, because bridged ETH is not the same asset as native ETH.",
      },
    ],
    highlights: [
      "Same-chain ETH to USDC quotes come from DEX aggregators such as OKX DEX and ParaSwap, while cross-chain routes come from LI.FI, Bungee, Rango and Relay.",
      "Each route shows expected output, gas, provider fees, ETA and a risk level so expensive mainnet gas is visible before you sign.",
      "Rollup routes usually need an approval transaction, which is listed before the swap itself.",
    ],
    faq: [
      {
        question: "Should I swap ETH on the same chain or bridge it?",
        answer:
          "If the token you want already exists on your chain, a same-chain swap avoids a bridge: it needs one signature (plus an approval for ERC20 inputs) and settles in seconds. Bridge routes are for moving value to another network or to a chain that has no local liquidity for the token.",
      },
      {
        question: "How is gas included in the comparison?",
        answer:
          "Quotes report gas in USD when the provider returns it, and the comparison ranks routes by the amount you actually receive. A route with a slightly better rate can still lose if its bridge fee or gas is higher.",
      },
      {
        question: "Which wallets work for ETH execution?",
        answer:
          "Any injected EVM wallet works, and WalletConnect is used for mobile wallets. SwapMesh never asks for your seed phrase and cannot move funds without your signature.",
      },
    ],
    related: ["usdc", "usdt", "btc", "sol", "dai"],
  },
  {
    slug: "usdt",
    symbol: "USDT",
    name: "Tether",
    title: "Swap Tether (USDT) across chains",
    summary:
      "Compare USDT routes on TRON (TRC20), Ethereum, Solana, Arbitrum, Base and more. See live quotes, fees, settlement times and chain warnings before you move stablecoins.",
    intro:
      "USDT runs on more chains than any other stablecoin, and the chain you choose changes cost, speed and risk. SwapMesh reads the exact token and chain from your request so a TRC20 USDT route is never confused with an ERC20 or Solana one.",
    chains: [
      {
        name: "TRON (TRC20)",
        note: "TRC20 addresses start with T and use 6 decimals. TRON is the most common USDT transfer network, and TRON-source wallet execution is not supported in the web widget yet — use the direct-transfer flow for those routes.",
      },
      {
        name: "Ethereum, Arbitrum, Base, Optimism, Polygon, BNB Chain, Avalanche",
        note: "ERC20 and chain-specific USDT contracts. Confirm the network in your wallet before signing, because sending to a different chain's contract is not recoverable.",
      },
      {
        name: "Solana",
        note: "SPL USDT with a Solana program address; same-chain swaps run through Jupiter and OKX DEX.",
      },
      {
        name: "TON",
        note: "USDT on TON is a jetton. Direct-transfer providers currently cover TON routes when wallet-signed bridges are unavailable.",
      },
    ],
    highlights: [
      "Every quote is bound to one chain and one token contract, so bridged or wrapped variants cannot be mixed up.",
      "Stablecoin swaps between USDT and USDC are compared on the same route list, including direct-transfer orders.",
      "Routes that cannot be executed from your connected wallet are labelled instead of being recommended.",
    ],
    faq: [
      {
        question: "Why does my USDT route say it is not executable?",
        answer:
          "USDT routes on chains without a wallet-signed path (for example TRON sources) are shown for comparison only. SwapMesh marks them as indicative and never recommends an indicative route as the best executable one.",
      },
      {
        question: "How do I swap USDT from TRON without a wallet connection?",
        answer:
          "Open the direct swap flow: it compares custodial providers, creates an order with a deposit address and exact amount, and pays the converted asset to the recipient you entered. Review KYC and refund terms before sending.",
      },
      {
        question: "What does a USDT swap cost?",
        answer:
          "TRON and Solana routes are usually the cheapest because fees are small and finality is fast; Ethereum routes add mainnet gas. Each quote lists gas, provider fees and the net amount you receive.",
      },
    ],
    related: ["usdc", "btc", "eth", "ton", "dai", "bnb"],
  },
  {
    slug: "usdc",
    symbol: "USDC",
    name: "USD Coin",
    title: "Swap USD Coin (USDC) across chains",
    summary:
      "Compare USDC swaps and bridges between Ethereum, Solana, Base, Arbitrum, Optimism, Polygon and Avalanche: executable output, fees, ETA and provider risk.",
    intro:
      "USDC is issued natively on most major chains, which means many USDC moves are same-chain swaps while others are true bridges. SwapMesh shows both and labels bridged variants such as USDC.e so a cheap route is never confused with the canonical asset.",
    chains: [
      {
        name: "Ethereum, Arbitrum, Base, Optimism, Polygon, Avalanche",
        note: "Native USDC contracts, each with 6 decimals. Some chains also have a bridged USDC.e token that trades at a small discount — check which one you are swapping.",
      },
      {
        name: "Solana",
        note: "SPL USDC; same-chain swaps route through Jupiter, which settles in a single Solana transaction.",
      },
      {
        name: "BNB Chain",
        note: "USDC on BNB Chain uses 18 decimals, unlike the 6-decimal versions elsewhere, so raw units are expanded before quoting.",
      },
    ],
    highlights: [
      "Same-chain stablecoin swaps and cross-chain USDC bridges are compared on the same page.",
      "Bridged tokens (USDC.e) are named clearly so you can pick the canonical USDC when it matters.",
      "Solana and EVM routes are both supported, with wallet-signing in the browser or through WalletConnect.",
    ],
    faq: [
      {
        question: "Is bridged USDC different from native USDC?",
        answer:
          "Yes. Bridges minted their own USDC.e tokens before native USDC existed on some chains. They are redeemable but not the same contract, so a route that pays USDC.e may be cheaper and still not what your recipient expects.",
      },
      {
        question: "Which chain is cheapest to move USDC?",
        answer:
          "Same-chain swaps on rollups or Solana cost the least because there is no bridge. When you need to change chains, compare the fee plus expected time of each bridge route instead of looking at the rate alone.",
      },
      {
        question: "Does SwapMesh support USDC on Solana?",
        answer:
          "Yes. Same-chain Solana swaps are built through Jupiter and cross-chain routes through the configured bridge aggregators, with the destination Solana address validated before signing.",
      },
    ],
    related: ["usdt", "eth", "sol", "btc", "dai"],
  },
  {
    slug: "sol",
    symbol: "SOL",
    name: "Solana",
    title: "Swap Solana (SOL) across chains",
    summary:
      "Compare SOL swap and bridge quotes: Solana same-chain swaps through Jupiter and OKX DEX, plus cross-chain routes to ETH, USDC, BTC and TON.",
    intro:
      "SOL lives on one chain, so SOL routes are either same-chain swaps inside Solana or bridges that leave it. SwapMesh compares both, showing when a Solana-local swap settles instantly and when a bridge out is worth the extra step.",
    chains: [
      {
        name: "Solana",
        note: "Native SOL with 9 decimals. Same-chain swaps settle in a single transaction, and bridges out of Solana carry their own fee and ETA.",
      },
    ],
    highlights: [
      "Same-chain SOL and SPL token swaps are executed through Jupiter or OKX DEX depending on which returns the better executable output.",
      "Cross-chain SOL routes through LI.FI and Bungee handle the bridge step, with the destination network chosen by you.",
      "Solana transactions are signed in your Solana wallet; SwapMesh never holds keys or funds.",
    ],
    faq: [
      {
        question: "How do I swap SOL to USDC?",
        answer:
          "Pick Solana as both chains and choose SOL as the input and USDC as the output. Jupiter and OKX DEX then compete on the same-chain route, and you execute with a Solana wallet in one transaction.",
      },
      {
        question: "Why does a SOL bridge route need a Solana address?",
        answer:
          "The bridge builds a Solana transaction that you sign locally. The backend validates the address format before it quotes, so a typo is rejected before funds move.",
      },
      {
        question: "What are Solana network fees?",
        answer:
          "Solana base fees are tiny compared with Ethereum mainnet, so the difference between routes usually comes from the bridge or DEX fee and the amount you receive rather than gas.",
      },
    ],
    related: ["usdc", "usdt", "eth", "btc"],
  },
  {
    slug: "ton",
    symbol: "TON",
    name: "Toncoin",
    title: "Swap Toncoin (TON) across chains",
    summary:
      "Compare TON routes to and from USDT, BTC, ETH and TRON. When wallet-signed bridges are unavailable, SwapMesh falls back to direct-transfer providers and says so.",
    intro:
      "TON is one of the fastest chains in the comparison but has thinner bridge coverage, so some routes are only available through direct-transfer providers. SwapMesh does not hide that: wallet-signed quotes are listed when a provider supports TON, and the fallback is labelled when it is not.",
    chains: [
      {
        name: "TON",
        note: "Native TON with 9 decimals, plus USDT as a TON jetton. Some providers ask for a memo or comment on deposits; the order screen shows it when required.",
      },
    ],
    highlights: [
      "LI.FI, Bungee, Rango and Relay cover TON only on some routes, so coverage is reported per quote instead of assumed.",
      "When no wallet-signed provider returns a route, the direct-transfer panel is promoted as the recommended path.",
      "Direct-transfer orders show the deposit address, amount, expiry and KYC requirements before you send funds.",
    ],
    faq: [
      {
        question: "Why is there no wallet-signed TON route?",
        answer:
          "Not every bridge provider quotes TON. When none returns an executable route for your pair, SwapMesh lists the provider warnings and switches the page to direct-transfer providers instead of showing an empty comparison.",
      },
      {
        question: "How does the direct-transfer fallback work?",
        answer:
          "A custodial provider creates an order with a deposit address and an exact amount. You send the funds from any wallet or exchange withdrawal and receive the converted asset at the recipient address you entered. Review limits, KYC and refund rules first.",
      },
      {
        question: "Which TON pairs can I compare?",
        answer:
          "The listed pages cover BTC to TON, ETH to TON, TON to USDT, USDT to TON and the reverse direction, plus TON bridge routes to TRON, Bitcoin and Ethereum.",
      },
    ],
    related: ["usdt", "btc", "eth"],
  },
  {
    slug: "ltc",
    symbol: "LTC",
    name: "Litecoin",
    title: "Swap Litecoin (LTC) across chains",
    summary:
      "Compare LTC swap and bridge routes to BTC and back: fees, ETA and executable quotes from cross-chain aggregators and direct-transfer providers.",
    intro:
      "Litecoin is usually swapped against Bitcoin rather than stablecoins, so the interesting comparison is route type: direct chains versus exchange-style transfers. SwapMesh shows both with fees, ETA and executable status.",
    chains: [
      {
        name: "Litecoin",
        note: "Native LTC with 8 decimals. Litecoin blocks arrive faster than Bitcoin's, which usually shortens settlement on LTC routes.",
      },
    ],
    highlights: [
      "Tracks the BTC to LTC and LTC to BTC routes, plus the next hop to stablecoins if you need one.",
      "Fixed-rate direct-transfer quotes keep the payout stable while the deposit confirms.",
      "Each quote lists the fee and the amount you actually receive, not only the headline rate.",
    ],
    faq: [
      {
        question: "How do I swap LTC to BTC?",
        answer:
          "Open the LTC to BTC page, enter an amount and compare the routes. Wallet-signed bridges and direct-transfer providers are listed together, and the executable ones are ranked by the BTC you receive.",
      },
      {
        question: "How long does an LTC to BTC swap take?",
        answer:
          "It depends on the route. Deposit-based routes wait for a Litecoin confirmation and the provider's conversion, while bridge routes wait for the bridge's own confirmation threshold. The ETA column reports what the provider estimates.",
      },
      {
        question: "Does Litecoin need a memo or tag?",
        answer:
          "No. Litecoin deposits only need the address and the exact amount shown on the order screen; memos and tags are used by chains such as TON.",
      },
    ],
    related: ["btc", "usdt"],
  },
  {
    slug: "dai",
    symbol: "DAI",
    name: "Dai",
    title: "Swap Dai (DAI) across chains",
    summary:
      "Compare DAI swaps against ETH, USDT and USDC: live quotes from same-chain DEX aggregators with the DAI you receive, gas and price impact before you sign.",
    intro:
      "DAI is an overcollateralised stablecoin issued on Ethereum and bridged to the major rollups and sidechains. Most DAI moves are same-chain swaps, so SwapMesh compares DEX aggregator quotes by the DAI you actually receive after fees instead of the headline rate.",
    chains: [
      {
        name: "Ethereum",
        note: "Native DAI with 18 decimals. Selling ETH for DAI takes one signature; selling an ERC20 for DAI needs an approval first.",
      },
      {
        name: "Arbitrum, Base, Optimism, Polygon, BNB Chain, Avalanche",
        note: "Bridged DAI on each chain. Confirm you are swapping the DAI contract for that network, because the same symbol exists on several chains.",
      },
    ],
    highlights: [
      "ETH to DAI and DAI to USDT quotes come from same-chain DEX aggregators such as OKX DEX and ParaSwap when enabled.",
      "Gas is reported in USD when the provider returns it, which matters most for small DAI swaps on Ethereum mainnet.",
      "Stablecoin pairs should land close to 1:1 minus fees; a large gap usually means thin liquidity or high price impact.",
    ],
    faq: [
      {
        question: "Is DAI the same token on every chain?",
        answer:
          "The symbol is the same but the contracts are not: DAI on Arbitrum, Base, Optimism, Polygon, BNB Chain and Avalanche are bridged versions of Ethereum DAI. SwapMesh quotes the contract registered for the chain you select.",
      },
      {
        question: "How do I swap ETH to DAI?",
        answer:
          "Choose Ethereum as both the source and destination chain, ETH as the input and DAI as the output. A same-chain aggregator quote returns the DAI amount after fees and you execute it with one signature.",
      },
      {
        question: "Why is my DAI to USDT quote below 1:1?",
        answer:
          "The gap is the pool fee, price impact and gas on the route. Small trades in deep pools stay close to parity while large trades move the pool price, which the price impact field shows before you sign.",
      },
    ],
    related: ["usdt", "usdc", "eth"],
  },
  {
    slug: "bnb",
    symbol: "BNB",
    name: "BNB",
    title: "Swap BNB to USDT on BNB Smart Chain",
    summary:
      "Compare BNB to USDT swaps on BNB Smart Chain: live DEX aggregator quotes with the USDT you receive, gas and price impact before you sign.",
    intro:
      "BNB is the native gas token of BNB Smart Chain (chain id 56). Swaps against BEP20 stablecoins stay on one chain, so the whole comparison is the DEX aggregator output: best executable amount, gas and price impact.",
    chains: [
      {
        name: "BNB Smart Chain",
        note: "Native BNB with 18 decimals. USDT on BSC also uses 18 decimals, unlike the 6-decimal USDT contracts on Ethereum, Tron and Solana.",
      },
    ],
    highlights: [
      "BNB to USDT is quoted by same-chain DEX aggregators such as OKX DEX and ParaSwap when enabled.",
      "USDT on BNB Smart Chain uses 18 decimals; confirm the BEP20 contract address in your wallet before signing.",
      "Same-chain swaps settle in one transaction, so gas and price impact are the only costs beyond the rate.",
    ],
    faq: [
      {
        question: "Can I bridge native BNB to another chain?",
        answer:
          "Bridge coverage for native BNB as a transfer asset depends on the configured providers. The listed page compares the same-chain BNB to USDT route, which DEX aggregators quote directly.",
      },
      {
        question: "Why does USDT on BSC have 18 decimals?",
        answer:
          "BNB Smart Chain's BEP20 USDT uses 18 decimals while ERC20, TRC20 and SPL USDT use 6. Raw units are converted before quoting, so amounts stay comparable, but the contract in your wallet must be the BSC one.",
      },
      {
        question: "What does a BNB to USDT swap cost?",
        answer:
          "One swap transaction on BSC, usually a fraction of a cent in BNB gas, plus the pool fee and price impact already reflected in the quoted output. Gas is reported in USD when the provider supplies it.",
      },
    ],
    related: ["usdt", "usdc", "eth"],
  },
];


const COIN_BY_SLUG = new Map(COIN_PAGES.map((coin) => [coin.slug, coin]));

export function getCoinPage(slug: string): CoinPage | undefined {
  return COIN_BY_SLUG.get(slug);
}

export function coinHref(slug: string): string {
  return `/coins/${slug}`;
}

export interface CoinRouteLink {
  slug: string;
  href: string;
  label: string;
  chainLabel: string;
}

// coinSwapRoutes lists the curated swap pairs that involve the coin symbol.
export function coinSwapRoutes(symbol: string, locale: Locale = "en"): CoinRouteLink[] {
  const target = symbol.toUpperCase();
  return SWAP_PAIRS.filter(
    (pair: SwapPair) =>
      pair.fromToken.toUpperCase() === target || pair.toToken.toUpperCase() === target,
  ).map((pair) => ({
    slug: pair.slug,
    href: swapPairHref(pair.slug),
    label:
      locale === "zh"
        ? `${pair.fromLabel} 兑换 ${pair.toLabel}`
        : `${pair.fromLabel} to ${pair.toLabel}`,
    chainLabel: `${pair.fromChainName} → ${pair.toChainName}`,
  }));
}

// coinBridgeRoutes lists the curated bridge routes that involve the coin
// symbol, either as the source or the destination asset.
export function coinBridgeRoutes(symbol: string, locale: Locale = "en"): CoinRouteLink[] {
  const target = symbol.toUpperCase();
  return BRIDGE_ROUTES.filter(
    (route: BridgeRoute) =>
      route.fromToken.toUpperCase() === target || route.toToken.toUpperCase() === target,
  ).map((route) => ({
    slug: route.slug,
    href: bridgeRouteHref(route.slug),
    label:
      locale === "zh"
        ? `${route.fromChainName} 到 ${route.toChainName}`
        : `${route.fromChainName} to ${route.toChainName}`,
    chainLabel: `${route.fromLabel} → ${route.toLabel}`,
  }));
}
