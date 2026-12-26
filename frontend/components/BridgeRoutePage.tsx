import Link from "next/link";
import SiteHeader from "@/components/SiteHeader";
import SwapWidget from "@/components/SwapWidget";
import { ArrowRightIcon, RouteIcon, ShieldIcon } from "@/components/icons";
import { DEFAULT_BRAND_NAME } from "@/lib/brand";
import {
  bridgeRouteFaq,
  bridgeRouteNotes,
  bridgeRouteSummary,
  bridgeRouteTitle,
} from "@/lib/bridgeRouteContent";
import { bridgeRouteHref, type BridgeRoute } from "@/lib/bridgeRoutes";
import { directTransferFirst } from "@/lib/directSwap";
import { localizedHref, t, type Locale } from "@/lib/i18n";
import { getSwapPair, swapPairHref, type SwapPair } from "@/lib/swapPairs";

const siteUrl = (
  process.env.NEXT_PUBLIC_SITE_URL?.trim() || "http://localhost:3000"
).replace(/\/$/, "");

export function bridgeRouteJsonLd(route: BridgeRoute, locale: Locale) {
  const tr = (key: Parameters<typeof t>[1], vars?: Record<string, string | number>) =>
    t(locale, key, vars);
  const canonical = `${siteUrl}${localizedHref(locale, bridgeRouteHref(route.slug))}`;
  const faq = bridgeRouteFaq(route, locale);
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
            name: tr("br.crumbBridge"),
            item: `${siteUrl}${localizedHref(locale, "/bridge")}`,
          },
          {
            "@type": "ListItem",
            position: 3,
            name: bridgeRouteTitle(route, locale),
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

function SwapLinkCard({ pair, locale }: { pair: SwapPair; locale: Locale }) {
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

export default function BridgeRoutePage({
  route,
  locale,
}: {
  route: BridgeRoute;
  locale: Locale;
}) {
  const tr = (key: Parameters<typeof t>[1], vars?: Record<string, string | number>) =>
    t(locale, key, vars);
  const relatedPairs = route.relatedSwap
    .map((swapSlug) => getSwapPair(swapSlug))
    .filter((pair): pair is SwapPair => Boolean(pair));
  const faq = bridgeRouteFaq(route, locale);
  const labels = { from: route.fromChainName, to: route.toChainName };

  return (
    <div className="min-h-screen">
      <SiteHeader />

      <main className="mx-auto w-full max-w-6xl px-4 pb-16 pt-8 sm:px-6 sm:pt-10">
        <nav aria-label="Breadcrumb" className="text-[11px] text-slate-500">
          <Link href={localizedHref(locale, "/")} className="transition hover:text-white">
            {tr("dp.crumbHome")}
          </Link>
          <span className="mx-1.5 text-slate-700">/</span>
          <Link href={localizedHref(locale, "/bridge")} className="transition hover:text-white">
            {tr("br.crumbBridge")}
          </Link>
          <span className="mx-1.5 text-slate-700">/</span>
          <span className="text-slate-400">{tr("spi.pairLabel", labels)}</span>
        </nav>

        <header className="mx-auto mt-6 max-w-3xl text-center">
          <div className="flex flex-wrap items-center justify-center gap-2">
            <span className="inline-flex items-center gap-2 rounded-full border border-[var(--brand-accent-border)] bg-[var(--brand-accent-soft)] px-3 py-1 text-[11px] font-medium uppercase tracking-[0.2em] text-[var(--brand-accent)]">
              <RouteIcon className="h-3.5 w-3.5" />
              {tr("br.badge")}
            </span>
            {directTransferFirst(route.fromChain, route.toChain) ? (
              <span className="inline-flex items-center rounded-full border border-emerald-400/25 bg-emerald-400/10 px-3 py-1 text-[11px] font-medium uppercase tracking-[0.2em] text-emerald-300">
                {tr("spa.directBadge")}
              </span>
            ) : null}
          </div>
          <h1 className="mt-5 text-balance text-3xl font-semibold tracking-tight text-white sm:text-4xl lg:text-5xl">
            {tr("br.h1", labels)}
          </h1>
          <p className="mt-4 text-balance text-sm leading-relaxed text-slate-400 sm:text-base">
            {bridgeRouteSummary(route, locale)}
          </p>
        </header>

        <div className="mt-8">
          <SwapWidget
            initialFromChain={route.fromChain}
            initialToChain={route.toChain}
            initialFromToken={route.fromToken}
            initialToToken={route.toToken}
            initialAmount={route.defaultAmount}
            advancedToolsCollapsed
            title={`${route.fromChainName} → ${route.toChainName}`}
          />
        </div>

        <section className="mt-12 grid grid-cols-1 gap-4 lg:grid-cols-3">
          <article className="rounded-2xl border border-white/[0.07] bg-white/[0.025] p-5">
            <div className="flex h-9 w-9 items-center justify-center rounded-xl border border-[var(--brand-accent-border)] bg-[var(--brand-accent-soft)] text-[var(--brand-accent)]">
              <RouteIcon className="h-4 w-4" />
            </div>
            <h2 className="mt-3 text-sm font-semibold text-white">{tr("br.notesTitle")}</h2>
            <ul className="mt-2 space-y-2 text-xs leading-relaxed text-slate-500">
              {bridgeRouteNotes(route, locale).map((note) => (
                <li key={note}>{note}</li>
              ))}
            </ul>
          </article>

          <article className="rounded-2xl border border-white/[0.07] bg-white/[0.025] p-5">
            <div className="flex h-9 w-9 items-center justify-center rounded-xl border border-[var(--brand-accent-border)] bg-[var(--brand-accent-soft)] text-[var(--brand-accent)]">
              <ShieldIcon className="h-4 w-4" />
            </div>
            <h2 className="mt-3 text-sm font-semibold text-white">{tr("br.beforeTitle")}</h2>
            <ul className="mt-2 space-y-2 text-xs leading-relaxed text-slate-500">
              <li>{tr("spa.checklist.i1")}</li>
              <li>{tr("br.before.i2")}</li>
              <li>{tr("spa.checklist.i3")}</li>
              <li>{tr("spa.checklist.i4")}</li>
            </ul>
          </article>

          <article className="rounded-2xl border border-white/[0.07] bg-white/[0.025] p-5">
            <h2 className="text-sm font-semibold text-white">{tr("br.howTitle")}</h2>
            <ul className="mt-3 space-y-2 text-xs leading-relaxed text-slate-500">
              <li>{tr("br.how.i1")}</li>
              <li>{tr("br.how.i2")}</li>
              <li>{tr("br.how.i3")}</li>
              <li>{tr("br.how.i4")}</li>
            </ul>
          </article>
        </section>

        <section className="mt-10 rounded-2xl border border-white/[0.07] bg-white/[0.02] p-5 sm:p-6">
          <h2 className="text-base font-semibold text-white">{tr("br.faq.title", labels)}</h2>
          <dl className="mt-4 grid grid-cols-1 gap-4 sm:grid-cols-2">
            {faq.map((item) => (
              <div key={item.question}>
                <dt className="text-sm font-medium text-slate-200">{item.question}</dt>
                <dd className="mt-1 text-xs leading-relaxed text-slate-500">{item.answer}</dd>
              </div>
            ))}
          </dl>
        </section>

        {relatedPairs.length > 0 ? (
          <section className="mt-10">
            <h2 className="text-base font-semibold text-white">{tr("br.related.title")}</h2>
            <div className="mt-4 grid grid-cols-1 gap-3 sm:grid-cols-3">
              {relatedPairs.map((pair) => (
                <SwapLinkCard key={pair.slug} pair={pair} locale={locale} />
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
        dangerouslySetInnerHTML={{ __html: bridgeRouteJsonLd(route, locale) }}
      />
    </div>
  );
}
