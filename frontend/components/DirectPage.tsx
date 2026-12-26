import Link from "next/link";
import SiteHeader from "@/components/SiteHeader";
import DirectSwapWidget from "@/components/DirectSwapWidget";
import { RouteIcon, ShieldIcon, SparkIcon } from "@/components/icons";
import { DEFAULT_BRAND_NAME } from "@/lib/brand";
import { localizedHref, t, type Locale } from "@/lib/i18n";

const siteUrl = (
  process.env.NEXT_PUBLIC_SITE_URL?.trim() || "http://localhost:3000"
).replace(/\/$/, "");

export function directPageFaq(locale: Locale) {
  const tr = (key: Parameters<typeof t>[1]) => t(locale, key);
  return [
    { question: tr("dp.faq.q1"), answer: tr("dp.faq.a1") },
    { question: tr("dp.faq.q2"), answer: tr("dp.faq.a2") },
    { question: tr("dp.faq.q3"), answer: tr("dp.faq.a3") },
    { question: tr("dp.faq.q4"), answer: tr("dp.faq.a4") },
  ];
}

export function directPageJsonLd(locale: Locale) {
  const tr = (key: Parameters<typeof t>[1]) => t(locale, key);
  const url = `${siteUrl}${localizedHref(locale, "/direct")}`;
  return JSON.stringify({
    "@context": "https://schema.org",
    "@graph": [
      {
        "@type": "WebPage",
        headline: tr("dp.metaTitle"),
        description: tr("dp.metaDescription"),
        url,
      },
      {
        "@type": "FAQPage",
        mainEntity: directPageFaq(locale).map((item) => ({
          "@type": "Question",
          name: item.question,
          acceptedAnswer: { "@type": "Answer", text: item.answer },
        })),
      },
    ],
  }).replace(/</g, "\\u003c");
}

export default function DirectPage({ locale }: { locale: Locale }) {
  const tr = (key: Parameters<typeof t>[1], vars?: Record<string, string | number>) =>
    t(locale, key, vars);
  const faq = directPageFaq(locale);
  const steps = [
    { title: tr("dp.step1.title"), description: tr("dp.step1.body"), icon: RouteIcon },
    { title: tr("dp.step2.title"), description: tr("dp.step2.body"), icon: SparkIcon },
    { title: tr("dp.step3.title"), description: tr("dp.step3.body"), icon: ShieldIcon },
  ];
  const disclosures = [
    tr("dp.disclosures.custody"),
    tr("dp.disclosures.terms"),
    tr("dp.disclosures.exact"),
  ];

  return (
    <div className="min-h-screen">
      <script
        type="application/ld+json"
        dangerouslySetInnerHTML={{ __html: directPageJsonLd(locale) }}
      />
      <SiteHeader />

      <main className="mx-auto w-full max-w-6xl px-4 pb-16 pt-8 sm:px-6 sm:pt-10">
        <nav aria-label="Breadcrumb" className="text-[11px] text-slate-500">
          <Link href={localizedHref(locale, "/")} className="transition hover:text-white">
            {tr("dp.crumbHome")}
          </Link>
          <span className="mx-1.5 text-slate-700">/</span>
          <span className="text-slate-400">{tr("dp.crumbCurrent")}</span>
        </nav>

        <header className="mt-6 max-w-3xl">
          <span className="inline-flex items-center gap-2 rounded-full border border-[var(--brand-accent-border)] bg-[var(--brand-accent-soft)] px-3 py-1 text-[11px] font-medium uppercase tracking-[0.2em] text-[var(--brand-accent)]">
            <SparkIcon className="h-3.5 w-3.5" />
            {tr("dp.badge")}
          </span>
          <h1 className="mt-5 text-3xl font-semibold tracking-tight text-white sm:text-4xl">
            {tr("dp.h1")}
          </h1>
          <p className="mt-3 text-sm leading-relaxed text-slate-400 sm:text-base">
            {tr("dp.intro", { brand: DEFAULT_BRAND_NAME })}
          </p>
          <div className="mt-5 flex flex-wrap gap-2">
            <Link
              href={localizedHref(locale, "/")}
              className="rounded-xl border border-white/10 bg-white/[0.04] px-4 py-2 text-xs font-medium text-slate-300 transition hover:border-white/20 hover:text-white"
            >
              {tr("dp.nav.wallet")}
            </Link>
            <Link
              href={localizedHref(locale, "/providers")}
              className="rounded-xl border border-white/10 bg-white/[0.04] px-4 py-2 text-xs font-medium text-slate-300 transition hover:border-white/20 hover:text-white"
            >
              {tr("dp.nav.providers")}
            </Link>
            <Link
              href={localizedHref(locale, "/developers")}
              className="rounded-xl border border-white/10 bg-white/[0.04] px-4 py-2 text-xs font-medium text-slate-300 transition hover:border-white/20 hover:text-white"
            >
              {tr("dp.nav.api")}
            </Link>
          </div>
        </header>

        <div className="mt-8">
          <DirectSwapWidget />
        </div>

        <section className="mt-12 grid grid-cols-1 gap-4 sm:grid-cols-3">
          {steps.map(({ title, description, icon: Icon }) => (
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

        <section className="mt-10 rounded-2xl border border-amber-400/15 bg-amber-400/[0.04] p-5 sm:p-6">
          <h2 className="text-base font-semibold text-amber-100/90">
            {tr("dp.disclosures.title")}
          </h2>
          <ul className="mt-3 list-disc space-y-2 pl-4 text-xs leading-relaxed text-amber-200/80">
            {disclosures.map((item) => (
              <li key={item}>{item}</li>
            ))}
            <li>{tr("dp.disclosures.nonAtomic")}</li>
          </ul>
        </section>

        <section className="mt-10 rounded-2xl border border-white/[0.07] bg-white/[0.02] p-5 sm:p-6">
          <h2 className="text-base font-semibold text-white">{tr("dp.faq.title")}</h2>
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
        {tr("dp.footer")}
      </footer>
    </div>
  );
}
