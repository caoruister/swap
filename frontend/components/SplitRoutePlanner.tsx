"use client";

import { useState } from "react";
import { ApiError, getSplitQuotePlan } from "@/lib/api";
import { formatAmount, formatEta, formatUsd, providerLabel } from "@/lib/format";
import type { QuoteRequest, SplitQuoteResponse } from "@/types/api";

interface SplitRoutePlannerProps {
  quoteRequest: QuoteRequest | null;
}

const LEG_OPTIONS = [2, 3, 4];

function planErrorMessage(error: unknown): string {
  if (error instanceof ApiError) return error.message;
  return error instanceof Error ? error.message : "Request failed";
}

function recommendationLabel(recommended: string): string {
  switch (recommended) {
    case "split":
      return "Split recommended";
    case "direct":
      return "Direct route recommended";
    default:
      return "No executable route";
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
      setError(planErrorMessage(planError));
    } finally {
      setLoading(false);
    }
  };

  const result = plan?.plan;

  return (
    <section className="mt-6 rounded-2xl border border-white/[0.07] bg-white/[0.02] p-4 sm:p-5">
      <div className="flex flex-wrap items-start justify-between gap-3">
        <div>
          <h2 className="text-sm font-semibold text-white">Split route planner</h2>
          <p className="mt-0.5 max-w-2xl text-xs leading-relaxed text-slate-500">
            Compare the best single quote against splitting the amount across multiple legs.
            Split legs are separate transactions signed individually — they are not atomic.
          </p>
        </div>
        <div className="flex items-center gap-2">
          <label htmlFor="split-legs" className="text-[11px] text-slate-500">
            Legs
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
            {loading ? "Planning…" : "Plan split route"}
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
              {recommendationLabel(result.recommended)}
            </span>
            <span className="text-[11px] text-slate-500">
              {result.legs_requested} legs requested · {result.legs_feasible} feasible · strategy{" "}
              {result.strategy}
            </span>
          </div>

          <div className="grid grid-cols-1 gap-3 sm:grid-cols-2">
            <div className="rounded-xl border border-white/[0.06] bg-white/[0.02] p-3">
              <p className="text-[11px] uppercase tracking-wide text-slate-500">Best direct</p>
              {result.direct ? (
                <>
                  <p className="mt-1 text-sm font-semibold text-white">
                    {formatAmount(result.direct.amount_out, 6)} {plan?.to_token.symbol}
                  </p>
                  <p className="mt-0.5 text-[11px] text-slate-500">
                    via {providerLabel(result.direct.provider)}
                    {result.direct.eta_seconds
                      ? ` · ETA ${formatEta(result.direct.eta_seconds)}`
                      : ""}
                    {result.direct.fee_total_usd
                      ? ` · fees ${formatUsd(result.direct.fee_total_usd)}`
                      : ""}
                  </p>
                </>
              ) : (
                <p className="mt-1 text-xs text-slate-500">No executable direct quote</p>
              )}
            </div>
            <div className="rounded-xl border border-white/[0.06] bg-white/[0.02] p-3">
              <p className="text-[11px] uppercase tracking-wide text-slate-500">
                Split total ({result.legs.length} legs)
              </p>
              {result.feasible && result.split_amount_out ? (
                <>
                  <p className="mt-1 text-sm font-semibold text-white">
                    {formatAmount(result.split_amount_out, 6)} {plan?.to_token.symbol}
                  </p>
                  <p className="mt-0.5 text-[11px] text-slate-500">
                    {result.improvement_amount_out
                      ? `+${formatAmount(result.improvement_amount_out, 6)} (${result.improvement_percent}%) over direct`
                      : "Not better than direct"}
                    {result.total_eta_seconds
                      ? ` · total ETA ${formatEta(result.total_eta_seconds)}`
                      : ""}
                  </p>
                </>
              ) : (
                <p className="mt-1 text-xs text-slate-500">
                  Split is not executable with all requested legs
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
                    Leg {leg.index + 1} · {formatAmount(leg.amount_in, 6)} →{" "}
                    {leg.quote_id
                      ? `${formatAmount(leg.amount_out, 6)}${plan ? ` ${plan.to_token.symbol}` : ""}`
                      : "unavailable"}
                  </span>
                  <span className="block truncate text-[11px] text-slate-600">
                    {leg.error
                      ? leg.error
                      : `${providerLabel(leg.provider ?? "")}${
                          leg.eta_seconds ? ` · ETA ${formatEta(leg.eta_seconds)}` : ""
                        }`}
                  </span>
                </span>
                <span className="shrink-0 text-[11px] text-slate-500">
                  {leg.quote_id ? "Quote ready" : "No quote"}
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
