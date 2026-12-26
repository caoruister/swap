import Link from "next/link";
import ProviderProfilePanel from "@/components/ProviderProfile";
import SiteHeader from "@/components/SiteHeader";
import { ArrowRightIcon, ShieldIcon, SparkIcon } from "@/components/icons";
import { DEFAULT_BRAND_NAME } from "@/lib/brand";
import { bridgeRouteHref, getBridgeRoute, type BridgeRoute } from "@/lib/bridgeRoutes";
import { localizedHref, t, type Locale } from "@/lib/i18n";
import {
  buildProviderFaq,
  providerCategory,
  providerDescription,
  providerFeatures,
  providerKindLabel,
  providerSettlement,
  providerTagline,
} from "@/lib/providerContent";
import { providerProfileHref, type ProviderProfile } from "@/lib/providers";
import { getSwapPair, swapPairHref, type SwapPair } from "@/lib/swapPairs";

const siteUrl = (
  process.env.NEXT_PUBLIC_SITE_URL?.trim() || "http://localhost:3000"
).replace(/\/$/, "");

export function providerProfileTitle(profile: ProviderProfile, locale: Locale): string {
  if (locale === "zh") {
    return t("zh", "pv.meta.titleSuffix", { name: profile.name });
  }
  return `${profile.name} rating, routes and swap quotes`;
}

export function providerProfileJsonLd(profile: ProviderProfile, locale: Locale) {
  const tr = (key: Parameters<typeof t>[1], vars?: Record<string, string | number>) =>
    t(locale, key, vars);
  const canonical = `${siteUrl}${localizedHref(locale, providerProfileHref(profile.slug))}`;
  const faq = buildProviderFaq(profile, locale);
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
            name: tr("nav.providers"),
            item: `${siteUrl}${localizedHref(locale, "/providers")}`,
          },
          {
            "@type": "ListItem",
            position: 3,
            name: profile.name,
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

export default function ProviderProfilePage({
  profile,
  locale,
}: {
  profile: ProviderProfile;
  locale: Locale;
}) {
  const tr = (key: Parameters<typeof t>[1], vars?: Record<string, string | number>) =>
    t(locale, key, vars);
  const faq = buildProviderFaq(profile, locale);
  const swaps = relatedSwaps(profile.relatedSwap);
  const bridges = relatedBridges(profile.relatedBridge);
  const isDirect = profile.kind === "direct";

  return (
    <div className="min-h-screen">
      <SiteHeader />

      <main className="mx-auto w-full max-w-6xl px-4 pb-16 pt-8 sm:px-6 sm:pt-10">
        <script
          type="application/ld+json"
          dangerouslySetInnerHTML={{ __html: providerProfileJsonLd(profile, locale) }}
        />

        <nav aria-label="Breadcrumb" className="text-[11px] text-slate-500">
          <Link href={localizedHref(locale, "/")} className="transition hover:text-white">
            {tr("dp.crumbHome")}
          </Link>
          <span className="mx-1.5 text-slate-700">/</span>
          <Link
            href={localizedHref(locale, "/providers")}
            className="transition hover:text-white"
          >
            {tr("nav.providers")}
          </Link>
          <span className="mx-1.5 text-slate-700">/</span>
          <span className="text-slate-400">{profile.name}</span>
        </nav>

        <header className="mt-6 grid grid-cols-1 gap-6 lg:grid-cols-[1.35fr_0.65fr] lg:items-start">
          <div>
            <div className="flex flex-wrap items-center gap-2">
              <span className="inline-flex items-center gap-2 rounded-full border border-[var(--brand-accent-border)] bg-[var(--brand-accent-soft)] px-3 py-1 text-[11px] font-medium uppercase tracking-[0.2em] text-[var(--brand-accent)]">
                <ShieldIcon className="h-3.5 w-3.5" />
                {providerCategory(profile, locale)}
              </span>
              <span
                className={`rounded-full border px-2.5 py-1 text-[11px] font-medium ${
                  isDirect
                    ? "border-amber-400/25 bg-amber-400/10 text-amber-200"
                    : "border-white/10 bg-white/[0.04] text-slate-300"
                }`}
              >
                {providerKindLabel(profile.kind, locale)}
              </span>
              <span className="rounded-full border border-white/10 bg-white/[0.04] px-2.5 py-1 text-[11px] text-slate-400">
                {isDirect ? tr("pv.badge.direct") : tr("pv.badge.wallet")}
              </span>
            </div>
            <h1 className="mt-5 text-balance text-3xl font-semibold tracking-tight text-white sm:text-4xl lg:text-5xl">
              {tr("pv.h1", { name: profile.name })}
            </h1>
            <p className="mt-4 max-w-3xl text-balance text-sm leading-relaxed text-slate-400 sm:text-base">
              {providerTagline(profile, locale)}
            </p>
            <p className="mt-3 max-w-3xl text-sm leading-relaxed text-slate-500">
              {providerDescription(profile, locale)}
            </p>
            <div className="mt-5 flex flex-wrap gap-2">
              <Link
                href={localizedHref(locale, isDirect ? "/direct" : "/")}
                className="brand-gradient brand-shadow inline-flex items-center gap-1.5 rounded-xl px-4 py-2 text-xs font-semibold text-[var(--brand-accent-contrast)] transition hover:brightness-110"
              >
                {isDirect ? tr("pv.cta.direct") : tr("pv.cta.compare")}
                <ArrowRightIcon className="h-3.5 w-3.5" />
              </Link>
              <a
                href={profile.websiteUrl}
                target="_blank"
                rel="noopener noreferrer"
                className="inline-flex items-center gap-1.5 rounded-xl border border-white/10 bg-white/[0.04] px-4 py-2 text-xs font-medium text-slate-300 transition hover:border-white/20 hover:text-white"
              >
                {tr("pv.cta.website")}
              </a>
              <Link
                href={localizedHref(locale, "/providers")}
                className="inline-flex items-center gap-1.5 rounded-xl border border-white/10 bg-white/[0.04] px-4 py-2 text-xs font-medium text-slate-300 transition hover:border-white/20 hover:text-white"
              >
                {tr("pv.cta.all")}
              </Link>
            </div>
          </div>

          <aside className="rounded-2xl border border-white/[0.07] bg-white/[0.025] p-5">
            <h2 className="text-sm font-semibold text-white">{tr("pv.glance.title")}</h2>
            <dl className="mt-3 space-y-3 text-xs">
              <div>
                <dt className="text-[10px] uppercase tracking-wide text-slate-600">
                  {tr("pv.glance.type")}
                </dt>
                <dd className="mt-0.5 text-slate-300">{providerCategory(profile, locale)}</dd>
              </div>
              <div>
                <dt className="text-[10px] uppercase tracking-wide text-slate-600">
                  {tr("pv.glance.mode")}
                </dt>
                <dd className="mt-0.5 text-slate-300">
                  {isDirect ? tr("pv.glance.modeDirect") : tr("pv.glance.modeWallet")}
                </dd>
              </div>
              <div>
                <dt className="text-[10px] uppercase tracking-wide text-slate-600">
                  {tr("pv.glance.chains")}
                </dt>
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
            <h2 className="text-sm font-semibold text-amber-100">{tr("pv.disclosure.title")}</h2>
            <p className="mt-2 max-w-4xl text-xs leading-relaxed text-amber-100/75">
              {providerSettlement(profile, locale)}
            </p>
            <div className="mt-3 flex flex-wrap gap-2 text-[11px]">
              <Link
                href={localizedHref(locale, "/direct")}
                className="rounded-full border border-amber-300/25 bg-amber-300/10 px-3 py-1 font-medium text-amber-100 transition hover:bg-amber-300/15"
              >
                {tr("pv.disclosure.directFlow")}
              </Link>
              <Link
                href={localizedHref(locale, "/developers")}
                className="rounded-full border border-amber-300/20 px-3 py-1 text-amber-100/80 transition hover:border-amber-300/40 hover:text-amber-50"
              >
                {tr("pv.disclosure.api")}
              </Link>
            </div>
          </section>
        ) : (
          <section className="mt-6 rounded-2xl border border-[var(--brand-accent-border)] bg-[var(--brand-accent-soft)] p-5">
            <h2 className="text-sm font-semibold text-white">{tr("pv.settlement.title")}</h2>
            <p className="mt-2 max-w-4xl text-xs leading-relaxed text-slate-400">
              {providerSettlement(profile, locale)}
            </p>
          </section>
        )}

        <ProviderProfilePanel slug={profile.slug} source={profile.source} />

        <section className="mt-8 grid grid-cols-1 gap-4 lg:grid-cols-3">
          <article className="rounded-2xl border border-white/[0.07] bg-white/[0.025] p-5">
            <div className="flex h-9 w-9 items-center justify-center rounded-xl border border-[var(--brand-accent-border)] bg-[var(--brand-accent-soft)] text-[var(--brand-accent)]">
              <SparkIcon className="h-4 w-4" />
            </div>
            <h2 className="mt-3 text-sm font-semibold text-white">{tr("pv.normalizes.title")}</h2>
            <ul className="mt-2 space-y-2 text-xs leading-relaxed text-slate-500">
              {providerFeatures(profile, locale).map((feature) => (
                <li key={feature}>{feature}</li>
              ))}
              <li>{tr("pv.normalizes.extra")}</li>
            </ul>
          </article>

          <article className="rounded-2xl border border-white/[0.07] bg-white/[0.025] p-5">
            <h2 className="text-sm font-semibold text-white">{tr("pv.score.title")}</h2>
            <p className="mt-2 text-xs leading-relaxed text-slate-500">
              {tr("pv.score.body", { brand: DEFAULT_BRAND_NAME })}
            </p>
            <Link
              href={localizedHref(locale, "/providers")}
              className="mt-3 inline-flex items-center gap-1 text-xs font-medium text-slate-300 underline decoration-white/20 underline-offset-2 hover:text-white"
            >
              {tr("pv.score.link")}
              <ArrowRightIcon className="h-3.5 w-3.5" />
            </Link>
          </article>

          <article className="rounded-2xl border border-white/[0.07] bg-white/[0.025] p-5">
            <h2 className="text-sm font-semibold text-white">{tr("pv.commit.title")}</h2>
            <p className="mt-2 text-xs leading-relaxed text-slate-500">{tr("pv.commit.body")}</p>
            <div className="mt-3 flex flex-wrap gap-2 text-xs">
              <Link
                href={localizedHref(locale, "/compare")}
                className="text-slate-300 underline decoration-white/20 underline-offset-2 hover:text-white"
              >
                {tr("pv.commit.compare")}
              </Link>
              <Link
                href={localizedHref(locale, "/rates")}
                className="text-slate-300 underline decoration-white/20 underline-offset-2 hover:text-white"
              >
                {tr("pv.commit.rates")}
              </Link>
            </div>
          </article>
        </section>

        {swaps.length > 0 || bridges.length > 0 ? (
          <section className="mt-10">
            <div className="flex flex-wrap items-end justify-between gap-2">
              <div>
                <h2 className="text-base font-semibold text-white">
                  {tr("pv.routes.title", { name: profile.name })}
                </h2>
                <p className="mt-0.5 text-xs text-slate-500">
                  {tr("pv.routes.note", { name: profile.name })}
                </p>
              </div>
              <Link
                href={localizedHref(locale, "/swap")}
                className="text-xs text-slate-400 underline decoration-white/20 underline-offset-2 hover:text-white"
              >
                {tr("pv.routes.all")}
              </Link>
            </div>
            <div className="mt-4 grid grid-cols-1 gap-3 sm:grid-cols-2 lg:grid-cols-3">
              {swaps.map((pair) => (
                <Link
                  key={pair.slug}
                  href={localizedHref(locale, swapPairHref(pair.slug))}
                  className="group flex items-center justify-between gap-3 rounded-2xl border border-white/[0.07] bg-white/[0.025] p-4 transition hover:border-[var(--brand-accent-border)] hover:bg-white/[0.05]"
                >
                  <span className="min-w-0">
                    <span className="block text-sm font-semibold text-white">
                      {pair.fromLabel} → {pair.toLabel}
                    </span>
                    <span className="mt-0.5 block truncate text-xs text-slate-500">
                      {tr("spi.pairLabel", {
                        from: pair.fromChainName,
                        to: pair.toChainName,
                      })}
                    </span>
                  </span>
                  <ArrowRightIcon className="h-4 w-4 shrink-0 text-slate-500 transition group-hover:text-[var(--brand-accent)]" />
                </Link>
              ))}
              {bridges.map((route) => (
                <Link
                  key={route.slug}
                  href={localizedHref(locale, bridgeRouteHref(route.slug))}
                  className="group flex items-center justify-between gap-3 rounded-2xl border border-white/[0.07] bg-white/[0.025] p-4 transition hover:border-[var(--brand-accent-border)] hover:bg-white/[0.05]"
                >
                  <span className="min-w-0">
                    <span className="block text-sm font-semibold text-white">
                      {route.fromChainName} → {route.toChainName}
                    </span>
                    <span className="mt-0.5 block truncate text-xs text-slate-500">
                      {tr("pv.routes.bridgeSub", {
                        from: route.fromLabel,
                        to: route.toLabel,
                      })}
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
            {tr("pv.faq.title", { name: profile.name })}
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
        {tr("pv.footer")}
      </footer>
    </div>
  );
}
