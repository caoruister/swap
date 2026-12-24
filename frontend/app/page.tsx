import Link from "next/link";
import SiteHeader from "@/components/SiteHeader";
import SwapWidget from "@/components/SwapWidget";
import {
  ArrowRightIcon,
  CheckIcon,
  RouteIcon,
  SearchIcon,
  ShieldIcon,
  SparkIcon,
} from "@/components/icons";
import { SWAP_PAIRS, swapPairHref } from "@/lib/swapPairs";

const FEATURES = [
  {
    title: "Best route first",
    description:
      "Quotes are normalized across providers and ranked by executable output amount.",
    icon: RouteIcon,
  },
  {
    title: "Clear custody boundaries",
    description:
      "Wallet-signed routes keep funds in your wallet until you sign each transaction. Direct transfer orders send funds to a temporary third-party deposit address, which is disclosed before you send.",
    icon: ShieldIcon,
  },
  {
    title: "Clear risk signals",
    description:
      "Fees, ETA, minimum received and risk checks are surfaced before you sign.",
    icon: SparkIcon,
  },
];

const WALLET_COMPARISON = [
  {
    capability: "Quote without connecting a wallet",
    wallet: "Sometimes",
    swapmesh: "Yes — live routes without a wallet connection",
  },
  {
    capability: "Compare cross-chain aggregators and bridges",
    wallet: "Depends on wallet",
    swapmesh: "Multiple aggregators and direct providers compared side by side",
  },
  {
    capability: "Aggregator vs aggregator pricing",
    wallet: "Rarely",
    swapmesh: "Core workflow",
  },
  {
    capability: "Hardware wallet or exchange withdrawal swaps",
    wallet: "Depends on wallet",
    swapmesh: "Direct transfer orders with deposit instructions and disclosures",
  },
  {
    capability: "Fees, ETA, minimum received and risk",
    wallet: "Varies",
    swapmesh: "Normalized output, fee breakdown, ETA and risk flags",
  },
  {
    capability: "Historical quotes and provider ratings",
    wallet: "Usually not a focus",
    swapmesh: "Benchmark, recorded comparison and provider scores",
  },
  {
    capability: "Routing strategy",
    wallet: "Single default route",
    swapmesh: "Best output, fastest, lowest risk, fewest steps or fixed rate",
  },
];

const PROOF_LINKS = [
  {
    href: "/benchmark",
    title: "Wallet vs SwapMesh benchmark",
    description:
      "Compare an observed wallet quote with live SwapMesh routes, or review recorded provider spread evidence.",
  },
  {
    href: "/compare",
    title: "Recorded provider comparison",
    description:
      "See which provider wins each route and how wide the best-vs-worst spread is over time.",
  },
  {
    href: "/providers",
    title: "Provider scores and disclosures",
    description:
      "Check ratings, settlement models, KYC notes and refund policies before choosing a route.",
  },
];

export default function Home() {
  return (
    <div className="min-h-screen">
      <SiteHeader />

      <main className="mx-auto w-full max-w-6xl px-4 pb-16 pt-10 sm:px-6 sm:pt-14">
        <section className="mx-auto max-w-3xl text-center">
          <span className="inline-flex items-center gap-2 rounded-full border border-[var(--brand-accent-border)] bg-[var(--brand-accent-soft)] px-3 py-1 text-[11px] font-medium uppercase tracking-[0.2em] text-[var(--brand-accent)]">
            <SearchIcon className="h-3.5 w-3.5" />
            The search engine for crypto swaps
          </span>
          <h1 className="mt-5 text-balance text-4xl font-semibold tracking-tight text-white sm:text-5xl lg:text-6xl">
            Compare. Route.{" "}
            <span className="brand-gradient-text">Swap.</span>
          </h1>
          <p className="mx-auto mt-4 max-w-2xl text-balance text-sm leading-relaxed text-slate-400 sm:text-base">
            SwapMesh searches across cross-chain aggregators and direct-transfer
            providers so you can compare real output, fees, ETA and risk before
            you connect a wallet or send funds.
          </p>
        </section>

        <div className="mt-10">
          <SwapWidget />
        </div>

        <section className="mt-6 flex flex-wrap items-center justify-between gap-3 rounded-2xl border border-white/[0.07] bg-white/[0.02] p-4">
          <div className="min-w-0">
            <h2 className="text-sm font-semibold text-white">
              No wallet connection? Use direct transfer
            </h2>
            <p className="mt-1 max-w-2xl text-xs leading-relaxed text-slate-500">
              Compare providers that accept funds at a temporary deposit address and send the
              output to your recipient address — useful for hardware wallets and exchange
              withdrawals.
            </p>
          </div>
          <Link
            href="/direct"
            className="inline-flex shrink-0 items-center gap-1 rounded-xl border border-white/10 bg-white/[0.04] px-3 py-2 text-xs font-medium text-slate-300 transition hover:border-[var(--brand-accent-border)] hover:text-white"
          >
            Open direct swap
            <ArrowRightIcon className="h-3.5 w-3.5" />
          </Link>
        </section>

        <section aria-label="Why SwapMesh" className="mt-12">
          <div className="max-w-3xl">
            <span className="text-[11px] font-medium uppercase tracking-[0.2em] text-[var(--brand-accent)]">
              Why open SwapMesh instead of your wallet?
            </span>
            <h2 className="mt-3 text-2xl font-semibold tracking-tight text-white">
              Your wallet holds assets. SwapMesh helps you choose where to swap.
            </h2>
            <p className="mt-2 text-sm leading-relaxed text-slate-400">
              Wallets excel at custody, balances and signing. SwapMesh is a
              wallet-agnostic search layer that compares multiple liquidity
              sources, exposes the real cost and lets you choose between
              wallet-signed and direct-transfer execution.
            </p>
          </div>

          <div className="mt-5 overflow-x-auto rounded-2xl border border-white/[0.07]">
            <table className="w-full min-w-[44rem] text-left text-xs">
              <thead className="border-b border-white/[0.06] bg-white/[0.02] text-[10px] uppercase tracking-wide text-slate-500">
                <tr>
                  <th className="px-4 py-3 font-medium">Capability</th>
                  <th className="px-4 py-3 font-medium">Typical wallet swap</th>
                  <th className="px-4 py-3 font-medium text-slate-300">SwapMesh</th>
                </tr>
              </thead>
              <tbody className="divide-y divide-white/[0.05]">
                {WALLET_COMPARISON.map((row) => (
                  <tr key={row.capability} className="align-top">
                    <td className="px-4 py-3 font-medium text-slate-200">
                      {row.capability}
                    </td>
                    <td className="px-4 py-3 text-slate-500">{row.wallet}</td>
                    <td className="px-4 py-3 text-slate-300">
                      <span className="flex items-start gap-2">
                        <CheckIcon className="mt-0.5 h-3.5 w-3.5 shrink-0 text-[var(--brand-accent)]" />
                        <span>{row.swapmesh}</span>
                      </span>
                    </td>
                  </tr>
                ))}
              </tbody>
            </table>
          </div>
          <p className="mt-2 text-[11px] leading-relaxed text-slate-600">
            Wallet capabilities vary by app, version, region and account tier.
            This comparison describes SwapMesh&apos;s target workflow rather than a
            claim that every wallet lacks these features.
          </p>

          <div className="mt-5 grid gap-3 sm:grid-cols-3">
            {PROOF_LINKS.map((item) => (
              <Link
                key={item.href}
                href={item.href}
                className="group rounded-2xl border border-white/[0.07] bg-white/[0.025] p-4 transition hover:border-[var(--brand-accent-border)] hover:bg-white/[0.05]"
              >
                <span className="flex items-center justify-between gap-2 text-sm font-medium text-white">
                  {item.title}
                  <ArrowRightIcon className="h-4 w-4 shrink-0 text-slate-500 transition group-hover:text-[var(--brand-accent)]" />
                </span>
                <span className="mt-1.5 block text-xs leading-relaxed text-slate-500">
                  {item.description}
                </span>
              </Link>
            ))}
          </div>
        </section>

        <section className="mt-12">
          <div className="flex items-center justify-between gap-3">
            <h2 className="text-sm font-semibold text-white">Popular swap routes</h2>
            <Link
              href="/swap"
              className="inline-flex items-center gap-1 text-xs font-medium text-slate-400 transition hover:text-white"
            >
              All routes
              <ArrowRightIcon className="h-3.5 w-3.5" />
            </Link>
          </div>
          <div className="mt-4 grid gap-3 sm:grid-cols-3">
            {SWAP_PAIRS.slice(0, 6).map((pair) => (
              <Link
                key={pair.slug}
                href={swapPairHref(pair.slug)}
                className="group flex items-center justify-between gap-3 rounded-2xl border border-white/[0.07] bg-white/[0.025] p-3.5 transition hover:border-[var(--brand-accent-border)] hover:bg-white/[0.05]"
              >
                <span className="min-w-0">
                  <span className="block text-sm font-medium text-white">
                    {pair.fromLabel} → {pair.toLabel}
                  </span>
                  <span className="mt-0.5 block truncate text-[11px] text-slate-500">
                    {pair.fromChainName} to {pair.toChainName}
                  </span>
                </span>
                <ArrowRightIcon className="h-4 w-4 shrink-0 text-slate-500 transition group-hover:text-[var(--brand-accent)]" />
              </Link>
            ))}
          </div>
        </section>

        <section className="mt-12 grid gap-4 sm:grid-cols-3">
          {FEATURES.map(({ title, description, icon: Icon }) => (
            <div
              key={title}
              className="rounded-2xl border border-white/[0.07] bg-white/[0.025] p-4"
            >
              <div className="flex h-9 w-9 items-center justify-center rounded-xl border border-[var(--brand-accent-border)] bg-[var(--brand-accent-soft)] text-[var(--brand-accent)]">
                <Icon className="h-4 w-4" />
              </div>
              <h2 className="mt-3 text-sm font-semibold text-white">{title}</h2>
              <p className="mt-1.5 text-xs leading-relaxed text-slate-500">
                {description}
              </p>
            </div>
          ))}
        </section>
      </main>

      <footer className="mx-auto w-full max-w-6xl border-t border-white/[0.06] px-4 py-6 text-center text-[11px] leading-relaxed text-slate-600 sm:px-6">
        <nav
          aria-label="Footer"
          className="mb-3 flex flex-wrap items-center justify-center gap-x-4 gap-y-2 text-xs text-slate-500"
        >
          <Link href="/swap" className="transition hover:text-white">
            Swap routes
          </Link>
          <Link href="/direct" className="transition hover:text-white">
            Direct swap
          </Link>
          <Link href="/bridge" className="transition hover:text-white">
            Bridge routes
          </Link>
          <Link href="/providers" className="transition hover:text-white">
            Providers
          </Link>
          <Link href="/rates" className="transition hover:text-white">
            Rates
          </Link>
          <Link href="/compare" className="transition hover:text-white">
            Compare
          </Link>
          <Link href="/benchmark" className="transition hover:text-white">
            Benchmark
          </Link>
          <Link href="/developers" className="transition hover:text-white">
            Developers
          </Link>
        </nav>
        Quotes are indicative only and are not an offer or financial advice. Cross-chain
        transfers involve third-party bridge and DEX risk.
      </footer>
    </div>
  );
}
