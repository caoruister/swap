"use client";

import { useState } from "react";
import { useLocale, useT } from "@/components/LocaleProvider";
import { ApiError, getSplitQuotePlan } from "@/lib/api";
import { formatAmount, formatEta, formatUsd, providerLabel } from "@/lib/format";
import { t, type Locale } from "@/lib/i18n";
import type { QuoteRequest, SplitQuoteResponse } from "@/types/api";

interface SplitRoutePlannerProps {
  quoteRequest: QuoteRequest | null;
}

const LEG_OPTIONS = [2, 3, 4];

function planErrorMessage(error: unknown, locale: Locale): string {
  if (error instanceof ApiError) return error.message;
  if (error instanceof Error) return error.message;
  return t(locale, "dt.error.request");
}

function recommendationLabel(recommended: string, locale: Locale): string {
  switch (recommended) {
    case "split":
      return t(locale, "sr.rec.split");
    case "direct":
      return t(locale, "sr.rec.direct");
    default:
      return t(locale, "sr.rec.none");
  }
}

function recommendationClass(recommended: string): string {
  if (recommended === "split") {
    return "border-emerald-400/30 bg-emerald-400/10 text-emerald-300";
  }
  if (recommended === "direct") {
    return "border-sky-400/30 bg-sky-400/10 text-sky-300";
  }
  return "border-white/10 bg-white/[0.04] text-slate-400";
}

export default function SplitRoutePlanner({ quoteRequest }: SplitRoutePlannerProps) {
  const tr = useT();
  const locale = useLocale();
  const [legs, setLegs] = useState(2);
  const [plan, setPlan] = useState<SplitQuoteResponse | null>(null);
  const [loading, setLoading] = useState(false);
  const [error, setError] = useState<string | null>(null);

  const handlePlan = async () => {
    if (!quoteRequest) return;
    setLoading(true);
    setError(null);
    try {
      const response = await getSplitQuotePlan({ ...quoteRequest, legs });
      setPlan(response);
    } catch (planError) {
      setError(planErrorMessage(planError, locale));
    } finally {
      setLoading(false);
    }
  };

  const result = plan?.plan;

  return (
    <section className="mt-6 rounded-2xl border border-white/[0.07] bg-white/[0.02] p-4 sm:p-5">
      <div className="flex flex-wrap items-start justify-between gap-3">
        <div>
          <h2 className="text-sm font-semibold text-white">{tr("sr.title")}</h2>
          <p className="mt-0.5 max-w-2xl text-xs leading-relaxed text-slate-500">{tr("sr.note")}</p>
        </div>
        <div className="flex items-center gap-2">
          <label htmlFor="split-legs" className="text-[11px] text-slate-500">
            {tr("sr.legs")}
          </label>
          <select
            id="split-legs"
            value={legs}
            onChange={(event) => setLegs(Number(event.target.value))}
            className="rounded-lg border border-white/[0.08] bg-white/[0.03] px-2 py-1.5 text-xs text-slate-200 focus:border-[var(--brand-accent-border)] focus:outline-none"
          >
            {LEG_OPTIONS.map((option) => (
              <option key={option} value={option} className="bg-[#0b1324]">
                {option}
              </option>
            ))}
          </select>
          <button
            type="button"
            onClick={handlePlan}
            disabled={!quoteRequest || loading}
            className="rounded-xl border border-white/10 bg-white/[0.04] px-3 py-2 text-xs font-medium text-slate-300 transition hover:border-white/20 hover:bg-white/[0.08] hover:text-white disabled:cursor-not-allowed disabled:opacity-50"
          >
            {loading ? tr("sr.planning") : tr("sr.plan")}
          </button>
        </div>
      </div>

      {error ? (
        <p
          role="alert"
          className="mt-3 rounded-xl border border-rose-400/20 bg-rose-500/10 px-3 py-2 text-xs text-rose-200"
        >
          {error}
        </p>
      ) : null}

      {result ? (
        <div className="mt-4 space-y-3">
          <div className="flex flex-wrap items-center gap-2">
            <span
              className={`rounded-full border px-2.5 py-0.5 text-[11px] font-semibold ${recommendationClass(result.recommended)}`}
            >
              {recommendationLabel(result.recommended, locale)}
            </span>
            <span className="text-[11px] text-slate-500">
              {tr("sr.summary", {
                requested: result.legs_requested,
                feasible: result.legs_feasible,
                strategy: result.strategy,
              })}
            </span>
          </div>

          <div className="grid grid-cols-1 gap-3 sm:grid-cols-2">
            <div className="rounded-xl border border-white/[0.06] bg-white/[0.02] p-3">
              <p className="text-[11px] uppercase tracking-wide text-slate-500">{tr("sr.bestDirect")}</p>
              {result.direct ? (
                <>
                  <p className="mt-1 text-sm font-semibold text-white">
                    {formatAmount(result.direct.amount_out, 6)} {plan?.to_token.symbol}
                  </p>
                  <p className="mt-0.5 text-[11px] text-slate-500">
                    {tr("sr.via", { provider: providerLabel(result.direct.provider) })}
                    {result.direct.eta_seconds
                      ? ` · ${tr("dt.quotes.eta", {
                          eta: formatEta(result.direct.eta_seconds, locale),
                        })}`
                      : ""}
                    {result.direct.fee_total_usd
                      ? ` · ${tr("sr.fees", { fees: formatUsd(result.direct.fee_total_usd) })}`
                      : ""}
                  </p>
                </>
              ) : (
                <p className="mt-1 text-xs text-slate-500">{tr("sr.noDirect")}</p>
              )}
            </div>
            <div className="rounded-xl border border-white/[0.06] bg-white/[0.02] p-3">
              <p className="text-[11px] uppercase tracking-wide text-slate-500">
                {tr("sr.splitTotal", { count: result.legs.length })}
              </p>
              {result.feasible && result.split_amount_out ? (
                <>
                  <p className="mt-1 text-sm font-semibold text-white">
                    {formatAmount(result.split_amount_out, 6)} {plan?.to_token.symbol}
                  </p>
                  <p className="mt-0.5 text-[11px] text-slate-500">
                    {result.improvement_amount_out
                      ? tr("sr.overDirect", {
                          amount: formatAmount(result.improvement_amount_out, 6),
                          percent: result.improvement_percent ?? "",
                        })
                      : tr("sr.notBetter")}
                    {result.total_eta_seconds
                      ? ` · ${tr("sr.totalEta", {
                          eta: formatEta(result.total_eta_seconds, locale),
                        })}`
                      : ""}
                  </p>
                </>
              ) : (
                <p className="mt-1 text-xs text-slate-500">
                  {tr("sr.splitNotExecutable")}
                </p>
              )}
            </div>
          </div>

          <ol className="space-y-2">
            {result.legs.map((leg) => (
              <li
                key={leg.index}
                className="flex items-center justify-between gap-3 rounded-xl border border-white/[0.05] bg-white/[0.02] px-3 py-2 text-xs"
              >
                <span className="min-w-0">
                  <span className="block text-slate-300">
                    {tr("sr.leg", {
                      index: leg.index + 1,
                      input: formatAmount(leg.amount_in, 6),
                      output: leg.quote_id
                        ? `${formatAmount(leg.amount_out, 6)}${plan ? ` ${plan.to_token.symbol}` : ""}`
                        : tr("sr.legUnavailable"),
                    })}
                  </span>
                  <span className="block truncate text-[11px] text-slate-600">
                    {leg.error
                      ? leg.error
                      : `${providerLabel(leg.provider ?? "")}${
                          leg.eta_seconds
                            ? ` · ${tr("dt.quotes.eta", {
                                eta: formatEta(leg.eta_seconds, locale),
                              })}`
                            : ""
                        }`}
                  </span>
                </span>
                <span className="shrink-0 text-[11px] text-slate-500">
                  {leg.quote_id ? tr("sr.quoteReady") : tr("sr.noQuote")}
                </span>
              </li>
            ))}
          </ol>

          {result.warnings && result.warnings.length > 0 ? (
            <ul className="list-disc space-y-1 rounded-xl border border-amber-400/10 bg-amber-400/[0.05] px-4 py-2.5 text-[11px] text-amber-200/80">
              {result.warnings.map((warning) => (
                <li key={warning}>{warning}</li>
              ))}
            </ul>
          ) : null}
        </div>
      ) : null}
    </section>
  );
}
