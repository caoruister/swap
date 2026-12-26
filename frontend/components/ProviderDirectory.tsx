"use client";

import Link from "next/link";
import { useEffect, useState } from "react";
import { ArrowRightIcon } from "@/components/icons";
import { getProviderHealth, getProviderScores } from "@/lib/api";
import { providerLabel } from "@/lib/format";
import {
  formatLatencyMs,
  formatObservedSince,
  formatPercent,
  providerHealthStatusLabel,
  summarizeProviderHealth,
  type ProviderHealthStatus,
} from "@/lib/provider-health";
import { getProviderProfile, providerKindLabel, providerProfileHref } from "@/lib/providers";
import type {
  ProviderHealthResponse,
  ProviderScoreItem,
  ProviderScoreResponse,
} from "@/types/api";

function ratingLabel(item: ProviderScoreItem): string {
  if (item.rating === "disabled") return "Disabled";
  if (!item.rated) return "Unrated";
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

function healthClass(status: ProviderHealthStatus): string {
  switch (status) {
    case "operational":
      return "border-emerald-400/25 bg-emerald-400/10 text-emerald-300";
    case "degraded":
      return "border-amber-400/25 bg-amber-400/10 text-amber-300";
    default:
      return "border-white/10 bg-white/[0.04] text-slate-400";
  }
}

export default function ProviderDirectory() {
  const [data, setData] = useState<ProviderScoreResponse | null>(null);
  const [health, setHealth] = useState<ProviderHealthResponse | null>(null);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState<string | null>(null);

  useEffect(() => {
    let cancelled = false;
    getProviderHealth()
      .then((response) => {
        if (!cancelled) setHealth(response);
      })
      .catch(() => {
        // Reliability badges are an enhancement; the directory still renders without them.
      });
    getProviderScores()
      .then((response) => {
        if (!cancelled) setData(response);
      })
      .catch((fetchError: unknown) => {
        if (!cancelled) {
          setError(
            fetchError instanceof Error
              ? fetchError.message
              : "Unable to load provider ratings.",
          );
        }
      })
      .finally(() => {
        if (!cancelled) setLoading(false);
      });
    return () => {
      cancelled = true;
    };
  }, []);

  if (loading) {
    return (
      <div className="mt-8 grid grid-cols-1 gap-3 lg:grid-cols-2" aria-label="Loading provider ratings">
        {[0, 1, 2, 3].map((item) => (
          <div
            key={item}
            className="h-40 animate-pulse rounded-2xl border border-white/[0.06] bg-white/[0.03]"
          />
        ))}
      </div>
    );
  }

  if (error) {
    return (
      <p
        role="alert"
        className="mt-8 rounded-2xl border border-rose-400/20 bg-rose-500/10 px-4 py-4 text-sm text-rose-200"
      >
        Provider ratings are temporarily unavailable: {error}
      </p>
    );
  }

  if (!data || data.providers.length === 0) {
    return (
      <p className="mt-8 rounded-2xl border border-dashed border-white/10 bg-white/[0.02] px-4 py-8 text-center text-sm text-slate-500">
        No providers are configured on this deployment yet.
      </p>
    );
  }

  return (
    <>
      <div className="mt-6 flex flex-wrap gap-2 text-[11px] text-slate-400">
        <span className="rounded-full border border-white/10 bg-white/[0.04] px-3 py-1">
          Weights: success {Math.round(data.weights.transaction_success * 100)}% · safety{" "}
          {Math.round(data.weights.safety * 100)}% · accuracy{" "}
          {Math.round(data.weights.output_accuracy * 100)}% · exceptions{" "}
          {Math.round(data.weights.exception_handling * 100)}% · speed{" "}
          {Math.round(data.weights.arrival_speed * 100)}% · stability{" "}
          {Math.round(data.weights.api_stability * 100)}%
        </span>
        <span className="rounded-full border border-white/10 bg-white/[0.04] px-3 py-1">
          Rated only when coverage ≥ {data.minimum_samples.rated_coverage_percent}%
        </span>
        {formatObservedSince(health?.observed_since) ? (
          <span className="rounded-full border border-white/10 bg-white/[0.04] px-3 py-1">
            Live API counters since {formatObservedSince(health?.observed_since)} · reset on
            API restart
          </span>
        ) : null}
      </div>

      <section className="mt-6 grid grid-cols-1 gap-4 lg:grid-cols-2">
        {data.providers.map((provider) => {
          const profile = getProviderProfile(provider.provider);
          const displayName = profile?.name ?? providerLabel(provider.provider);
          const healthSummary = health
            ? summarizeProviderHealth(health, provider.provider)
            : null;
          return (
          <article
            key={provider.provider}
            className="rounded-2xl border border-white/[0.07] bg-white/[0.025] p-5"
          >
            <div className="flex flex-wrap items-center gap-2">
              {profile ? (
                <Link
                  href={providerProfileHref(provider.provider)}
                  className="font-mono text-base font-semibold text-white underline decoration-white/20 underline-offset-4 transition hover:decoration-white"
                >
                  {displayName}
                </Link>
              ) : (
                <h2 className="font-mono text-base font-semibold text-white">{displayName}</h2>
              )}
              <span className="rounded-full border border-white/10 bg-white/[0.04] px-2 py-0.5 text-[10px] font-medium uppercase tracking-wide text-slate-400">
                {providerKindLabel(provider.kind)}
              </span>
              <span
                className={`rounded-full border px-2.5 py-0.5 text-[11px] font-semibold ${ratingClass(provider)}`}
              >
                {ratingLabel(provider)}
              </span>
              {provider.rated && provider.score !== undefined ? (
                <span className="text-sm font-medium text-slate-200">
                  Score {provider.score.toFixed(1)}
                </span>
              ) : null}
              {healthSummary ? (
                <span
                  className={`rounded-full border px-2.5 py-0.5 text-[10px] font-medium ${healthClass(healthSummary.status)}`}
                >
                  {providerHealthStatusLabel(healthSummary.status)}
                  {healthSummary.status !== "no_data"
                    ? ` · ${formatPercent(healthSummary.successRatePercent)} · ${formatLatencyMs(healthSummary.averageLatencyMs)}`
                    : ""}
                </span>
              ) : null}
            </div>

            <p className="mt-2 text-xs leading-relaxed text-slate-500">
              Coverage {provider.coverage_percent.toFixed(0)}% ·{" "}
              {provider.quote_samples} executable quotes · {provider.tracked_swaps} tracked{" "}
              {provider.kind === "direct" ? "direct orders" : "swaps"} (
              {provider.completed_swaps} completed, {provider.failed_swaps} failed
              {provider.pending_swaps ? `, ${provider.pending_swaps} pending` : ""}
              {provider.expired_swaps ? `, ${provider.expired_swaps} expired` : ""}
              {provider.refunded_swaps ? `, ${provider.refunded_swaps} refunded` : ""})
            </p>
            {provider.kind === "direct" &&
            (provider.average_drift_percent !== undefined ||
              provider.average_arrival_seconds !== undefined) ? (
              <p className="mt-1 text-xs leading-relaxed text-slate-500">
                Direct order evidence:
                {provider.average_drift_percent !== undefined
                  ? ` avg quote deviation ${provider.average_drift_percent.toFixed(2)}%`
                  : ""}
                {provider.average_arrival_seconds !== undefined
                  ? ` avg arrival ${Math.max(1, Math.round(provider.average_arrival_seconds / 60))} min`
                  : ""}
              </p>
            ) : null}
            {provider.reason ? (
              <p className="mt-1 text-xs text-amber-200/80">{provider.reason}</p>
            ) : null}

            <dl className="mt-4 grid grid-cols-1 gap-1.5 sm:grid-cols-2">
              {provider.dimensions.map((dimension) => (
                <div
                  key={dimension.key}
                  className="rounded-xl border border-white/[0.05] bg-white/[0.02] px-3 py-2"
                >
                  <dt className="flex items-center justify-between gap-2 text-[11px] text-slate-400">
                    <span className="truncate">{dimension.label}</span>
                    <span className="font-mono text-slate-200">
                      {dimension.rated && dimension.score !== undefined
                        ? dimension.score.toFixed(0)
                        : "—"}
                    </span>
                  </dt>
                  <dd className="mt-1 text-[10px] leading-relaxed text-slate-600">
                    {dimension.detail || `${dimension.samples} samples`}
                  </dd>
                </div>
              ))}
            </dl>
            {profile ? (
              <Link
                href={providerProfileHref(provider.provider)}
                className="mt-4 inline-flex items-center gap-1 text-xs font-medium text-slate-300 transition hover:text-white"
              >
                View provider profile
                <ArrowRightIcon className="h-3.5 w-3.5" />
              </Link>
            ) : null}
          </article>
          );
        })}
      </section>
    </>
  );
}
