import Link from "next/link";
import SiteHeader from "@/components/SiteHeader";
import RatesBoard from "@/components/RatesBoard";
import { SparkIcon } from "@/components/icons";
import { DEFAULT_BRAND_NAME } from "@/lib/brand";
import { localizedHref, t, type Locale } from "@/lib/i18n";

export default function RatesPage({ locale }: { locale: Locale }) {
  const tr = (key: Parameters<typeof t>[1], vars?: Record<string, string | number>) =>
    t(locale, key, vars);
  return (
    <div className="min-h-screen">
      <SiteHeader />

      <main className="mx-auto w-full max-w-6xl px-4 pb-16 pt-8 sm:px-6 sm:pt-10">
        <nav aria-label="Breadcrumb" className="text-[11px] text-slate-500">
          <Link href={localizedHref(locale, "/")} className="transition hover:text-white">
            {tr("dp.crumbHome")}
          </Link>
          <span className="mx-1.5 text-slate-700">/</span>
          <span className="text-slate-400">{tr("rt.crumb")}</span>
        </nav>

        <header className="mt-6 max-w-3xl">
          <span className="inline-flex items-center gap-2 rounded-full border border-[var(--brand-accent-border)] bg-[var(--brand-accent-soft)] px-3 py-1 text-[11px] font-medium uppercase tracking-[0.2em] text-[var(--brand-accent)]">
            <SparkIcon className="h-3.5 w-3.5" />
            {tr("rt.badge")}
          </span>
          <h1 className="mt-5 text-3xl font-semibold tracking-tight text-white sm:text-4xl">
            {tr("rt.h1")}
          </h1>
          <p className="mt-3 text-sm leading-relaxed text-slate-400 sm:text-base">
            {tr("rt.intro", { brand: DEFAULT_BRAND_NAME })}
          </p>
        </header>

        <RatesBoard />

        <section className="mt-10 rounded-2xl border border-white/[0.07] bg-white/[0.02] p-5 sm:p-6">
          <h2 className="text-base font-semibold text-white">{tr("rt.how.title")}</h2>
          <div className="mt-4 grid grid-cols-1 gap-4 text-xs leading-relaxed text-slate-500 sm:grid-cols-3">
            <p>{tr("rt.how.p1")}</p>
            <p>{tr("rt.how.p2")}</p>
            <p>
              {tr("rt.how.p3.prefix")}
              <Link
                href={localizedHref(locale, "/swap")}
                className="text-slate-300 underline hover:text-white"
              >
                {tr("rt.how.p3.swap")}
              </Link>
              {tr("rt.how.p3.mid")}
              <Link
                href={localizedHref(locale, "/")}
                className="text-slate-300 underline hover:text-white"
              >
                {tr("rt.how.p3.widget")}
              </Link>
              {tr("rt.how.p3.suffix")}
            </p>
          </div>
        </section>
      </main>

      <footer className="mx-auto w-full max-w-6xl border-t border-white/[0.06] px-4 py-6 text-center text-[11px] leading-relaxed text-slate-600 sm:px-6">
        {tr("rt.footer")}
      </footer>
    </div>
  );
}
