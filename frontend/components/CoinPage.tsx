import Link from "next/link";
import SiteHeader from "@/components/SiteHeader";
import { ArrowRightIcon, RouteIcon, ShieldIcon, SparkIcon } from "@/components/icons";
import {
  coinChains,
  coinFaq,
  coinHighlights,
  coinIntro,
  coinTitle,
} from "@/lib/coinContent";
import {
  coinBridgeRoutes,
  coinHref,
  coinSwapRoutes,
  getCoinPage,
  type CoinPage as CoinPageData,
  type CoinRouteLink,
} from "@/lib/coins";
import { DEFAULT_BRAND_NAME } from "@/lib/brand";
import { localizedHref, t, type Locale } from "@/lib/i18n";

const siteUrl = (
  process.env.NEXT_PUBLIC_SITE_URL?.trim() || "http://localhost:3000"
).replace(/\/$/, "");

export function coinPageJsonLd(coin: CoinPageData, locale: Locale) {
  const tr = (key: Parameters<typeof t>[1], vars?: Record<string, string | number>) =>
    t(locale, key, vars);
  const canonical = `${siteUrl}${localizedHref(locale, coinHref(coin.slug))}`;
  const routeUrls = [
    ...coinSwapRoutes(coin.symbol, locale),
    ...coinBridgeRoutes(coin.symbol, locale),
  ].map((route) => `${siteUrl}${localizedHref(locale, route.href)}`);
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
            name: tr("nav.coins"),
            item: `${siteUrl}${localizedHref(locale, "/coins")}`,
          },
          {
            "@type": "ListItem",
            position: 3,
            name: `${coin.name} (${coin.symbol})`,
            item: canonical,
          },
        ],
      },
      {
        "@type": "FAQPage",
        mainEntity: coinFaq(coin, locale).map((item) => ({
          "@type": "Question",
          name: item.question,
          acceptedAnswer: { "@type": "Answer", text: item.answer },
        })),
      },
      ...(routeUrls.length > 0
        ? [
            {
              "@type": "ItemList",
              name: tr("cp.swapRoutes.title", { symbol: coin.symbol }),
              itemListElement: routeUrls.map((url, index) => ({
                "@type": "ListItem",
                position: index + 1,
                url,
              })),
            },
          ]
        : []),
    ],
  }).replace(/</g, "\\u003c");
}

function RouteCard({ route, locale }: { route: CoinRouteLink; locale: Locale }) {
  return (
    <Link
      href={localizedHref(locale, route.href)}
      className="group flex items-center justify-between gap-3 rounded-2xl border border-white/[0.07] bg-white/[0.025] p-4 transition hover:border-[var(--brand-accent-border)] hover:bg-white/[0.05]"
    >
      <span className="min-w-0">
        <span className="block text-sm font-semibold text-white">{route.label}</span>
        <span className="mt-0.5 block truncate text-xs text-slate-500">{route.chainLabel}</span>
      </span>
      <ArrowRightIcon className="h-4 w-4 shrink-0 text-slate-500 transition group-hover:text-[var(--brand-accent)]" />
    </Link>
  );
}

export default function CoinPage({ coin, locale }: { coin: CoinPageData; locale: Locale }) {
  const tr = (key: Parameters<typeof t>[1], vars?: Record<string, string | number>) =>
    t(locale, key, vars);
  const swapRoutes = coinSwapRoutes(coin.symbol, locale);
  const bridgeRoutes = coinBridgeRoutes(coin.symbol, locale);
  const related = coin.related
    .map((relatedSlug) => getCoinPage(relatedSlug))
    .filter((item): item is CoinPageData => Boolean(item));
  const chains = coinChains(coin, locale);
  const highlights = coinHighlights(coin, locale);
  const faq = coinFaq(coin, locale);

  return (
    <div className="min-h-screen">
      <SiteHeader />

      <main className="mx-auto w-full max-w-6xl px-4 pb-16 pt-8 sm:px-6 sm:pt-10">
        <nav aria-label="Breadcrumb" className="text-[11px] text-slate-500">
          <Link href={localizedHref(locale, "/")} className="transition hover:text-white">
            {tr("dp.crumbHome")}
          </Link>
          <span className="mx-1.5 text-slate-700">/</span>
          <Link href={localizedHref(locale, "/coins")} className="transition hover:text-white">
            {tr("nav.coins")}
          </Link>
          <span className="mx-1.5 text-slate-700">/</span>
          <span className="text-slate-400">
            {coin.name} ({coin.symbol})
          </span>
        </nav>

        <header className="mx-auto mt-6 max-w-3xl text-center">
          <span className="inline-flex items-center gap-2 rounded-full border border-[var(--brand-accent-border)] bg-[var(--brand-accent-soft)] px-3 py-1 text-[11px] font-medium uppercase tracking-[0.2em] text-[var(--brand-accent)]">
            <SparkIcon className="h-3.5 w-3.5" />
            {tr("cp.badge")}
          </span>
          <h1 className="mt-5 text-balance text-3xl font-semibold tracking-tight text-white sm:text-4xl lg:text-5xl">
            {coinTitle(coin, locale)}
          </h1>
          <p className="mt-4 text-balance text-sm leading-relaxed text-slate-400 sm:text-base">
            {coinIntro(coin, locale)}
          </p>
          <div className="mt-6 flex flex-wrap items-center justify-center gap-2">
            <Link
              href={localizedHref(locale, "/")}
              className="inline-flex items-center gap-2 rounded-xl border border-[var(--brand-accent-border)] bg-[var(--brand-accent-soft)] px-4 py-2 text-xs font-semibold text-[var(--brand-accent)] transition hover:bg-[var(--brand-accent-soft-strong)]"
            >
              {tr("cp.compareCta")}
              <ArrowRightIcon className="h-3.5 w-3.5" />
            </Link>
            <Link
              href={localizedHref(locale, "/rates")}
              className="inline-flex items-center gap-2 rounded-xl border border-white/10 bg-white/[0.04] px-4 py-2 text-xs font-medium text-slate-300 transition hover:border-[var(--brand-accent-border)] hover:text-white"
            >
              {tr("cp.rateHistory", { symbol: coin.symbol })}
            </Link>
            <Link
              href={localizedHref(locale, "/benchmark")}
              className="inline-flex items-center gap-2 rounded-xl border border-white/10 bg-white/[0.04] px-4 py-2 text-xs font-medium text-slate-300 transition hover:border-[var(--brand-accent-border)] hover:text-white"
            >
              {tr("cp.benchmarkCta")}
            </Link>
          </div>
        </header>

        <section className="mt-10 grid grid-cols-1 gap-4 lg:grid-cols-3">
          {chains.map((chain) => (
            <article
              key={chain.name}
              className="rounded-2xl border border-white/[0.07] bg-white/[0.025] p-5"
            >
              <div className="flex h-9 w-9 items-center justify-center rounded-xl border border-[var(--brand-accent-border)] bg-[var(--brand-accent-soft)] text-[var(--brand-accent)]">
                <RouteIcon className="h-4 w-4" />
              </div>
              <h2 className="mt-3 text-sm font-semibold text-white">{chain.name}</h2>
              <p className="mt-2 text-xs leading-relaxed text-slate-500">{chain.note}</p>
            </article>
          ))}
        </section>

        {swapRoutes.length > 0 ? (
          <section className="mt-12">
            <h2 className="text-base font-semibold text-white">
              {tr("cp.swapRoutes.title", { symbol: coin.symbol })}
            </h2>
            <p className="mt-1 text-xs text-slate-500">{tr("cp.swapRoutes.note")}</p>
            <div className="mt-4 grid grid-cols-1 gap-3 sm:grid-cols-2 lg:grid-cols-3">
              {swapRoutes.map((route) => (
                <RouteCard key={route.slug} route={route} locale={locale} />
              ))}
            </div>
          </section>
        ) : null}

        {bridgeRoutes.length > 0 ? (
          <section className="mt-12">
            <h2 className="text-base font-semibold text-white">
              {tr("cp.bridgeRoutes.title", { symbol: coin.symbol })}
            </h2>
            <p className="mt-1 text-xs text-slate-500">
              {tr("cp.bridgeRoutes.note", { name: coin.name })}
            </p>
            <div className="mt-4 grid grid-cols-1 gap-3 sm:grid-cols-2 lg:grid-cols-3">
              {bridgeRoutes.map((route) => (
                <RouteCard key={route.slug} route={route} locale={locale} />
              ))}
            </div>
          </section>
        ) : null}

        <section className="mt-12 grid grid-cols-1 gap-4 lg:grid-cols-2">
          <article className="rounded-2xl border border-white/[0.07] bg-white/[0.025] p-5">
            <div className="flex h-9 w-9 items-center justify-center rounded-xl border border-[var(--brand-accent-border)] bg-[var(--brand-accent-soft)] text-[var(--brand-accent)]">
              <ShieldIcon className="h-4 w-4" />
            </div>
            <h2 className="mt-3 text-sm font-semibold text-white">
              {tr("cp.check.title", { symbol: coin.symbol })}
            </h2>
            <ul className="mt-2 space-y-2 text-xs leading-relaxed text-slate-500">
              {highlights.map((highlight) => (
                <li key={highlight}>{highlight}</li>
              ))}
            </ul>
          </article>

          <article className="rounded-2xl border border-white/[0.07] bg-white/[0.025] p-5">
            <h2 className="text-sm font-semibold text-white">{tr("spa.checklist.title")}</h2>
            <ul className="mt-3 space-y-2 text-xs leading-relaxed text-slate-500">
              <li>{tr("cp.checklist.i1")}</li>
              <li>{tr("cp.checklist.i2")}</li>
              <li>{tr("cp.checklist.i3")}</li>
              <li>{tr("spa.checklist.i4")}</li>
            </ul>
          </article>
        </section>

        <section className="mt-10 rounded-2xl border border-white/[0.07] bg-white/[0.02] p-5 sm:p-6">
          <h2 className="text-base font-semibold text-white">
            {tr("cp.faq.title", { name: coin.name })}
          </h2>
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
            <h2 className="text-base font-semibold text-white">{tr("cp.related.title")}</h2>
            <div className="mt-4 grid grid-cols-1 gap-3 sm:grid-cols-3">
              {related.map((item) => (
                <Link
                  key={item.slug}
                  href={localizedHref(locale, coinHref(item.slug))}
                  className="group flex items-center justify-between gap-3 rounded-2xl border border-white/[0.07] bg-white/[0.025] p-4 transition hover:border-[var(--brand-accent-border)] hover:bg-white/[0.05]"
                >
                  <span className="min-w-0">
                    <span className="block text-sm font-semibold text-white">
                      {item.name} ({item.symbol})
                    </span>
                    <span className="mt-0.5 block truncate text-xs text-slate-500">
                      {coinTitle(item, locale)}
                    </span>
                  </span>
                  <ArrowRightIcon className="h-4 w-4 shrink-0 text-slate-500 transition group-hover:text-[var(--brand-accent)]" />
                </Link>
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
        dangerouslySetInnerHTML={{ __html: coinPageJsonLd(coin, locale) }}
      />
    </div>
  );
}
