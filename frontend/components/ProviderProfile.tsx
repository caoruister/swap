"use client";

import Link from "next/link";
import { useEffect, useMemo, useState } from "react";
import { useLocale, useT } from "@/components/LocaleProvider";
import { getProviderHealth, getProviderScores, getQuoteCompare } from "@/lib/api";
import { formatAmount, formatEta, providerLabel } from "@/lib/format";
import { localizedHref, t, type Locale, type MessageKey } from "@/lib/i18n";
import { providerKindLabel } from "@/lib/providerContent";
import { providerScoreText } from "@/lib/providerScoreText";
import {
  formatLatencyMs,
  formatObservedSince,
  formatPercent,
  providerHealthStatusLabel,
  summarizeProviderHealth,
  type ProviderHealthStatus,
} from "@/lib/provider-health";
import { findProviderRouteHref, type ProviderSource } from "@/lib/providers";
import type {
  ProviderHealthResponse,
  ProviderQuoteStats,
  ProviderScoreItem,
  ProviderScoreResponse,
  QuoteComparePair,
  QuoteCompareResponse,
} from "@/types/api";

interface ProviderProfileProps {
  slug: string;
  source: ProviderSource;
}

interface RouteStat {
  pair: QuoteComparePair;
  stats: ProviderQuoteStats;
  href: string | null;
}

function ratingLabel(item: ProviderScoreItem, locale: Locale): string {
  if (item.rating === "disabled") return t(locale, "pd.disabled");
  if (!item.rated) return t(locale, "pd.unrated");
  return item.rating;
}

function ratingClass(item: ProviderScoreItem): string {
  if (item.status === "disabled" || item.rating === "disabled") {
    return "border-rose-400/30 bg-rose-400/10 text-rose-300";
  }
  if (!item.rated) return "border-white/10 bg-white/[0.04] text-slate-400";
  switch (item.rating) {
    case "A":
      return "border-emerald-400/30 bg-emerald-400/10 text-emerald-300";
    case "B":
      return "border-sky-400/30 bg-sky-400/10 text-sky-300";
    case "C":
      return "border-amber-400/30 bg-amber-400/10 text-amber-300";
    default:
      return "border-rose-400/30 bg-rose-400/10 text-rose-300";
  }
}

function formatTimestamp(value?: string): string {
  if (!value) return "—";
  const timestamp = Date.parse(value);
  if (!Number.isFinite(timestamp) || timestamp <= 0) return "—";
  return `${new Date(timestamp).toISOString().slice(0, 16).replace("T", " ")} UTC`;
}

function healthStatusClass(status: ProviderHealthStatus): string {
  switch (status) {
    case "operational":
      return "border-emerald-400/30 bg-emerald-400/10 text-emerald-300";
    case "degraded":
      return "border-amber-400/30 bg-amber-400/10 text-amber-300";
    default:
      return "border-white/10 bg-white/[0.04] text-slate-400";
  }
}

const DIMENSION_KEYS: Record<string, MessageKey> = {
  transaction_success: "pd.dim.transactionSuccess",
  safety: "pd.dim.safety",
  output_accuracy: "pd.dim.outputAccuracy",
  exception_handling: "pd.dim.exceptionHandling",
  arrival_speed: "pd.dim.arrivalSpeed",
  api_stability: "pd.dim.apiStability",
};

function dimensionLabel(key: string, fallback: string, locale: Locale): string {
  const dictKey = DIMENSION_KEYS[key];
  return dictKey ? t(locale, dictKey) : fallback;
}

export default function ProviderProfile({ slug, source }: ProviderProfileProps) {
  const tr = useT();
  const locale = useLocale();
  const [score, setScore] = useState<ProviderScoreItem | null>(null);
  const [scoreLoaded, setScoreLoaded] = useState(false);
  const [scoreError, setScoreError] = useState<string | null>(null);
  const [health, setHealth] = useState<ProviderHealthResponse | null>(null);
  const [healthLoaded, setHealthLoaded] = useState(false);
  const [healthError, setHealthError] = useState<string | null>(null);
  const [compare, setCompare] = useState<QuoteCompareResponse | null>(null);
  const [compareLoaded, setCompareLoaded] = useState(false);
  const [compareError, setCompareError] = useState<string | null>(null);

  useEffect(() => {
    let cancelled = false;
    getProviderHealth()
      .then((response) => {
        if (!cancelled) setHealth(response);
      })
      .catch((error: unknown) => {
        if (cancelled) return;
        setHealthError(
          error instanceof Error
            ? error.message
            : t(locale, "pp.health.loadError"),
        );
      })
      .finally(() => {
        if (!cancelled) setHealthLoaded(true);
      });

    getProviderScores()
      .then((response: ProviderScoreResponse) => {
        if (cancelled) return;
        const found =
          response.providers.find(
            (item) => item.provider.toLowerCase() === slug.toLowerCase(),
          ) ?? null;
        setScore(found);
      })
      .catch((error: unknown) => {
        if (cancelled) return;
        setScoreError(
          error instanceof Error ? error.message : t(locale, "pp.score.loadError"),
        );
      })
      .finally(() => {
        if (!cancelled) setScoreLoaded(true);
      });

    getQuoteCompare({ provider: slug, source })
      .then((response: QuoteCompareResponse) => {
        if (!cancelled) setCompare(response);
      })
      .catch((error: unknown) => {
        if (cancelled) return;
        setCompareError(
          error instanceof Error
            ? error.message
            : t(locale, "pp.history.loadError"),
        );
      })
      .finally(() => {
        if (!cancelled) setCompareLoaded(true);
      });

    return () => {
      cancelled = true;
    };
  }, [slug, source, locale]);

  const history = useMemo(() => {
    if (!compare) return null;
    const routes: RouteStat[] = [];
    let snapshots = 0;
    let observations = 0;
    let quotes = 0;
    let wins = 0;
    let riskyQuotes = 0;
    let providerRiskQuotes = 0;
    let etaWeighted = 0;
    let etaQuotes = 0;
    let latestQuotedAt = "";
    for (const pair of compare.pairs ?? []) {
      const stats = (pair.providers ?? []).find(
        (item) => item.provider.toLowerCase() === slug.toLowerCase(),
      );
      if (!stats) continue;
      const pairSamples = pair.summary?.samples ?? 0;
      snapshots += pairSamples;
      observations += stats.observations;
      quotes += stats.quotes;
      wins += stats.wins;
      riskyQuotes += stats.risky_quotes ?? 0;
      providerRiskQuotes += stats.provider_risk_quotes ?? 0;
      if (stats.average_eta_seconds && stats.quotes > 0) {
        etaWeighted += stats.average_eta_seconds * stats.quotes;
        etaQuotes += stats.quotes;
      }
      if (stats.last_quoted_at && stats.last_quoted_at > latestQuotedAt) {
        latestQuotedAt = stats.last_quoted_at;
      }
      routes.push({ pair, stats, href: findProviderRouteHref(pair) });
    }
    routes.sort((a, b) => {
      if (a.stats.quotes !== b.stats.quotes) return b.stats.quotes - a.stats.quotes;
      if (a.stats.wins !== b.stats.wins) return b.stats.wins - a.stats.wins;
      return a.pair.from_token.localeCompare(b.pair.from_token);
    });
    return {
      routes,
      snapshots,
      observations,
      quotes,
      wins,
      riskyQuotes,
      providerRiskQuotes,
      etaSeconds: etaQuotes > 0 ? etaWeighted / etaQuotes : null,
      latestQuotedAt,
      winRate: snapshots > 0 ? (wins / snapshots) * 100 : null,
    };
  }, [compare, slug]);

  const healthSummary = useMemo(
    () => (health ? summarizeProviderHealth(health, slug) : null),
    [health, slug],
  );
  const observedSince = formatObservedSince(health?.observed_since);

  const sourceLabel = tr(source === "direct" ? "pp.source.direct" : "pp.source.wallet");

  return (
    <div className="mt-8 space-y-6">
      <section
        aria-labelledby="provider-score-heading"
        className="rounded-2xl border border-white/[0.07] bg-white/[0.025] p-5 sm:p-6"
      >
        <div className="flex flex-wrap items-start justify-between gap-3">
          <div>
            <h2 id="provider-score-heading" className="text-base font-semibold text-white">
              {tr("pp.score.title")}
            </h2>
            <p className="mt-0.5 text-xs leading-relaxed text-slate-500">
              {tr("pp.score.note")}
            </p>
          </div>
          <Link
            href={localizedHref(locale, "/providers")}
            className="rounded-full border border-white/10 bg-white/[0.04] px-3 py-1 text-[11px] font-medium text-slate-300 transition hover:border-white/20 hover:text-white"
          >
            {tr("pp.allScores")}
          </Link>
        </div>

        {!scoreLoaded ? (
          <div className="mt-4 h-36 animate-pulse rounded-xl border border-white/[0.05] bg-white/[0.02]" />
        ) : scoreError ? (
          <p
            role="alert"
            className="mt-4 rounded-xl border border-rose-400/20 bg-rose-500/10 px-3 py-2 text-xs text-rose-200"
          >
            Provider score is temporarily unavailable: {scoreError}
          </p>
        ) : score ? (
          <div className="mt-4">
            <div className="flex flex-wrap items-center gap-2">
              <span className="font-mono text-lg font-semibold text-white">
                {providerLabel(score.provider)}
              </span>
              <span className="rounded-full border border-white/10 bg-white/[0.04] px-2 py-0.5 text-[10px] font-medium uppercase tracking-wide text-slate-400">
                {providerKindLabel(score.kind, locale)}
              </span>
              <span
                className={`rounded-full border px-2.5 py-0.5 text-[11px] font-semibold ${ratingClass(score)}`}
              >
                {ratingLabel(score, locale)}
              </span>
              {score.rated && score.score !== undefined ? (
                <span className="text-sm font-medium text-slate-200">
                  {tr("pd.score", { score: score.score.toFixed(1) })}
                </span>
              ) : null}
              <span className="text-[11px] text-slate-500">
                {tr("pd.coverage", { coverage: score.coverage_percent.toFixed(0) })}
              </span>
            </div>
            <p className="mt-2 text-xs leading-relaxed text-slate-500">
              {tr("pp.score.summaryLine", {
                quotes: score.quote_samples,
                tracked: score.tracked_swaps,
                unit: tr(score.kind === "direct" ? "pd.unit.direct" : "pd.unit.swaps"),
              })}{" "}
              (
              {[
                tr("pd.detail.completed", { count: score.completed_swaps }),
                tr("pd.detail.failed", { count: score.failed_swaps }),
                score.pending_swaps
                  ? tr("pd.detail.pending", { count: score.pending_swaps })
                  : null,
                score.expired_swaps
                  ? tr("pd.detail.expired", { count: score.expired_swaps })
                  : null,
                score.refunded_swaps
                  ? tr("pd.detail.refunded", { count: score.refunded_swaps })
                  : null,
              ]
                .filter((item): item is string => Boolean(item))
                .join(tr("pd.listSep"))}
              )
            </p>
            {score.kind === "direct" &&
            (score.average_drift_percent !== undefined ||
              score.average_arrival_seconds !== undefined) ? (
              <p className="mt-1 text-xs leading-relaxed text-slate-500">
                {tr("pd.directEvidence")}
                {score.average_drift_percent !== undefined
                  ? ` ${tr("pd.avgDrift", {
                      value: score.average_drift_percent.toFixed(2),
                    })}`
                  : ""}
                {score.average_arrival_seconds !== undefined
                  ? ` ${tr("pd.avgArrival", {
                      minutes: Math.max(1, Math.round(score.average_arrival_seconds / 60)),
                    })}`
                  : ""}
              </p>
            ) : null}
            {score.reason ? (
              <p className="mt-1 text-xs leading-relaxed text-amber-200/80">
                {providerScoreText(score.reason, locale)}
              </p>
            ) : null}
            <dl className="mt-4 grid grid-cols-1 gap-1.5 sm:grid-cols-2 lg:grid-cols-3">
              {score.dimensions.map((dimension) => (
                <div
                  key={dimension.key}
                  className="rounded-xl border border-white/[0.05] bg-white/[0.02] px-3 py-2"
                >
                  <dt className="flex items-start justify-between gap-2 text-[11px] text-slate-400">
                    <span>{dimensionLabel(dimension.key, dimension.label, locale)}</span>
                    <span className="shrink-0 font-mono text-slate-200">
                      {dimension.rated && dimension.score !== undefined
                        ? dimension.score.toFixed(0)
                        : "—"}
                    </span>
                  </dt>
                  <dd className="mt-1 text-[10px] leading-relaxed text-slate-600">
                    {providerScoreText(dimension.detail, locale) ||
                      tr("pd.samples", { count: dimension.samples })}
                  </dd>
                </div>
              ))}
            </dl>
            <p className="mt-3 text-[10px] text-slate-600">
              {tr("pp.evaluated", { time: formatTimestamp(score.evaluated_at) })}
            </p>
          </div>
        ) : (
          <div className="mt-4 rounded-xl border border-dashed border-white/10 bg-white/[0.02] px-4 py-5 text-xs leading-relaxed text-slate-500">
            {tr("pp.score.notConfigured")}
          </div>
        )}
      </section>

      <section
        aria-labelledby="provider-health-heading"
        className="rounded-2xl border border-white/[0.07] bg-white/[0.025] p-5 sm:p-6"
      >
        <div className="flex flex-wrap items-start justify-between gap-3">
          <div>
            <h2 id="provider-health-heading" className="text-base font-semibold text-white">
              {tr("pp.health.title")}
            </h2>
            <p className="mt-0.5 text-xs leading-relaxed text-slate-500">
              {tr("pp.health.note")}
            </p>
          </div>
          <Link
            href={localizedHref(locale, "/providers")}
            className="rounded-full border border-white/10 bg-white/[0.04] px-3 py-1 text-[11px] font-medium text-slate-300 transition hover:border-white/20 hover:text-white"
          >
            {tr("pp.health.all")}
          </Link>
        </div>

        {!healthLoaded ? (
          <div className="mt-4 h-24 animate-pulse rounded-xl border border-white/[0.05] bg-white/[0.02]" />
        ) : healthError ? (
          <p
            role="alert"
            className="mt-4 rounded-xl border border-rose-400/20 bg-rose-500/10 px-3 py-2 text-xs text-rose-200"
          >
            {tr("pp.health.error", { detail: healthError ?? "" })}
          </p>
        ) : !healthSummary || healthSummary.status === "no_data" ? (
          <div className="mt-4 rounded-xl border border-dashed border-white/10 bg-white/[0.02] px-4 py-5 text-xs leading-relaxed text-slate-500">
            {healthSummary ? tr("pp.health.noSamples") : tr("pp.health.notConfigured")}
          </div>
        ) : (
          <div className="mt-4">
            <div className="flex flex-wrap items-center gap-2">
              <span
                className={`rounded-full border px-2.5 py-0.5 text-[11px] font-semibold ${healthStatusClass(healthSummary.status)}`}
              >
                {providerHealthStatusLabel(healthSummary.status, locale)}
              </span>
              <span className="text-[11px] text-slate-500">
                {tr("pp.health.callLine", {
                  requests: healthSummary.requests,
                  errors: tr(
                    healthSummary.errors === 1
                      ? "pp.health.errorCount.one"
                      : "pp.health.errorCount.other",
                    { count: healthSummary.errors },
                  ),
                })}
                {healthSummary.businessErrors > 0
                  ? tr(
                      healthSummary.businessErrors === 1
                        ? "pp.health.businessLine.one"
                        : "pp.health.businessLine.other",
                      { count: healthSummary.businessErrors },
                    )
                  : ""}
              </span>
            </div>
            <div className="mt-3 grid grid-cols-2 gap-2 sm:grid-cols-4">
              <div className="rounded-xl border border-white/[0.05] bg-white/[0.02] px-3 py-2">
                <p className="text-[10px] uppercase tracking-wide text-slate-600">
                  {tr("pp.tile.availability")}
                </p>
                <p className="mt-0.5 font-medium text-slate-200">
                  {formatPercent(healthSummary.successRatePercent)}
                </p>
              </div>
              <div className="rounded-xl border border-white/[0.05] bg-white/[0.02] px-3 py-2">
                <p className="text-[10px] uppercase tracking-wide text-slate-600">
                  {tr("pp.tile.avgLatency")}
                </p>
                <p className="mt-0.5 font-medium text-slate-200">
                  {formatLatencyMs(healthSummary.averageLatencyMs)}
                </p>
              </div>
              <div className="rounded-xl border border-white/[0.05] bg-white/[0.02] px-3 py-2">
                <p className="text-[10px] uppercase tracking-wide text-slate-600">
                  {tr("pp.tile.observedCalls")}
                </p>
                <p className="mt-0.5 font-medium text-slate-200">
                  {healthSummary.requests}
                </p>
              </div>
              <div className="rounded-xl border border-white/[0.05] bg-white/[0.02] px-3 py-2">
                <p className="text-[10px] uppercase tracking-wide text-slate-600">{tr("pp.tile.errors")}</p>
                <p className="mt-0.5 font-medium text-slate-200">
                  {healthSummary.errors}
                </p>
              </div>
            </div>
            <div className="mt-4 overflow-x-auto rounded-xl border border-white/[0.06]">
              <table className="w-full min-w-[34rem] text-left text-xs">
                <thead className="border-b border-white/[0.06] bg-white/[0.02] text-[10px] uppercase tracking-wide text-slate-500">
                  <tr>
                    <th className="px-3 py-2 font-medium">{tr("pp.col.operation")}</th>
                    <th className="px-3 py-2 font-medium">{tr("pp.col.calls")}</th>
                    <th className="px-3 py-2 font-medium">{tr("pp.col.errors")}</th>
                    <th className="px-3 py-2 font-medium">{tr("pp.col.availability")}</th>
                    <th className="px-3 py-2 font-medium">{tr("pp.col.avg")}</th>
                    <th className="px-3 py-2 font-medium">{tr("pp.col.p50")}</th>
                    <th className="px-3 py-2 font-medium">{tr("pp.col.p95")}</th>
                  </tr>
                </thead>
                <tbody className="divide-y divide-white/[0.05]">
                  {healthSummary.operations.map((operation) => (
                    <tr key={operation.operation} className="text-slate-300">
                      <td className="px-3 py-2 font-medium capitalize text-white">
                        {operation.operation}
                      </td>
                      <td className="px-3 py-2">{operation.requests}</td>
                      <td className="px-3 py-2">{operation.errors}</td>
                      <td className="px-3 py-2">
                        {formatPercent(operation.successRatePercent)}
                      </td>
                      <td className="px-3 py-2">{formatLatencyMs(operation.averageLatencyMs)}</td>
                      <td className="px-3 py-2">{formatLatencyMs(operation.p50LatencyMs)}</td>
                      <td className="px-3 py-2">{formatLatencyMs(operation.p95LatencyMs)}</td>
                    </tr>
                  ))}
                </tbody>
              </table>
            </div>
            <p className="mt-2 text-[10px] leading-relaxed text-slate-600">
              {observedSince ? tr("pp.health.since", { since: observedSince }) : ""}
              {tr("pp.health.noteBottom")}
            </p>
          </div>
        )}
      </section>

      <section
        aria-labelledby="provider-history-heading"
        className="rounded-2xl border border-white/[0.07] bg-white/[0.025] p-5 sm:p-6"
      >
        <div className="flex flex-wrap items-start justify-between gap-3">
          <div>
            <h2 id="provider-history-heading" className="text-base font-semibold text-white">
              {tr("pp.history.title")}
            </h2>
            <p className="mt-0.5 text-xs leading-relaxed text-slate-500">
              {tr("pp.history.note", { source: sourceLabel })}
            </p>
          </div>
          <Link
            href={localizedHref(locale, "/compare")}
            className="rounded-full border border-white/10 bg-white/[0.04] px-3 py-1 text-[11px] font-medium text-slate-300 transition hover:border-white/20 hover:text-white"
          >
            {tr("pp.history.board")}
          </Link>
        </div>

        {!compareLoaded ? (
          <div className="mt-4 h-24 animate-pulse rounded-xl border border-white/[0.05] bg-white/[0.02]" />
        ) : compareError ? (
          <p
            role="alert"
            className="mt-4 rounded-xl border border-rose-400/20 bg-rose-500/10 px-3 py-2 text-xs text-rose-200"
          >
            {tr("pp.history.error", { detail: compareError ?? "" })}
          </p>
        ) : !history || history.routes.length === 0 || history.quotes === 0 ? (
          <div className="mt-4 rounded-xl border border-dashed border-white/10 bg-white/[0.02] px-4 py-5 text-xs leading-relaxed text-slate-500">
            {tr("pp.history.empty", { source: sourceLabel })}
          </div>
        ) : (
          <div className="mt-4">
            <div className="grid grid-cols-2 gap-2 sm:grid-cols-3 lg:grid-cols-6">
              <div className="rounded-xl border border-white/[0.05] bg-white/[0.02] px-3 py-2">
                <p className="text-[10px] uppercase tracking-wide text-slate-600">{tr("pp.tile.routes")}</p>
                <p className="mt-0.5 font-medium text-slate-200">{history.routes.length}</p>
              </div>
              <div className="rounded-xl border border-white/[0.05] bg-white/[0.02] px-3 py-2">
                <p className="text-[10px] uppercase tracking-wide text-slate-600">{tr("pp.tile.snapshots")}</p>
                <p className="mt-0.5 font-medium text-slate-200">{history.snapshots}</p>
              </div>
              <div className="rounded-xl border border-white/[0.05] bg-white/[0.02] px-3 py-2">
                <p className="text-[10px] uppercase tracking-wide text-slate-600">{tr("pp.tile.quotes")}</p>
                <p className="mt-0.5 font-medium text-slate-200">{history.quotes}</p>
              </div>
              <div className="rounded-xl border border-white/[0.05] bg-white/[0.02] px-3 py-2">
                <p className="text-[10px] uppercase tracking-wide text-slate-600">{tr("pp.tile.wins")}</p>
                <p className="mt-0.5 font-medium text-slate-200">{history.wins}</p>
              </div>
              <div className="rounded-xl border border-white/[0.05] bg-white/[0.02] px-3 py-2">
                <p className="text-[10px] uppercase tracking-wide text-slate-600">{tr("pp.tile.winRate")}</p>
                <p className="mt-0.5 font-medium text-slate-200">
                  {history.winRate !== null ? `${history.winRate.toFixed(1)}%` : "—"}
                </p>
              </div>
              <div className="rounded-xl border border-white/[0.05] bg-white/[0.02] px-3 py-2">
                <p className="text-[10px] uppercase tracking-wide text-slate-600">{tr("pp.tile.avgEta")}</p>
                <p className="mt-0.5 font-medium text-slate-200">
                  {formatEta(history.etaSeconds ?? undefined, locale)}
                </p>
              </div>
            </div>
            {history.quotes > 0 ? (
              <p className="mt-3 text-[11px] leading-relaxed text-slate-500">
                {tr("pp.risk.base", {
                  risky: history.riskyQuotes,
                  quotes: history.quotes,
                })}
                {history.providerRiskQuotes > 0
                  ? tr("pp.risk.provider", { count: history.providerRiskQuotes })
                  : ""}
                {history.latestQuotedAt
                  ? tr("pp.risk.latest", { time: formatTimestamp(history.latestQuotedAt) })
                  : ""}
              </p>
            ) : null}

            <div className="mt-4 overflow-x-auto rounded-xl border border-white/[0.06]">
              <table className="w-full min-w-[36rem] text-left text-xs">
                <thead className="border-b border-white/[0.06] bg-white/[0.02] text-[10px] uppercase tracking-wide text-slate-500">
                  <tr>
                    <th className="px-3 py-2 font-medium">{tr("pp.col.route")}</th>
                    <th className="px-3 py-2 font-medium">{tr("pp.col.samples")}</th>
                    <th className="px-3 py-2 font-medium">{tr("pp.col.quotes")}</th>
                    <th className="px-3 py-2 font-medium">{tr("pp.col.wins")}</th>
                    <th className="px-3 py-2 font-medium">{tr("pp.col.winRate")}</th>
                    <th className="px-3 py-2 font-medium">{tr("pp.col.avgOutput")}</th>
                    <th className="px-3 py-2 font-medium">{tr("pp.col.avgEta")}</th>
                  </tr>
                </thead>
                <tbody className="divide-y divide-white/[0.05]">
                  {history.routes.slice(0, 8).map((entry) => (
                    <tr key={`${entry.pair.from_chain_id}-${entry.pair.to_chain_id}-${entry.pair.from_token}-${entry.pair.to_token}`} className="text-slate-300">
                      <td className="px-3 py-2">
                        {entry.href ? (
                          <Link
                            href={localizedHref(locale, entry.href)}
                            className="font-medium text-white underline decoration-white/20 underline-offset-2 hover:decoration-white"
                          >
                            {entry.pair.from_token} → {entry.pair.to_token}
                          </Link>
                        ) : (
                          <span className="font-medium text-white">
                            {entry.pair.from_token} → {entry.pair.to_token}
                          </span>
                        )}
                        <span className="mt-0.5 block text-[10px] text-slate-500">
                          {tr("bm.chainTo", {
                            from: entry.pair.from_chain_name || entry.pair.from_chain_id,
                            to: entry.pair.to_chain_name || entry.pair.to_chain_id,
                          })}
                        </span>
                      </td>
                      <td className="px-3 py-2">{entry.pair.summary?.samples ?? 0}</td>
                      <td className="px-3 py-2">{entry.stats.quotes}</td>
                      <td className="px-3 py-2">{entry.stats.wins}</td>
                      <td className="px-3 py-2">{entry.stats.win_rate}%</td>
                      <td className="px-3 py-2">
                        {entry.stats.average_amount_out
                          ? formatAmount(entry.stats.average_amount_out, 6)
                          : "—"}
                      </td>
                      <td className="px-3 py-2 text-slate-400">
                        {entry.stats.average_eta_seconds
                          ? formatEta(entry.stats.average_eta_seconds, locale)
                          : "—"}
                      </td>
                    </tr>
                  ))}
                </tbody>
              </table>
            </div>
            {history.routes.length > 8 ? (
              <p className="mt-2 text-[11px] text-slate-500">
                {tr("pp.showing", { total: history.routes.length })}
              </p>
            ) : null}
          </div>
        )}
      </section>
    </div>
  );
}
