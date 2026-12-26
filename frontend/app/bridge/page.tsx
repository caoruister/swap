import type { Metadata } from "next";
import Link from "next/link";
import SiteHeader from "@/components/SiteHeader";
import CoinLinks from "@/components/CoinLinks";
import { ArrowRightIcon } from "@/components/icons";
import { BRIDGE_ROUTES, bridgeRouteHref } from "@/lib/bridgeRoutes";

export const metadata: Metadata = {
  title: "Crypto Bridge Routes",
  description:
    "Compare crypto bridge routes across Ethereum, Solana, Tron, Arbitrum, Base, Bitcoin, TON and Litecoin. See bridge fees, ETA and risk before you bridge.",
  alternates: { canonical: "/bridge" },
  openGraph: {
    type: "website",
    title: "Crypto Bridge Routes",
    description:
      "Compare crypto bridge routes across Ethereum, Solana, Tron, Arbitrum, Base, Bitcoin, TON and Litecoin.",
    url: "/bridge",
  },
};

export default function BridgeIndexPage() {
  return (
    <div className="min-h-screen">
      <SiteHeader />

      <main className="mx-auto w-full max-w-5xl px-4 pb-16 pt-8 sm:px-6 sm:pt-10">
        <nav aria-label="Breadcrumb" className="text-[11px] text-slate-500">
          <Link href="/" className="transition hover:text-white">
            Home
          </Link>
          <span className="mx-1.5 text-slate-700">/</span>
          <span className="text-slate-400">Bridge</span>
        </nav>

        <header className="mt-6 max-w-2xl">
          <h1 className="text-2xl font-semibold tracking-tight text-white sm:text-3xl">
            Crypto bridge routes
          </h1>
          <p className="mt-2 text-sm leading-relaxed text-slate-400">
            Choose a chain pair to compare cross-chain bridge quotes from configured providers.
            Bridge routes usually include a source swap, bridge transfer and destination step —
            compare the real amount received, fees, ETA and risk flags before signing.
          </p>
        </header>

        <section className="mt-8 grid grid-cols-1 gap-3 sm:grid-cols-2">
          {BRIDGE_ROUTES.map((route) => (
            <Link
              key={route.slug}
              href={bridgeRouteHref(route.slug)}
              className="group flex items-center justify-between gap-4 rounded-2xl border border-white/[0.07] bg-white/[0.025] p-4 transition hover:border-[var(--brand-accent-border)] hover:bg-white/[0.05]"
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
        </section>

        <CoinLinks className="mt-8" />

        <p className="mt-6 text-[11px] text-slate-600">
          Need a token pair instead? Browse{" "}
          <Link href="/swap" className="text-slate-400 underline hover:text-white">
            swap routes
          </Link>{" "}
          or compare live quotes on the{" "}
          <Link href="/" className="text-slate-400 underline hover:text-white">
            main swap widget
          </Link>
          .
        </p>
      </main>
    </div>
  );
}
