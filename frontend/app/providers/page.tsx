import type { Metadata } from "next";
import Link from "next/link";
import SiteHeader from "@/components/SiteHeader";
import ProviderDirectory from "@/components/ProviderDirectory";
import { ShieldIcon, SparkIcon } from "@/components/icons";
import { DEFAULT_BRAND_NAME } from "@/lib/brand";

export const metadata: Metadata = {
  title: "Crypto Exchange Providers",
  description:
    "Compare crypto swap and bridge providers by historical success, safety, quote accuracy, refund handling, arrival speed and API stability.",
  alternates: { canonical: "/providers" },
  openGraph: {
    type: "website",
    title: "Crypto Exchange Providers",
    description:
      "Evidence-based provider credit ratings for crypto swap and cross-chain bridge providers.",
    url: "/providers",
  },
};

const FAQ = [
  {
    question: "How are provider ratings calculated?",
    answer:
      "Ratings combine tracked swap outcomes, quote risk signals and provider API stability. Weights are 25% transaction success, 25% safety record, 20% quoted-vs-received accuracy, 15% refund handling, 10% arrival speed and 5% API stability.",
  },
  {
    question: "Why do some providers show as unrated?",
    answer:
      "A provider receives a numeric score and letter grade only when at least 60% of the rating weight is backed by real observations. Otherwise it is shown as unrated with its per-dimension sample counts, so missing data never looks like a high score.",
  },
  {
    question: "How are direct transfer providers scored?",
    answer:
      "Direct providers use the same six dimensions. Because every direct transfer is custodial and non-atomic while in progress, those expected disclosures cap the safety dimension at 75 instead of zeroing it; provider-specific signals such as high KYC requirements or floating-rate quotes lower it further. Non-terminal orders are refreshed in the background so completed, failed, refunded, expired, drift and arrival-time evidence accumulates even if the user closes the browser.",
  },
  {
    question: "What happens when a provider has a security issue?",
    answer:
      "Providers with a known major security risk are disabled rather than scored. Disabled providers are excluded from quoting and shown here as disabled.",
  },
  {
    question: "Does provider rating replace route comparison?",
    answer:
      "No. Provider rating is an additional transparency signal. Every quote still shows normalized output, fees, ETA, minimum received, risk flags and route steps so you can compare the real cost before signing.",
  },
];

export default function ProvidersPage() {
  return (
    <div className="min-h-screen">
      <SiteHeader />

      <main className="mx-auto w-full max-w-6xl px-4 pb-16 pt-8 sm:px-6 sm:pt-10">
        <nav aria-label="Breadcrumb" className="text-[11px] text-slate-500">
          <Link href="/" className="transition hover:text-white">
            Home
          </Link>
          <span className="mx-1.5 text-slate-700">/</span>
          <span className="text-slate-400">Providers</span>
        </nav>

        <header className="mt-6 max-w-3xl">
          <span className="inline-flex items-center gap-2 rounded-full border border-[var(--brand-accent-border)] bg-[var(--brand-accent-soft)] px-3 py-1 text-[11px] font-medium uppercase tracking-[0.2em] text-[var(--brand-accent)]">
            <ShieldIcon className="h-3.5 w-3.5" />
            Provider transparency
          </span>
          <h1 className="mt-5 text-3xl font-semibold tracking-tight text-white sm:text-4xl">
            Crypto exchange providers
          </h1>
          <p className="mt-3 text-sm leading-relaxed text-slate-400 sm:text-base">
            {DEFAULT_BRAND_NAME} rates swap and bridge providers with real observed data:
            completed transactions, quote risk signals, quoted-vs-received accuracy, refund
            handling, actual arrival speed and API stability.
          </p>
        </header>

        <ProviderDirectory />

        <section className="mt-12 grid grid-cols-1 gap-4 lg:grid-cols-3">
          <article className="rounded-2xl border border-white/[0.07] bg-white/[0.025] p-5">
            <div className="flex h-9 w-9 items-center justify-center rounded-xl border border-[var(--brand-accent-border)] bg-[var(--brand-accent-soft)] text-[var(--brand-accent)]">
              <SparkIcon className="h-4 w-4" />
            </div>
            <h2 className="mt-3 text-sm font-semibold text-white">Evidence over marketing</h2>
            <p className="mt-2 text-xs leading-relaxed text-slate-500">
              Providers are not ranked by paid placement. Ratings come from tracked swap
              outcomes, quote history and provider operation metrics, and each dimension shows
              its sample size and detail.
            </p>
          </article>
          <article className="rounded-2xl border border-white/[0.07] bg-white/[0.025] p-5">
            <h2 className="text-sm font-semibold text-white">Understand the six dimensions</h2>
            <ul className="mt-3 space-y-2 text-xs leading-relaxed text-slate-500">
              <li>Historical transaction success — 25%</li>
              <li>
                Safety record from quote risk signals — 25% (direct providers are capped for
                expected custody/non-atomic disclosures and penalized for provider-specific flags)
              </li>
              <li>Quoted vs received accuracy — 20%</li>
              <li>Refund and exception handling — 15%</li>
              <li>Actual arrival speed — 10%</li>
              <li>API stability — 5%</li>
            </ul>
          </article>
          <article className="rounded-2xl border border-white/[0.07] bg-white/[0.025] p-5">
            <h2 className="text-sm font-semibold text-white">Compare before you swap</h2>
            <p className="mt-2 text-xs leading-relaxed text-slate-500">
              Use the live{" "}
              <Link href="/" className="text-slate-300 underline hover:text-white">
                swap widget
              </Link>
              , browse{" "}
              <Link href="/swap" className="text-slate-300 underline hover:text-white">
                swap routes
              </Link>{" "}
              or{" "}
              <Link href="/bridge" className="text-slate-300 underline hover:text-white">
                bridge routes
              </Link>
              , and review recorded{" "}
              <Link href="/rates" className="text-slate-300 underline hover:text-white">
                quote rates
              </Link>
              .
            </p>
          </article>
        </section>

        <section className="mt-10 rounded-2xl border border-white/[0.07] bg-white/[0.02] p-5 sm:p-6">
          <h2 className="text-base font-semibold text-white">Provider rating FAQ</h2>
          <dl className="mt-4 grid grid-cols-1 gap-4 sm:grid-cols-2">
            {FAQ.map((item) => (
              <div key={item.question}>
                <dt className="text-sm font-medium text-slate-200">{item.question}</dt>
                <dd className="mt-1 text-xs leading-relaxed text-slate-500">
                  {item.answer}
                </dd>
              </div>
            ))}
          </dl>
        </section>
      </main>

      <footer className="mx-auto w-full max-w-6xl border-t border-white/[0.06] px-4 py-6 text-center text-[11px] leading-relaxed text-slate-600 sm:px-6">
        Provider ratings are based on observed in-process data and are provided for
        transparency only, not as an endorsement or financial advice.
      </footer>
    </div>
  );
}
