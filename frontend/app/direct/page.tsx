import type { Metadata } from "next";
import Link from "next/link";
import SiteHeader from "@/components/SiteHeader";
import DirectSwapWidget from "@/components/DirectSwapWidget";
import { RouteIcon, ShieldIcon, SparkIcon } from "@/components/icons";
import { DEFAULT_BRAND_NAME } from "@/lib/brand";

const siteUrl = (
  process.env.NEXT_PUBLIC_SITE_URL?.trim() || "http://localhost:3000"
).replace(/\/$/, "");

export const metadata: Metadata = {
  title: "Direct Crypto Swap Without a Wallet",
  description:
    "Compare direct transfer crypto swap providers, create a deposit order and track settlement without connecting a wallet. Built for hardware wallets and exchange withdrawals.",
  alternates: { canonical: "/direct" },
  openGraph: {
    type: "website",
    title: "Direct Crypto Swap Without a Wallet",
    description:
      "Compare direct transfer providers and swap from a hardware wallet or exchange withdrawal without connecting a wallet.",
    url: "/direct",
  },
};

const STEPS = [
  {
    title: "1. Compare transfer quotes",
    description:
      "Enter the pair, amount and recipient address. Compare direct transfer providers by output amount, limits, KYC requirements and refund policy — no wallet connection required.",
    icon: RouteIcon,
  },
  {
    title: "2. Create an order and send funds",
    description:
      "Create a deposit order to get a provider deposit address, optional memo/tag, exact amount and expiry. Send funds from a hardware wallet, exchange withdrawal or any other wallet.",
    icon: SparkIcon,
  },
  {
    title: "3. Track settlement to the recipient",
    description:
      "The provider detects the deposit, converts the asset and sends the output to the recipient address. Refresh the order to follow status, payout transaction hash or refund details.",
    icon: ShieldIcon,
  },
];

const DISCLOSURES = [
  "Direct transfer orders are custodial while in progress: funds are sent to a third-party provider's temporary deposit address and released to the recipient after the provider completes the swap.",
  "Refund rules, KYC requirements, supported regions and limits vary by provider. Review the provider terms before sending funds.",
  "Send only the exact asset, network and amount shown in the deposit instructions. Sending a different asset or network can result in permanent loss.",
];

const FAQ = [
  {
    question: "What is a direct transfer swap?",
    answer:
      "A direct transfer swap does not ask you to connect a wallet or sign a transaction. Instead, you create an order and send funds to a temporary third-party provider deposit address; the provider converts the asset and sends the output to your recipient address.",
  },
  {
    question: "When should I use direct transfer instead of a wallet swap?",
    answer:
      "Direct transfer is useful when you cannot or do not want to connect a wallet, for example when sending from a hardware wallet, an exchange withdrawal or a separate device. Wallet swaps remain available for same-chain DEX and cross-chain bridge routes that require wallet signatures.",
  },
  {
    question: "Are direct transfer orders non-custodial?",
    answer:
      "No. Direct transfer orders are custodial while the provider processes them: the deposit address belongs to the provider and the funds are held there until the swap completes. SwapMesh does not take custody of funds itself, but the third-party provider does.",
  },
  {
    question: "Why do some direct transfer providers require KYC?",
    answer:
      "Instant exchange providers may require identity verification for certain amounts, regions or assets. Each quote shows KYC requirements and a rating when the provider supplies them, along with refund terms so you can compare before creating an order.",
  },
];

const faqJsonLd = JSON.stringify({
  "@context": "https://schema.org",
  "@graph": [
    {
      "@type": "WebPage",
      headline: "Direct Crypto Swap Without a Wallet",
      description:
        "Compare direct transfer crypto swap providers, create a deposit order and track settlement without connecting a wallet.",
      url: `${siteUrl}/direct`,
    },
    {
      "@type": "FAQPage",
      mainEntity: FAQ.map((item) => ({
        "@type": "Question",
        name: item.question,
        acceptedAnswer: { "@type": "Answer", text: item.answer },
      })),
    },
  ],
}).replace(/</g, "\\u003c");

export default function DirectPage() {
  return (
    <div className="min-h-screen">
      <script
        type="application/ld+json"
        dangerouslySetInnerHTML={{ __html: faqJsonLd }}
      />
      <SiteHeader />

      <main className="mx-auto w-full max-w-6xl px-4 pb-16 pt-8 sm:px-6 sm:pt-10">
        <nav aria-label="Breadcrumb" className="text-[11px] text-slate-500">
          <Link href="/" className="transition hover:text-white">
            Home
          </Link>
          <span className="mx-1.5 text-slate-700">/</span>
          <span className="text-slate-400">Direct swap</span>
        </nav>

        <header className="mt-6 max-w-3xl">
          <span className="inline-flex items-center gap-2 rounded-full border border-[var(--brand-accent-border)] bg-[var(--brand-accent-soft)] px-3 py-1 text-[11px] font-medium uppercase tracking-[0.2em] text-[var(--brand-accent)]">
            <SparkIcon className="h-3.5 w-3.5" />
            No wallet connection
          </span>
          <h1 className="mt-5 text-3xl font-semibold tracking-tight text-white sm:text-4xl">
            Direct swap without a wallet
          </h1>
          <p className="mt-3 text-sm leading-relaxed text-slate-400 sm:text-base">
            {DEFAULT_BRAND_NAME} compares direct transfer providers that accept funds at a
            temporary deposit address and deliver the output to your recipient address. Useful
            for hardware wallets, exchange withdrawals and cross-ecosystem routes where wallet
            signing is not practical.
          </p>
          <div className="mt-5 flex flex-wrap gap-2">
            <Link
              href="/"
              className="rounded-xl border border-white/10 bg-white/[0.04] px-4 py-2 text-xs font-medium text-slate-300 transition hover:border-white/20 hover:text-white"
            >
              Wallet swap
            </Link>
            <Link
              href="/providers"
              className="rounded-xl border border-white/10 bg-white/[0.04] px-4 py-2 text-xs font-medium text-slate-300 transition hover:border-white/20 hover:text-white"
            >
              Provider ratings
            </Link>
            <Link
              href="/developers"
              className="rounded-xl border border-white/10 bg-white/[0.04] px-4 py-2 text-xs font-medium text-slate-300 transition hover:border-white/20 hover:text-white"
            >
              Direct transfer API
            </Link>
          </div>
        </header>

        <div className="mt-8">
          <DirectSwapWidget />
        </div>

        <section className="mt-12 grid grid-cols-1 gap-4 sm:grid-cols-3">
          {STEPS.map(({ title, description, icon: Icon }) => (
            <article
              key={title}
              className="rounded-2xl border border-white/[0.07] bg-white/[0.025] p-4"
            >
              <div className="flex h-9 w-9 items-center justify-center rounded-xl border border-[var(--brand-accent-border)] bg-[var(--brand-accent-soft)] text-[var(--brand-accent)]">
                <Icon className="h-4 w-4" />
              </div>
              <h2 className="mt-3 text-sm font-semibold text-white">{title}</h2>
              <p className="mt-1.5 text-xs leading-relaxed text-slate-500">{description}</p>
            </article>
          ))}
        </section>

        <section className="mt-10 rounded-2xl border border-amber-400/15 bg-amber-400/[0.04] p-5 sm:p-6">
          <h2 className="text-base font-semibold text-amber-100/90">
            What to know before you send
          </h2>
          <ul className="mt-3 list-disc space-y-2 pl-4 text-xs leading-relaxed text-amber-200/80">
            {DISCLOSURES.map((item) => (
              <li key={item}>{item}</li>
            ))}
            <li>
              Direct transfer orders are not atomic: the deposit, conversion and payout are
              separate steps handled by the provider.
            </li>
          </ul>
        </section>

        <section className="mt-10 rounded-2xl border border-white/[0.07] bg-white/[0.02] p-5 sm:p-6">
          <h2 className="text-base font-semibold text-white">Direct swap FAQ</h2>
          <dl className="mt-4 grid grid-cols-1 gap-4 sm:grid-cols-2">
            {FAQ.map((item) => (
              <div key={item.question}>
                <dt className="text-sm font-medium text-slate-200">{item.question}</dt>
                <dd className="mt-1 text-xs leading-relaxed text-slate-500">{item.answer}</dd>
              </div>
            ))}
          </dl>
        </section>
      </main>

      <footer className="mx-auto w-full max-w-6xl border-t border-white/[0.06] px-4 py-6 text-center text-[11px] leading-relaxed text-slate-600 sm:px-6">
        Direct transfer orders are processed by third-party providers. Always verify the
        deposit address, asset, network, memo, amount and refund policy before sending funds.
      </footer>
    </div>
  );
}
