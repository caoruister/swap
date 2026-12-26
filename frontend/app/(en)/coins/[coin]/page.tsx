import type { Metadata } from "next";
import Link from "next/link";
import { notFound } from "next/navigation";
import SiteHeader from "@/components/SiteHeader";
import { ArrowRightIcon, RouteIcon, ShieldIcon, SparkIcon } from "@/components/icons";
import { DEFAULT_BRAND_NAME } from "@/lib/brand";
import {
  COIN_PAGES,
  coinBridgeRoutes,
  coinHref,
  coinSwapRoutes,
  getCoinPage,
  type CoinRouteLink,
} from "@/lib/coins";

export function generateStaticParams() {
  return COIN_PAGES.map((coin) => ({ coin: coin.slug }));
}

export async function generateMetadata({
  params,
}: {
  params: Promise<{ coin: string }>;
}): Promise<Metadata> {
  const { coin: slug } = await params;
  const coin = getCoinPage(slug);
  if (!coin) {
    return { title: "Coin not found" };
  }
  const canonical = coinHref(coin.slug);
  return {
    title: coin.title,
    description: coin.summary,
    keywords: [
      `swap ${coin.symbol}`,
      `${coin.name} swap`,
      `swap ${coin.name} across chains`,
      `${coin.symbol} bridge`,
      `${coin.symbol} swap routes`,
      "crypto swap rates",
    ],
    alternates: { canonical },
    openGraph: {
      type: "website",
      title: coin.title,
      description: coin.summary,
      url: canonical,
    },
    twitter: {
      card: "summary",
      title: coin.title,
      description: coin.summary,
    },
  };
}

function RouteCard({ route }: { route: CoinRouteLink }) {
  return (
    <Link
      href={route.href}
      className="group flex items-center justify-between gap-3 rounded-2xl border border-white/[0.07] bg-white/[0.025] p-4 transition hover:border-[var(--brand-accent-border)] hover:bg-white/[0.05]"
    >
      <span className="min-w-0">
        <span className="block text-sm font-semibold text-white">{route.label}</span>
        <span className="mt-0.5 block truncate text-xs text-slate-500">
          {route.chainLabel}
        </span>
      </span>
      <ArrowRightIcon className="h-4 w-4 shrink-0 text-slate-500 transition group-hover:text-[var(--brand-accent)]" />
    </Link>
  );
}

export default async function CoinPageRoute({
  params,
}: {
  params: Promise<{ coin: string }>;
}) {
  const { coin: slug } = await params;
  const coin = getCoinPage(slug);
  if (!coin) {
    notFound();
  }
  const swapRoutes = coinSwapRoutes(coin.symbol);
  const bridgeRoutes = coinBridgeRoutes(coin.symbol);
  const related = coin.related
    .map((relatedSlug) => getCoinPage(relatedSlug))
    .filter((item): item is NonNullable<typeof item> => Boolean(item));
  const siteUrl = (
    process.env.NEXT_PUBLIC_SITE_URL?.trim() || "http://localhost:3000"
  ).replace(/\/$/, "");
  const canonical = `${siteUrl}${coinHref(coin.slug)}`;
  const routeUrls = [...swapRoutes, ...bridgeRoutes].map((route) => `${siteUrl}${route.href}`);
  const jsonLdText = JSON.stringify({
    "@context": "https://schema.org",
    "@graph": [
      {
        "@type": "BreadcrumbList",
        itemListElement: [
          { "@type": "ListItem", position: 1, name: DEFAULT_BRAND_NAME, item: `${siteUrl}/` },
          { "@type": "ListItem", position: 2, name: "Coins", item: `${siteUrl}/coins` },
          { "@type": "ListItem", position: 3, name: `${coin.name} (${coin.symbol})`, item: canonical },
        ],
      },
      {
        "@type": "FAQPage",
        mainEntity: coin.faq.map((item) => ({
          "@type": "Question",
          name: item.question,
          acceptedAnswer: { "@type": "Answer", text: item.answer },
        })),
      },
      ...(routeUrls.length > 0
        ? [
            {
              "@type": "ItemList",
              name: `${coin.name} swap routes`,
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

  return (
    <div className="min-h-screen">
      <SiteHeader />

      <main className="mx-auto w-full max-w-6xl px-4 pb-16 pt-8 sm:px-6 sm:pt-10">
        <nav aria-label="Breadcrumb" className="text-[11px] text-slate-500">
          <Link href="/" className="transition hover:text-white">
            Home
          </Link>
          <span className="mx-1.5 text-slate-700">/</span>
          <Link href="/coins" className="transition hover:text-white">
            Coins
          </Link>
          <span className="mx-1.5 text-slate-700">/</span>
          <span className="text-slate-400">
            {coin.name} ({coin.symbol})
          </span>
        </nav>

        <header className="mx-auto mt-6 max-w-3xl text-center">
          <span className="inline-flex items-center gap-2 rounded-full border border-[var(--brand-accent-border)] bg-[var(--brand-accent-soft)] px-3 py-1 text-[11px] font-medium uppercase tracking-[0.2em] text-[var(--brand-accent)]">
            <SparkIcon className="h-3.5 w-3.5" />
            Coin routes
          </span>
          <h1 className="mt-5 text-balance text-3xl font-semibold tracking-tight text-white sm:text-4xl lg:text-5xl">
            {coin.title}
          </h1>
          <p className="mt-4 text-balance text-sm leading-relaxed text-slate-400 sm:text-base">
            {coin.intro}
          </p>
          <div className="mt-6 flex flex-wrap items-center justify-center gap-2">
            <Link
              href="/"
              className="inline-flex items-center gap-2 rounded-xl border border-[var(--brand-accent-border)] bg-[var(--brand-accent-soft)] px-4 py-2 text-xs font-semibold text-[var(--brand-accent)] transition hover:bg-[var(--brand-accent-soft-strong)]"
            >
              Compare live quotes
              <ArrowRightIcon className="h-3.5 w-3.5" />
            </Link>
            <Link
              href="/rates"
              className="inline-flex items-center gap-2 rounded-xl border border-white/10 bg-white/[0.04] px-4 py-2 text-xs font-medium text-slate-300 transition hover:border-[var(--brand-accent-border)] hover:text-white"
            >
              {coin.symbol} rate history
            </Link>
            <Link
              href="/benchmark"
              className="inline-flex items-center gap-2 rounded-xl border border-white/10 bg-white/[0.04] px-4 py-2 text-xs font-medium text-slate-300 transition hover:border-[var(--brand-accent-border)] hover:text-white"
            >
              Compare against your wallet
            </Link>
          </div>
        </header>

        <section className="mt-10 grid grid-cols-1 gap-4 lg:grid-cols-3">
          {coin.chains.map((chain) => (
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
              {coin.symbol} swap routes
            </h2>
            <p className="mt-1 text-xs text-slate-500">
              Curated route pages with live quote comparison, provider evidence and risk
              checks.
            </p>
            <div className="mt-4 grid grid-cols-1 gap-3 sm:grid-cols-2 lg:grid-cols-3">
              {swapRoutes.map((route) => (
                <RouteCard key={route.slug} route={route} />
              ))}
            </div>
          </section>
        ) : null}

        {bridgeRoutes.length > 0 ? (
          <section className="mt-12">
            <h2 className="text-base font-semibold text-white">
              {coin.symbol} bridge routes
            </h2>
            <p className="mt-1 text-xs text-slate-500">
              Cross-chain bridge pages that move {coin.name} between networks.
            </p>
            <div className="mt-4 grid grid-cols-1 gap-3 sm:grid-cols-2 lg:grid-cols-3">
              {bridgeRoutes.map((route) => (
                <RouteCard key={route.slug} route={route} />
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
              What to check before swapping {coin.symbol}
            </h2>
            <ul className="mt-2 space-y-2 text-xs leading-relaxed text-slate-500">
              {coin.highlights.map((highlight) => (
                <li key={highlight}>{highlight}</li>
              ))}
            </ul>
          </article>

          <article className="rounded-2xl border border-white/[0.07] bg-white/[0.025] p-5">
            <h2 className="text-sm font-semibold text-white">Route comparison checklist</h2>
            <ul className="mt-3 space-y-2 text-xs leading-relaxed text-slate-500">
              <li>Compare the amount you receive, not only the headline rate.</li>
              <li>Read gas, provider fees, ETA and price impact together.</li>
              <li>Make sure the destination chain and token contract match your recipient.</li>
              <li>Refresh quotes before signing if they have expired.</li>
            </ul>
          </article>
        </section>

        <section className="mt-10 rounded-2xl border border-white/[0.07] bg-white/[0.02] p-5 sm:p-6">
          <h2 className="text-base font-semibold text-white">{coin.name} FAQ</h2>
          <dl className="mt-4 grid grid-cols-1 gap-4 sm:grid-cols-2">
            {coin.faq.map((item) => (
              <div key={item.question}>
                <dt className="text-sm font-medium text-slate-200">{item.question}</dt>
                <dd className="mt-1 text-xs leading-relaxed text-slate-500">{item.answer}</dd>
              </div>
            ))}
          </dl>
        </section>

        {related.length > 0 ? (
          <section className="mt-10">
            <h2 className="text-base font-semibold text-white">Related coins</h2>
            <div className="mt-4 grid grid-cols-1 gap-3 sm:grid-cols-3">
              {related.map((item) => (
                <Link
                  key={item.slug}
                  href={coinHref(item.slug)}
                  className="group flex items-center justify-between gap-3 rounded-2xl border border-white/[0.07] bg-white/[0.025] p-4 transition hover:border-[var(--brand-accent-border)] hover:bg-white/[0.05]"
                >
                  <span className="min-w-0">
                    <span className="block text-sm font-semibold text-white">
                      {item.name} ({item.symbol})
                    </span>
                    <span className="mt-0.5 block truncate text-xs text-slate-500">
                      {item.title}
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
        Quotes are indicative only and are not an offer or financial advice. Cross-chain
        transfers involve third-party bridge and DEX risk.
      </footer>

      <script
        type="application/ld+json"
        dangerouslySetInnerHTML={{ __html: jsonLdText }}
      />
    </div>
  );
}
