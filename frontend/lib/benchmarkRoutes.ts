export interface BenchmarkRoute {
  id: string;
  label: string;
  fromChain: string;
  fromToken: string;
  toChain: string;
  toToken: string;
  defaultAmount: string;
  swapSlug: string;
  p0: boolean;
}

export const BENCHMARK_ROUTES: ReadonlyArray<BenchmarkRoute> = [
  {
    id: "btc-to-usdt",
    label: "BTC → USDT (TRON)",
    fromChain: "bitcoin",
    fromToken: "BTC",
    toChain: "tron",
    toToken: "USDT",
    defaultAmount: "0.1",
    swapSlug: "btc-to-usdt",
    p0: true,
  },
  {
    id: "usdt-to-btc",
    label: "USDT (TRON) → BTC",
    fromChain: "tron",
    fromToken: "USDT",
    toChain: "bitcoin",
    toToken: "BTC",
    defaultAmount: "100",
    swapSlug: "usdt-to-btc",
    p0: true,
  },
  {
    id: "eth-to-btc",
    label: "ETH → BTC",
    fromChain: "ethereum",
    fromToken: "ETH",
    toChain: "bitcoin",
    toToken: "BTC",
    defaultAmount: "1",
    swapSlug: "eth-to-btc",
    p0: true,
  },
  {
    id: "usdt-to-usdc",
    label: "USDT (TRON) → USDC (Solana)",
    fromChain: "tron",
    fromToken: "USDT",
    toChain: "solana",
    toToken: "USDC",
    defaultAmount: "100",
    swapSlug: "usdt-to-usdc",
    p0: true,
  },
  {
    id: "btc-to-ton",
    label: "BTC → TON",
    fromChain: "bitcoin",
    fromToken: "BTC",
    toChain: "ton",
    toToken: "TON",
    defaultAmount: "0.1",
    swapSlug: "btc-to-ton",
    p0: true,
  },
  {
    id: "btc-to-ltc",
    label: "BTC → LTC",
    fromChain: "bitcoin",
    fromToken: "BTC",
    toChain: "litecoin",
    toToken: "LTC",
    defaultAmount: "0.1",
    swapSlug: "btc-to-ltc",
    p0: true,
  },
  {
    id: "eth-to-usdc",
    label: "ETH → USDC (Ethereum)",
    fromChain: "ethereum",
    fromToken: "ETH",
    toChain: "ethereum",
    toToken: "USDC",
    defaultAmount: "1",
    swapSlug: "eth-to-usdc",
    p0: false,
  },
];

export const P0_BENCHMARK_ROUTES = BENCHMARK_ROUTES.filter((route) => route.p0);

export function getBenchmarkRoute(id: string): BenchmarkRoute | undefined {
  const normalized = id.trim().toLowerCase();
  return BENCHMARK_ROUTES.find((route) => route.id === normalized);
}

export function benchmarkRouteForSwapSlug(slug: string): BenchmarkRoute | undefined {
  const normalized = slug.trim().toLowerCase();
  return BENCHMARK_ROUTES.find((route) => route.swapSlug === normalized);
}

export function benchmarkPrefillHref(route: BenchmarkRoute): string {
  const params = new URLSearchParams({
    route: route.id,
    amount: route.defaultAmount,
  });
  return `/benchmark?${params.toString()}`;
}
