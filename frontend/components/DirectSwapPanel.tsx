"use client";

import Link from "next/link";
import type { DirectSwapQuote, DirectSwapQuotesResponse } from "@/types/api";
import { useLocale, useT } from "@/components/LocaleProvider";
import { formatAmount, formatEta, formatUsd, providerLabel, riskFlagsLabel } from "@/lib/format";

interface DirectSwapPanelProps {
  response: DirectSwapQuotesResponse | null;
  loading: boolean;
  error: string | null;
  fromSymbol: string;
  toSymbol: string;
  fromChainName: string;
  toChainName: string;
  href: string;
  recommended?: boolean;
}

export default function DirectSwapPanel({
  response,
  loading,
  error,
  fromSymbol,
  toSymbol,
  fromChainName,
  toChainName,
  href,
  recommended = false,
}: DirectSwapPanelProps) {
  const tr = useT();
  const quotes = response?.quotes ?? [];
  if (!loading && quotes.length === 0) return null;
  const executableQuotes = quotes.filter((quote) => quote.executable);
  const bestProvider = response?.best_provider || executableQuotes[0]?.provider || "";

  return (
    <section
      aria-label="Direct transfer quotes"
      className={`min-w-0 rounded-[28px] border bg-[#0b1220]/80 p-4 shadow-[0_24px_80px_-40px_rgba(0,0,0,0.9)] backdrop-blur-xl sm:p-5 ${
        recommended ? "border-emerald-400/25" : "border-white/10"
      }`}
    >
      <div className="flex items-start justify-between gap-3">
        <div>
          <h2 className="flex items-center gap-2 text-sm font-semibold text-white">
            {tr("direct.title")}
            <span className="rounded-full border border-white/10 bg-white/[0.04] px-2 py-0.5 text-[10px] font-medium uppercase tracking-[0.12em] text-slate-400">
              {tr("direct.noConnection")}
            </span>
            {recommended ? (
              <span className="rounded-full border border-emerald-400/25 bg-emerald-400/10 px-2 py-0.5 text-[10px] font-semibold uppercase tracking-[0.12em] text-emerald-300">
                {tr("direct.recommended")}
              </span>
            ) : null}
          </h2>
          <p className="mt-1 text-xs text-slate-500">
            {tr("direct.pairLine", {
              from: fromSymbol,
              fromChain: fromChainName,
              to: toSymbol,
              toChain: toChainName,
            })}
          </p>
        </div>
        <span className="whitespace-nowrap text-[11px] text-slate-500">
          {loading && quotes.length === 0
            ? tr("direct.checking")
            : tr(quotes.length === 1 ? "direct.providers.one" : "direct.providers.other", {
                count: quotes.length,
              })}
        </span>
      </div>

      <div className="mt-4 space-y-2.5">
        {loading && quotes.length === 0 ? (
          <div className="animate-pulse rounded-2xl border border-white/[0.06] bg-white/[0.03] p-4">
            <div className="h-3.5 w-28 rounded bg-white/10" />
            <div className="mt-2 h-3 w-44 rounded bg-white/[0.07]" />
            <div className="mt-4 h-3 w-full rounded bg-white/[0.05]" />
          </div>
        ) : (
          quotes.map((quote, index) => (
            <DirectQuoteRow
              key={`${quote.provider}-${quote.quote_id ?? index}`}
              quote={quote}
              best={quote.executable && quote.provider === bestProvider}
              fromSymbol={fromSymbol}
              toSymbol={toSymbol}
            />
          ))
        )}
      </div>

      {error && quotes.length === 0 ? null : (
        <>
          <Link
            href={href}
            className="brand-gradient brand-shadow mt-4 flex w-full items-center justify-center gap-2 rounded-2xl px-4 py-3 text-sm font-semibold text-[var(--brand-accent-contrast)] transition hover:brightness-110 focus:outline-none focus-visible:ring-2 focus-visible:ring-[var(--brand-accent-border-strong)] focus-visible:ring-offset-2 focus-visible:ring-offset-[#0b1220]"
          >
            {tr("direct.cta")}
          </Link>
          <p className="mt-3 text-[11px] leading-relaxed text-slate-600">
            {tr("direct.disclaimer")}
          </p>
        </>
      )}
    </section>
  );
}

function DirectQuoteRow({
  quote,
  best,
  fromSymbol,
  toSymbol,
}: {
  quote: DirectSwapQuote;
  best: boolean;
  fromSymbol: string;
  toSymbol: string;
}) {
  const tr = useT();
  const locale = useLocale();
  const warnings = quote.warnings?.filter(Boolean) ?? [];
  const flags = riskFlagsLabel(quote.risk?.flags, locale);
  return (
    <div className="rounded-2xl border border-white/[0.07] bg-white/[0.025] p-3.5">
      <div className="flex items-start justify-between gap-3">
        <div className="min-w-0">
          <div className="flex flex-wrap items-center gap-1.5">
            <span className="text-sm font-semibold text-white">
              {providerLabel(quote.provider)}
            </span>
            <span className="rounded-full border border-white/10 bg-white/[0.04] px-1.5 py-0.5 text-[10px] font-medium text-slate-400">
              {quote.fixed ? tr("direct.fixedRate") : tr("direct.variableRate")}
            </span>
            {!quote.executable ? (
              <span className="rounded-full border border-amber-400/25 bg-amber-400/10 px-1.5 py-0.5 text-[10px] font-medium text-amber-200">
                {tr("direct.quoteOnly")}
              </span>
            ) : null}
            {best ? (
              <span className="rounded-full border border-emerald-400/20 bg-emerald-400/10 px-1.5 py-0.5 text-[10px] font-medium text-emerald-300">
                {tr("direct.bestOutput")}
              </span>
            ) : null}
          </div>
          <p className="mt-1 text-xs text-slate-500">
            {quote.rate
              ? tr("direct.rate", {
                  from: fromSymbol,
                  rate: formatAmount(quote.rate, 8),
                  to: toSymbol,
                })
              : tr("direct.rateFallback")}
            {quote.eta_seconds
            ? ` · ${tr("dt.quotes.eta", { eta: formatEta(quote.eta_seconds, locale) })}`
            : ""}
          </p>
        </div>
        <div className="shrink-0 text-right">
          <div className="text-sm font-semibold tracking-tight text-white">
            {formatAmount(quote.amount_out, 6)}{" "}
            <span className="text-xs font-medium text-slate-400">{toSymbol}</span>
          </div>
          {quote.amount_out_usd ? (
            <div className="mt-0.5 text-[11px] text-slate-500">
              {formatUsd(quote.amount_out_usd)}
            </div>
          ) : null}
        </div>
      </div>

      <div className="mt-2.5 flex flex-wrap items-center gap-x-2 gap-y-1 border-t border-white/[0.05] pt-2.5 text-[11px] text-slate-500">
        {quote.min_amount || quote.max_amount ? (
          <span>
            {tr("direct.limits", {
              min: quote.min_amount ? formatAmount(quote.min_amount, 8) : "—",
              max: quote.max_amount ? formatAmount(quote.max_amount, 8) : "—",
              symbol: fromSymbol,
            })}
          </span>
        ) : null}
        {quote.kyc_rating ? <span>KYC {quote.kyc_rating}</span> : null}
        {flags ? <span>{flags}</span> : null}
      </div>

      {warnings.length > 0 ? (
        <p className="mt-2 text-[11px] leading-relaxed text-amber-200/75">{warnings[0]}</p>
      ) : null}
    </div>
  );
}
