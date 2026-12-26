import type { Metadata } from "next";
import Link from "next/link";
import SiteHeader from "@/components/SiteHeader";
import CoinLinks from "@/components/CoinLinks";
import { ArrowRightIcon } from "@/components/icons";
import { SWAP_PAIRS, swapPairHref } from "@/lib/swapPairs";

export const metadata: Metadata = {
  title: "Crypto Swap Routes",
  description:
    "Compare crypto swap routes across Bitcoin, Ethereum, Tron, Solana, Base, Litecoin and TON. See live quotes, fees, ETA and risk before you swap.",
  alternates: { canonical: "/swap" },
  openGraph: {
    type: "website",
    title: "Crypto Swap Routes",
    description:
      "Compare crypto swap routes across Bitcoin, Ethereum, Tron, Solana, Base, Litecoin and TON.",
    url: "/swap",
  },
};

export default function SwapIndexPage() {
  return (
    <div className="min-h-screen">
      <SiteHeader />

      <main className="mx-auto w-full max-w-5xl px-4 pb-16 pt-8 sm:px-6 sm:pt-10">
        <nav aria-label="Breadcrumb" className="text-[11px] text-slate-500">
          <Link href="/" className="transition hover:text-white">
            Home
          </Link>
          <span className="mx-1.5 text-slate-700">/</span>
          <span className="text-slate-400">Swap</span>
        </nav>

        <header className="mt-6 max-w-2xl">
          <h1 className="text-2xl font-semibold tracking-tight text-white sm:text-3xl">
            Crypto swap routes
          </h1>
          <p className="mt-2 text-sm leading-relaxed text-slate-400">
            Choose a pair to compare live quotes from the configured providers. Each page
            shows normalized output, fees, ETA and risk flags before you connect a wallet.
          </p>
        </header>

        <section className="mt-8 grid grid-cols-1 gap-3 sm:grid-cols-2">
          {SWAP_PAIRS.map((pair) => (
            <Link
              key={pair.slug}
              href={swapPairHref(pair.slug)}
              className="group flex items-center justify-between gap-4 rounded-2xl border border-white/[0.07] bg-white/[0.025] p-4 transition hover:border-[var(--brand-accent-border)] hover:bg-white/[0.05]"
            >
              <span className="min-w-0">
                <span className="block text-sm font-semibold text-white">
                  {pair.fromLabel} to {pair.toLabel}
                </span>
                <span className="mt-0.5 block text-xs text-slate-500">
                  {pair.fromChainName} → {pair.toChainName}
                </span>
              </span>
              <ArrowRightIcon className="h-4 w-4 shrink-0 text-slate-500 transition group-hover:text-[var(--brand-accent)]" />
            </Link>
          ))}
        </section>

        <CoinLinks className="mt-8" />

        <p className="mt-6 text-[11px] text-slate-600">
          Looking for a pair that is not listed? Use the{" "}
          <Link href="/" className="text-slate-400 underline hover:text-white">
            main swap widget
          </Link>{" "}
          to pick any supported chain and token.
        </p>
      </main>
    </div>
  );
}
