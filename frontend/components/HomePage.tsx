import Link from "next/link";
import SiteHeader from "@/components/SiteHeader";
import SwapWidget from "@/components/SwapWidget";
import {
  ArrowRightIcon,
  CheckIcon,
  ChevronDownIcon,
  SearchIcon,
} from "@/components/icons";
import { localizedHref, t, type MessageKey, type Locale } from "@/lib/i18n";
import { SWAP_PAIRS, swapPairHref } from "@/lib/swapPairs";

const WALLET_COMPARISON: ReadonlyArray<{
  capability: MessageKey;
  wallet: MessageKey;
  swapmesh: MessageKey;
}> = [
  {
    capability: "home.compare.row1.capability",
    wallet: "home.compare.row1.wallet",
    swapmesh: "home.compare.row1.swapmesh",
  },
  {
    capability: "home.compare.row2.capability",
    wallet: "home.compare.row2.wallet",
    swapmesh: "home.compare.row2.swapmesh",
  },
  {
    capability: "home.compare.row3.capability",
    wallet: "home.compare.row3.wallet",
    swapmesh: "home.compare.row3.swapmesh",
  },
  {
    capability: "home.compare.row4.capability",
    wallet: "home.compare.row4.wallet",
    swapmesh: "home.compare.row4.swapmesh",
  },
  {
    capability: "home.compare.row5.capability",
    wallet: "home.compare.row5.wallet",
    swapmesh: "home.compare.row5.swapmesh",
  },
  {
    capability: "home.compare.row6.capability",
    wallet: "home.compare.row6.wallet",
    swapmesh: "home.compare.row6.swapmesh",
  },
  {
    capability: "home.compare.row7.capability",
    wallet: "home.compare.row7.wallet",
    swapmesh: "home.compare.row7.swapmesh",
  },
];

const PROOF_LINKS: ReadonlyArray<{
  href: string;
  title: MessageKey;
  description: MessageKey;
}> = [
  {
    href: "/benchmark",
    title: "home.proof.benchmark.title",
    description: "home.proof.benchmark.body",
  },
  {
    href: "/compare",
    title: "home.proof.compare.title",
    description: "home.proof.compare.body",
  },
  {
    href: "/providers",
    title: "home.proof.providers.title",
    description: "home.proof.providers.body",
  },
];

const FOOTER_LINKS: ReadonlyArray<{ href: string; label: MessageKey }> = [
  { href: "/swap", label: "nav.swapRoutes" },
  { href: "/direct", label: "nav.direct" },
  { href: "/bridge", label: "nav.bridgeRoutes" },
  { href: "/coins", label: "nav.coins" },
  { href: "/providers", label: "nav.providers" },
  { href: "/rates", label: "nav.rates" },
  { href: "/compare", label: "nav.compare" },
  { href: "/benchmark", label: "nav.benchmark" },
  { href: "/developers", label: "nav.developers" },
];

export default function HomePage({ locale }: { locale: Locale }) {
  const tr = (key: MessageKey, vars?: Record<string, string | number>) =>
    t(locale, key, vars);
  const href = (path: string) => localizedHref(locale, path);

  return (
    <div className="min-h-screen">
      <SiteHeader />

      <main className="mx-auto w-full max-w-6xl px-4 pb-16 pt-10 sm:px-6 sm:pt-14">
        <section className="mx-auto max-w-3xl text-center">
          <span className="inline-flex items-center gap-2 rounded-full border border-[var(--brand-accent-border)] bg-[var(--brand-accent-soft)] px-3 py-1 text-[11px] font-medium uppercase tracking-[0.2em] text-[var(--brand-accent)]">
            <SearchIcon className="h-3.5 w-3.5" />
            {tr("home.badge")}
          </span>
          <h1 className="mt-5 text-balance text-4xl font-semibold tracking-tight text-white sm:text-5xl lg:text-6xl">
            {tr("home.title")}{" "}
            <span className="brand-gradient-text">{tr("home.titleAccent")}</span>
          </h1>
          <p className="mx-auto mt-4 max-w-2xl text-balance text-sm leading-relaxed text-slate-400 sm:text-base">
            {tr("home.subtitle")}
          </p>
        </section>

        <div className="mt-8 sm:mt-10">
          <SwapWidget advancedToolsCollapsed />
        </div>

        <section className="mt-10 sm:mt-12">
          <div className="flex items-center justify-between gap-3">
            <h2 className="text-sm font-semibold text-white">{tr("home.popular.title")}</h2>
            <Link
              href={href("/swap")}
              className="inline-flex items-center gap-1 text-xs font-medium text-slate-400 transition hover:text-white"
            >
              {tr("home.popular.all")}
              <ArrowRightIcon className="h-3.5 w-3.5" />
            </Link>
          </div>
          <div className="mt-4 grid grid-cols-1 gap-3 sm:grid-cols-3">
            {SWAP_PAIRS.slice(0, 6).map((pair) => (
              <Link
                key={pair.slug}
                href={href(swapPairHref(pair.slug))}
                className="group flex items-center justify-between gap-3 rounded-2xl border border-white/[0.07] bg-white/[0.025] p-3.5 transition hover:border-[var(--brand-accent-border)] hover:bg-white/[0.05]"
              >
                <span className="min-w-0">
                  <span className="block text-sm font-medium text-white">
                    {pair.fromLabel} → {pair.toLabel}
                  </span>
                  <span className="mt-0.5 block truncate text-[11px] text-slate-500">
                    {tr("home.pair.chains", {
                      from: pair.fromChainName,
                      to: pair.toChainName,
                    })}
                  </span>
                </span>
                <ArrowRightIcon className="h-4 w-4 shrink-0 text-slate-500 transition group-hover:text-[var(--brand-accent)]" />
              </Link>
            ))}
          </div>
        </section>

        <section className="mt-8 flex flex-wrap items-center justify-between gap-3 rounded-2xl border border-white/[0.07] bg-white/[0.02] p-4">
          <div className="min-w-0">
            <h2 className="text-sm font-semibold text-white">{tr("home.direct.title")}</h2>
            <p className="mt-1 max-w-2xl text-xs leading-relaxed text-slate-500">
              {tr("home.direct.body")}
            </p>
          </div>
          <Link
            href={href("/direct")}
            className="inline-flex shrink-0 items-center gap-1 rounded-xl border border-white/10 bg-white/[0.04] px-3 py-2 text-xs font-medium text-slate-300 transition hover:border-[var(--brand-accent-border)] hover:text-white"
          >
            {tr("home.direct.cta")}
            <ArrowRightIcon className="h-3.5 w-3.5" />
          </Link>
        </section>

        <section aria-label={tr("home.why.aria")} className="mt-10 sm:mt-12">
          <div className="max-w-3xl">
            <span className="text-[11px] font-medium uppercase tracking-[0.2em] text-[var(--brand-accent)]">
              {tr("home.why.eyebrow")}
            </span>
            <h2 className="mt-3 text-2xl font-semibold tracking-tight text-white">
              {tr("home.why.title")}
            </h2>
            <p className="mt-2 text-sm leading-relaxed text-slate-400">
              {tr("home.why.body")}
            </p>
          </div>

          <div className="mt-5 grid grid-cols-1 gap-3 sm:grid-cols-3">
            {PROOF_LINKS.map((item) => (
              <Link
                key={item.href}
                href={href(item.href)}
                className="group rounded-2xl border border-white/[0.07] bg-white/[0.025] p-4 transition hover:border-[var(--brand-accent-border)] hover:bg-white/[0.05]"
              >
                <span className="flex items-center justify-between gap-2 text-sm font-medium text-white">
                  {tr(item.title)}
                  <ArrowRightIcon className="h-4 w-4 shrink-0 text-slate-500 transition group-hover:text-[var(--brand-accent)]" />
                </span>
                <span className="mt-1.5 block text-xs leading-relaxed text-slate-500">
                  {tr(item.description)}
                </span>
              </Link>
            ))}
          </div>

          <details className="group mt-4 rounded-2xl border border-white/[0.07] bg-white/[0.02] p-4 sm:p-5">
            <summary className="flex cursor-pointer list-none items-center justify-between gap-3 text-sm font-semibold text-white focus:outline-none focus-visible:ring-2 focus-visible:ring-[var(--brand-accent-border-strong)] [&::-webkit-details-marker]:hidden">
              {tr("home.compare.summary")}
              <ChevronDownIcon className="h-4 w-4 shrink-0 text-slate-500 transition group-open:rotate-180" />
            </summary>
            <div className="mt-4 overflow-x-auto rounded-2xl border border-white/[0.07]">
              <table className="w-full min-w-[44rem] text-left text-xs">
                <thead className="border-b border-white/[0.06] bg-white/[0.02] text-[10px] uppercase tracking-wide text-slate-500">
                  <tr>
                    <th className="px-4 py-3 font-medium">{tr("home.compare.capability")}</th>
                    <th className="px-4 py-3 font-medium">{tr("home.compare.wallet")}</th>
                    <th className="px-4 py-3 font-medium text-slate-300">
                      {tr("home.compare.swapmesh")}
                    </th>
                  </tr>
                </thead>
                <tbody className="divide-y divide-white/[0.05]">
                  {WALLET_COMPARISON.map((row) => (
                    <tr key={row.capability} className="align-top">
                      <td className="px-4 py-3 font-medium text-slate-200">
                        {tr(row.capability)}
                      </td>
                      <td className="px-4 py-3 text-slate-500">{tr(row.wallet)}</td>
                      <td className="px-4 py-3 text-slate-300">
                        <span className="flex items-start gap-2">
                          <CheckIcon className="mt-0.5 h-3.5 w-3.5 shrink-0 text-[var(--brand-accent)]" />
                          <span>{tr(row.swapmesh)}</span>
                        </span>
                      </td>
                    </tr>
                  ))}
                </tbody>
              </table>
            </div>
            <p className="mt-2 text-[11px] leading-relaxed text-slate-600">
              {tr("home.compare.note")}
            </p>
          </details>
        </section>
      </main>

      <footer className="mx-auto w-full max-w-6xl border-t border-white/[0.06] px-4 py-6 text-center text-[11px] leading-relaxed text-slate-600 sm:px-6">
        <nav
          aria-label="Footer"
          className="mb-3 flex flex-wrap items-center justify-center gap-x-4 gap-y-2 text-xs text-slate-500"
        >
          {FOOTER_LINKS.map((item) => (
            <Link key={item.href} href={href(item.href)} className="transition hover:text-white">
              {tr(item.label)}
            </Link>
          ))}
        </nav>
        {tr("footer.disclaimer")}
      </footer>
    </div>
  );
}
