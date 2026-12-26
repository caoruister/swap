import Link from "next/link";
import BenchmarkWorkspace from "@/components/BenchmarkWorkspace";
import SiteHeader from "@/components/SiteHeader";
import { ArrowRightIcon, SearchIcon, ShieldIcon, SparkIcon } from "@/components/icons";
import { P0_BENCHMARK_ROUTES } from "@/lib/benchmarkRoutes";
import { DEFAULT_BRAND_NAME } from "@/lib/brand";
import { localizedHref, t, type Locale } from "@/lib/i18n";
import { swapPairHref } from "@/lib/swapPairs";

const siteUrl = (
  process.env.NEXT_PUBLIC_SITE_URL?.trim() || "http://localhost:3000"
).replace(/\/$/, "");

export function benchmarkFaq(locale: Locale) {
  const tr = (key: Parameters<typeof t>[1]) => t(locale, key);
  return [
    { question: tr("bm.faq.q1"), answer: tr("bm.faq.a1") },
    { question: tr("bm.faq.q2"), answer: tr("bm.faq.a2") },
    { question: tr("bm.faq.q3"), answer: tr("bm.faq.a3") },
    { question: tr("bm.faq.q4"), answer: tr("bm.faq.a4") },
    { question: tr("bm.faq.q5"), answer: tr("bm.faq.a5") },
    { question: tr("bm.faq.q6"), answer: tr("bm.faq.a6") },
    { question: tr("bm.faq.q7"), answer: tr("bm.faq.a7") },
  ];
}

export function benchmarkJsonLd(locale: Locale) {
  const tr = (key: Parameters<typeof t>[1]) => t(locale, key);
  const canonical = `${siteUrl}${localizedHref(locale, "/benchmark")}`;
  return JSON.stringify({
    "@context": "https://schema.org",
    "@graph": [
      {
        "@type": "BreadcrumbList",
        itemListElement: [
          { "@type": "ListItem", position: 1, name: DEFAULT_BRAND_NAME, item: `${siteUrl}/` },
          { "@type": "ListItem", position: 2, name: tr("bm.crumb"), item: canonical },
        ],
      },
      {
        "@type": "FAQPage",
        mainEntity: benchmarkFaq(locale).map((item) => ({
          "@type": "Question",
          name: item.question,
          acceptedAnswer: { "@type": "Answer", text: item.answer },
        })),
      },
    ],
  }).replace(/</g, "\\u003c");
}

export default function BenchmarkPage({ locale }: { locale: Locale }) {
  const tr = (key: Parameters<typeof t>[1], vars?: Record<string, string | number>) =>
    t(locale, key, vars);
  const faq = benchmarkFaq(locale);

  return (
    <div className="min-h-screen">
      <SiteHeader />
      <main className="mx-auto w-full max-w-6xl px-4 pb-16 pt-8 sm:px-6 sm:pt-10">
        <script
          type="application/ld+json"
          dangerouslySetInnerHTML={{ __html: benchmarkJsonLd(locale) }}
        />

        <nav aria-label="Breadcrumb" className="text-[11px] text-slate-500">
          <Link href={localizedHref(locale, "/")} className="transition hover:text-white">
            {tr("dp.crumbHome")}
          </Link>
          <span className="mx-1.5 text-slate-700">/</span>
          <span className="text-slate-400">{tr("bm.crumb")}</span>
        </nav>

        <header className="mt-6 max-w-3xl">
          <span className="inline-flex items-center gap-2 rounded-full border border-[var(--brand-accent-border)] bg-[var(--brand-accent-soft)] px-3 py-1 text-[11px] font-medium uppercase tracking-[0.2em] text-[var(--brand-accent)]">
            <SearchIcon className="h-3.5 w-3.5" />
            {tr("bm.badge")}
          </span>
          <h1 className="mt-5 text-balance text-3xl font-semibold tracking-tight text-white sm:text-4xl">
            {tr("bm.h1")}
          </h1>
          <p className="mt-3 text-sm leading-relaxed text-slate-400 sm:text-base">
            {tr("bm.intro")}
          </p>
        </header>

        <BenchmarkWorkspace />

        <section className="mt-10 grid grid-cols-1 gap-4 lg:grid-cols-3">
          <article className="rounded-2xl border border-white/[0.07] bg-white/[0.025] p-5">
            <div className="flex h-9 w-9 items-center justify-center rounded-xl border border-[var(--brand-accent-border)] bg-[var(--brand-accent-soft)] text-[var(--brand-accent)]">
              <SparkIcon className="h-4 w-4" />
            </div>
            <h2 className="mt-3 text-sm font-semibold text-white">{tr("bm.card1.title")}</h2>
            <p className="mt-2 text-xs leading-relaxed text-slate-500">{tr("bm.card1.body")}</p>
          </article>
          <article className="rounded-2xl border border-white/[0.07] bg-white/[0.025] p-5">
            <h2 className="text-sm font-semibold text-white">{tr("bm.card2.title")}</h2>
            <p className="mt-2 text-xs leading-relaxed text-slate-500">{tr("bm.card2.body")}</p>
          </article>
          <article className="rounded-2xl border border-white/[0.07] bg-white/[0.025] p-5">
            <div className="flex h-9 w-9 items-center justify-center rounded-xl border border-[var(--brand-accent-border)] bg-[var(--brand-accent-soft)] text-[var(--brand-accent)]">
              <ShieldIcon className="h-4 w-4" />
            </div>
            <h2 className="mt-3 text-sm font-semibold text-white">{tr("bm.card3.title")}</h2>
            <p className="mt-2 text-xs leading-relaxed text-slate-500">{tr("bm.card3.body")}</p>
          </article>
        </section>

        <section className="mt-10 grid grid-cols-1 gap-4 lg:grid-cols-2">
          <article className="rounded-2xl border border-white/[0.07] bg-white/[0.025] p-5 sm:p-6">
            <h2 className="text-base font-semibold text-white">{tr("bm.capture.title")}</h2>
            <p className="mt-2 text-xs leading-relaxed text-slate-500">{tr("bm.capture.body")}</p>
            <pre className="mt-3 overflow-x-auto rounded-xl border border-white/[0.07] bg-black/30 p-3 font-mono text-[11px] leading-relaxed text-slate-300">
{`# 1. write a capture worksheet (routes x amounts x wallets)
WORKSHEET_FILE=wallet-benchmark.tsv ./scripts/wallet-benchmark.sh

# 2. fill wallet_amount_out from your wallet, then submit every row
BASE_URL=https://swapmesh.best/api \\
  BATCH_FILE=wallet-benchmark.tsv \\
  ADMIN_TOKEN=... SUBMIT=1 \\
  ./scripts/wallet-benchmark.sh

# progress toward the 100-sample goal
BASE_URL=https://swapmesh.best/api SUMMARY=1 \\
  ./scripts/wallet-benchmark.sh`}
            </pre>
            <div className="mt-3 flex flex-wrap gap-3 text-xs">
              <Link
                href="/admin"
                className="inline-flex items-center gap-1 font-medium text-slate-300 underline decoration-white/20 underline-offset-2 hover:text-white"
              >
                {tr("bm.capture.admin")}
                <ArrowRightIcon className="h-3.5 w-3.5" />
              </Link>
              <Link
                href={localizedHref(locale, "/developers")}
                className="text-slate-300 underline decoration-white/20 underline-offset-2 hover:text-white"
              >
                {tr("bm.capture.apiDocs")}
              </Link>
            </div>
          </article>

          <article className="rounded-2xl border border-white/[0.07] bg-white/[0.025] p-5 sm:p-6">
            <h2 className="text-base font-semibold text-white">{tr("bm.matrix.title")}</h2>
            <p className="mt-2 text-xs leading-relaxed text-slate-500">{tr("bm.matrix.body")}</p>
            <div className="mt-3 grid grid-cols-1 gap-2 sm:grid-cols-2">
              {P0_BENCHMARK_ROUTES.map((route) => (
                <Link
                  key={route.id}
                  href={localizedHref(locale, swapPairHref(route.swapSlug))}
                  className="group flex items-center justify-between gap-2 rounded-xl border border-white/[0.06] bg-white/[0.02] px-3 py-2 text-xs text-slate-300 transition hover:border-[var(--brand-accent-border)] hover:text-white"
                >
                  {route.label}
                  <ArrowRightIcon className="h-3.5 w-3.5 shrink-0 text-slate-600 transition group-hover:text-[var(--brand-accent)]" />
                </Link>
              ))}
            </div>
            <p className="mt-3 text-[11px] leading-relaxed text-slate-600">{tr("bm.matrix.note")}</p>
          </article>
        </section>

        <section className="mt-10 rounded-2xl border border-white/[0.07] bg-white/[0.02] p-5 sm:p-6">
          <h2 className="text-base font-semibold text-white">{tr("bm.faq.title")}</h2>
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
        {tr("bm.footer")}
      </footer>
    </div>
  );
}
