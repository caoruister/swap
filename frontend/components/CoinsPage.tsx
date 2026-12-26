import Link from "next/link";
import SiteHeader from "@/components/SiteHeader";
import { ArrowRightIcon } from "@/components/icons";
import { coinSummary } from "@/lib/coinContent";
import { COIN_PAGES, coinHref } from "@/lib/coins";
import { localizedHref, t, type Locale } from "@/lib/i18n";

export default function CoinsPage({ locale }: { locale: Locale }) {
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
          <span className="text-slate-400">{tr("nav.coins")}</span>
        </nav>

        <header className="mt-6 max-w-2xl">
          <h1 className="text-2xl font-semibold tracking-tight text-white sm:text-3xl">
            {tr("ci.h1")}
          </h1>
          <p className="mt-2 text-sm leading-relaxed text-slate-400">{tr("ci.intro")}</p>
        </header>

        <section className="mt-8 grid grid-cols-1 gap-3 sm:grid-cols-2">
          {COIN_PAGES.map((coin) => (
            <Link
              key={coin.slug}
              href={localizedHref(locale, coinHref(coin.slug))}
              className="group flex items-start justify-between gap-4 rounded-2xl border border-white/[0.07] bg-white/[0.025] p-4 transition hover:border-[var(--brand-accent-border)] hover:bg-white/[0.05]"
            >
              <span className="min-w-0">
                <span className="block text-sm font-semibold text-white">
                  {coin.name} ({coin.symbol})
                </span>
                <span className="mt-0.5 block text-xs leading-relaxed text-slate-500">
                  {coinSummary(coin, locale)}
                </span>
              </span>
              <ArrowRightIcon className="mt-0.5 h-4 w-4 shrink-0 text-slate-500 transition group-hover:text-[var(--brand-accent)]" />
            </Link>
          ))}
        </section>

        <p className="mt-8 text-[11px] text-slate-600">
          {tr("ci.missing.prefix")}
          <Link
            href={localizedHref(locale, "/")}
            className="text-slate-400 underline hover:text-white"
          >
            {tr("ci.missing.widget")}
          </Link>
          {tr("ci.missing.mid")}
          <Link
            href={localizedHref(locale, "/swap")}
            className="text-slate-400 underline hover:text-white"
          >
            {tr("ci.missing.swap")}
          </Link>
          {tr("ci.missing.and")}
          <Link
            href={localizedHref(locale, "/bridge")}
            className="text-slate-400 underline hover:text-white"
          >
            {tr("ci.missing.bridge")}
          </Link>
          {tr("ci.missing.suffix")}
        </p>
      </main>
    </div>
  );
}
