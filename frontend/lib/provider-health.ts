import { DEFAULT_LOCALE, t, type Locale } from "@/lib/i18n";
import type {
  ProviderHealthItem,
  ProviderHealthResponse,
  ProviderOperationStats,
} from "@/types/api";

const DEGRADED_SUCCESS_RATE_PERCENT = 95;

export interface ProviderOperationSummary {
  operation: string;
  requests: number;
  errors: number;
  businessErrors: number;
  successRatePercent: number | null;
  averageLatencyMs: number | null;
  p50LatencyMs: number | null;
  p95LatencyMs: number | null;
}

export type ProviderHealthStatus = "operational" | "degraded" | "no_data";

export interface ProviderHealthSummary {
  provider: string;
  kind: string;
  requests: number;
  errors: number;
  businessErrors: number;
  successRatePercent: number | null;
  averageLatencyMs: number | null;
  status: ProviderHealthStatus;
  operations: ProviderOperationSummary[];
}

function successRate(requests: number, errors: number): number | null {
  if (requests <= 0) return null;
  const rate = ((requests - errors) / requests) * 100;
  return Math.max(0, Math.min(100, rate));
}

function secondsToMs(seconds: number | undefined): number | null {
  if (typeof seconds !== "number" || !Number.isFinite(seconds) || seconds <= 0) {
    return null;
  }
  return seconds * 1000;
}

function summarizeOperation(
  operation: string,
  stats: ProviderOperationStats,
): ProviderOperationSummary {
  return {
    operation,
    requests: stats.requests,
    errors: stats.errors,
    businessErrors: stats.business_errors ?? 0,
    successRatePercent: successRate(stats.requests, stats.errors),
    averageLatencyMs:
      stats.duration_count > 0
        ? secondsToMs(stats.duration_sum_seconds / stats.duration_count)
        : null,
    p50LatencyMs: secondsToMs(stats.duration_p50_seconds),
    p95LatencyMs: secondsToMs(stats.duration_p95_seconds),
  };
}

export function summarizeProviderHealthItem(
  item: ProviderHealthItem,
): ProviderHealthSummary {
  const entries = Object.entries(item.operations ?? {});
  const operations = entries
    .map(([operation, stats]) => summarizeOperation(operation, stats))
    .sort((a, b) => b.requests - a.requests || a.operation.localeCompare(b.operation));
  let requests = 0;
  let errors = 0;
  let businessErrors = 0;
  let durationSum = 0;
  let durationCount = 0;
  for (const [, stats] of entries) {
    requests += stats.requests;
    errors += stats.errors;
    businessErrors += stats.business_errors ?? 0;
    durationSum += stats.duration_sum_seconds;
    durationCount += stats.duration_count;
  }
  const rate = successRate(requests, errors);
  let status: ProviderHealthStatus = "no_data";
  if (rate !== null) {
    status = rate < DEGRADED_SUCCESS_RATE_PERCENT ? "degraded" : "operational";
  }
  return {
    provider: item.name,
    kind: item.kind,
    requests,
    errors,
    businessErrors,
    successRatePercent: rate,
    averageLatencyMs: durationCount > 0 ? secondsToMs(durationSum / durationCount) : null,
    status,
    operations,
  };
}

export function summarizeProviderHealth(
  response: ProviderHealthResponse,
  provider: string,
): ProviderHealthSummary | null {
  const name = provider.trim().toLowerCase();
  const item = (response.providers ?? []).find(
    (entry) => entry.name.toLowerCase() === name,
  );
  return item ? summarizeProviderHealthItem(item) : null;
}

export function formatLatencyMs(value: number | null): string {
  if (value === null || !Number.isFinite(value)) return "—";
  if (value < 1000) return `${Math.max(1, Math.round(value))} ms`;
  return `${(value / 1000).toFixed(1)} s`;
}

export function formatPercent(value: number | null): string {
  if (value === null || !Number.isFinite(value)) return "—";
  return `${value.toFixed(1)}%`;
}

export function providerHealthStatusLabel(
  status: ProviderHealthStatus,
  locale: Locale = DEFAULT_LOCALE,
): string {
  switch (status) {
    case "operational":
      return t(locale, "pd.health.operational");
    case "degraded":
      return t(locale, "pd.health.degraded");
    default:
      return t(locale, "pd.health.noSamples");
  }
}

export function formatObservedSince(value?: string): string | null {
  if (!value) return null;
  const timestamp = Date.parse(value);
  if (!Number.isFinite(timestamp) || timestamp <= 0) return null;
  return `${new Date(timestamp).toISOString().slice(0, 16).replace("T", " ")} UTC`;
}
