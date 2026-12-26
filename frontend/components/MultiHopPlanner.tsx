"use client";

import { useState } from "react";
import { ApiError, getMultiHopQuotePlan } from "@/lib/api";
import { formatAmount, formatEta, formatUsd, providerLabel } from "@/lib/format";
import type { Chain, MultiHopPath, MultiHopQuoteResponse, QuoteRequest, TokenRef } from "@/types/api";

interface MultiHopPlannerProps {
  quoteRequest: QuoteRequest | null;
  chains?: Chain[];
}

const CANDIDATE_OPTIONS = [2, 4, 6];

function planErrorMessage(error: unknown): string {
  if (error instanceof ApiError) return error.message;
  return error instanceof Error ? error.message : "Request failed";
}

function recommendationLabel(recommended: string): string {
  switch (recommended) {
    case "multihop":
      return "Multi-hop recommended";
    case "direct":
      return "Direct route recommended";
    default:
      return "No executable route";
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

function pathLabel(path: MultiHopPath, chains: Chain[]): string {
  const intermediates = path.intermediate_tokens ?? [];
  if (intermediates.length === 0) return "direct";
  return intermediates.map((token) => tokenLabel(token, chains)).join(" → ");
}

export default function MultiHopPlanner({ quoteRequest, chains = [] }: MultiHopPlannerProps) {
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
      setError(planErrorMessage(planError));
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
          <h2 className="text-sm font-semibold text-white">Multi-hop route planner</h2>
          <p className="mt-0.5 max-w-2xl text-xs leading-relaxed text-slate-500">
            Compare the best direct route against routes that hop through an intermediate hub
            asset. Each hop is a separate, non-atomic swap and intermediate assets sit in your
            wallet between hops.
          </p>
        </div>
        <div className="flex items-center gap-2">
          <label htmlFor="multihop-candidates" className="text-[11px] text-slate-500">
            Candidate hubs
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
            {loading ? "Planning…" : "Find multi-hop routes"}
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
              {recommendationLabel(plan.recommended)}
            </span>
            <span className="text-[11px] text-slate-500">
              Up to {plan.max_hops} hops · {plan.paths.length}{" "}
              {plan.paths.length === 1 ? "path" : "paths"} evaluated · strategy {plan.strategy}
            </span>
          </div>

          {plan.reason ? <p className="text-[11px] text-slate-400">{plan.reason}</p> : null}

          <div className="grid grid-cols-1 gap-3 sm:grid-cols-2">
            <div className="rounded-xl border border-white/[0.06] bg-white/[0.02] p-3">
              <p className="text-[11px] uppercase tracking-wide text-slate-500">Best direct</p>
              {plan.direct ? (
                <>
                  <p className="mt-1 text-sm font-semibold text-white">
                    {formatAmount(plan.direct.amount_out, 6)} {toSymbol}
                  </p>
                  <p className="mt-0.5 text-[11px] text-slate-500">
                    via {providerLabel(plan.direct.provider)}
                    {plan.direct.eta_seconds ? ` · ETA ${formatEta(plan.direct.eta_seconds)}` : ""}
                    {plan.direct.fee_total_usd ? ` · fees ${formatUsd(plan.direct.fee_total_usd)}` : ""}
                  </p>
                </>
              ) : (
                <p className="mt-1 text-xs text-slate-500">No executable direct quote</p>
              )}
            </div>
            <div className="rounded-xl border border-white/[0.06] bg-white/[0.02] p-3">
              <p className="text-[11px] uppercase tracking-wide text-slate-500">Best multi-hop</p>
              {bestPath ? (
                <>
                  <p className="mt-1 text-sm font-semibold text-white">
                    {formatAmount(bestPath.amount_out, 6)} {toSymbol}
                  </p>
                  <p className="mt-0.5 text-[11px] text-slate-500">
                    via {pathLabel(bestPath, chains)}
                    {bestPath.improvement_amount_out
                      ? ` · +${formatAmount(bestPath.improvement_amount_out, 6)} (${bestPath.improvement_percent}%) over direct`
                      : ""}
                    {bestPath.total_eta_seconds
                      ? ` · total ETA ${formatEta(bestPath.total_eta_seconds)}`
                      : ""}
                  </p>
                </>
              ) : (
                <p className="mt-1 text-xs text-slate-500">No executable multi-hop path</p>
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
                      via {pathLabel(path, chains)}
                      {isBest ? (
                        <span className="ml-2 rounded-full border border-emerald-400/30 bg-emerald-400/10 px-2 py-0.5 text-[10px] font-semibold text-emerald-300">
                          Best path
                        </span>
                      ) : null}
                    </span>
                    <span className="shrink-0 text-[11px] text-slate-400">
                      {path.feasible
                        ? `${formatAmount(path.amount_out, 6)} ${toSymbol}`
                        : "Not executable"}
                    </span>
                  </div>
                  <ol className="mt-1.5 space-y-1">
                    {(path.hops ?? []).map((hop) => (
                      <li
                        key={hop.index}
                        className="flex items-center justify-between gap-3 text-[11px] text-slate-500"
                      >
                        <span className="min-w-0 truncate">
                          Hop {hop.index + 1} · {hop.from_token.symbol} → {hop.to_token.symbol}
                          {hop.error
                            ? ` · ${hop.error}`
                            : hop.provider
                              ? ` · ${providerLabel(hop.provider)}`
                              : ""}
                        </span>
                        <span className="shrink-0 text-slate-400">
                          {hop.error
                            ? "Unavailable"
                            : `${formatAmount(hop.amount_out, 6)}${
                                hop.eta_seconds ? ` · ${formatEta(hop.eta_seconds)}` : ""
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
