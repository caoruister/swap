import Link from "next/link";
import SiteHeader from "@/components/SiteHeader";
import ProviderDirectory from "@/components/ProviderDirectory";
import { ShieldIcon, SparkIcon } from "@/components/icons";
import { DEFAULT_BRAND_NAME } from "@/lib/brand";
import { localizedHref, t, type Locale } from "@/lib/i18n";

export function providersFaq(locale: Locale) {
  const tr = (key: Parameters<typeof t>[1]) => t(locale, key);
  return [1, 2, 3, 4, 5].map((index) => ({
    question: tr(`pr.faq.q${index}` as Parameters<typeof t>[1]),
    answer: tr(`pr.faq.a${index}` as Parameters<typeof t>[1]),
  }));
}

export function providersJsonLd(locale: Locale) {
  const siteUrl = (
    process.env.NEXT_PUBLIC_SITE_URL?.trim() || "http://localhost:3000"
  ).replace(/\/$/, "");
  const tr = (key: Parameters<typeof t>[1]) => t(locale, key);
  return JSON.stringify({
    "@context": "https://schema.org",
    "@type": "FAQPage",
    mainEntity: providersFaq(locale).map((item) => ({
      "@type": "Question",
      name: item.question,
      acceptedAnswer: { "@type": "Answer", text: item.answer },
    })),
    url: `${siteUrl}${localizedHref(locale, "/providers")}`,
    name: tr("pr.metaTitle"),
  }).replace(/</g, "\\u003c");
}

export default function ProvidersPage({ locale }: { locale: Locale }) {
  const tr = (key: Parameters<typeof t>[1], vars?: Record<string, string | number>) =>
    t(locale, key, vars);
  const faq = providersFaq(locale);

  return (
    <div className="min-h-screen">
      <SiteHeader />

      <main className="mx-auto w-full max-w-6xl px-4 pb-16 pt-8 sm:px-6 sm:pt-10">
        <script
          type="application/ld+json"
          dangerouslySetInnerHTML={{ __html: providersJsonLd(locale) }}
        />
        <nav aria-label="Breadcrumb" className="text-[11px] text-slate-500">
          <Link href={localizedHref(locale, "/")} className="transition hover:text-white">
            {tr("dp.crumbHome")}
          </Link>
          <span className="mx-1.5 text-slate-700">/</span>
          <span className="text-slate-400">{tr("nav.providers")}</span>
        </nav>

        <header className="mt-6 max-w-3xl">
          <span className="inline-flex items-center gap-2 rounded-full border border-[var(--brand-accent-border)] bg-[var(--brand-accent-soft)] px-3 py-1 text-[11px] font-medium uppercase tracking-[0.2em] text-[var(--brand-accent)]">
            <ShieldIcon className="h-3.5 w-3.5" />
            {tr("pr.badge")}
          </span>
          <h1 className="mt-5 text-3xl font-semibold tracking-tight text-white sm:text-4xl">
            {tr("pr.h1")}
          </h1>
          <p className="mt-3 text-sm leading-relaxed text-slate-400 sm:text-base">
            {tr("pr.intro", { brand: DEFAULT_BRAND_NAME })}
          </p>
        </header>

        <ProviderDirectory />

        <section className="mt-12 grid grid-cols-1 gap-4 lg:grid-cols-3">
          <article className="rounded-2xl border border-white/[0.07] bg-white/[0.025] p-5">
            <div className="flex h-9 w-9 items-center justify-center rounded-xl border border-[var(--brand-accent-border)] bg-[var(--brand-accent-soft)] text-[var(--brand-accent)]">
              <SparkIcon className="h-4 w-4" />
            </div>
            <h2 className="mt-3 text-sm font-semibold text-white">{tr("pr.evidence.title")}</h2>
            <p className="mt-2 text-xs leading-relaxed text-slate-500">{tr("pr.evidence.body")}</p>
          </article>
          <article className="rounded-2xl border border-white/[0.07] bg-white/[0.025] p-5">
            <h2 className="text-sm font-semibold text-white">{tr("pr.dims.title")}</h2>
            <ul className="mt-3 space-y-2 text-xs leading-relaxed text-slate-500">
              <li>{tr("pr.dims.i1")}</li>
              <li>{tr("pr.dims.i2")}</li>
              <li>{tr("pr.dims.i3")}</li>
              <li>{tr("pr.dims.i4")}</li>
              <li>{tr("pr.dims.i5")}</li>
              <li>{tr("pr.dims.i6")}</li>
            </ul>
          </article>
          <article className="rounded-2xl border border-white/[0.07] bg-white/[0.025] p-5">
            <h2 className="text-sm font-semibold text-white">{tr("pr.compare.title")}</h2>
            <p className="mt-2 text-xs leading-relaxed text-slate-500">
              {tr("pr.compare.p1")}
              <Link
                href={localizedHref(locale, "/")}
                className="text-slate-300 underline hover:text-white"
              >
                {tr("pr.compare.link1")}
              </Link>
              {tr("pr.compare.p2")}
              <Link
                href={localizedHref(locale, "/swap")}
                className="text-slate-300 underline hover:text-white"
              >
                {tr("pr.compare.link2")}
              </Link>
              {tr("pr.compare.p3")}
              <Link
                href={localizedHref(locale, "/bridge")}
                className="text-slate-300 underline hover:text-white"
              >
                {tr("pr.compare.link3")}
              </Link>
              {tr("pr.compare.p4")}
              <Link
                href={localizedHref(locale, "/rates")}
                className="text-slate-300 underline hover:text-white"
              >
                {tr("pr.compare.link4")}
              </Link>
              {tr("pr.compare.p5")}
            </p>
          </article>
        </section>

        <section className="mt-10 rounded-2xl border border-white/[0.07] bg-white/[0.02] p-5 sm:p-6">
          <h2 className="text-base font-semibold text-white">{tr("pr.faq.title")}</h2>
          <dl className="mt-4 grid grid-cols-1 gap-4 sm:grid-cols-2">
            {faq.map((item) => (
              <div key={item.question}>
                <dt className="text-sm font-medium text-slate-200">{item.question}</dt>
                <dd className="mt-1 text-xs leading-relaxed text-slate-500">{item.answer}</dd>
              </div>
            ))}
          </dl>
        </section>
      </main>

      <footer className="mx-auto w-full max-w-6xl border-t border-white/[0.06] px-4 py-6 text-center text-[11px] leading-relaxed text-slate-600 sm:px-6">
        {tr("pr.footer")}
      </footer>
    </div>
  );
}
