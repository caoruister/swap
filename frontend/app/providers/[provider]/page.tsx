import type { Metadata } from "next";
import Link from "next/link";
import { notFound } from "next/navigation";
import ProviderProfile from "@/components/ProviderProfile";
import SiteHeader from "@/components/SiteHeader";
import { ArrowRightIcon, ShieldIcon, SparkIcon } from "@/components/icons";
import { DEFAULT_BRAND_NAME } from "@/lib/brand";
import { bridgeRouteHref, getBridgeRoute, type BridgeRoute } from "@/lib/bridgeRoutes";
import {
  PROVIDER_PROFILES,
  buildProviderFaq,
  getProviderProfile,
  providerKindLabel,
  providerProfileHref,
} from "@/lib/providers";
import { getSwapPair, swapPairHref, type SwapPair } from "@/lib/swapPairs";

export function generateStaticParams() {
  return PROVIDER_PROFILES.map((profile) => ({ provider: profile.slug }));
}

export async function generateMetadata({
  params,
}: {
  params: Promise<{ provider: string }>;
}): Promise<Metadata> {
  const { provider: slug } = await params;
  const profile = getProviderProfile(slug);
  if (!profile) {
    return { title: "Provider profile not found" };
  }
  const canonical = providerProfileHref(profile.slug);
  const title = `${profile.name} rating, routes and swap quotes`;
  return {
    title,
    description: profile.tagline,
    keywords: [
      `${profile.name} review`,
      `${profile.name} rating`,
      `${profile.name} swap`,
      `${profile.name} fees`,
      `${profile.name} supported chains`,
      "crypto exchange providers",
      "crypto swap comparison",
    ],
    alternates: { canonical },
    openGraph: {
      type: "website",
      title,
      description: profile.tagline,
      url: canonical,
    },
    twitter: {
      card: "summary",
      title,
      description: profile.tagline,
    },
  };
}

function relatedSwaps(profileSlugs: string[]): SwapPair[] {
  return profileSlugs
    .map((slug) => getSwapPair(slug))
    .filter((pair): pair is SwapPair => Boolean(pair));
}

function relatedBridges(profileSlugs: string[]): BridgeRoute[] {
  return profileSlugs
    .map((slug) => getBridgeRoute(slug))
    .filter((route): route is BridgeRoute => Boolean(route));
}

export default async function ProviderProfilePage({
  params,
}: {
  params: Promise<{ provider: string }>;
}) {
  const { provider: slug } = await params;
  const profile = getProviderProfile(slug);
  if (!profile) {
    notFound();
  }

  const faq = buildProviderFaq(profile);
  const swaps = relatedSwaps(profile.relatedSwap);
  const bridges = relatedBridges(profile.relatedBridge);
  const siteUrl = (
    process.env.NEXT_PUBLIC_SITE_URL?.trim() || "http://localhost:3000"
  ).replace(/\/$/, "");
  const canonical = `${siteUrl}${providerProfileHref(profile.slug)}`;
  const jsonLdText = JSON.stringify({
    "@context": "https://schema.org",
    "@graph": [
      {
        "@type": "BreadcrumbList",
        itemListElement: [
          { "@type": "ListItem", position: 1, name: DEFAULT_BRAND_NAME, item: `${siteUrl}/` },
          { "@type": "ListItem", position: 2, name: "Providers", item: `${siteUrl}/providers` },
          {
            "@type": "ListItem",
            position: 3,
            name: `${profile.name} provider profile`,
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
  const isDirect = profile.kind === "direct";

  return (
    <div className="min-h-screen">
      <SiteHeader />

      <main className="mx-auto w-full max-w-6xl px-4 pb-16 pt-8 sm:px-6 sm:pt-10">
        <script
          type="application/ld+json"
          dangerouslySetInnerHTML={{ __html: jsonLdText }}
        />

        <nav aria-label="Breadcrumb" className="text-[11px] text-slate-500">
          <Link href="/" className="transition hover:text-white">
            Home
          </Link>
          <span className="mx-1.5 text-slate-700">/</span>
          <Link href="/providers" className="transition hover:text-white">
            Providers
          </Link>
          <span className="mx-1.5 text-slate-700">/</span>
          <span className="text-slate-400">{profile.name}</span>
        </nav>

        <header className="mt-6 grid grid-cols-1 gap-6 lg:grid-cols-[1.35fr_0.65fr] lg:items-start">
          <div>
            <div className="flex flex-wrap items-center gap-2">
              <span className="inline-flex items-center gap-2 rounded-full border border-[var(--brand-accent-border)] bg-[var(--brand-accent-soft)] px-3 py-1 text-[11px] font-medium uppercase tracking-[0.2em] text-[var(--brand-accent)]">
                <ShieldIcon className="h-3.5 w-3.5" />
                {profile.category}
              </span>
              <span
                className={`rounded-full border px-2.5 py-1 text-[11px] font-medium ${
                  isDirect
                    ? "border-amber-400/25 bg-amber-400/10 text-amber-200"
                    : "border-white/10 bg-white/[0.04] text-slate-300"
                }`}
              >
                {providerKindLabel(profile.kind)}
              </span>
              <span className="rounded-full border border-white/10 bg-white/[0.04] px-2.5 py-1 text-[11px] text-slate-400">
                {isDirect ? "No wallet connection" : "Wallet-signed"}
              </span>
            </div>
            <h1 className="mt-5 text-balance text-3xl font-semibold tracking-tight text-white sm:text-4xl lg:text-5xl">
              {profile.name} provider profile
            </h1>
            <p className="mt-4 max-w-3xl text-balance text-sm leading-relaxed text-slate-400 sm:text-base">
              {profile.tagline}
            </p>
            <p className="mt-3 max-w-3xl text-sm leading-relaxed text-slate-500">
              {profile.description}
            </p>
            <div className="mt-5 flex flex-wrap gap-2">
              <Link
                href={isDirect ? "/direct" : "/"}
                className="brand-gradient brand-shadow inline-flex items-center gap-1.5 rounded-xl px-4 py-2 text-xs font-semibold text-[var(--brand-accent-contrast)] transition hover:brightness-110"
              >
                {isDirect ? "Open direct swap" : "Compare live quotes"}
                <ArrowRightIcon className="h-3.5 w-3.5" />
              </Link>
              <a
                href={profile.websiteUrl}
                target="_blank"
                rel="noopener noreferrer"
                className="inline-flex items-center gap-1.5 rounded-xl border border-white/10 bg-white/[0.04] px-4 py-2 text-xs font-medium text-slate-300 transition hover:border-white/20 hover:text-white"
              >
                Provider website
              </a>
              <Link
                href="/providers"
                className="inline-flex items-center gap-1.5 rounded-xl border border-white/10 bg-white/[0.04] px-4 py-2 text-xs font-medium text-slate-300 transition hover:border-white/20 hover:text-white"
              >
                All providers
              </Link>
            </div>
          </div>

          <aside className="rounded-2xl border border-white/[0.07] bg-white/[0.025] p-5">
            <h2 className="text-sm font-semibold text-white">At a glance</h2>
            <dl className="mt-3 space-y-3 text-xs">
              <div>
                <dt className="text-[10px] uppercase tracking-wide text-slate-600">Type</dt>
                <dd className="mt-0.5 text-slate-300">{profile.category}</dd>
              </div>
              <div>
                <dt className="text-[10px] uppercase tracking-wide text-slate-600">
                  Route mode
                </dt>
                <dd className="mt-0.5 text-slate-300">
                  {isDirect
                    ? "Deposit-address direct transfer (custodial while in progress)"
                    : "Wallet-signed route; SwapMesh never holds funds"}
                </dd>
              </div>
              <div>
                <dt className="text-[10px] uppercase tracking-wide text-slate-600">Chains</dt>
                <dd className="mt-1 flex flex-wrap gap-1">
                  {profile.chains.map((chain) => (
                    <span
                      key={chain}
                      className="rounded-full border border-white/10 bg-white/[0.04] px-2 py-0.5 text-[10px] text-slate-400"
                    >
                      {chain}
                    </span>
                  ))}
                </dd>
              </div>
            </dl>
          </aside>
        </header>

        {isDirect ? (
          <section className="mt-6 rounded-2xl border border-amber-400/20 bg-amber-400/[0.06] p-5">
            <h2 className="text-sm font-semibold text-amber-100">
              Custody, KYC and refund disclosure
            </h2>
            <p className="mt-2 max-w-4xl text-xs leading-relaxed text-amber-100/75">
              {profile.settlement}
            </p>
            <div className="mt-3 flex flex-wrap gap-2 text-[11px]">
              <Link
                href="/direct"
                className="rounded-full border border-amber-300/25 bg-amber-300/10 px-3 py-1 font-medium text-amber-100 transition hover:bg-amber-300/15"
              >
                Read the direct transfer flow
              </Link>
              <Link
                href="/developers"
                className="rounded-full border border-amber-300/20 px-3 py-1 text-amber-100/80 transition hover:border-amber-300/40 hover:text-amber-50"
              >
                Direct API endpoints
              </Link>
            </div>
          </section>
        ) : (
          <section className="mt-6 rounded-2xl border border-[var(--brand-accent-border)] bg-[var(--brand-accent-soft)] p-5">
            <h2 className="text-sm font-semibold text-white">Settlement and risk model</h2>
            <p className="mt-2 max-w-4xl text-xs leading-relaxed text-slate-400">
              {profile.settlement}
            </p>
          </section>
        )}

        <ProviderProfile slug={profile.slug} source={profile.source} />

        <section className="mt-8 grid grid-cols-1 gap-4 lg:grid-cols-3">
          <article className="rounded-2xl border border-white/[0.07] bg-white/[0.025] p-5">
            <div className="flex h-9 w-9 items-center justify-center rounded-xl border border-[var(--brand-accent-border)] bg-[var(--brand-accent-soft)] text-[var(--brand-accent)]">
              <SparkIcon className="h-4 w-4" />
            </div>
            <h2 className="mt-3 text-sm font-semibold text-white">
              What SwapMesh normalizes
            </h2>
            <ul className="mt-2 space-y-2 text-xs leading-relaxed text-slate-500">
              {profile.features.map((feature) => (
                <li key={feature}>{feature}</li>
              ))}
              <li>Output amount, fees, ETA, route steps and risk flags in one comparable format</li>
            </ul>
          </article>

          <article className="rounded-2xl border border-white/[0.07] bg-white/[0.025] p-5">
            <h2 className="text-sm font-semibold text-white">How the score is built</h2>
            <p className="mt-2 text-xs leading-relaxed text-slate-500">
              {DEFAULT_BRAND_NAME} combines historical transaction success, safety signals,
              quoted-vs-received accuracy, refund handling, arrival speed and API stability.
              Providers are never ranked by paid placement, and unrated providers stay
              unrated until enough real observations exist.
            </p>
            <Link
              href="/providers"
              className="mt-3 inline-flex items-center gap-1 text-xs font-medium text-slate-300 underline decoration-white/20 underline-offset-2 hover:text-white"
            >
              Provider rating methodology
              <ArrowRightIcon className="h-3.5 w-3.5" />
            </Link>
          </article>

          <article className="rounded-2xl border border-white/[0.07] bg-white/[0.025] p-5">
            <h2 className="text-sm font-semibold text-white">Compare before you commit</h2>
            <p className="mt-2 text-xs leading-relaxed text-slate-500">
              Requesting a quote does not connect a wallet. Check the actual amount received,
              fees, ETA and risk flags across every configured provider before creating a
              direct order or signing a transaction.
            </p>
            <div className="mt-3 flex flex-wrap gap-2 text-xs">
              <Link
                href="/compare"
                className="text-slate-300 underline decoration-white/20 underline-offset-2 hover:text-white"
              >
                Compare recorded routes
              </Link>
              <Link
                href="/rates"
                className="text-slate-300 underline decoration-white/20 underline-offset-2 hover:text-white"
              >
                Quote rate trends
              </Link>
            </div>
          </article>
        </section>

        {swaps.length > 0 || bridges.length > 0 ? (
          <section className="mt-10">
            <div className="flex flex-wrap items-end justify-between gap-2">
              <div>
                <h2 className="text-base font-semibold text-white">
                  Compare {profile.name} on live routes
                </h2>
                <p className="mt-0.5 text-xs text-slate-500">
                  Open a route to compare {profile.name} against the other configured providers.
                </p>
              </div>
              <Link
                href="/swap"
                className="text-xs text-slate-400 underline decoration-white/20 underline-offset-2 hover:text-white"
              >
                All swap routes
              </Link>
            </div>
            <div className="mt-4 grid grid-cols-1 gap-3 sm:grid-cols-2 lg:grid-cols-3">
              {swaps.map((pair) => (
                <Link
                  key={pair.slug}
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
              ))}
              {bridges.map((route) => (
                <Link
                  key={route.slug}
                  href={bridgeRouteHref(route.slug)}
                  className="group flex items-center justify-between gap-3 rounded-2xl border border-white/[0.07] bg-white/[0.025] p-4 transition hover:border-[var(--brand-accent-border)] hover:bg-white/[0.05]"
                >
                  <span className="min-w-0">
                    <span className="block text-sm font-semibold text-white">
                      {route.fromChainName} → {route.toChainName}
                    </span>
                    <span className="mt-0.5 block truncate text-xs text-slate-500">
                      Bridge {route.fromLabel} to {route.toLabel}
                    </span>
                  </span>
                  <ArrowRightIcon className="h-4 w-4 shrink-0 text-slate-500 transition group-hover:text-[var(--brand-accent)]" />
                </Link>
              ))}
            </div>
          </section>
        ) : null}

        <section className="mt-10 rounded-2xl border border-white/[0.07] bg-white/[0.02] p-5 sm:p-6">
          <h2 className="text-base font-semibold text-white">
            {profile.name} FAQ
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
      </main>

      <footer className="mx-auto w-full max-w-6xl border-t border-white/[0.06] px-4 py-6 text-center text-[11px] leading-relaxed text-slate-600 sm:px-6">
        Provider profiles summarize observed SwapMesh data and public product behavior for
        transparency only, not as an endorsement or financial advice. Always verify current
        provider terms, limits and KYC requirements before transacting.
      </footer>
    </div>
  );
}
