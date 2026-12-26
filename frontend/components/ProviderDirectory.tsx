"use client";

import Link from "next/link";
import { useEffect, useState } from "react";
import { ArrowRightIcon } from "@/components/icons";
import { useLocale, useT } from "@/components/LocaleProvider";
import { getProviderHealth, getProviderScores } from "@/lib/api";
import { providerLabel } from "@/lib/format";
import { localizedHref, t, type Locale, type MessageKey } from "@/lib/i18n";
import {
  formatLatencyMs,
  formatObservedSince,
  formatPercent,
  providerHealthStatusLabel,
  summarizeProviderHealth,
  type ProviderHealthStatus,
} from "@/lib/provider-health";
import { providerKindLabel } from "@/lib/providerContent";
import { providerScoreText } from "@/lib/providerScoreText";
import { getProviderProfile, providerProfileHref } from "@/lib/providers";
import type {
  ProviderHealthResponse,
  ProviderScoreItem,
  ProviderScoreResponse,
} from "@/types/api";

function ratingLabel(item: ProviderScoreItem, locale: Locale): string {
  if (item.rating === "disabled") return t(locale, "pd.disabled");
  if (!item.rated) return t(locale, "pd.unrated");
  return item.rating;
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
  const tr = useT();
  const locale = useLocale();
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
              : t(locale, "pd.loadError"),
          );
        }
      })
      .finally(() => {
        if (!cancelled) setLoading(false);
      });
    return () => {
      cancelled = true;
    };
  }, [locale]);

  if (loading) {
    return (
      <div className="mt-8 grid grid-cols-1 gap-3 lg:grid-cols-2" aria-label={tr("pd.loadingAria")}>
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
        {tr("pd.error", { detail: error ?? "" })}
      </p>
    );
  }

  if (!data || data.providers.length === 0) {
    return (
      <p className="mt-8 rounded-2xl border border-dashed border-white/10 bg-white/[0.02] px-4 py-8 text-center text-sm text-slate-500">
        {tr("pd.empty")}
      </p>
    );
  }

  return (
    <>
      <div className="mt-6 flex flex-wrap gap-2 text-[11px] text-slate-400">
        <span className="rounded-full border border-white/10 bg-white/[0.04] px-3 py-1">
          {tr("pd.weights", {
            success: Math.round(data.weights.transaction_success * 100),
            safety: Math.round(data.weights.safety * 100),
            accuracy: Math.round(data.weights.output_accuracy * 100),
            exceptions: Math.round(data.weights.exception_handling * 100),
            speed: Math.round(data.weights.arrival_speed * 100),
            stability: Math.round(data.weights.api_stability * 100),
          })}
        </span>
        <span className="rounded-full border border-white/10 bg-white/[0.04] px-3 py-1">
          {tr("pd.minCoverage", {
            percent: data.minimum_samples.rated_coverage_percent,
          })}
        </span>
        {formatObservedSince(health?.observed_since) ? (
          <span className="rounded-full border border-white/10 bg-white/[0.04] px-3 py-1">
            {tr("pd.liveCounters", {
              since: formatObservedSince(health?.observed_since) ?? "",
            })}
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
                  href={localizedHref(locale, providerProfileHref(provider.provider))}
                  className="font-mono text-base font-semibold text-white underline decoration-white/20 underline-offset-4 transition hover:decoration-white"
                >
                  {displayName}
                </Link>
              ) : (
                <h2 className="font-mono text-base font-semibold text-white">{displayName}</h2>
              )}
              <span className="rounded-full border border-white/10 bg-white/[0.04] px-2 py-0.5 text-[10px] font-medium uppercase tracking-wide text-slate-400">
                {providerKindLabel(provider.kind, locale)}
              </span>
              <span
                className={`rounded-full border px-2.5 py-0.5 text-[11px] font-semibold ${ratingClass(provider)}`}
              >
                {ratingLabel(provider, locale)}
              </span>
              {provider.rated && provider.score !== undefined ? (
                <span className="text-sm font-medium text-slate-200">
                  {tr("pd.score", { score: provider.score.toFixed(1) })}
                </span>
              ) : null}
              {healthSummary ? (
                <span
                  className={`rounded-full border px-2.5 py-0.5 text-[10px] font-medium ${healthClass(healthSummary.status)}`}
                >
                  {providerHealthStatusLabel(healthSummary.status, locale)}
                  {healthSummary.status !== "no_data"
                    ? ` · ${formatPercent(healthSummary.successRatePercent)} · ${formatLatencyMs(healthSummary.averageLatencyMs)}`
                    : ""}
                </span>
              ) : null}
            </div>

            <p className="mt-2 text-xs leading-relaxed text-slate-500">
              {tr("pd.coverageLine", {
                coverage: provider.coverage_percent.toFixed(0),
                quotes: provider.quote_samples,
                tracked: provider.tracked_swaps,
                unit: tr(provider.kind === "direct" ? "pd.unit.direct" : "pd.unit.swaps"),
              })}{" "}
              (
              {[
                tr("pd.detail.completed", { count: provider.completed_swaps }),
                tr("pd.detail.failed", { count: provider.failed_swaps }),
                provider.pending_swaps
                  ? tr("pd.detail.pending", { count: provider.pending_swaps })
                  : null,
                provider.expired_swaps
                  ? tr("pd.detail.expired", { count: provider.expired_swaps })
                  : null,
                provider.refunded_swaps
                  ? tr("pd.detail.refunded", { count: provider.refunded_swaps })
                  : null,
              ]
                .filter((item): item is string => Boolean(item))
                .join(tr("pd.listSep"))}
              )
            </p>
            {provider.kind === "direct" &&
            (provider.average_drift_percent !== undefined ||
              provider.average_arrival_seconds !== undefined) ? (
              <p className="mt-1 text-xs leading-relaxed text-slate-500">
                {tr("pd.directEvidence")}
                {provider.average_drift_percent !== undefined
                  ? ` ${tr("pd.avgDrift", {
                      value: provider.average_drift_percent.toFixed(2),
                    })}`
                  : ""}
                {provider.average_arrival_seconds !== undefined
                  ? ` ${tr("pd.avgArrival", {
                      minutes: Math.max(1, Math.round(provider.average_arrival_seconds / 60)),
                    })}`
                  : ""}
              </p>
            ) : null}
            {provider.reason ? (
              <p className="mt-1 text-xs text-amber-200/80">
                {providerScoreText(provider.reason, locale)}
              </p>
            ) : null}

            <dl className="mt-4 grid grid-cols-1 gap-1.5 sm:grid-cols-2">
              {provider.dimensions.map((dimension) => (
                <div
                  key={dimension.key}
                  className="rounded-xl border border-white/[0.05] bg-white/[0.02] px-3 py-2"
                >
                  <dt className="flex items-center justify-between gap-2 text-[11px] text-slate-400">
                    <span className="truncate">
                      {dimensionLabel(dimension.key, dimension.label, locale)}
                    </span>
                    <span className="font-mono text-slate-200">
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
            {profile ? (
              <Link
                href={localizedHref(locale, providerProfileHref(provider.provider))}
                className="mt-4 inline-flex items-center gap-1 text-xs font-medium text-slate-300 transition hover:text-white"
              >
                {tr("pd.viewProfile")}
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
