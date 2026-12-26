"use client";

import Link from "next/link";
import { useEffect, useMemo, useState } from "react";
import { getQuoteCompare } from "@/lib/api";
import { formatAmount, formatEta, providerLabel } from "@/lib/format";
import { SWAP_PAIRS, swapPairHref, type SwapPair } from "@/lib/swapPairs";
import type { QuoteComparePair, QuoteCompareResponse } from "@/types/api";

const TIME_RANGES = [
  { value: "24h", label: "24h", hours: 24 },
  { value: "7d", label: "7d", hours: 24 * 7 },
  { value: "all", label: "All", hours: 0 },
] as const;

type TimeRange = (typeof TIME_RANGES)[number]["value"];

const SOURCES = [
  { value: "all", label: "All routes" },
  { value: "wallet", label: "Wallet routes" },
  { value: "direct", label: "Direct transfers" },
] as const;

type RouteSource = (typeof SOURCES)[number]["value"];

function rangeSince(range: TimeRange): string | undefined {
  const hours = TIME_RANGES.find((item) => item.value === range)?.hours ?? 0;
  if (hours <= 0) return undefined;
  return new Date(Date.now() - hours * 3_600_000).toISOString();
}

function findSwapPair(entry: QuoteComparePair): SwapPair | undefined {
  const fromChain = (entry.from_chain_name ?? "").trim().toLowerCase();
  const toChain = (entry.to_chain_name ?? "").trim().toLowerCase();
  return SWAP_PAIRS.find(
    (pair) =>
      pair.fromChainName.toLowerCase() === fromChain &&
      pair.toChainName.toLowerCase() === toChain &&
      pair.fromToken.toLowerCase() === entry.from_token.toLowerCase() &&
      pair.toToken.toLowerCase() === entry.to_token.toLowerCase(),
  );
}

function formatRecordedAt(value?: string): string {
  if (!value) return "";
  const timestamp = Date.parse(value);
  if (!Number.isFinite(timestamp) || timestamp <= 0) return "";
  return `${new Date(timestamp).toISOString().slice(0, 16).replace("T", " ")} UTC`;
}

function pairKey(entry: QuoteComparePair): string {
  return [
    entry.from_chain_id,
    entry.to_chain_id,
    entry.from_token,
    entry.to_token,
  ].join("|");
}

export default function CompareBoard() {
  const [pairs, setPairs] = useState<QuoteComparePair[]>([]);
  const [range, setRange] = useState<TimeRange>("7d");
  const [source, setSource] = useState<RouteSource>("all");
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState<string | null>(null);

  useEffect(() => {
    let cancelled = false;
    const since = rangeSince(range);
    getQuoteCompare({
      ...(since ? { since } : {}),
      ...(source === "all" ? {} : { source }),
    })
      .then((response: QuoteCompareResponse) => {
        if (cancelled) return;
        setPairs(response.pairs ?? []);
        setError(null);
      })
      .catch(() => {
        if (cancelled) return;
        setPairs([]);
        setError("Unable to load recorded comparison data.");
      })
      .finally(() => {
        if (!cancelled) setLoading(false);
      });
    return () => {
      cancelled = true;
    };
  }, [range, source]);

  const handleRangeChange = (next: TimeRange) => {
    if (next === range) return;
    setLoading(true);
    setRange(next);
  };

  const handleSourceChange = (next: RouteSource) => {
    if (next === source) return;
    setLoading(true);
    setSource(next);
  };

  const stats = useMemo(() => {
    const totalSamples = pairs.reduce(
      (sum, entry) => sum + (entry.summary.samples ?? 0),
      0,
    );
    const spreads = pairs
      .map((entry) => Number(entry.summary.average_spread_percent))
      .filter((value) => Number.isFinite(value));
    const averageSpread = spreads.length
      ? (spreads.reduce((sum, value) => sum + value, 0) / spreads.length).toFixed(2)
      : null;
    const providerWins = new Map<string, number>();
    for (const entry of pairs) {
      for (const provider of entry.providers ?? []) {
        providerWins.set(
          provider.provider,
          (providerWins.get(provider.provider) ?? 0) + provider.wins,
        );
      }
    }
    let topProvider = "";
    let topWins = 0;
    for (const [provider, wins] of providerWins) {
      if (wins > topWins) {
        topProvider = provider;
        topWins = wins;
      }
    }
    return { totalSamples, averageSpread, topProvider };
  }, [pairs]);

  const activeRange =
    TIME_RANGES.find((item) => item.value === range) ?? TIME_RANGES[1];
  const activeSource = SOURCES.find((item) => item.value === source) ?? SOURCES[0];

  return (
    <div className="mt-8">
      <div className="flex flex-wrap items-center justify-between gap-3">
        <p className="text-xs text-slate-500">
          {pairs.length} recorded {pairs.length === 1 ? "route" : "routes"} ·{" "}
          {activeSource.label} · {activeRange.label}{" "}
          {range === "all" ? "history" : "window"}
        </p>
        <div className="flex flex-wrap items-center gap-3">
          <div
            role="radiogroup"
            aria-label="Route source"
            className="flex flex-wrap gap-1.5"
          >
            {SOURCES.map((option) => {
              const active = option.value === source;
              return (
                <button
                  key={option.value}
                  type="button"
                  role="radio"
                  aria-checked={active}
                  aria-label={`Route source ${option.label}`}
                  onClick={() => handleSourceChange(option.value)}
                  className={`rounded-full border px-2.5 py-1 text-[11px] font-medium transition focus:outline-none focus-visible:ring-2 focus-visible:ring-[var(--brand-accent-border-strong)] ${
                    active
                      ? "border-[var(--brand-accent-border-strong)] bg-[var(--brand-accent-soft)] text-[var(--brand-accent)]"
                      : "border-white/10 bg-white/[0.03] text-slate-400 hover:border-white/20 hover:text-white"
                  }`}
                >
                  {option.label}
                </button>
              );
            })}
          </div>
          <div
            role="radiogroup"
            aria-label="Time range"
            className="flex flex-wrap gap-1.5"
          >
            {TIME_RANGES.map((option) => {
              const active = option.value === range;
              return (
                <button
                  key={option.value}
                  type="button"
                  role="radio"
                  aria-checked={active}
                  aria-label={`Time range ${option.label}`}
                  onClick={() => handleRangeChange(option.value)}
                  className={`rounded-full border px-2.5 py-1 text-[11px] font-medium transition focus:outline-none focus-visible:ring-2 focus-visible:ring-[var(--brand-accent-border-strong)] ${
                    active
                      ? "border-[var(--brand-accent-border-strong)] bg-[var(--brand-accent-soft)] text-[var(--brand-accent)]"
                      : "border-white/10 bg-white/[0.03] text-slate-400 hover:border-white/20 hover:text-white"
                  }`}
                >
                  {option.label}
                </button>
              );
            })}
          </div>
        </div>
      </div>

      {loading ? (
        <div
          className="mt-4 grid grid-cols-1 gap-3 lg:grid-cols-2"
          aria-label="Loading comparison data"
        >
          {[0, 1, 2, 3].map((item) => (
            <div
              key={item}
              className="h-44 animate-pulse rounded-2xl border border-white/[0.06] bg-white/[0.03]"
            />
          ))}
        </div>
      ) : error ? (
        <p
          role="alert"
          className="mt-4 rounded-2xl border border-rose-400/20 bg-rose-500/10 px-4 py-4 text-sm text-rose-200"
        >
          {error}
        </p>
      ) : pairs.length === 0 ? (
        <p className="mt-4 rounded-2xl border border-dashed border-white/10 bg-white/[0.02] px-4 py-6 text-center text-xs leading-relaxed text-slate-500">
          {source === "direct"
            ? "No recorded direct transfer quote history yet. Every /v1/direct/quotes request records a sanitized provider comparison snapshot without recipient or refund addresses; snapshots will appear here as they accumulate. "
            : "No recorded quote history yet. The benchmark collector records multi-provider quotes every 30 minutes, and this page will fill in as snapshots accumulate. "}
          For a live route, open the{" "}
          <Link
            href={source === "direct" ? "/direct" : "/swap"}
            className="text-slate-300 underline hover:text-white"
          >
            {source === "direct" ? "direct swap" : "swap comparison"}
          </Link>{" "}
          or the{" "}
          <Link href="/" className="text-slate-300 underline hover:text-white">
            main swap widget
          </Link>
          .
        </p>
      ) : (
        <>
          <div className="mt-4 grid grid-cols-2 gap-2 sm:grid-cols-4">
            <div className="rounded-2xl border border-white/[0.07] bg-white/[0.025] px-4 py-3">
              <p className="text-[10px] uppercase tracking-wide text-slate-600">
                Recorded routes
              </p>
              <p className="mt-1 text-lg font-semibold text-white">{pairs.length}</p>
            </div>
            <div className="rounded-2xl border border-white/[0.07] bg-white/[0.025] px-4 py-3">
              <p className="text-[10px] uppercase tracking-wide text-slate-600">
                Snapshots
              </p>
              <p className="mt-1 text-lg font-semibold text-white">
                {stats.totalSamples}
              </p>
            </div>
            <div className="rounded-2xl border border-white/[0.07] bg-white/[0.025] px-4 py-3">
              <p className="text-[10px] uppercase tracking-wide text-slate-600">
                Avg spread
              </p>
              <p className="mt-1 text-lg font-semibold text-white">
                {stats.averageSpread !== null ? `${stats.averageSpread}%` : "—"}
              </p>
            </div>
            <div className="rounded-2xl border border-white/[0.07] bg-white/[0.025] px-4 py-3">
              <p className="text-[10px] uppercase tracking-wide text-slate-600">
                Top provider
              </p>
              <p className="mt-1 text-lg font-semibold text-white">
                {stats.topProvider ? providerLabel(stats.topProvider) : "—"}
              </p>
            </div>
          </div>

          <section className="mt-4 grid grid-cols-1 gap-4 lg:grid-cols-2">
            {pairs.map((entry) => {
              const summary = entry.summary;
              const swapPair = findSwapPair(entry);
              const recordedAt = formatRecordedAt(summary.last_recorded_at);
              const fromChainName = entry.from_chain_name || entry.from_chain_id;
              const toChainName = entry.to_chain_name || entry.to_chain_id;
              return (
                <article
                  key={pairKey(entry)}
                  className="rounded-2xl border border-white/[0.07] bg-white/[0.025] p-5"
                >
                  <div className="flex flex-wrap items-start justify-between gap-3">
                    <div>
                      <h2 className="text-base font-semibold text-white">
                        {entry.from_token} → {entry.to_token}
                      </h2>
                      <p className="mt-0.5 text-xs text-slate-500">
                        {fromChainName} to {toChainName}
                        {recordedAt ? ` · last snapshot ${recordedAt}` : ""}
                      </p>
                    </div>
                    {swapPair ? (
                      <Link
                        href={swapPairHref(swapPair.slug)}
                        className="rounded-full border border-white/10 bg-white/[0.04] px-2.5 py-1 text-[11px] font-medium text-slate-300 transition hover:border-white/20 hover:text-white"
                      >
                        Compare live
                      </Link>
                    ) : null}
                  </div>

                  <div className="mt-4 grid grid-cols-2 gap-2 text-xs sm:grid-cols-4">
                    <div className="rounded-xl border border-white/[0.05] bg-white/[0.02] px-3 py-2">
                      <p className="text-[10px] uppercase tracking-wide text-slate-600">
                        Samples
                      </p>
                      <p className="mt-0.5 font-medium text-slate-200">
                        {summary.samples}
                      </p>
                    </div>
                    <div className="rounded-xl border border-white/[0.05] bg-white/[0.02] px-3 py-2">
                      <p className="text-[10px] uppercase tracking-wide text-slate-600">
                        Best provider
                      </p>
                      <p className="mt-0.5 font-medium text-slate-200">
                        {summary.best_provider
                          ? providerLabel(summary.best_provider)
                          : "—"}
                      </p>
                    </div>
                    <div className="rounded-xl border border-white/[0.05] bg-white/[0.02] px-3 py-2">
                      <p className="text-[10px] uppercase tracking-wide text-slate-600">
                        Best output
                      </p>
                      <p className="mt-0.5 font-medium text-slate-200">
                        {summary.best_amount_out
                          ? `${formatAmount(summary.best_amount_out, 6)} ${entry.to_token}`
                          : "—"}
                      </p>
                    </div>
                    <div className="rounded-xl border border-white/[0.05] bg-white/[0.02] px-3 py-2">
                      <p className="text-[10px] uppercase tracking-wide text-slate-600">
                        Avg spread
                      </p>
                      <p className="mt-0.5 font-medium text-slate-200">
                        {summary.average_spread_percent
                          ? `${summary.average_spread_percent}%`
                          : "—"}
                      </p>
                    </div>
                  </div>

                  {entry.providers.length ? (
                    <div className="mt-4 overflow-x-auto rounded-xl border border-white/[0.06]">
                      <table className="w-full min-w-[26rem] text-left text-xs">
                        <thead className="border-b border-white/[0.06] bg-white/[0.02] text-[10px] uppercase tracking-wide text-slate-500">
                          <tr>
                            <th className="px-3 py-2 font-medium">Provider</th>
                            <th className="px-3 py-2 font-medium">Wins</th>
                            <th className="px-3 py-2 font-medium">Win rate</th>
                            <th className="px-3 py-2 font-medium">Avg output</th>
                            <th className="px-3 py-2 font-medium">Executable</th>
                            <th className="px-3 py-2 font-medium">Avg ETA</th>
                          </tr>
                        </thead>
                        <tbody className="divide-y divide-white/[0.05]">
                          {entry.providers.map((provider) => (
                            <tr key={provider.provider} className="text-slate-300">
                              <td className="px-3 py-2 font-mono text-white">
                                {providerLabel(provider.provider)}
                              </td>
                              <td className="px-3 py-2">{provider.wins}</td>
                              <td className="px-3 py-2">{provider.win_rate}%</td>
                              <td className="px-3 py-2">
                                {provider.average_amount_out
                                  ? formatAmount(provider.average_amount_out, 6)
                                  : "—"}
                              </td>
                              <td className="px-3 py-2">
                                {provider.executable_rate
                                  ? `${provider.executable_rate}%`
                                  : "—"}
                              </td>
                              <td className="px-3 py-2 text-slate-400">
                                {provider.average_eta_seconds
                                  ? formatEta(provider.average_eta_seconds)
                                  : "—"}
                              </td>
                            </tr>
                          ))}
                        </tbody>
                      </table>
                    </div>
                  ) : null}
                </article>
              );
            })}
          </section>
        </>
      )}
    </div>
  );
}
