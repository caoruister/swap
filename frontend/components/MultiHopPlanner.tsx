"use client";

import { useState } from "react";
import { useLocale, useT } from "@/components/LocaleProvider";
import { ApiError, getMultiHopQuotePlan } from "@/lib/api";
import { formatAmount, formatEta, formatUsd, providerLabel } from "@/lib/format";
import { t, type Locale } from "@/lib/i18n";
import type { Chain, MultiHopPath, MultiHopQuoteResponse, QuoteRequest, TokenRef } from "@/types/api";

interface MultiHopPlannerProps {
  quoteRequest: QuoteRequest | null;
  chains?: Chain[];
}

const CANDIDATE_OPTIONS = [2, 4, 6];

function planErrorMessage(error: unknown, locale: Locale): string {
  if (error instanceof ApiError) return error.message;
  if (error instanceof Error) return error.message;
  return t(locale, "dt.error.request");
}

function recommendationLabel(recommended: string, locale: Locale): string {
  switch (recommended) {
    case "multihop":
      return t(locale, "mh.rec.multihop");
    case "direct":
      return t(locale, "sr.rec.direct");
    default:
      return t(locale, "sr.rec.none");
  }
}

function recommendationClass(recommended: string): string {
  if (recommended === "multihop") {
    return "border-emerald-400/30 bg-emerald-400/10 text-emerald-300";
  }
  if (recommended === "direct") {
    return "border-sky-400/30 bg-sky-400/10 text-sky-300";
  }
  return "border-white/10 bg-white/[0.04] text-slate-400";
}

function tokenLabel(token: TokenRef, chains: Chain[]): string {
  const chain = chains.find((item) => item.id === token.chain_id);
  return chain ? `${token.symbol} (${chain.name})` : token.symbol;
}

function pathLabel(path: MultiHopPath, chains: Chain[], directLabel = "direct"): string {
  const intermediates = path.intermediate_tokens ?? [];
  if (intermediates.length === 0) return directLabel;
  return intermediates.map((token) => tokenLabel(token, chains)).join(" → ");
}

export default function MultiHopPlanner({ quoteRequest, chains = [] }: MultiHopPlannerProps) {
  const tr = useT();
  const locale = useLocale();
  const [maxCandidates, setMaxCandidates] = useState(4);
  const [response, setResponse] = useState<MultiHopQuoteResponse | null>(null);
  const [loading, setLoading] = useState(false);
  const [error, setError] = useState<string | null>(null);

  const handlePlan = async () => {
    if (!quoteRequest) return;
    setLoading(true);
    setError(null);
    try {
      const result = await getMultiHopQuotePlan({ ...quoteRequest, max_candidates: maxCandidates });
      setResponse(result);
    } catch (planError) {
      setError(planErrorMessage(planError, locale));
    } finally {
      setLoading(false);
    }
  };

  const plan = response?.plan;
  const bestPath =
    plan?.paths.find((path) => path.index === plan.best_path_index && path.feasible) ?? null;
  const toSymbol = response?.to_token.symbol ?? "";

  return (
    <section className="mt-6 rounded-2xl border border-white/[0.07] bg-white/[0.02] p-4 sm:p-5">
      <div className="flex flex-wrap items-start justify-between gap-3">
        <div>
          <h2 className="text-sm font-semibold text-white">{tr("mh.title")}</h2>
          <p className="mt-0.5 max-w-2xl text-xs leading-relaxed text-slate-500">{tr("mh.note")}</p>
        </div>
        <div className="flex items-center gap-2">
          <label htmlFor="multihop-candidates" className="text-[11px] text-slate-500">
            {tr("mh.candidates")}
          </label>
          <select
            id="multihop-candidates"
            value={maxCandidates}
            onChange={(event) => setMaxCandidates(Number(event.target.value))}
            className="rounded-lg border border-white/[0.08] bg-white/[0.03] px-2 py-1.5 text-xs text-slate-200 focus:border-[var(--brand-accent-border)] focus:outline-none"
          >
            {CANDIDATE_OPTIONS.map((option) => (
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
            {loading ? tr("sr.planning") : tr("mh.find")}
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

      {plan ? (
        <div className="mt-4 space-y-3">
          <div className="flex flex-wrap items-center gap-2">
            <span
              className={`rounded-full border px-2.5 py-0.5 text-[11px] font-semibold ${recommendationClass(plan.recommended)}`}
            >
              {recommendationLabel(plan.recommended, locale)}
            </span>
            <span className="text-[11px] text-slate-500">
              {tr("mh.summary", {
                hops: plan.max_hops,
                paths: tr(plan.paths.length === 1 ? "mh.path.one" : "mh.path.other", {
                  count: plan.paths.length,
                }),
                strategy: plan.strategy,
              })}
            </span>
          </div>

          {plan.reason ? <p className="text-[11px] text-slate-400">{plan.reason}</p> : null}

          <div className="grid grid-cols-1 gap-3 sm:grid-cols-2">
            <div className="rounded-xl border border-white/[0.06] bg-white/[0.02] p-3">
              <p className="text-[11px] uppercase tracking-wide text-slate-500">{tr("sr.bestDirect")}</p>
              {plan.direct ? (
                <>
                  <p className="mt-1 text-sm font-semibold text-white">
                    {formatAmount(plan.direct.amount_out, 6)} {toSymbol}
                  </p>
                  <p className="mt-0.5 text-[11px] text-slate-500">
                    {tr("sr.via", { provider: providerLabel(plan.direct.provider) })}
                    {plan.direct.eta_seconds
                      ? ` · ${tr("dt.quotes.eta", {
                          eta: formatEta(plan.direct.eta_seconds, locale),
                        })}`
                      : ""}
                    {plan.direct.fee_total_usd
                      ? ` · ${tr("sr.fees", { fees: formatUsd(plan.direct.fee_total_usd) })}`
                      : ""}
                  </p>
                </>
              ) : (
                <p className="mt-1 text-xs text-slate-500">{tr("sr.noDirect")}</p>
              )}
            </div>
            <div className="rounded-xl border border-white/[0.06] bg-white/[0.02] p-3">
              <p className="text-[11px] uppercase tracking-wide text-slate-500">{tr("mh.bestMultiHop")}</p>
              {bestPath ? (
                <>
                  <p className="mt-1 text-sm font-semibold text-white">
                    {formatAmount(bestPath.amount_out, 6)} {toSymbol}
                  </p>
                  <p className="mt-0.5 text-[11px] text-slate-500">
                    {tr("sr.via", { provider: pathLabel(bestPath, chains, tr("sr.bestDirect")) })}
                    {bestPath.improvement_amount_out
                      ? ` · ${tr("sr.overDirect", {
                          amount: formatAmount(bestPath.improvement_amount_out, 6),
                          percent: bestPath.improvement_percent ?? "",
                        })}`
                      : ""}
                    {bestPath.total_eta_seconds
                      ? ` · ${tr("sr.totalEta", {
                          eta: formatEta(bestPath.total_eta_seconds, locale),
                        })}`
                      : ""}
                  </p>
                </>
              ) : (
                <p className="mt-1 text-xs text-slate-500">{tr("mh.noMultiHop")}</p>
              )}
            </div>
          </div>

          <ul className="space-y-2">
            {plan.paths.map((path) => {
              const isBest = path.index === plan.best_path_index && path.feasible;
              return (
                <li
                  key={path.index}
                  className={`rounded-xl border px-3 py-2 text-xs ${
                    isBest
                      ? "border-emerald-400/25 bg-emerald-400/[0.06]"
                      : "border-white/[0.05] bg-white/[0.02]"
                  }`}
                >
                  <div className="flex flex-wrap items-center justify-between gap-2">
                    <span className="min-w-0 text-slate-300">
                      {tr("sr.via", { provider: pathLabel(path, chains, tr("sr.bestDirect")) })}
                      {isBest ? (
                        <span className="ml-2 rounded-full border border-emerald-400/30 bg-emerald-400/10 px-2 py-0.5 text-[10px] font-semibold text-emerald-300">
                          {tr("mh.bestPath")}
                        </span>
                      ) : null}
                    </span>
                    <span className="shrink-0 text-[11px] text-slate-400">
                      {path.feasible
                        ? `${formatAmount(path.amount_out, 6)} ${toSymbol}`
                        : tr("mh.notExecutable")}
                    </span>
                  </div>
                  <ol className="mt-1.5 space-y-1">
                    {(path.hops ?? []).map((hop) => (
                      <li
                        key={hop.index}
                        className="flex items-center justify-between gap-3 text-[11px] text-slate-500"
                      >
                        <span className="min-w-0 truncate">
                          {tr("mh.hop", {
                            index: hop.index + 1,
                            from: hop.from_token.symbol,
                            to: hop.to_token.symbol,
                          })}
                          {hop.error
                            ? ` · ${hop.error}`
                            : hop.provider
                              ? ` · ${providerLabel(hop.provider)}`
                              : ""}
                        </span>
                        <span className="shrink-0 text-slate-400">
                          {hop.error
                            ? tr("mh.unavailable")
                            : `${formatAmount(hop.amount_out, 6)}${
                                hop.eta_seconds
                                  ? ` · ${formatEta(hop.eta_seconds, locale)}`
                                  : ""
                              }`}
                        </span>
                      </li>
                    ))}
                  </ol>
                  {path.error ? (
                    <p className="mt-1 text-[11px] text-amber-200/80">{path.error}</p>
                  ) : null}
                </li>
              );
            })}
          </ul>

          {plan.warnings && plan.warnings.length > 0 ? (
            <ul className="list-disc space-y-1 rounded-xl border border-amber-400/10 bg-amber-400/[0.05] px-4 py-2.5 text-[11px] text-amber-200/80">
              {plan.warnings.map((warning) => (
                <li key={warning}>{warning}</li>
              ))}
            </ul>
          ) : null}
        </div>
      ) : null}
    </section>
  );
}
