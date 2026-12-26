import Link from "next/link";
import CompareBoard from "@/components/CompareBoard";
import SiteHeader from "@/components/SiteHeader";
import { ArrowRightIcon, RouteIcon, ShieldIcon, SparkIcon } from "@/components/icons";
import { BRIDGE_ROUTES, bridgeRouteHref } from "@/lib/bridgeRoutes";
import { DEFAULT_BRAND_NAME } from "@/lib/brand";
import { localizedHref, t, type Locale } from "@/lib/i18n";
import { SWAP_PAIRS, swapPairHref } from "@/lib/swapPairs";

export default function ComparePage({ locale }: { locale: Locale }) {
  const tr = (key: Parameters<typeof t>[1], vars?: Record<string, string | number>) =>
    t(locale, key, vars);
  const principles = [
    { title: tr("cmp.p1.title"), description: tr("cmp.p1.body"), icon: RouteIcon },
    { title: tr("cmp.p2.title"), description: tr("cmp.p2.body"), icon: SparkIcon },
    { title: tr("cmp.p3.title"), description: tr("cmp.p3.body"), icon: ShieldIcon },
  ];

  return (
    <div className="min-h-screen">
      <SiteHeader />

      <main className="mx-auto w-full max-w-6xl px-4 pb-16 pt-8 sm:px-6 sm:pt-10">
        <nav aria-label="Breadcrumb" className="text-[11px] text-slate-500">
          <Link href={localizedHref(locale, "/")} className="transition hover:text-white">
            {tr("dp.crumbHome")}
          </Link>
          <span className="mx-1.5 text-slate-700">/</span>
          <span className="text-slate-400">{tr("cmp.crumb")}</span>
        </nav>

        <header className="mt-6 max-w-3xl">
          <span className="inline-flex items-center gap-2 rounded-full border border-[var(--brand-accent-border)] bg-[var(--brand-accent-soft)] px-3 py-1 text-[11px] font-medium uppercase tracking-[0.2em] text-[var(--brand-accent)]">
            <SparkIcon className="h-3.5 w-3.5" />
            {tr("cmp.badge")}
          </span>
          <h1 className="mt-5 text-3xl font-semibold tracking-tight text-white sm:text-4xl">
            {tr("cmp.h1")}
          </h1>
          <p className="mt-3 text-sm leading-relaxed text-slate-400 sm:text-base">
            {tr("cmp.intro", { brand: DEFAULT_BRAND_NAME })}
          </p>
          <div className="mt-5 flex flex-wrap gap-2">
            <Link
              href={localizedHref(locale, "/")}
              className="brand-gradient brand-shadow rounded-xl px-4 py-2 text-xs font-semibold text-[var(--brand-accent-contrast)] transition hover:brightness-110"
            >
              {tr("cmp.cta.live")}
            </Link>
            <Link
              href={localizedHref(locale, "/providers")}
              className="rounded-xl border border-white/10 bg-white/[0.04] px-4 py-2 text-xs font-medium text-slate-300 transition hover:border-white/20 hover:text-white"
            >
              {tr("cmp.cta.providers")}
            </Link>
            <Link
              href={localizedHref(locale, "/rates")}
              className="rounded-xl border border-white/10 bg-white/[0.04] px-4 py-2 text-xs font-medium text-slate-300 transition hover:border-white/20 hover:text-white"
            >
              {tr("cmp.cta.rates")}
            </Link>
          </div>
        </header>

        <section className="mt-10">
          <h2 className="text-base font-semibold text-white">{tr("cmp.recorded.title")}</h2>
          <p className="mt-1.5 max-w-3xl text-xs leading-relaxed text-slate-500">
            {tr("cmp.recorded.note")}
          </p>
          <CompareBoard />
        </section>

        <section className="mt-10 grid grid-cols-1 gap-4 sm:grid-cols-3">
          {principles.map(({ title, description, icon: Icon }) => (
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
          <h2 className="text-base font-semibold text-white">{tr("cmp.popularSwap")}</h2>
          <div className="mt-4 grid grid-cols-1 gap-3 sm:grid-cols-2 lg:grid-cols-3">
            {SWAP_PAIRS.slice(0, 6).map((pair) => (
              <Link
                key={pair.slug}
                href={localizedHref(locale, swapPairHref(pair.slug))}
                className="group flex items-center justify-between gap-3 rounded-2xl border border-white/[0.07] bg-white/[0.025] p-4 transition hover:border-[var(--brand-accent-border)] hover:bg-white/[0.05]"
              >
                <span className="min-w-0">
                  <span className="block text-sm font-semibold text-white">
                    {pair.fromLabel} → {pair.toLabel}
                  </span>
                  <span className="mt-0.5 block truncate text-xs text-slate-500">
                    {tr("spi.pairLabel", {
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

        <section className="mt-10">
          <h2 className="text-base font-semibold text-white">{tr("cmp.popularBridge")}</h2>
          <div className="mt-4 grid grid-cols-1 gap-3 sm:grid-cols-2 lg:grid-cols-3">
            {BRIDGE_ROUTES.slice(0, 6).map((route) => (
              <Link
                key={route.slug}
                href={localizedHref(locale, bridgeRouteHref(route.slug))}
                className="group flex items-center justify-between gap-3 rounded-2xl border border-white/[0.07] bg-white/[0.025] p-4 transition hover:border-[var(--brand-accent-border)] hover:bg-white/[0.05]"
              >
                <span className="min-w-0">
                  <span className="block text-sm font-semibold text-white">
                    {route.fromChainName} → {route.toChainName}
                  </span>
                  <span className="mt-0.5 block truncate text-xs text-slate-500">
                    {tr("bri.pairLabel", { from: route.fromLabel, to: route.toLabel })}
                  </span>
                </span>
                <ArrowRightIcon className="h-4 w-4 shrink-0 text-slate-500 transition group-hover:text-[var(--brand-accent)]" />
              </Link>
            ))}
          </div>
        </section>
      </main>

      <footer className="mx-auto w-full max-w-6xl border-t border-white/[0.06] px-4 py-6 text-center text-[11px] leading-relaxed text-slate-600 sm:px-6">
        {tr("spa.footer")}
      </footer>
    </div>
  );
}
