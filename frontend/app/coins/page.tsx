import type { Metadata } from "next";
import Link from "next/link";
import SiteHeader from "@/components/SiteHeader";
import { ArrowRightIcon } from "@/components/icons";
import { COIN_PAGES, coinHref } from "@/lib/coins";

export const metadata: Metadata = {
  title: "Swap by coin",
  description:
    "Browse swap and bridge routes by coin: Bitcoin, Ethereum, Tether, USD Coin, Solana, Toncoin and Litecoin. Each page lists the pairs, chains and live quote entry point.",
  alternates: { canonical: "/coins" },
  openGraph: {
    type: "website",
    title: "Swap by coin",
    description:
      "Browse swap and bridge routes by coin: BTC, ETH, USDT, USDC, SOL, TON and LTC.",
    url: "/coins",
  },
};

export default function CoinsIndexPage() {
  return (
    <div className="min-h-screen">
      <SiteHeader />

      <main className="mx-auto w-full max-w-5xl px-4 pb-16 pt-8 sm:px-6 sm:pt-10">
        <nav aria-label="Breadcrumb" className="text-[11px] text-slate-500">
          <Link href="/" className="transition hover:text-white">
            Home
          </Link>
          <span className="mx-1.5 text-slate-700">/</span>
          <span className="text-slate-400">Coins</span>
        </nav>

        <header className="mt-6 max-w-2xl">
          <h1 className="text-2xl font-semibold tracking-tight text-white sm:text-3xl">
            Swap by coin
          </h1>
          <p className="mt-2 text-sm leading-relaxed text-slate-400">
            Pick a coin to see the chains it runs on, the swap and bridge routes that
            involve it, and what to check before you move it. Every route page opens the
            live quote comparison.
          </p>
        </header>

        <section className="mt-8 grid grid-cols-1 gap-3 sm:grid-cols-2">
          {COIN_PAGES.map((coin) => (
            <Link
              key={coin.slug}
              href={coinHref(coin.slug)}
              className="group flex items-start justify-between gap-4 rounded-2xl border border-white/[0.07] bg-white/[0.025] p-4 transition hover:border-[var(--brand-accent-border)] hover:bg-white/[0.05]"
            >
              <span className="min-w-0">
                <span className="block text-sm font-semibold text-white">
                  {coin.name} ({coin.symbol})
                </span>
                <span className="mt-0.5 block text-xs leading-relaxed text-slate-500">
                  {coin.summary}
                </span>
              </span>
              <ArrowRightIcon className="mt-0.5 h-4 w-4 shrink-0 text-slate-500 transition group-hover:text-[var(--brand-accent)]" />
            </Link>
          ))}
        </section>

        <p className="mt-8 text-[11px] text-slate-600">
          Looking for a pair that is not listed? Use the{" "}
          <Link href="/" className="text-slate-400 underline hover:text-white">
            main swap widget
          </Link>{" "}
          to pick any supported chain and token, or browse{" "}
          <Link href="/swap" className="text-slate-400 underline hover:text-white">
            swap routes
          </Link>{" "}
          and{" "}
          <Link href="/bridge" className="text-slate-400 underline hover:text-white">
            bridge routes
          </Link>
          .
        </p>
      </main>
    </div>
  );
}
