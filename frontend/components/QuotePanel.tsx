"use client";

import type { Chain, Quote, QuoteResponse } from "@/types/api";
import {
  formatAmount,
  formatCountdown,
  formatEta,
  formatUsd,
  providerLabel,
  providerTypeLabel,
  riskFlagsLabel,
  riskLabel,
  stepTypeLabel,
} from "@/lib/format";
import { useLocale, useT } from "@/components/LocaleProvider";
import { collectProviderNotices, formatQuoteError } from "@/lib/quote-notices";
import { strategyLabel } from "@/lib/routing";
import { useQuoteExpiry } from "@/hooks/useQuoteExpiry";
import { ArrowRightIcon, RouteIcon } from "@/components/icons";
import TokenIcon from "@/components/TokenIcon";

interface QuotePanelProps {
  quotes: Quote[];
  response: QuoteResponse | null;
  selectedQuote: Quote | null;
  onSelect: (quote: Quote) => void;
  loading: boolean;
  error: string | null;
  errorWarnings: string[];
  fallbackNotice?: string | null;
  chains: Chain[];
  fromSymbol: string;
  toSymbol: string;
}

function totalFeeLabel(quote: Quote): string {
  if (quote.fees.total_usd) return formatUsd(quote.fees.total_usd);
  if (quote.fees.protocol_fee_usd) return formatUsd(quote.fees.protocol_fee_usd);
  if (quote.fees.bridge_fee_usd) return formatUsd(quote.fees.bridge_fee_usd);
  if (quote.fees.gas_usd) return formatUsd(quote.fees.gas_usd);
  return "—";
}

function routeLabel(quote: Quote, locale: ReturnType<typeof useLocale>): string {
  if (!quote.route?.length) return providerLabel(quote.provider);
  return quote.route
    .map(
      (step) =>
        `${stepTypeLabel(step.type, locale)}${step.provider ? ` · ${step.provider}` : ""}`,
    )
    .join(" → ");
}

function chainName(chains: Chain[], chainId: string): string {
  return chains.find((chain) => chain.id === chainId)?.name ?? chainId;
}

function uniqueFastestQuote(quotes: Quote[]): Quote | null {
  const withEta = quotes.filter((quote) => quote.eta_seconds > 0);
  if (withEta.length < 2) return null;
  const minEta = Math.min(...withEta.map((quote) => quote.eta_seconds));
  const fastest = withEta.filter((quote) => quote.eta_seconds === minEta);
  return fastest.length === 1 ? fastest[0] : null;
}

function uniqueFewestStepsQuote(quotes: Quote[]): Quote | null {
  if (quotes.length < 2) return null;
  const steps = (quote: Quote) => quote.route?.length ?? 1;
  const minSteps = Math.min(...quotes.map(steps));
  const fewest = quotes.filter((quote) => steps(quote) === minSteps);
  return fewest.length === 1 ? fewest[0] : null;
}

function highestOutputQuote(quotes: Quote[]): Quote | null {
  return quotes.reduce<Quote | null>((best, quote) => {
    if (!best) return quote;
    return Number(quote.amount_out) > Number(best.amount_out) ? quote : best;
  }, null);
}

function QuoteRow({
  quote,
  selected,
  best,
  fastest,
  fewestSteps,
  bestOutputQuote,
  onSelect,
}: {
  quote: Quote;
  selected: boolean;
  best: boolean;
  fastest: boolean;
  fewestSteps: boolean;
  bestOutputQuote: Quote | null;
  onSelect: (quote: Quote) => void;
}) {
  const tr = useT();
  const locale = useLocale();
  const disabled = !quote.executable;
  const bestOut = bestOutputQuote ? Number(bestOutputQuote.amount_out) : Number.NaN;
  const out = Number(quote.amount_out);
  const showDelta =
    quote.id !== bestOutputQuote?.id &&
    Number.isFinite(bestOut) &&
    bestOut > 0 &&
    Number.isFinite(out) &&
    out > 0 &&
    out < bestOut;
  const deltaAmount = showDelta ? bestOut - out : 0;
  const deltaPercent = showDelta ? (deltaAmount / bestOut) * 100 : 0;
  const minOut = quote.amount_out_min
    ? formatAmount(quote.amount_out_min, 6)
    : null;
  return (
    <button
      type="button"
      onClick={() => {
        if (!disabled) onSelect(quote);
      }}
      disabled={disabled}
      aria-pressed={selected}
      className={`w-full rounded-2xl border p-3.5 text-left transition ${
        selected
          ? "border-[var(--brand-accent-border-strong)] bg-[var(--brand-accent-soft)] shadow-[0_0_0_1px_var(--brand-accent-border)]"
          : "border-white/[0.07] bg-white/[0.025] hover:border-white/20 hover:bg-white/[0.05]"
      } ${disabled ? "cursor-not-allowed opacity-65" : ""}`}
    >
      <div className="flex items-start justify-between gap-3">
        <div className="min-w-0 flex-1">
          <div className="flex flex-wrap items-center gap-1.5">
            <span className="text-sm font-semibold text-white">
              {providerLabel(quote.provider)}
            </span>
            <span className="rounded-full border border-white/10 bg-white/[0.04] px-2 py-0.5 text-[10px] font-medium uppercase tracking-wide text-slate-400">
              {providerTypeLabel(quote.provider_type, locale)}
            </span>
            {best ? (
              <span className="rounded-full border border-emerald-400/25 bg-emerald-400/10 px-2 py-0.5 text-[10px] font-semibold uppercase tracking-wide text-emerald-300">
                {tr("quote.badge.best")}
              </span>
            ) : null}
            {disabled ? (
              <span className="rounded-full border border-amber-400/25 bg-amber-400/10 px-2 py-0.5 text-[10px] font-medium uppercase tracking-wide text-amber-300">
                {tr("quote.badge.indicative")}
              </span>
            ) : null}
            {fastest ? (
              <span className="rounded-full border border-sky-400/25 bg-sky-400/10 px-2 py-0.5 text-[10px] font-medium uppercase tracking-wide text-sky-300">
                {tr("quote.badge.fastest")}
              </span>
            ) : null}
            {fewestSteps ? (
              <span className="rounded-full border border-white/10 bg-white/[0.04] px-2 py-0.5 text-[10px] font-medium uppercase tracking-wide text-slate-300">
                {tr("quote.badge.fewestSteps")}
              </span>
            ) : null}
            {quote.risk.level !== "low" ? (
              <span className="rounded-full border border-amber-400/25 bg-amber-400/10 px-2 py-0.5 text-[10px] font-medium uppercase tracking-wide text-amber-300">
                {riskLabel(quote.risk.level, locale)}
              </span>
            ) : null}
          </div>
          <p className="mt-1 line-clamp-2 text-xs leading-relaxed text-slate-500">
            {routeLabel(quote, locale)}
          </p>
        </div>
        <div className="shrink-0 text-right">
          <div className="text-sm font-semibold text-white">
            {formatAmount(quote.amount_out, 6)}{" "}
            <span className="text-xs font-medium text-slate-400">
              {quote.to_token.symbol}
            </span>
          </div>
          <div className="mt-0.5 text-xs text-slate-500">
            {formatUsd(quote.amount_out_usd)}
          </div>
        </div>
      </div>

      <div className="mt-3 flex items-center justify-between gap-2 border-t border-white/[0.05] pt-2.5 text-[11px] text-slate-500">
        <div className="flex min-w-0 items-center gap-2">
          <span className="whitespace-nowrap">
            {tr("quote.row.eta", { eta: formatEta(quote.eta_seconds) })}
          </span>
          <span>·</span>
          <span className="truncate">
            {tr("quote.row.fees", { fee: totalFeeLabel(quote) })}
          </span>
        </div>
        <span
          className={`shrink-0 font-medium ${
            disabled
              ? "text-amber-300"
              : selected
                ? "text-[var(--brand-accent)]"
                : "text-slate-400"
          }`}
        >
          {disabled
            ? tr("quote.row.referenceOnly")
            : selected
              ? tr("quote.row.selected")
              : tr("quote.row.select")}
        </span>
      </div>
      {showDelta || minOut ? (
        <div className="mt-1.5 flex flex-wrap items-center gap-x-2 gap-y-0.5 text-[11px] text-slate-500">
          {showDelta ? (
            <span className="text-amber-300/80">
              {tr("quote.row.delta", {
                amount: formatAmount(deltaAmount, 6),
                symbol: quote.to_token.symbol,
                percent: deltaPercent.toFixed(2),
              })}
            </span>
          ) : null}
          {minOut ? (
            <span className="truncate">
              {tr("quote.row.min", { amount: minOut, symbol: quote.to_token.symbol })}
            </span>
          ) : null}
        </div>
      ) : null}
    </button>
  );
}

function DetailRow({ label, value }: { label: string; value: string }) {
  return (
    <div className="flex items-center justify-between gap-3 text-xs">
      <span className="text-slate-500">{label}</span>
      <span className="text-right font-medium text-slate-200">{value}</span>
    </div>
  );
}

export default function QuotePanel({
  quotes,
  response,
  selectedQuote,
  onSelect,
  loading,
  error,
  errorWarnings,
  fallbackNotice,
  chains,
  fromSymbol,
  toSymbol,
}: QuotePanelProps) {
  const tr = useT();
  const locale = useLocale();
  const responseWarnings = response?.warnings ?? [];
  const responseNotices = collectProviderNotices(responseWarnings, locale);
  const errorNotices = collectProviderNotices(errorWarnings, locale);
  const selectedQuoteNotices = collectProviderNotices(
    (selectedQuote?.warnings ?? []).filter(
      (warning) => !responseWarnings.includes(warning),
    ),
    locale,
  );
  const technicalError = error
    ? error.length > 600
      ? `${error.slice(0, 600)}…`
      : error
    : null;
  const selectedRiskFlags = selectedQuote
    ? riskFlagsLabel(selectedQuote.risk.flags, locale)
    : "";
  const quoteExpiry = useQuoteExpiry(selectedQuote?.expires_at);
  const executableQuotes = quotes.filter((quote) => quote.executable);
  const bestOutputQuote = highestOutputQuote(executableQuotes);
  const fastestQuote = uniqueFastestQuote(executableQuotes);
  const fewestStepsQuote = uniqueFewestStepsQuote(executableQuotes);

  return (
    <section className="min-w-0 rounded-[28px] border border-white/10 bg-[#0b1220]/80 p-4 shadow-[0_24px_80px_-28px_rgba(0,0,0,0.9)] backdrop-blur-xl sm:p-5">
      <div className="flex items-center justify-between gap-3">
        <div>
          <h2 className="text-sm font-semibold text-white">{tr("quote.title")}</h2>
          <p className="mt-0.5 text-xs text-slate-500">
            {fromSymbol || (locale === "zh" ? "从" : "From")} →{" "}
            {toSymbol || (locale === "zh" ? "到" : "To")}
          </p>
        </div>
        <div className="flex flex-wrap items-center justify-end gap-1.5">
          {response?.strategy ? (
            <span className="rounded-full border border-[var(--brand-accent-border)] bg-[var(--brand-accent-soft)] px-2.5 py-1 text-[11px] font-medium text-[var(--brand-accent)]">
              {strategyLabel(response.strategy, locale)}
            </span>
          ) : null}
          <span className="rounded-full border border-white/10 bg-white/[0.04] px-2.5 py-1 text-[11px] font-medium text-slate-400">
            {tr(quotes.length === 1 ? "quote.routes.one" : "quote.routes.other", {
              count: quotes.length,
            })}
          </span>
        </div>
      </div>

      {fallbackNotice ? (
        <div
          role="status"
          className="mt-4 rounded-2xl border border-sky-400/20 bg-sky-400/[0.06] p-3.5 text-xs text-sky-100"
        >
          <p className="font-semibold text-sky-100">{tr("quote.unavailable")}</p>
          <p className="mt-1 leading-relaxed text-sky-200/80">{fallbackNotice}</p>
        </div>
      ) : error ? (
        <div
          role="alert"
          className="mt-4 rounded-2xl border border-rose-400/20 bg-rose-500/10 p-3.5 text-xs text-rose-200"
        >
          <p className="font-semibold text-rose-100">{tr("quote.error.title")}</p>
          <p className="mt-1 break-words text-rose-200/80">
            {formatQuoteError(error, locale)}
          </p>
          <details className="mt-2 text-[11px] text-rose-200/70">
            <summary className="cursor-pointer select-none">
              {tr("quote.error.technical")}
            </summary>
            {technicalError ? (
              <p className="mt-1 break-words font-mono leading-relaxed">
                {technicalError}
              </p>
            ) : null}
            {errorNotices.length > 0 ? (
              <ul className="mt-1 list-disc space-y-1 pl-4">
                {errorNotices.map((notice) => (
                  <li key={notice}>{notice}</li>
                ))}
              </ul>
            ) : null}
          </details>
        </div>
      ) : null}

      {responseNotices.length > 0 ? (
        <div
          role="status"
          className="mt-4 rounded-2xl border border-amber-400/15 bg-amber-400/[0.06] p-3 text-[11px] leading-relaxed text-amber-200/85"
        >
          <p className="font-medium text-amber-100">{tr("quote.notices")}</p>
          <ul className="mt-1 list-disc space-y-1 break-words pl-4">
            {responseNotices.map((notice) => (
              <li key={notice}>{notice}</li>
            ))}
          </ul>
        </div>
      ) : null}

      {selectedQuote ? (
        <div className="mt-4 rounded-2xl border border-white/[0.07] bg-white/[0.03] p-4">
          <div className="flex items-start justify-between gap-3">
            <div className="min-w-0">
              <p className="text-xs font-medium uppercase tracking-[0.16em] text-slate-500">
                {tr("quote.selectedRoute")}
              </p>
              <div className="mt-1.5 flex flex-wrap items-center gap-2">
                <TokenIcon symbol={selectedQuote.to_token.symbol} size="lg" />
                <div>
                  <p className="text-base font-semibold text-white">
                    {providerLabel(selectedQuote.provider)}
                  </p>
                  <p className="text-[11px] text-slate-500">
                    {chainName(chains, selectedQuote.from_chain_id)} →{" "}
                    {chainName(chains, selectedQuote.to_chain_id)}
                  </p>
                </div>
              </div>
            </div>
            <div className="shrink-0 text-right">
              <div className="text-lg font-semibold tracking-tight text-white">
                {formatAmount(selectedQuote.amount_out, 6)}
              </div>
              <div className="text-[11px] text-slate-500">
                {selectedQuote.to_token.symbol} ·{" "}
                {formatUsd(selectedQuote.amount_out_usd)}
              </div>
            </div>
          </div>

          {selectedQuote.route && selectedQuote.route.length > 0 ? (
            <div className="mt-4">
              <p className="mb-2 flex items-center gap-1.5 text-[11px] font-medium uppercase tracking-[0.14em] text-slate-500">
                <RouteIcon className="h-3.5 w-3.5" />
                {tr("quote.route")}
              </p>
              <div className="flex flex-wrap items-center gap-1.5">
                {selectedQuote.route.map((step, index) => (
                  <span key={`${step.type}-${step.provider ?? "step"}-${index}`} className="flex items-center gap-1.5">
                    {index > 0 ? (
                      <ArrowRightIcon className="h-3 w-3 text-slate-600" />
                    ) : null}
                    <span className="rounded-lg border border-white/10 bg-white/[0.04] px-2 py-1 text-[11px] text-slate-300">
                      <span className="text-slate-500">{stepTypeLabel(step.type, locale)}</span>
                      {step.provider ? (
                        <span className="ml-1 font-medium text-slate-200">
                          {step.provider}
                        </span>
                      ) : null}
                    </span>
                  </span>
                ))}
              </div>
            </div>
          ) : null}

          <div className="mt-4 space-y-2 border-t border-white/[0.06] pt-3">
            <DetailRow
              label={tr("quote.detail.networkFee")}
              value={formatUsd(selectedQuote.fees.gas_usd)}
            />
            {selectedQuote.fees.protocol_fee_usd ? (
              <DetailRow
                label={tr("quote.detail.protocolFee")}
                value={formatUsd(selectedQuote.fees.protocol_fee_usd)}
              />
            ) : null}
            {selectedQuote.fees.bridge_fee_usd ? (
              <DetailRow
                label={tr("quote.detail.bridgeFee")}
                value={formatUsd(selectedQuote.fees.bridge_fee_usd)}
              />
            ) : null}
            {selectedQuote.fees.integrator_fee_usd ? (
              <DetailRow
                label={tr("quote.detail.integratorFee")}
                value={formatUsd(selectedQuote.fees.integrator_fee_usd)}
              />
            ) : null}
            {selectedQuote.amount_out_min ? (
              <DetailRow
                label={tr("quote.detail.minReceived")}
                value={`${formatAmount(selectedQuote.amount_out_min, 6)} ${selectedQuote.to_token.symbol}`}
              />
            ) : null}
            <DetailRow label={tr("quote.detail.totalFees")} value={totalFeeLabel(selectedQuote)} />
            <DetailRow
              label={tr("quote.detail.estimatedTime")}
              value={formatEta(selectedQuote.eta_seconds)}
            />
            {quoteExpiry.secondsRemaining !== null ? (
              <DetailRow
                label={tr("quote.detail.quoteExpires")}
                value={
                  quoteExpiry.expired
                    ? tr("quote.detail.expired")
                    : tr("quote.detail.expiresIn", {
                        duration: formatCountdown(quoteExpiry.secondsRemaining),
                      })
                }
              />
            ) : null}
            {selectedQuote.price_impact ? (
              <DetailRow label={tr("quote.detail.priceImpact")} value={selectedQuote.price_impact} />
            ) : null}
            <DetailRow
              label={tr("quote.detail.risk")}
              value={
                selectedRiskFlags
                  ? `${riskLabel(selectedQuote.risk.level, locale)} · ${selectedRiskFlags}`
                  : riskLabel(selectedQuote.risk.level, locale)
              }
            />
          </div>

          {selectedQuoteNotices.length > 0 ? (
            <ul className="mt-3 list-disc space-y-1 rounded-xl border border-amber-400/10 bg-amber-400/[0.05] px-4 py-2.5 text-[11px] text-amber-200/80">
              {selectedQuoteNotices.map((notice) => (
                <li key={notice}>{notice}</li>
              ))}
            </ul>
          ) : null}
        </div>
      ) : null}

      <div className="mt-4">
        {loading && quotes.length === 0 ? (
          <div className="space-y-3" aria-label="Loading quotes">
            {[0, 1].map((item) => (
              <div
                key={item}
                className="animate-pulse rounded-2xl border border-white/[0.06] bg-white/[0.03] p-4"
              >
                <div className="h-3.5 w-24 rounded bg-white/10" />
                <div className="mt-2 h-3 w-40 rounded bg-white/[0.07]" />
                <div className="mt-4 h-3 w-full rounded bg-white/[0.05]" />
              </div>
            ))}
          </div>
        ) : quotes.length > 0 ? (
          <div className="space-y-2.5 lg:max-h-[26rem] overflow-y-auto pr-1 scrollbar-thin">
            {quotes.map((quote) => (
              <QuoteRow
                key={quote.id}
                quote={quote}
                selected={selectedQuote?.id === quote.id}
                best={quote.id === response?.best_quote_id}
                fastest={fastestQuote?.id === quote.id}
                fewestSteps={fewestStepsQuote?.id === quote.id}
                bestOutputQuote={bestOutputQuote}
                onSelect={onSelect}
              />
            ))}
          </div>
        ) : !error ? (
          <div className="rounded-2xl border border-dashed border-white/10 bg-white/[0.02] px-4 py-8 text-center">
            <p className="text-sm font-medium text-slate-300">
              {response ? tr("quote.empty.noRoutes") : tr("quote.empty.noQuotes")}
            </p>
            <p className="mx-auto mt-1.5 max-w-xs text-xs leading-relaxed text-slate-500">
              {response ? tr("quote.empty.noRoutesHint") : tr("quote.empty.noQuotesHint")}
            </p>
          </div>
        ) : null}
      </div>

      <p className="mt-4 text-[11px] leading-relaxed text-slate-600">
        {response?.strategy_reason || tr("quote.footer.sort")} {tr("quote.footer.indicative")}
      </p>
    </section>
  );
}
