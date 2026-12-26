import type { Metadata } from "next";
import Link from "next/link";
import BenchmarkWorkspace from "@/components/BenchmarkWorkspace";
import SiteHeader from "@/components/SiteHeader";
import { ArrowRightIcon, SearchIcon, ShieldIcon, SparkIcon } from "@/components/icons";
import { P0_BENCHMARK_ROUTES } from "@/lib/benchmarkRoutes";
import { DEFAULT_BRAND_NAME } from "@/lib/brand";
import { swapPairHref } from "@/lib/swapPairs";

export const metadata: Metadata = {
  title: "Wallet vs SwapMesh benchmark",
  description:
    "Compare same-pair, same-amount, same-time crypto swap quotes from OKX, MetaMask, Trust Wallet and Phantom against SwapMesh's best wallet and direct-transfer routes.",
  alternates: { canonical: "/benchmark" },
  openGraph: {
    type: "website",
    title: "Wallet vs SwapMesh benchmark",
    description:
      "Observed wallet quotes compared with SwapMesh's best cross-chain and direct-transfer quotes. Anonymous samples, transparent methodology.",
    url: "/benchmark",
  },
  twitter: {
    card: "summary",
    title: "Wallet vs SwapMesh benchmark",
    description:
      "Observed wallet quotes compared with SwapMesh's best cross-chain and direct-transfer quotes.",
  },
};

const FAQ = [
  {
    question: "What is the SwapMesh wallet benchmark?",
    answer:
      "It records the output a wallet shows for a swap (for example OKX Wallet, MetaMask, Trust Wallet or Phantom) and compares it with SwapMesh's best executable quote for the same pair, amount and time. SwapMesh best considers both wallet-signed routes and direct-transfer providers.",
  },
  {
    question: "How are samples captured?",
    answer:
      "Use the wallet quote comparator on this page: enter the route, amount and the output your wallet displays, then compare it with SwapMesh's live quotes. You can optionally add the result as an anonymous sample. Samples can also be captured with the wallet-benchmark script or the admin capture form.",
  },
  {
    question: "Do I need to connect a wallet?",
    answer:
      "No. The comparator never asks for a wallet connection, address or signature. You open your wallet separately, read the quote it shows, and type only the wallet label and displayed output amount.",
  },
  {
    question: "Are wallet addresses or user identities stored?",
    answer:
      "No. Samples contain only a generic wallet label, chain/token identifiers, amount, observed output amounts, provider names and timestamp. No wallet address, email, account ID or IP is stored with the sample.",
  },
  {
    question: "Why can wallet quotes differ from SwapMesh?",
    answer:
      "Wallets can choose their own routing, fees, slippage defaults, KYC or regional restrictions. SwapMesh compares multiple cross-chain aggregators and direct-transfer providers and shows the executable output, fees, ETA and risk flags for each route. Wallet quotes also vary by account tier, region and time, so samples are directional evidence rather than a guarantee for every user.",
  },
  {
    question: "When does the benchmark show a winner?",
    answer:
      "A positive difference means SwapMesh showed a higher output than the wallet quote. Samples with no executable comparison quote are still recorded but excluded from averages. SwapMesh reports sample counts and averages alongside each result so insufficient data never looks like a proven advantage.",
  },
  {
    question: "What does the provider spread panel show?",
    answer:
      "It summarizes SwapMesh's recorded quote history: how many providers competed on each route, which provider won, and the average spread between the best and worst executable quote. It is provider-level evidence rather than a wallet quote sample, and it updates automatically as quote history accumulates.",
  },
];

function formatJsonLd() {
  const siteUrl = (
    process.env.NEXT_PUBLIC_SITE_URL?.trim() || "http://localhost:3000"
  ).replace(/\/$/, "");
  const canonical = `${siteUrl}/benchmark`;
  return JSON.stringify({
    "@context": "https://schema.org",
    "@graph": [
      {
        "@type": "BreadcrumbList",
        itemListElement: [
          { "@type": "ListItem", position: 1, name: DEFAULT_BRAND_NAME, item: `${siteUrl}/` },
          { "@type": "ListItem", position: 2, name: "Benchmark", item: canonical },
        ],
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
}

export default function BenchmarkPage() {
  return (
    <div className="min-h-screen">
      <SiteHeader />
      <main className="mx-auto w-full max-w-6xl px-4 pb-16 pt-8 sm:px-6 sm:pt-10">
        <script
          type="application/ld+json"
          dangerouslySetInnerHTML={{ __html: formatJsonLd() }}
        />

        <nav aria-label="Breadcrumb" className="text-[11px] text-slate-500">
          <Link href="/" className="transition hover:text-white">
            Home
          </Link>
          <span className="mx-1.5 text-slate-700">/</span>
          <span className="text-slate-400">Benchmark</span>
        </nav>

        <header className="mt-6 max-w-3xl">
          <span className="inline-flex items-center gap-2 rounded-full border border-[var(--brand-accent-border)] bg-[var(--brand-accent-soft)] px-3 py-1 text-[11px] font-medium uppercase tracking-[0.2em] text-[var(--brand-accent)]">
            <SearchIcon className="h-3.5 w-3.5" />
            Wallet transparency benchmark
          </span>
          <h1 className="mt-5 text-balance text-3xl font-semibold tracking-tight text-white sm:text-4xl">
            Wallet vs SwapMesh benchmark
          </h1>
          <p className="mt-3 text-sm leading-relaxed text-slate-400 sm:text-base">
            Same pair, same amount, same time: observe a quote in your wallet and compare it
            with SwapMesh&apos;s best executable cross-chain and direct-transfer routes. Every
            result shows sample counts, capture method and the exact difference.
          </p>
        </header>

        <BenchmarkWorkspace />

        <section className="mt-10 grid grid-cols-1 gap-4 lg:grid-cols-3">
          <article className="rounded-2xl border border-white/[0.07] bg-white/[0.025] p-5">
            <div className="flex h-9 w-9 items-center justify-center rounded-xl border border-[var(--brand-accent-border)] bg-[var(--brand-accent-soft)] text-[var(--brand-accent)]">
              <SparkIcon className="h-4 w-4" />
            </div>
            <h2 className="mt-3 text-sm font-semibold text-white">
              Same pair, same amount, same time
            </h2>
            <p className="mt-2 text-xs leading-relaxed text-slate-500">
              Capture the amount your wallet displays for the destination token, then let the
              benchmark fetch the current SwapMesh wallet-signed and direct-transfer quotes for
              that exact route and amount.
            </p>
          </article>
          <article className="rounded-2xl border border-white/[0.07] bg-white/[0.025] p-5">
            <h2 className="text-sm font-semibold text-white">Wallet-signed vs direct transfer</h2>
            <p className="mt-2 text-xs leading-relaxed text-slate-500">
              Wallets usually favor same-ecosystem DEX routes. SwapMesh also compares
              cross-chain aggregators and direct-transfer providers, so cross-ecosystem pairs
              can have a different best route than the wallet shows.
            </p>
          </article>
          <article className="rounded-2xl border border-white/[0.07] bg-white/[0.025] p-5">
            <div className="flex h-9 w-9 items-center justify-center rounded-xl border border-[var(--brand-accent-border)] bg-[var(--brand-accent-soft)] text-[var(--brand-accent)]">
              <ShieldIcon className="h-4 w-4" />
            </div>
            <h2 className="mt-3 text-sm font-semibold text-white">Anonymous by design</h2>
            <p className="mt-2 text-xs leading-relaxed text-slate-500">
              Samples contain a wallet label (for example okx, metamask, trust or phantom),
              route, amount, observed outputs and timestamp. No wallet address, account ID,
              email or IP is stored with a sample.
            </p>
          </article>
        </section>

        <section className="mt-10 grid grid-cols-1 gap-4 lg:grid-cols-2">
          <article className="rounded-2xl border border-white/[0.07] bg-white/[0.025] p-5 sm:p-6">
            <h2 className="text-base font-semibold text-white">How to capture a sample</h2>
            <p className="mt-2 text-xs leading-relaxed text-slate-500">
              Use the comparator above for a quick check, or run the benchmark script against
              the SwapMesh API. Worksheet mode writes a grid for every benchmark route, amount
              tier and wallet; fill in the wallet outputs and batch import mode submits them all.
            </p>
            <pre className="mt-3 overflow-x-auto rounded-xl border border-white/[0.07] bg-black/30 p-3 font-mono text-[11px] leading-relaxed text-slate-300">
{`# 1. write a capture worksheet (routes x amounts x wallets)
WORKSHEET_FILE=wallet-benchmark.tsv ./scripts/wallet-benchmark.sh

# 2. fill wallet_amount_out from your wallet, then submit every row
BASE_URL=https://swapmesh.best/api \\
  BATCH_FILE=wallet-benchmark.tsv \\
  ADMIN_TOKEN=... SUBMIT=1 \\
  ./scripts/wallet-benchmark.sh

# progress toward the 100-sample goal
BASE_URL=https://swapmesh.best/api SUMMARY=1 \\
  ./scripts/wallet-benchmark.sh`}
            </pre>
            <div className="mt-3 flex flex-wrap gap-3 text-xs">
              <Link
                href="/admin"
                className="inline-flex items-center gap-1 font-medium text-slate-300 underline decoration-white/20 underline-offset-2 hover:text-white"
              >
                Capture in Admin
                <ArrowRightIcon className="h-3.5 w-3.5" />
              </Link>
              <Link
                href="/developers"
                className="text-slate-300 underline decoration-white/20 underline-offset-2 hover:text-white"
              >
                Benchmark API docs
              </Link>
            </div>
          </article>

          <article className="rounded-2xl border border-white/[0.07] bg-white/[0.025] p-5 sm:p-6">
            <h2 className="text-base font-semibold text-white">P0 route matrix</h2>
            <p className="mt-2 text-xs leading-relaxed text-slate-500">
              Benchmark these cross-ecosystem routes first; each route opens the live swap
              comparison page.
            </p>
            <div className="mt-3 grid grid-cols-1 gap-2 sm:grid-cols-2">
              {P0_BENCHMARK_ROUTES.map((route) => (
                <Link
                  key={route.id}
                  href={swapPairHref(route.swapSlug)}
                  className="group flex items-center justify-between gap-2 rounded-xl border border-white/[0.06] bg-white/[0.02] px-3 py-2 text-xs text-slate-300 transition hover:border-[var(--brand-accent-border)] hover:text-white"
                >
                  {route.label}
                  <ArrowRightIcon className="h-3.5 w-3.5 shrink-0 text-slate-600 transition group-hover:text-[var(--brand-accent)]" />
                </Link>
              ))}
            </div>
            <p className="mt-3 text-[11px] leading-relaxed text-slate-600">
              Wallet quotes vary by account tier, region, default slippage and selected network.
              Manual captures are point-in-time observations, not a guarantee of the quote every
              user will see.
            </p>
          </article>
        </section>

        <section className="mt-10 rounded-2xl border border-white/[0.07] bg-white/[0.02] p-5 sm:p-6">
          <h2 className="text-base font-semibold text-white">Benchmark FAQ</h2>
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
        Benchmark samples are point-in-time observations for transparency, not financial
        advice or a guarantee of future quotes. Verify fees, limits, KYC and risks with each
        provider before transacting.
      </footer>
    </div>
  );
}
