import type { Metadata } from "next";
import Link from "next/link";
import SiteHeader from "@/components/SiteHeader";
import { ArrowRightIcon, RouteIcon, ShieldIcon, SparkIcon } from "@/components/icons";
import { DEFAULT_BRAND_NAME } from "@/lib/brand";

const siteUrl = (
  process.env.NEXT_PUBLIC_SITE_URL?.trim() || "http://localhost:3000"
).replace(/\/$/, "");

export const metadata: Metadata = {
  title: "Crypto Swap API & Widget SDK",
  description:
    "Integrate cross-chain swap quotes, transaction building, tracking, provider ratings and price alerts with the SwapMesh open API and embeddable widget SDK.",
  alternates: { canonical: "/developers" },
  openGraph: {
    type: "website",
    title: "Crypto Swap API & Widget SDK",
    description:
      "Open API and embeddable swap widget SDK for cross-chain quotes, execution and provider transparency.",
    url: "/developers",
  },
};

interface Endpoint {
  method: string;
  path: string;
  summary: string;
}

const ENDPOINTS: Endpoint[] = [
  {
    method: "GET",
    path: "/v1/chains",
    summary: "Supported chain registry (EVM, Solana, Bitcoin, Tron) with CAIP-2 ids and aliases.",
  },
  {
    method: "GET",
    path: "/v1/tokens",
    summary: "Curated tokens per chain, filterable by symbol, address or search query.",
  },
  {
    method: "POST",
    path: "/v1/quotes",
    summary:
      "Aggregated normalized quotes with routing strategies, fees, ETA, risk flags and best quote.",
  },
  {
    method: "POST",
    path: "/v1/quotes/split",
    summary:
      "Plan a non-atomic split route: 2-4 legs, each with its own best executable quote, compared with the best direct quote.",
  },
  {
    method: "POST",
    path: "/v1/quotes/multihop",
    summary:
      "Plan non-atomic multi-hop routes through intermediate hub assets and compare them with the best direct quote.",
  },
  {
    method: "POST",
    path: "/v1/swap/build",
    summary: "Build unsigned EVM or Solana transaction payloads for a selected quote.",
  },
  {
    method: "POST",
    path: "/v1/swap/track",
    summary: "Register a broadcast swap for status tracking (idempotent per sender/tx hash).",
  },
  {
    method: "GET",
    path: "/v1/swap/status",
    summary: "Normalized status across LI.FI, Rango, Bungee, Relay, Jupiter, OKX DEX and ParaSwap.",
  },
  {
    method: "GET",
    path: "/v1/swap/history",
    summary: "Recent tracked swaps for a wallet address.",
  },
  {
    method: "GET",
    path: "/v1/direct/providers",
    summary:
      "Configured direct transfer (deposit address) providers with custodial and disclosure metadata.",
  },
  {
    method: "POST",
    path: "/v1/direct/quotes",
    summary:
      "Compare direct transfer quotes without a wallet connection: output, limits, KYC, refund policy and disclosures.",
  },
  {
    method: "POST",
    path: "/v1/direct/orders",
    summary:
      "Create a custodial direct transfer order: temporary deposit address, memo/tag, exact amount and expiry.",
  },
  {
    method: "GET",
    path: "/v1/direct/orders",
    summary:
      "Get or refresh a direct transfer order status (awaiting_deposit, confirming, processing, completed, failed, expired, refunded).",
  },
  {
    method: "GET",
    path: "/v1/quotes/history",
    summary: "Sanitized multi-provider quote snapshots (no wallet addresses or raw payloads).",
  },
  {
    method: "GET",
    path: "/v1/quotes/stats",
    summary: "Provider comparison stats: win rate, average output, average ETA and spread.",
  },
  {
    method: "GET",
    path: "/v1/quotes/trend",
    summary:
      "Time-bucketed historical quote output trend: highest, average, lowest, spread and best provider.",
  },
  {
    method: "GET",
    path: "/v1/providers/score",
    summary: "Evidence-based provider credit ratings with explicit unrated handling.",
  },
  {
    method: "GET",
    path: "/v1/providers/health",
    summary: "Observed provider operation counts, error counts and latency summaries.",
  },
  {
    method: "POST",
    path: "/v1/alerts",
    summary: "Create anonymous price/route alerts with amount, rate, fee and ETA conditions.",
  },
  {
    method: "GET",
    path: "/v1/alerts",
    summary: "Fetch alert status, last check result and notifications by id.",
  },
  {
    method: "GET",
    path: "/v1/benchmark/summary",
    summary:
      "Anonymized wallet-vs-SwapMesh quote benchmark totals, wallet/pair aggregates and recent samples.",
  },
  {
    method: "POST",
    path: "/v1/benchmark/compare",
    summary:
      "Compare an observed wallet quote with SwapMesh live wallet-signed and direct-transfer quotes without storing a sample.",
  },
  {
    method: "POST",
    path: "/v1/benchmark/samples",
    summary:
      "Store an anonymous community benchmark sample after validating it against live SwapMesh quotes.",
  },
  {
    method: "GET",
    path: "/v1/config",
    summary: "Public non-secret platform configuration (providers, fees, limits).",
  },
];

const FAQ = [
  {
    question: "Do I need an API key to use the quote endpoints?",
    answer:
      "By default the public endpoints are usable without a key and are rate limited per client IP. Deployments can require API keys (X-API-Key or Authorization: Bearer) and per-key quotas; responses include X-RateLimit-Limit and X-RateLimit-Remaining headers.",
  },
  {
    question: "Does the API hold funds or private keys?",
    answer:
      "No. The API is non-custodial: it returns unsigned transaction payloads and never receives private keys, seed phrases or signatures. Signing happens in the user's wallet.",
  },
  {
    question: "Can I white-label the swap widget?",
    answer:
      "Yes. The embeddable widget at /embed supports presets, brand name, logo, accent colors, disclaimer and transparent options, plus a cross-origin postMessage SDK at /embed.js. You can also disable the panel or use the API directly.",
  },
  {
    question: "Where is the machine-readable API contract?",
    answer:
      "The OpenAPI 3.1 contract is published at /openapi.yaml, and a human-readable integration guide lives in the repository docs/API.md.",
  },
];

function methodClass(method: string): string {
  switch (method) {
    case "POST":
      return "border-emerald-400/30 bg-emerald-400/10 text-emerald-300";
    case "DELETE":
      return "border-rose-400/30 bg-rose-400/10 text-rose-300";
    default:
      return "border-sky-400/30 bg-sky-400/10 text-sky-300";
  }
}

function CodeBlock({ label, children }: { label: string; children: string }) {
  return (
    <div className="rounded-xl border border-white/[0.07] bg-[#070d18]">
      <div className="flex items-center justify-between border-b border-white/[0.06] px-3 py-1.5">
        <span className="text-[10px] font-medium uppercase tracking-wide text-slate-500">
          {label}
        </span>
      </div>
      <pre className="overflow-x-auto px-3 py-2.5 text-[11px] leading-relaxed text-slate-300">
        <code>{children}</code>
      </pre>
    </div>
  );
}

export default function DevelopersPage() {
  const apiBase = `${siteUrl}/api`;
  const quoteExample = `curl -sS "${apiBase}/v1/quotes" \\
  -H 'Content-Type: application/json' \\
  -d '{
    "from_chain_id": "bitcoin",
    "to_chain_id": "tron",
    "from_token": "BTC",
    "to_token": "USDT",
    "amount": "0.1",
    "strategy": "best_output"
  }'`;
  const buildExample = `curl -sS "${apiBase}/v1/swap/build" \\
  -H 'Content-Type: application/json' \\
  -d '{
    "provider": "lifi",
    "from_chain_id": "ethereum",
    "to_chain_id": "solana",
    "from_token": "ETH",
    "to_token": "USDC",
    "amount": "0.1",
    "sender": "0xYourEvmAddress",
    "recipient": "YourSolanaAddress"
  }'`;
  const sdkExample = `<div
  id="swap"
  data-swap-embed
  data-from-chain="ethereum"
  data-to-chain="solana"
  data-from-token="ETH"
  data-to-token="USDC"
  data-amount="1"
></div>
<script src="${siteUrl}/embed.js"></script>
<script>
  SwapEmbed.mount("#swap", {
    fromChain: "ethereum",
    toChain: "solana",
    fromToken: "ETH",
    toToken: "USDC",
    amount: "1",
    brandName: "Your App",
    accent: "#38bdf8",
    onQuote: (quote) => console.log(quote.provider, quote.amount_out),
  });
</script>`;
  const jsonLdText = JSON.stringify({
    "@context": "https://schema.org",
    "@graph": [
      {
        "@type": "TechArticle",
        headline: "Crypto Swap API & Widget SDK",
        description:
          "Open API and embeddable swap widget SDK for cross-chain quotes, execution, tracking and provider transparency.",
        url: `${siteUrl}/developers`,
        publisher: { "@type": "Organization", name: DEFAULT_BRAND_NAME },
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

  return (
    <div className="min-h-screen">
      <SiteHeader />

      <main className="mx-auto w-full max-w-6xl px-4 pb-16 pt-8 sm:px-6 sm:pt-10">
        <nav aria-label="Breadcrumb" className="text-[11px] text-slate-500">
          <Link href="/" className="transition hover:text-white">
            Home
          </Link>
          <span className="mx-1.5 text-slate-700">/</span>
          <span className="text-slate-400">Developers</span>
        </nav>

        <header className="mt-6 max-w-3xl">
          <span className="inline-flex items-center gap-2 rounded-full border border-[var(--brand-accent-border)] bg-[var(--brand-accent-soft)] px-3 py-1 text-[11px] font-medium uppercase tracking-[0.2em] text-[var(--brand-accent)]">
            <SparkIcon className="h-3.5 w-3.5" />
            Open API & SDK
          </span>
          <h1 className="mt-5 text-3xl font-semibold tracking-tight text-white sm:text-4xl">
            {DEFAULT_BRAND_NAME} Developer API
          </h1>
          <p className="mt-3 text-sm leading-relaxed text-slate-400 sm:text-base">
            Query normalized cross-chain and same-chain quotes, build unsigned wallet
            transactions, track settlement, compare provider reliability and embed the swap
            widget on any site. The API is non-custodial and never receives private keys.
          </p>
          <div className="mt-5 flex flex-wrap gap-2">
            <Link
              href="/openapi.yaml"
              className="brand-gradient brand-shadow rounded-xl px-4 py-2 text-xs font-semibold text-[var(--brand-accent-contrast)] transition hover:brightness-110"
            >
              OpenAPI 3.1 contract
            </Link>
            <Link
              href="/embed"
              className="rounded-xl border border-white/10 bg-white/[0.04] px-4 py-2 text-xs font-medium text-slate-300 transition hover:border-white/20 hover:text-white"
            >
              Widget preview
            </Link>
            <Link
              href="/admin"
              className="rounded-xl border border-white/10 bg-white/[0.04] px-4 py-2 text-xs font-medium text-slate-300 transition hover:border-white/20 hover:text-white"
            >
              API key console
            </Link>
          </div>
        </header>

        <section className="mt-10 grid grid-cols-1 gap-4 sm:grid-cols-3">
          <article className="rounded-2xl border border-white/[0.07] bg-white/[0.025] p-4">
            <div className="flex h-9 w-9 items-center justify-center rounded-xl border border-[var(--brand-accent-border)] bg-[var(--brand-accent-soft)] text-[var(--brand-accent)]">
              <RouteIcon className="h-4 w-4" />
            </div>
            <h2 className="mt-3 text-sm font-semibold text-white">Base URL</h2>
            <p className="mt-1.5 break-all font-mono text-[11px] text-slate-300">{apiBase}</p>
            <p className="mt-1.5 text-xs leading-relaxed text-slate-500">
              Same-origin <code className="font-mono">/api/*</code> is rewritten to the Go API.
              Direct API deployments can point to the API origin instead.
            </p>
          </article>
          <article className="rounded-2xl border border-white/[0.07] bg-white/[0.025] p-4">
            <div className="flex h-9 w-9 items-center justify-center rounded-xl border border-[var(--brand-accent-border)] bg-[var(--brand-accent-soft)] text-[var(--brand-accent)]">
              <ShieldIcon className="h-4 w-4" />
            </div>
            <h2 className="mt-3 text-sm font-semibold text-white">Authentication</h2>
            <p className="mt-1.5 text-xs leading-relaxed text-slate-500">
              Public requests are rate limited per IP. When keys are enabled send{" "}
              <code className="font-mono">X-API-Key</code> or{" "}
              <code className="font-mono">Authorization: Bearer</code>. Responses include{" "}
              <code className="font-mono">X-RateLimit-Limit</code> and{" "}
              <code className="font-mono">X-RateLimit-Remaining</code>.
            </p>
          </article>
          <article className="rounded-2xl border border-white/[0.07] bg-white/[0.025] p-4">
            <div className="flex h-9 w-9 items-center justify-center rounded-xl border border-[var(--brand-accent-border)] bg-[var(--brand-accent-soft)] text-[var(--brand-accent)]">
              <SparkIcon className="h-4 w-4" />
            </div>
            <h2 className="mt-3 text-sm font-semibold text-white">Errors & tracing</h2>
            <p className="mt-1.5 text-xs leading-relaxed text-slate-500">
              Errors use <code className="font-mono">{"{ \"error\": \"...\" }"}</code> with{" "}
              <code className="font-mono">400/401/403/404/409/429/502</code> codes. Quote and
              swap responses include <code className="font-mono">X-Request-Id</code>.
            </p>
          </article>
        </section>

        <section className="mt-10">
          <h2 className="text-base font-semibold text-white">Core endpoints</h2>
          <div className="mt-4 overflow-x-auto rounded-2xl border border-white/[0.07]">
            <table className="w-full min-w-[40rem] text-left text-xs">
              <thead className="border-b border-white/[0.06] bg-white/[0.02] text-[10px] uppercase tracking-wide text-slate-500">
                <tr>
                  <th className="px-3 py-2 font-medium">Method</th>
                  <th className="px-3 py-2 font-medium">Path</th>
                  <th className="px-3 py-2 font-medium">Description</th>
                </tr>
              </thead>
              <tbody className="divide-y divide-white/[0.05]">
                {ENDPOINTS.map((endpoint) => (
                  <tr key={`${endpoint.method}:${endpoint.path}`} className="text-slate-300">
                    <td className="px-3 py-2">
                      <span
                        className={`rounded-md border px-1.5 py-0.5 text-[10px] font-semibold ${methodClass(endpoint.method)}`}
                      >
                        {endpoint.method}
                      </span>
                    </td>
                    <td className="px-3 py-2 font-mono text-white">{endpoint.path}</td>
                    <td className="px-3 py-2 text-slate-400">{endpoint.summary}</td>
                  </tr>
                ))}
              </tbody>
            </table>
          </div>
        </section>

        <section className="mt-10 grid grid-cols-1 gap-4 lg:grid-cols-2">
          <div>
            <h2 className="text-base font-semibold text-white">Quickstart: quote</h2>
            <p className="mt-1.5 text-xs leading-relaxed text-slate-500">
              Quotes do not require a wallet connection. Pass{" "}
              <code className="font-mono">strategy</code> to rank by best output, fastest
              arrival, lowest risk, fewest steps or fixed rate.
            </p>
            <div className="mt-3">
              <CodeBlock label="bash">{quoteExample}</CodeBlock>
            </div>
          </div>
          <div>
            <h2 className="text-base font-semibold text-white">Quickstart: build transaction</h2>
            <p className="mt-1.5 text-xs leading-relaxed text-slate-500">
              Build returns unsigned EVM or Solana payloads (plus optional approval) that the
              user signs in their own wallet.
            </p>
            <div className="mt-3">
              <CodeBlock label="bash">{buildExample}</CodeBlock>
            </div>
          </div>
        </section>

        <section className="mt-10">
          <h2 className="text-base font-semibold text-white">Embeddable swap widget SDK</h2>
          <p className="mt-1.5 max-w-3xl text-xs leading-relaxed text-slate-500">
            Mount a white-label widget with{" "}
            <code className="font-mono">SwapEmbed.mount</code> or declarative{" "}
            <code className="font-mono">data-swap-embed</code> attributes. Presets cover chains,
            tokens, amount, recipient and routing strategy; branding covers brand name, logo
            and accent colours. The widget emits{" "}
            <code className="font-mono">swap:ready</code>,{" "}
            <code className="font-mono">swap:quote</code>,{" "}
            <code className="font-mono">swap:tracked</code> and{" "}
            <code className="font-mono">swap:resize</code> messages.
          </p>
          <div className="mt-4 grid grid-cols-1 gap-4 lg:grid-cols-[1.2fr_0.8fr]">
            <CodeBlock label="html">{sdkExample}</CodeBlock>
            <div className="rounded-xl border border-white/[0.07] bg-white/[0.025] p-4">
              <h3 className="text-sm font-semibold text-white">SDK options</h3>
              <ul className="mt-2 space-y-1.5 text-[11px] leading-relaxed text-slate-500">
                <li>
                  <code className="font-mono text-slate-300">fromChain</code> /{" "}
                  <code className="font-mono text-slate-300">toChain</code> — chain id or alias
                </li>
                <li>
                  <code className="font-mono text-slate-300">fromToken</code> /{" "}
                  <code className="font-mono text-slate-300">toToken</code> — symbol or address
                </li>
                <li>
                  <code className="font-mono text-slate-300">amount</code> /{" "}
                  <code className="font-mono text-slate-300">recipient</code>
                </li>
                <li>
                  <code className="font-mono text-slate-300">strategy</code> — routing strategy
                </li>
                <li>
                  <code className="font-mono text-slate-300">brandName</code> /{" "}
                  <code className="font-mono text-slate-300">brandLogo</code> /{" "}
                  <code className="font-mono text-slate-300">accent</code>
                </li>
                <li>
                  <code className="font-mono text-slate-300">parentOrigin</code> — postMessage
                  target origin
                </li>
              </ul>
            </div>
          </div>
        </section>

        <section className="mt-10 rounded-2xl border border-white/[0.07] bg-white/[0.02] p-5 sm:p-6">
          <h2 className="text-base font-semibold text-white">Developer FAQ</h2>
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
          <div className="mt-6 flex flex-wrap gap-2">
            <Link
              href="/openapi.yaml"
              className="inline-flex items-center gap-1 rounded-xl border border-white/10 bg-white/[0.04] px-3 py-2 text-xs font-medium text-slate-300 transition hover:border-white/20 hover:text-white"
            >
              /openapi.yaml
              <ArrowRightIcon className="h-3.5 w-3.5" />
            </Link>
            <Link
              href="/providers"
              className="inline-flex items-center gap-1 rounded-xl border border-white/10 bg-white/[0.04] px-3 py-2 text-xs font-medium text-slate-300 transition hover:border-white/20 hover:text-white"
            >
              Provider ratings
              <ArrowRightIcon className="h-3.5 w-3.5" />
            </Link>
            <Link
              href="/rates"
              className="inline-flex items-center gap-1 rounded-xl border border-white/10 bg-white/[0.04] px-3 py-2 text-xs font-medium text-slate-300 transition hover:border-white/20 hover:text-white"
            >
              Recorded rates
              <ArrowRightIcon className="h-3.5 w-3.5" />
            </Link>
          </div>
        </section>
      </main>

      <footer className="mx-auto w-full max-w-6xl border-t border-white/[0.06] px-4 py-6 text-center text-[11px] leading-relaxed text-slate-600 sm:px-6">
        Quotes are indicative only and are not an offer or financial advice. The API is
        non-custodial; private keys never reach the backend.
      </footer>

      <script
        type="application/ld+json"
        dangerouslySetInnerHTML={{ __html: jsonLdText }}
      />
    </div>
  );
}
