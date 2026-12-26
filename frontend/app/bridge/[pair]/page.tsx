import type { Metadata } from "next";
import Link from "next/link";
import { notFound } from "next/navigation";
import SiteHeader from "@/components/SiteHeader";
import SwapWidget from "@/components/SwapWidget";
import { ArrowRightIcon, RouteIcon, ShieldIcon } from "@/components/icons";
import { DEFAULT_BRAND_NAME } from "@/lib/brand";
import { directTransferFirst } from "@/lib/directSwap";
import {
  BRIDGE_ROUTES,
  bridgeRouteHref,
  bridgeRouteTitle,
  getBridgeRoute,
  type BridgeRoute,
} from "@/lib/bridgeRoutes";
import { getSwapPair, swapPairHref, type SwapPair } from "@/lib/swapPairs";

export function generateStaticParams() {
  return BRIDGE_ROUTES.map((route) => ({ pair: route.slug }));
}

export async function generateMetadata({
  params,
}: {
  params: Promise<{ pair: string }>;
}): Promise<Metadata> {
  const { pair: slug } = await params;
  const route = getBridgeRoute(slug);
  if (!route) {
    return { title: "Bridge route not found" };
  }
  const title = bridgeRouteTitle(route);
  const canonical = bridgeRouteHref(route.slug);
  return {
    title,
    description: route.summary,
    keywords: [
      `${route.fromChainName} to ${route.toChainName} bridge`,
      `${route.fromLabel} to ${route.toLabel} bridge`,
      `${route.fromChainName} ${route.toChainName} crypto bridge`,
      "cross-chain bridge",
      "crypto bridge fees",
    ],
    alternates: { canonical },
    openGraph: {
      type: "website",
      title,
      description: route.summary,
      url: canonical,
    },
    twitter: {
      card: "summary",
      title,
      description: route.summary,
    },
  };
}

function buildBridgeFaq(route: BridgeRoute) {
  return [
    {
      question: `How do I bridge ${route.fromLabel} from ${route.fromChainName} to ${route.toLabel} on ${route.toChainName}?`,
      answer: `Enter an amount above. ${DEFAULT_BRAND_NAME} queries the configured cross-chain providers, compares executable routes by output, fees and ETA, and lets you choose a route before connecting a wallet.`,
    },
    {
      question: "What costs are included in a cross-chain bridge quote?",
      answer:
        "Routes show normalized output, bridge and protocol fees, network gas when the provider supplies it, price impact, minimum received and estimated arrival time, plus risk flags so you can compare the real cost.",
    },
    {
      question: "Do I need to connect a wallet to compare bridge routes?",
      answer:
        "No. Quote comparison works without a wallet. A wallet is only needed to execute a supported route; EVM and Solana source routes can be signed through injected wallets or WalletConnect when configured.",
    },
    {
      question: "What risks should I check before bridging?",
      answer:
        "Review the route steps, bridge or solver provider, minimum received, ETA and risk flags. Cross-chain routes depend on third-party bridge, DEX and solver infrastructure and usually take longer than same-chain swaps.",
    },
  ];
}

function SwapLinkCard({ pair }: { pair: SwapPair }) {
  return (
    <Link
      href={swapPairHref(pair.slug)}
      className="group flex items-center justify-between gap-3 rounded-2xl border border-white/[0.07] bg-white/[0.025] p-4 transition hover:border-[var(--brand-accent-border)] hover:bg-white/[0.05]"
    >
      <span className="min-w-0">
        <span className="block text-sm font-semibold text-white">
          {pair.fromLabel} → {pair.toLabel}
        </span>
        <span className="mt-0.5 block truncate text-xs text-slate-500">
          {pair.fromChainName} to {pair.toChainName}
        </span>
      </span>
      <ArrowRightIcon className="h-4 w-4 shrink-0 text-slate-500 transition group-hover:text-[var(--brand-accent)]" />
    </Link>
  );
}

export default async function BridgeRoutePage({
  params,
}: {
  params: Promise<{ pair: string }>;
}) {
  const { pair: slug } = await params;
  const route = getBridgeRoute(slug);
  if (!route) {
    notFound();
  }

  const relatedPairs = route.relatedSwap
    .map((swapSlug) => getSwapPair(swapSlug))
    .filter((pair): pair is SwapPair => Boolean(pair));
  const faq = buildBridgeFaq(route);
  const siteUrl = (
    process.env.NEXT_PUBLIC_SITE_URL?.trim() || "http://localhost:3000"
  ).replace(/\/$/, "");
  const canonical = `${siteUrl}${bridgeRouteHref(route.slug)}`;
  const jsonLdText = JSON.stringify({
    "@context": "https://schema.org",
    "@graph": [
      {
        "@type": "BreadcrumbList",
        itemListElement: [
          { "@type": "ListItem", position: 1, name: DEFAULT_BRAND_NAME, item: `${siteUrl}/` },
          { "@type": "ListItem", position: 2, name: "Bridge", item: `${siteUrl}/bridge` },
          { "@type": "ListItem", position: 3, name: bridgeRouteTitle(route), item: canonical },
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

  return (
    <div className="min-h-screen">
      <SiteHeader />

      <main className="mx-auto w-full max-w-6xl px-4 pb-16 pt-8 sm:px-6 sm:pt-10">
        <nav aria-label="Breadcrumb" className="text-[11px] text-slate-500">
          <Link href="/" className="transition hover:text-white">
            Home
          </Link>
          <span className="mx-1.5 text-slate-700">/</span>
          <Link href="/bridge" className="transition hover:text-white">
            Bridge
          </Link>
          <span className="mx-1.5 text-slate-700">/</span>
          <span className="text-slate-400">
            {route.fromChainName} to {route.toChainName}
          </span>
        </nav>

        <header className="mx-auto mt-6 max-w-3xl text-center">
          <div className="flex flex-wrap items-center justify-center gap-2">
            <span className="inline-flex items-center gap-2 rounded-full border border-[var(--brand-accent-border)] bg-[var(--brand-accent-soft)] px-3 py-1 text-[11px] font-medium uppercase tracking-[0.2em] text-[var(--brand-accent)]">
              <RouteIcon className="h-3.5 w-3.5" />
              Cross-chain bridge comparison
            </span>
            {directTransferFirst(route.fromChain, route.toChain) ? (
              <span className="inline-flex items-center rounded-full border border-emerald-400/25 bg-emerald-400/10 px-3 py-1 text-[11px] font-medium uppercase tracking-[0.2em] text-emerald-300">
                Direct transfer available
              </span>
            ) : null}
          </div>
          <h1 className="mt-5 text-balance text-3xl font-semibold tracking-tight text-white sm:text-4xl lg:text-5xl">
            {route.fromChainName} to {route.toChainName} bridge
          </h1>
          <p className="mt-4 text-balance text-sm leading-relaxed text-slate-400 sm:text-base">
            {route.summary}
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
            <h2 className="mt-3 text-sm font-semibold text-white">Bridge route notes</h2>
            <ul className="mt-2 space-y-2 text-xs leading-relaxed text-slate-500">
              {route.networkNotes.map((note) => (
                <li key={note}>{note}</li>
              ))}
            </ul>
          </article>

          <article className="rounded-2xl border border-white/[0.07] bg-white/[0.025] p-5">
            <div className="flex h-9 w-9 items-center justify-center rounded-xl border border-[var(--brand-accent-border)] bg-[var(--brand-accent-soft)] text-[var(--brand-accent)]">
              <ShieldIcon className="h-4 w-4" />
            </div>
            <h2 className="mt-3 text-sm font-semibold text-white">Before you bridge</h2>
            <ul className="mt-2 space-y-2 text-xs leading-relaxed text-slate-500">
              <li>Compare the actual amount received, not only the headline rate.</li>
              <li>Check bridge fee, gas, price impact, minimum received and ETA together.</li>
              <li>Read risk flags and provider notes for each cross-chain route.</li>
              <li>Refresh quotes before signing if they have expired.</li>
            </ul>
          </article>

          <article className="rounded-2xl border border-white/[0.07] bg-white/[0.025] p-5">
            <h2 className="text-sm font-semibold text-white">How bridge routes are compared</h2>
            <ul className="mt-3 space-y-2 text-xs leading-relaxed text-slate-500">
              <li>Configured cross-chain providers are queried concurrently.</li>
              <li>Quotes are normalized into decimal and base-unit amounts.</li>
              <li>Executable routes are ranked according to your routing strategy.</li>
              <li>Non-executable demo quotes are flagged and never recommended.</li>
            </ul>
          </article>
        </section>

        <section className="mt-10 rounded-2xl border border-white/[0.07] bg-white/[0.02] p-5 sm:p-6">
          <h2 className="text-base font-semibold text-white">
            {route.fromChainName} to {route.toChainName} bridge FAQ
          </h2>
          <dl className="mt-4 grid grid-cols-1 gap-4 sm:grid-cols-2">
            {faq.map((item) => (
              <div key={item.question}>
                <dt className="text-sm font-medium text-slate-200">{item.question}</dt>
                <dd className="mt-1 text-xs leading-relaxed text-slate-500">
                  {item.answer}
                </dd>
              </div>
            ))}
          </dl>
        </section>

        {relatedPairs.length > 0 ? (
          <section className="mt-10">
            <h2 className="text-base font-semibold text-white">Related swap routes</h2>
            <div className="mt-4 grid grid-cols-1 gap-3 sm:grid-cols-3">
              {relatedPairs.map((pair) => (
                <SwapLinkCard key={pair.slug} pair={pair} />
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
