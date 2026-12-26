import type { Metadata } from "next";
import Link from "next/link";
import { notFound } from "next/navigation";
import SiteHeader from "@/components/SiteHeader";
import SwapWidget from "@/components/SwapWidget";
import PairRouteEvidence from "@/components/PairRouteEvidence";
import { ArrowRightIcon, ShieldIcon, SparkIcon } from "@/components/icons";
import { benchmarkPrefillHref, benchmarkRouteForSwapSlug } from "@/lib/benchmarkRoutes";
import { DEFAULT_BRAND_NAME } from "@/lib/brand";
import { directTransferFirst } from "@/lib/directSwap";
import {
  SWAP_PAIRS,
  directSwapPairHref,
  getSwapPair,
  swapPairHref,
  swapPairTitle,
  type SwapPair,
} from "@/lib/swapPairs";

export function generateStaticParams() {
  return SWAP_PAIRS.map((pair) => ({ pair: pair.slug }));
}

export async function generateMetadata({
  params,
}: {
  params: Promise<{ pair: string }>;
}): Promise<Metadata> {
  const { pair: slug } = await params;
  const pair = getSwapPair(slug);
  if (!pair) {
    return { title: "Swap route not found" };
  }
  const title = swapPairTitle(pair);
  const canonical = swapPairHref(pair.slug);
  return {
    title,
    description: pair.summary,
    keywords: [
      `swap ${pair.fromLabel} to ${pair.toLabel}`,
      `${pair.fromLabel} to ${pair.toLabel}`,
      `${pair.fromLabel} ${pair.toLabel} bridge`,
      `${pair.fromChainName} to ${pair.toChainName}`,
      "crypto swap rates",
      "cross-chain swap",
    ],
    alternates: { canonical },
    openGraph: {
      type: "website",
      title,
      description: pair.summary,
      url: canonical,
    },
    twitter: {
      card: "summary",
      title,
      description: pair.summary,
    },
  };
}

function buildFaq(pair: SwapPair) {
  return [
    {
      question: `How do I compare ${pair.fromLabel} to ${pair.toLabel} rates?`,
      answer: `Enter an amount in the widget above. ${DEFAULT_BRAND_NAME} fetches quotes from the configured providers without connecting a wallet and ranks executable routes by the amount you receive.`,
    },
    {
      question: "Do I need to connect a wallet to get a quote?",
      answer:
        "No. Quote comparison works without connecting a wallet. A wallet is only needed when you execute a route that supports wallet signing.",
    },
    {
      question: "What costs are shown before I swap?",
      answer:
        "Each route shows the normalized output amount, gas and protocol fees when provided by the provider, estimated time, price impact and a risk assessment so you can compare the real cost.",
    },
    {
      question: "Which providers are compared?",
      answer:
        "The deployment queries every configured cross-chain and same-chain provider (for example LI.FI, Rango, Bungee, Relay, Jupiter, OKX DEX and ParaSwap where enabled) plus configured direct transfer providers such as ChangeNOW and SideShift, and displays each executable quote alongside warnings and risk flags.",
    },
    {
      question: `Can I swap ${pair.fromLabel} to ${pair.toLabel} without connecting a wallet?`,
      answer:
        "Yes. The direct transfer option on this page compares custodial providers, creates a deposit order and lets you send funds from a hardware wallet or exchange withdrawal without connecting a wallet. Direct transfer orders are non-atomic and custodial while in progress, so review limits, KYC requirements and refund rules first.",
    },
  ];
}

function PairCard({ pair }: { pair: SwapPair }) {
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

export default async function SwapPairPage({
  params,
}: {
  params: Promise<{ pair: string }>;
}) {
  const { pair: slug } = await params;
  const pair = getSwapPair(slug);
  if (!pair) {
    notFound();
  }

  const benchmarkRoute = benchmarkRouteForSwapSlug(pair.slug);
  const benchmarkHref = benchmarkRoute ? benchmarkPrefillHref(benchmarkRoute) : undefined;
  const related = pair.related
    .map((relatedSlug) => getSwapPair(relatedSlug))
    .filter((item): item is SwapPair => Boolean(item));
  const faq = buildFaq(pair);
  const siteUrl = (
    process.env.NEXT_PUBLIC_SITE_URL?.trim() || "http://localhost:3000"
  ).replace(/\/$/, "");
  const canonical = `${siteUrl}${swapPairHref(pair.slug)}`;
  const jsonLdText = JSON.stringify({
    "@context": "https://schema.org",
    "@graph": [
      {
        "@type": "BreadcrumbList",
        itemListElement: [
          { "@type": "ListItem", position: 1, name: DEFAULT_BRAND_NAME, item: `${siteUrl}/` },
          { "@type": "ListItem", position: 2, name: "Swap", item: `${siteUrl}/swap` },
          {
            "@type": "ListItem",
            position: 3,
            name: swapPairTitle(pair),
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

  return (
    <div className="min-h-screen">
      <SiteHeader />

      <main className="mx-auto w-full max-w-6xl px-4 pb-16 pt-8 sm:px-6 sm:pt-10">
        <nav aria-label="Breadcrumb" className="text-[11px] text-slate-500">
          <Link href="/" className="transition hover:text-white">
            Home
          </Link>
          <span className="mx-1.5 text-slate-700">/</span>
          <Link href="/swap" className="transition hover:text-white">
            Swap
          </Link>
          <span className="mx-1.5 text-slate-700">/</span>
          <span className="text-slate-400">
            {pair.fromLabel} to {pair.toLabel}
          </span>
        </nav>

        <header className="mx-auto mt-6 max-w-3xl text-center">
          <div className="flex flex-wrap items-center justify-center gap-2">
            <span className="inline-flex items-center gap-2 rounded-full border border-[var(--brand-accent-border)] bg-[var(--brand-accent-soft)] px-3 py-1 text-[11px] font-medium uppercase tracking-[0.2em] text-[var(--brand-accent)]">
              <SparkIcon className="h-3.5 w-3.5" />
              Live route comparison
            </span>
            {directTransferFirst(pair.fromChain, pair.toChain) ? (
              <span className="inline-flex items-center rounded-full border border-emerald-400/25 bg-emerald-400/10 px-3 py-1 text-[11px] font-medium uppercase tracking-[0.2em] text-emerald-300">
                Direct transfer available
              </span>
            ) : null}
          </div>
          <h1 className="mt-5 text-balance text-3xl font-semibold tracking-tight text-white sm:text-4xl lg:text-5xl">
            Swap {pair.fromLabel} to {pair.toLabel}
          </h1>
          <p className="mt-4 text-balance text-sm leading-relaxed text-slate-400 sm:text-base">
            {pair.summary}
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
              No wallet connection? Swap {pair.fromLabel} to {pair.toLabel} by direct transfer
            </h2>
            <p className="mt-1 max-w-2xl text-xs leading-relaxed text-slate-500">
              Compare custodial direct-transfer providers, create a deposit order and send funds
              from a hardware wallet or exchange withdrawal — no wallet connection required.
            </p>
          </div>
          <div className="flex flex-wrap items-center gap-2">
            <Link
              href={directSwapPairHref(pair)}
              className="inline-flex shrink-0 items-center gap-1 rounded-xl border border-white/10 bg-white/[0.04] px-3 py-2 text-xs font-medium text-slate-300 transition hover:border-[var(--brand-accent-border)] hover:text-white"
            >
              Open direct swap
              <ArrowRightIcon className="h-3.5 w-3.5" />
            </Link>
            {benchmarkHref ? (
              <Link
                href={benchmarkHref}
                className="rounded-xl border border-white/10 bg-white/[0.04] px-3 py-2 text-xs font-medium text-slate-300 transition hover:border-[var(--brand-accent-border)] hover:text-white"
              >
                Compare your wallet quote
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
              {pair.fromChainName} to {pair.toChainName} network notes
            </h2>
            <ul className="mt-2 space-y-2 text-xs leading-relaxed text-slate-500">
              {pair.networkNotes.map((note) => (
                <li key={note}>{note}</li>
              ))}
            </ul>
          </article>

          <article className="rounded-2xl border border-white/[0.07] bg-white/[0.025] p-5">
            <div className="flex h-9 w-9 items-center justify-center rounded-xl border border-[var(--brand-accent-border)] bg-[var(--brand-accent-soft)] text-[var(--brand-accent)]">
              <SparkIcon className="h-4 w-4" />
            </div>
            <h2 className="mt-3 text-sm font-semibold text-white">
              How {pair.fromLabel} to {pair.toLabel} quotes are compared
            </h2>
            <ul className="mt-2 space-y-2 text-xs leading-relaxed text-slate-500">
              {pair.routeNotes.map((note) => (
                <li key={note}>{note}</li>
              ))}
            </ul>
          </article>

          <article className="rounded-2xl border border-white/[0.07] bg-white/[0.025] p-5">
            <h2 className="text-sm font-semibold text-white">
              Route comparison checklist
            </h2>
            <ul className="mt-3 space-y-2 text-xs leading-relaxed text-slate-500">
              <li>Compare the actual amount received, not only the headline rate.</li>
              <li>Check fees, ETA and price impact together before choosing a route.</li>
              <li>Read risk flags and bridge or provider notes for each quote.</li>
              <li>Refresh quotes before signing if they have expired.</li>
            </ul>
          </article>
        </section>

        <section className="mt-10 rounded-2xl border border-white/[0.07] bg-white/[0.02] p-5 sm:p-6">
          <h2 className="text-base font-semibold text-white">
            {pair.fromLabel} to {pair.toLabel} FAQ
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

        {related.length > 0 ? (
          <section className="mt-10">
            <h2 className="text-base font-semibold text-white">Related swap routes</h2>
            <div className="mt-4 grid grid-cols-1 gap-3 sm:grid-cols-3">
              {related.map((item) => (
                <PairCard key={item.slug} pair={item} />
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
