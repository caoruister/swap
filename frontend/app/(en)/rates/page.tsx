import type { Metadata } from "next";
import Link from "next/link";
import SiteHeader from "@/components/SiteHeader";
import RatesBoard from "@/components/RatesBoard";
import { SparkIcon } from "@/components/icons";
import { DEFAULT_BRAND_NAME } from "@/lib/brand";

export const metadata: Metadata = {
  title: "Crypto Swap Rates",
  description:
    "Review recorded crypto swap rates, trend charts, provider spreads and best routes across Bitcoin, Ethereum, Tron, Solana, Base, Litecoin and TON.",
  alternates: { canonical: "/rates" },
  openGraph: {
    type: "website",
    title: "Crypto Swap Rates",
    description:
      "Recorded crypto swap rates, provider spreads and best routes across major chains.",
    url: "/rates",
  },
};

export default function RatesPage() {
  return (
    <div className="min-h-screen">
      <SiteHeader />

      <main className="mx-auto w-full max-w-6xl px-4 pb-16 pt-8 sm:px-6 sm:pt-10">
        <nav aria-label="Breadcrumb" className="text-[11px] text-slate-500">
          <Link href="/" className="transition hover:text-white">
            Home
          </Link>
          <span className="mx-1.5 text-slate-700">/</span>
          <span className="text-slate-400">Rates</span>
        </nav>

        <header className="mt-6 max-w-3xl">
          <span className="inline-flex items-center gap-2 rounded-full border border-[var(--brand-accent-border)] bg-[var(--brand-accent-soft)] px-3 py-1 text-[11px] font-medium uppercase tracking-[0.2em] text-[var(--brand-accent)]">
            <SparkIcon className="h-3.5 w-3.5" />
            Quote history
          </span>
          <h1 className="mt-5 text-3xl font-semibold tracking-tight text-white sm:text-4xl">
            Crypto swap rates
          </h1>
          <p className="mt-3 text-sm leading-relaxed text-slate-400 sm:text-base">
            {DEFAULT_BRAND_NAME} records sanitized multi-provider quote snapshots and aggregates
            them by route. Use this page to review provider win rates, average output, average
            spread and arrival times over time, with highest/average/lowest trend charts and a
            1h, 24h, 7d or all-history window.
          </p>
        </header>

        <RatesBoard />

        <section className="mt-10 rounded-2xl border border-white/[0.07] bg-white/[0.02] p-5 sm:p-6">
          <h2 className="text-base font-semibold text-white">How recorded rates work</h2>
          <div className="mt-4 grid grid-cols-1 gap-4 text-xs leading-relaxed text-slate-500 sm:grid-cols-3">
            <p>
              Every successful multi-provider quote response is stored as a sanitized snapshot
              (chain/token references, amounts, fees, ETA, risk flags and provider names). Wallet
              addresses and raw provider payloads are never stored.
            </p>
            <p>
              Statistics only include executable quotes; non-executable demo quotes never count
              as wins. A snapshot contributes to the sample count when it has at least one
              executable quote.
            </p>
            <p>
              This page reads recorded statistics without making live provider calls. For a
              current quote on a specific pair, open its{" "}
              <Link href="/swap" className="text-slate-300 underline hover:text-white">
                swap route page
              </Link>{" "}
              or use the{" "}
              <Link href="/" className="text-slate-300 underline hover:text-white">
                main swap widget
              </Link>
              .
            </p>
          </div>
        </section>
      </main>

      <footer className="mx-auto w-full max-w-6xl border-t border-white/[0.06] px-4 py-6 text-center text-[11px] leading-relaxed text-slate-600 sm:px-6">
        Recorded rates are historical snapshots and are not real-time market quotes or
        financial advice.
      </footer>
    </div>
  );
}
