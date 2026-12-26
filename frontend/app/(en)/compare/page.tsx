import type { Metadata } from "next";
import Link from "next/link";
import SiteHeader from "@/components/SiteHeader";
import CompareBoard from "@/components/CompareBoard";
import { ArrowRightIcon, RouteIcon, ShieldIcon, SparkIcon } from "@/components/icons";
import { DEFAULT_BRAND_NAME } from "@/lib/brand";
import { SWAP_PAIRS, swapPairHref } from "@/lib/swapPairs";
import { BRIDGE_ROUTES, bridgeRouteHref } from "@/lib/bridgeRoutes";

export const metadata: Metadata = {
  title: "Crypto Swap Comparison",
  description:
    "Compare crypto swap and bridge routes by real output amount, provider win rates, spreads, fees, ETA and risk before you sign.",
  alternates: { canonical: "/compare" },
  openGraph: {
    type: "website",
    title: "Crypto Swap Comparison",
    description:
      "Compare crypto swap and bridge routes by output, fees, ETA and provider reliability.",
    url: "/compare",
  },
};

const PRINCIPLES = [
  {
    title: "Actual amount matters",
    description:
      "Routes show the normalized amount you receive after fees, not only a headline exchange rate.",
    icon: RouteIcon,
  },
  {
    title: "Full cost transparency",
    description:
      "Gas, protocol, bridge and integrator fees are broken out when the provider supplies them.",
    icon: SparkIcon,
  },
  {
    title: "Risk before reward",
    description:
      "Slippage, price impact, missing minimum output, long ETA and non-executable quotes are flagged before signing.",
    icon: ShieldIcon,
  },
];

export default function ComparePage() {
  return (
    <div className="min-h-screen">
      <SiteHeader />

      <main className="mx-auto w-full max-w-6xl px-4 pb-16 pt-8 sm:px-6 sm:pt-10">
        <nav aria-label="Breadcrumb" className="text-[11px] text-slate-500">
          <Link href="/" className="transition hover:text-white">
            Home
          </Link>
          <span className="mx-1.5 text-slate-700">/</span>
          <span className="text-slate-400">Compare</span>
        </nav>

        <header className="mt-6 max-w-3xl">
          <span className="inline-flex items-center gap-2 rounded-full border border-[var(--brand-accent-border)] bg-[var(--brand-accent-soft)] px-3 py-1 text-[11px] font-medium uppercase tracking-[0.2em] text-[var(--brand-accent)]">
            <SparkIcon className="h-3.5 w-3.5" />
            Crypto swap comparison
          </span>
          <h1 className="mt-5 text-3xl font-semibold tracking-tight text-white sm:text-4xl">
            Compare. Route. Swap.
          </h1>
          <p className="mt-3 text-sm leading-relaxed text-slate-400 sm:text-base">
            {DEFAULT_BRAND_NAME} aggregates swap and cross-chain bridge providers, normalizes
            their quotes and shows the real output, fees, ETA and risk so you can choose a route
            before connecting a wallet. Recorded multi-provider snapshots turn this page into a
            live provider comparison across tracked routes.
          </p>
          <div className="mt-5 flex flex-wrap gap-2">
            <Link
              href="/"
              className="brand-gradient brand-shadow rounded-xl px-4 py-2 text-xs font-semibold text-[var(--brand-accent-contrast)] transition hover:brightness-110"
            >
              Open live comparison
            </Link>
            <Link
              href="/providers"
              className="rounded-xl border border-white/10 bg-white/[0.04] px-4 py-2 text-xs font-medium text-slate-300 transition hover:border-white/20 hover:text-white"
            >
              Provider ratings
            </Link>
            <Link
              href="/rates"
              className="rounded-xl border border-white/10 bg-white/[0.04] px-4 py-2 text-xs font-medium text-slate-300 transition hover:border-white/20 hover:text-white"
            >
              Recorded rates
            </Link>
          </div>
        </header>

        <section className="mt-10">
          <h2 className="text-base font-semibold text-white">Recorded route comparison</h2>
          <p className="mt-1.5 max-w-3xl text-xs leading-relaxed text-slate-500">
            Historical quote snapshots are grouped by route and normalized so you can compare
            wallet-signable routes and direct-transfer providers by best provider, win rates,
            average output, spread and executable rates over 24h, 7d or all recorded history.
          </p>
          <CompareBoard />
        </section>

        <section className="mt-10 grid grid-cols-1 gap-4 sm:grid-cols-3">
          {PRINCIPLES.map(({ title, description, icon: Icon }) => (
            <article
              key={title}
              className="rounded-2xl border border-white/[0.07] bg-white/[0.025] p-4"
            >
              <div className="flex h-9 w-9 items-center justify-center rounded-xl border border-[var(--brand-accent-border)] bg-[var(--brand-accent-soft)] text-[var(--brand-accent)]">
                <Icon className="h-4 w-4" />
              </div>
              <h2 className="mt-3 text-sm font-semibold text-white">{title}</h2>
              <p className="mt-1.5 text-xs leading-relaxed text-slate-500">{description}</p>
            </article>
          ))}
        </section>

        <section className="mt-10">
          <h2 className="text-base font-semibold text-white">Popular swap comparisons</h2>
          <div className="mt-4 grid grid-cols-1 gap-3 sm:grid-cols-2 lg:grid-cols-3">
            {SWAP_PAIRS.slice(0, 6).map((pair) => (
              <Link
                key={pair.slug}
                href={swapPairHref(pair.slug)}
                className="group flex items-center justify-between gap-3 rounded-2xl border border-white/[0.07] bg-white/[0.025] p-4 transition hover:border-[var(--brand-accent-border)] hover:bg-white/[0.05]"
              >
                <span className="min-w-0">
                  <span className="block text-sm font-semibold text-white">
                    {pair.fromLabel} → {pair.toLabel}
                  </span>
                  <span className="mt-0.5 block truncate text-xs text-slate-500">
                    {pair.fromChainName} to {pair.toChainName}
                  </span>
                </span>
                <ArrowRightIcon className="h-4 w-4 shrink-0 text-slate-500 transition group-hover:text-[var(--brand-accent)]" />
              </Link>
            ))}
          </div>
        </section>

        <section className="mt-10">
          <h2 className="text-base font-semibold text-white">Popular bridge comparisons</h2>
          <div className="mt-4 grid grid-cols-1 gap-3 sm:grid-cols-2 lg:grid-cols-3">
            {BRIDGE_ROUTES.slice(0, 6).map((route) => (
              <Link
                key={route.slug}
                href={bridgeRouteHref(route.slug)}
                className="group flex items-center justify-between gap-3 rounded-2xl border border-white/[0.07] bg-white/[0.025] p-4 transition hover:border-[var(--brand-accent-border)] hover:bg-white/[0.05]"
              >
                <span className="min-w-0">
                  <span className="block text-sm font-semibold text-white">
                    {route.fromChainName} → {route.toChainName}
                  </span>
                  <span className="mt-0.5 block truncate text-xs text-slate-500">
                    {route.fromLabel} to {route.toLabel}
                  </span>
                </span>
                <ArrowRightIcon className="h-4 w-4 shrink-0 text-slate-500 transition group-hover:text-[var(--brand-accent)]" />
              </Link>
            ))}
          </div>
        </section>
      </main>

      <footer className="mx-auto w-full max-w-6xl border-t border-white/[0.06] px-4 py-6 text-center text-[11px] leading-relaxed text-slate-600 sm:px-6">
        Quotes are indicative only and are not an offer or financial advice. Cross-chain
        transfers involve third-party bridge and DEX risk.
      </footer>
    </div>
  );
}
