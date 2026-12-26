import Link from "next/link";
import SiteHeader from "@/components/SiteHeader";
import CoinLinks from "@/components/CoinLinks";
import { ArrowRightIcon } from "@/components/icons";
import { BRIDGE_ROUTES, bridgeRouteHref } from "@/lib/bridgeRoutes";
import { localizedHref, t, type Locale } from "@/lib/i18n";

export default function BridgeRoutesPage({ locale }: { locale: Locale }) {
  const tr = (key: Parameters<typeof t>[1], vars?: Record<string, string | number>) =>
    t(locale, key, vars);
  return (
    <div className="min-h-screen">
      <SiteHeader />

      <main className="mx-auto w-full max-w-5xl px-4 pb-16 pt-8 sm:px-6 sm:pt-10">
        <nav aria-label="Breadcrumb" className="text-[11px] text-slate-500">
          <Link href={localizedHref(locale, "/")} className="transition hover:text-white">
            {tr("dp.crumbHome")}
          </Link>
          <span className="mx-1.5 text-slate-700">/</span>
          <span className="text-slate-400">{tr("bri.crumb")}</span>
        </nav>

        <header className="mt-6 max-w-2xl">
          <h1 className="text-2xl font-semibold tracking-tight text-white sm:text-3xl">
            {tr("bri.h1")}
          </h1>
          <p className="mt-2 text-sm leading-relaxed text-slate-400">{tr("bri.intro")}</p>
        </header>

        <section className="mt-8 grid grid-cols-1 gap-3 sm:grid-cols-2">
          {BRIDGE_ROUTES.map((route) => (
            <Link
              key={route.slug}
              href={localizedHref(locale, bridgeRouteHref(route.slug))}
              className="group flex items-center justify-between gap-4 rounded-2xl border border-white/[0.07] bg-white/[0.025] p-4 transition hover:border-[var(--brand-accent-border)] hover:bg-white/[0.05]"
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
        </section>

        <CoinLinks className="mt-8" />

        <p className="mt-6 text-[11px] text-slate-600">
          {tr("bri.missing.prefix")}
          <Link
            href={localizedHref(locale, "/swap")}
            className="text-slate-400 underline hover:text-white"
          >
            {tr("bri.missing.swap")}
          </Link>
          {tr("bri.missing.mid")}
          <Link
            href={localizedHref(locale, "/")}
            className="text-slate-400 underline hover:text-white"
          >
            {tr("bri.missing.widget")}
          </Link>
          {tr("bri.missing.suffix")}
        </p>
      </main>
    </div>
  );
}
