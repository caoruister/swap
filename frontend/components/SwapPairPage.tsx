import Link from "next/link";
import SiteHeader from "@/components/SiteHeader";
import SwapWidget from "@/components/SwapWidget";
import PairRouteEvidence from "@/components/PairRouteEvidence";
import { ArrowRightIcon, ShieldIcon, SparkIcon } from "@/components/icons";
import { benchmarkPrefillHref, benchmarkRouteForSwapSlug } from "@/lib/benchmarkRoutes";
import { DEFAULT_BRAND_NAME } from "@/lib/brand";
import { directTransferFirst } from "@/lib/directSwap";
import { localizedHref, t, type Locale } from "@/lib/i18n";
import {
  swapPairFaq,
  swapPairNetworkNotes,
  swapPairRouteNotes,
  swapPairSummary,
  swapPairTitle,
} from "@/lib/swapPairContent";
import { directSwapPairHref, getSwapPair, swapPairHref, type SwapPair } from "@/lib/swapPairs";

const siteUrl = (
  process.env.NEXT_PUBLIC_SITE_URL?.trim() || "http://localhost:3000"
).replace(/\/$/, "");

export function swapPairJsonLd(pair: SwapPair, locale: Locale) {
  const tr = (key: Parameters<typeof t>[1], vars?: Record<string, string | number>) =>
    t(locale, key, vars);
  const canonical = `${siteUrl}${localizedHref(locale, swapPairHref(pair.slug))}`;
  const faq = swapPairFaq(pair, locale);
  return JSON.stringify({
    "@context": "https://schema.org",
    "@graph": [
      {
        "@type": "BreadcrumbList",
        itemListElement: [
          { "@type": "ListItem", position: 1, name: DEFAULT_BRAND_NAME, item: `${siteUrl}/` },
          {
            "@type": "ListItem",
            position: 2,
            name: tr("spa.crumbSwap"),
            item: `${siteUrl}${localizedHref(locale, "/swap")}`,
          },
          {
            "@type": "ListItem",
            position: 3,
            name: swapPairTitle(pair, locale),
            item: canonical,
          },
        ],
      },
      {
        "@type": "FAQPage",
        mainEntity: faq.map((item) => ({
          "@type": "Question",
          name: item.question,
          acceptedAnswer: { "@type": "Answer", text: item.answer },
        })),
      },
    ],
  }).replace(/</g, "\\u003c");
}

function PairCard({ pair, locale }: { pair: SwapPair; locale: Locale }) {
  const tr = (key: Parameters<typeof t>[1], vars?: Record<string, string | number>) =>
    t(locale, key, vars);
  return (
    <Link
      href={localizedHref(locale, swapPairHref(pair.slug))}
      className="group flex items-center justify-between gap-3 rounded-2xl border border-white/[0.07] bg-white/[0.025] p-4 transition hover:border-[var(--brand-accent-border)] hover:bg-white/[0.05]"
    >
      <span className="min-w-0">
        <span className="block text-sm font-semibold text-white">
          {pair.fromLabel} → {pair.toLabel}
        </span>
        <span className="mt-0.5 block truncate text-xs text-slate-500">
          {tr("spi.pairLabel", { from: pair.fromChainName, to: pair.toChainName })}
        </span>
      </span>
      <ArrowRightIcon className="h-4 w-4 shrink-0 text-slate-500 transition group-hover:text-[var(--brand-accent)]" />
    </Link>
  );
}

export default function SwapPairPage({
  pair,
  locale,
}: {
  pair: SwapPair;
  locale: Locale;
}) {
  const tr = (key: Parameters<typeof t>[1], vars?: Record<string, string | number>) =>
    t(locale, key, vars);
  const benchmarkRoute = benchmarkRouteForSwapSlug(pair.slug);
  const benchmarkHref = benchmarkRoute ? benchmarkPrefillHref(benchmarkRoute) : undefined;
  const related = pair.related
    .map((relatedSlug) => getSwapPair(relatedSlug))
    .filter((item): item is SwapPair => Boolean(item));
  const faq = swapPairFaq(pair, locale);
  const networkNotes = swapPairNetworkNotes(pair, locale);
  const routeNotes = swapPairRouteNotes(pair, locale);
  const labels = { from: pair.fromLabel, to: pair.toLabel };

  return (
    <div className="min-h-screen">
      <SiteHeader />

      <main className="mx-auto w-full max-w-6xl px-4 pb-16 pt-8 sm:px-6 sm:pt-10">
        <nav aria-label="Breadcrumb" className="text-[11px] text-slate-500">
          <Link href={localizedHref(locale, "/")} className="transition hover:text-white">
            {tr("dp.crumbHome")}
          </Link>
          <span className="mx-1.5 text-slate-700">/</span>
          <Link href={localizedHref(locale, "/swap")} className="transition hover:text-white">
            {tr("spa.crumbSwap")}
          </Link>
          <span className="mx-1.5 text-slate-700">/</span>
          <span className="text-slate-400">
            {tr("spi.pairLabel", labels)}
          </span>
        </nav>

        <header className="mx-auto mt-6 max-w-3xl text-center">
          <div className="flex flex-wrap items-center justify-center gap-2">
            <span className="inline-flex items-center gap-2 rounded-full border border-[var(--brand-accent-border)] bg-[var(--brand-accent-soft)] px-3 py-1 text-[11px] font-medium uppercase tracking-[0.2em] text-[var(--brand-accent)]">
              <SparkIcon className="h-3.5 w-3.5" />
              {tr("spa.badge")}
            </span>
            {directTransferFirst(pair.fromChain, pair.toChain) ? (
              <span className="inline-flex items-center rounded-full border border-emerald-400/25 bg-emerald-400/10 px-3 py-1 text-[11px] font-medium uppercase tracking-[0.2em] text-emerald-300">
                {tr("spa.directBadge")}
              </span>
            ) : null}
          </div>
          <h1 className="mt-5 text-balance text-3xl font-semibold tracking-tight text-white sm:text-4xl lg:text-5xl">
            {tr("spa.h1", labels)}
          </h1>
          <p className="mt-4 text-balance text-sm leading-relaxed text-slate-400 sm:text-base">
            {swapPairSummary(pair, locale)}
          </p>
        </header>

        <div className="mt-8">
          <SwapWidget
            initialFromChain={pair.fromChain}
            initialToChain={pair.toChain}
            initialFromToken={pair.fromToken}
            initialToToken={pair.toToken}
            initialAmount={pair.defaultAmount}
            advancedToolsCollapsed
            title={`${pair.fromLabel} → ${pair.toLabel}`}
          />
        </div>

        <section className="mt-6 flex flex-wrap items-center justify-between gap-4 rounded-2xl border border-white/[0.07] bg-white/[0.02] p-5">
          <div className="min-w-0">
            <h2 className="text-sm font-semibold text-white">
              {tr("spa.directSection.title", labels)}
            </h2>
            <p className="mt-1 max-w-2xl text-xs leading-relaxed text-slate-500">
              {tr("spa.directSection.body")}
            </p>
          </div>
          <div className="flex flex-wrap items-center gap-2">
            <Link
              href={localizedHref(locale, directSwapPairHref(pair))}
              className="inline-flex shrink-0 items-center gap-1 rounded-xl border border-white/10 bg-white/[0.04] px-3 py-2 text-xs font-medium text-slate-300 transition hover:border-[var(--brand-accent-border)] hover:text-white"
            >
              {tr("spa.directSection.cta")}
              <ArrowRightIcon className="h-3.5 w-3.5" />
            </Link>
            {benchmarkHref ? (
              <Link
                href={localizedHref(locale, benchmarkHref)}
                className="rounded-xl border border-white/10 bg-white/[0.04] px-3 py-2 text-xs font-medium text-slate-300 transition hover:border-[var(--brand-accent-border)] hover:text-white"
              >
                {tr("spa.directSection.benchmark")}
              </Link>
            ) : null}
          </div>
        </section>

        <PairRouteEvidence
          fromChainName={pair.fromChainName}
          toChainName={pair.toChainName}
          fromToken={pair.fromToken}
          toToken={pair.toToken}
          benchmarkHref={benchmarkHref}
        />

        <section className="mt-12 grid grid-cols-1 gap-4 lg:grid-cols-3">
          <article className="rounded-2xl border border-white/[0.07] bg-white/[0.025] p-5">
            <div className="flex h-9 w-9 items-center justify-center rounded-xl border border-[var(--brand-accent-border)] bg-[var(--brand-accent-soft)] text-[var(--brand-accent)]">
              <ShieldIcon className="h-4 w-4" />
            </div>
            <h2 className="mt-3 text-sm font-semibold text-white">
              {tr("spa.networkNotes.title", labels)}
            </h2>
            <ul className="mt-2 space-y-2 text-xs leading-relaxed text-slate-500">
              {networkNotes.map((note) => (
                <li key={note}>{note}</li>
              ))}
            </ul>
          </article>

          <article className="rounded-2xl border border-white/[0.07] bg-white/[0.025] p-5">
            <div className="flex h-9 w-9 items-center justify-center rounded-xl border border-[var(--brand-accent-border)] bg-[var(--brand-accent-soft)] text-[var(--brand-accent)]">
              <SparkIcon className="h-4 w-4" />
            </div>
            <h2 className="mt-3 text-sm font-semibold text-white">
              {tr("spa.routeNotes.title", labels)}
            </h2>
            <ul className="mt-2 space-y-2 text-xs leading-relaxed text-slate-500">
              {routeNotes.map((note) => (
                <li key={note}>{note}</li>
              ))}
            </ul>
          </article>

          <article className="rounded-2xl border border-white/[0.07] bg-white/[0.025] p-5">
            <h2 className="text-sm font-semibold text-white">{tr("spa.checklist.title")}</h2>
            <ul className="mt-3 space-y-2 text-xs leading-relaxed text-slate-500">
              <li>{tr("spa.checklist.i1")}</li>
              <li>{tr("spa.checklist.i2")}</li>
              <li>{tr("spa.checklist.i3")}</li>
              <li>{tr("spa.checklist.i4")}</li>
            </ul>
          </article>
        </section>

        <section className="mt-10 rounded-2xl border border-white/[0.07] bg-white/[0.02] p-5 sm:p-6">
          <h2 className="text-base font-semibold text-white">{tr("spa.faq.title", labels)}</h2>
          <dl className="mt-4 grid grid-cols-1 gap-4 sm:grid-cols-2">
            {faq.map((item) => (
              <div key={item.question}>
                <dt className="text-sm font-medium text-slate-200">{item.question}</dt>
                <dd className="mt-1 text-xs leading-relaxed text-slate-500">{item.answer}</dd>
              </div>
            ))}
          </dl>
        </section>

        {related.length > 0 ? (
          <section className="mt-10">
            <h2 className="text-base font-semibold text-white">{tr("spa.related.title")}</h2>
            <div className="mt-4 grid grid-cols-1 gap-3 sm:grid-cols-3">
              {related.map((item) => (
                <PairCard key={item.slug} pair={item} locale={locale} />
              ))}
            </div>
          </section>
        ) : null}
      </main>

      <footer className="mx-auto w-full max-w-6xl border-t border-white/[0.06] px-4 py-6 text-center text-[11px] leading-relaxed text-slate-600 sm:px-6">
        {tr("spa.footer")}
      </footer>

      <script
        type="application/ld+json"
        dangerouslySetInnerHTML={{ __html: swapPairJsonLd(pair, locale) }}
      />
    </div>
  );
}
