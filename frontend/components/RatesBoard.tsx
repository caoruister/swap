"use client";

import Link from "next/link";
import { useEffect, useMemo, useState } from "react";
import { useLocale, useT } from "@/components/LocaleProvider";
import { getQuoteStats, getQuoteTrend } from "@/lib/api";
import { formatAmount, formatEta } from "@/lib/format";
import { localizedHref, t } from "@/lib/i18n";
import { SWAP_PAIRS, directSwapPairHref, swapPairHref, type SwapPair } from "@/lib/swapPairs";
import RateTrendChart from "@/components/RateTrendChart";
import type { QuoteStatsResponse, QuoteTrendResponse } from "@/types/api";

const FEATURED_SLUGS = [
  "btc-to-usdt",
  "usdt-to-btc",
  "eth-to-btc",
  "eth-to-sol",
  "eth-to-usdc",
  "usdc-to-usdt",
];

const TIME_RANGES = [
  { value: "1h", label: "1h", hours: 1 },
  { value: "24h", label: "24h", hours: 24 },
  { value: "7d", label: "7d", hours: 24 * 7 },
  { value: "all", label: "all", hours: 0 },
] as const;

type TimeRange = (typeof TIME_RANGES)[number]["value"];

function trackedPairs(): SwapPair[] {
  const bySlug = new Map(SWAP_PAIRS.map((pair) => [pair.slug, pair]));
  const featured = FEATURED_SLUGS.map((slug) => bySlug.get(slug)).filter(
    (pair): pair is SwapPair => Boolean(pair),
  );
  const seen = new Set(featured.map((pair) => pair.slug));
  return [...featured, ...SWAP_PAIRS.filter((pair) => !seen.has(pair.slug))];
}

function rangeSince(range: TimeRange): string | undefined {
  const hours = TIME_RANGES.find((item) => item.value === range)?.hours ?? 0;
  if (hours <= 0) return undefined;
  return new Date(Date.now() - hours * 3_600_000).toISOString();
}

interface PairHistory {
  stats: QuoteStatsResponse;
  trend: QuoteTrendResponse | null;
}

export default function RatesBoard() {
  const tr = useT();
  const locale = useLocale();
  const pairs = useMemo(() => trackedPairs(), []);
  const [history, setHistory] = useState<Record<string, PairHistory>>({});
  const [range, setRange] = useState<TimeRange>("24h");
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState<string | null>(null);

  useEffect(() => {
    let cancelled = false;
    const since = rangeSince(range);
    Promise.all(
      pairs.map(async (pair) => {
        const query: {
          from_chain_id: string;
          to_chain_id: string;
          from_token: string;
          to_token: string;
          since?: string;
        } = {
          from_chain_id: pair.fromChain,
          to_chain_id: pair.toChain,
          from_token: pair.fromToken,
          to_token: pair.toToken,
        };
        if (since) query.since = since;
        try {
          const [stats, trend] = await Promise.all([
            getQuoteStats(query),
            getQuoteTrend(query).catch(() => null),
          ]);
          return [pair.slug, { stats, trend }] as const;
        } catch {
          return [pair.slug, null] as const;
        }
      }),
    )
      .then((entries) => {
        if (cancelled) return;
        const next: Record<string, PairHistory> = {};
        let failures = 0;
        for (const [slug, entry] of entries) {
          if (entry) {
            next[slug] = entry;
          } else {
            failures += 1;
          }
        }
        setHistory(next);
        setError(
          failures === pairs.length ? t(locale, "rb.error") : null,
        );
      })
      .finally(() => {
        if (!cancelled) setLoading(false);
      });
    return () => {
      cancelled = true;
    };
  }, [pairs, range, locale]);

  const handleRangeChange = (next: TimeRange) => {
    if (next === range) return;
    setLoading(true);
    setRange(next);
  };

  const activeRange = TIME_RANGES.find((item) => item.value === range) ?? TIME_RANGES[1];

  return (
    <div className="mt-8">
      <div className="flex flex-wrap items-center justify-between gap-3">
        <p className="text-xs text-slate-500">
          {tr("rb.routesLine", {
            count: pairs.length,
            range: activeRange.value === "all" ? tr("rb.range.all") : activeRange.label,
            scope: tr(range === "all" ? "rb.scope.history" : "rb.scope.window"),
          })}
        </p>
        <div
          role="radiogroup"
          aria-label={tr("rb.range.aria")}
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
                aria-label={tr("rb.rangeOption.aria", {
                  label: option.value === "all" ? tr("rb.range.all") : option.label,
                })}
                onClick={() => handleRangeChange(option.value)}
                className={`rounded-full border px-2.5 py-1 text-[11px] font-medium transition focus:outline-none focus-visible:ring-2 focus-visible:ring-[var(--brand-accent-border-strong)] ${
                  active
                    ? "border-[var(--brand-accent-border-strong)] bg-[var(--brand-accent-soft)] text-[var(--brand-accent)]"
                    : "border-white/10 bg-white/[0.03] text-slate-400 hover:border-white/20 hover:text-white"
                }`}
              >
                {option.value === "all" ? tr("rb.range.all") : option.label}
              </button>
            );
          })}
        </div>
      </div>

      {loading ? (
        <div className="mt-4 grid grid-cols-1 gap-3 lg:grid-cols-2" aria-label={tr("rb.loading")}>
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
      ) : (
        <section className="mt-4 grid grid-cols-1 gap-4 lg:grid-cols-2">
      {pairs.map((pair) => {
        const pairHistory = history[pair.slug];
        const pairStats = pairHistory?.stats;
        const pairTrend = pairHistory?.trend;
        const summary = pairStats?.summary;
        const hasSamples = Boolean(summary && summary.samples > 0);
        return (
          <article
            key={pair.slug}
            className="rounded-2xl border border-white/[0.07] bg-white/[0.025] p-5"
          >
            <div className="flex flex-wrap items-start justify-between gap-3">
              <div>
                <h2 className="text-base font-semibold text-white">
                  {pair.fromLabel} → {pair.toLabel}
                </h2>
                <p className="mt-0.5 text-xs text-slate-500">
                  {tr("bm.chainTo", {
                    from: pair.fromChainName,
                    to: pair.toChainName,
                  })}
                </p>
              </div>
              <div className="flex flex-wrap items-center gap-1.5">
                <Link
                  href={localizedHref(locale, swapPairHref(pair.slug))}
                  className="rounded-full border border-white/10 bg-white/[0.04] px-2.5 py-1 text-[11px] font-medium text-slate-300 transition hover:border-white/20 hover:text-white"
                >
                  {tr("rb.compareLive")}
                </Link>
                <Link
                  href={localizedHref(locale, directSwapPairHref(pair))}
                  className="rounded-full border border-white/10 bg-white/[0.04] px-2.5 py-1 text-[11px] font-medium text-slate-300 transition hover:border-white/20 hover:text-white"
                >
                  {tr("rb.directSwap")}
                </Link>
              </div>
            </div>

            {hasSamples && summary ? (
              <>
                <div className="mt-4 grid grid-cols-2 gap-2 text-xs sm:grid-cols-4">
                  <div className="rounded-xl border border-white/[0.05] bg-white/[0.02] px-3 py-2">
                    <p className="text-[10px] uppercase tracking-wide text-slate-600">{tr("rb.tile.samples")}</p>
                    <p className="mt-0.5 font-medium text-slate-200">{summary.samples}</p>
                  </div>
                  <div className="rounded-xl border border-white/[0.05] bg-white/[0.02] px-3 py-2">
                    <p className="text-[10px] uppercase tracking-wide text-slate-600">{tr("rb.tile.bestProvider")}</p>
                    <p className="mt-0.5 font-medium text-slate-200">
                      {summary.best_provider || "—"}
                    </p>
                  </div>
                  <div className="rounded-xl border border-white/[0.05] bg-white/[0.02] px-3 py-2">
                    <p className="text-[10px] uppercase tracking-wide text-slate-600">
                      {tr("rb.tile.avgBest")}
                    </p>
                    <p className="mt-0.5 font-medium text-slate-200">
                      {summary.average_best_amount_out
                        ? formatAmount(summary.average_best_amount_out, 6)
                        : "—"}
                    </p>
                  </div>
                  <div className="rounded-xl border border-white/[0.05] bg-white/[0.02] px-3 py-2">
                    <p className="text-[10px] uppercase tracking-wide text-slate-600">{tr("rb.tile.avgSpread")}</p>
                    <p className="mt-0.5 font-medium text-slate-200">
                      {summary.average_spread_percent
                        ? `${summary.average_spread_percent}%`
                        : "—"}
                    </p>
                  </div>
                </div>

                {pairTrend && pairTrend.points.length > 0 ? (
                  <RateTrendChart points={pairTrend.points} symbol={pair.toToken} />
                ) : null}

                {pairStats?.providers?.length ? (
                  <div className="mt-4 overflow-x-auto rounded-xl border border-white/[0.06]">
                    <table className="w-full min-w-[24rem] text-left text-xs">
                      <thead className="border-b border-white/[0.06] bg-white/[0.02] text-[10px] uppercase tracking-wide text-slate-500">
                        <tr>
                          <th className="px-3 py-2 font-medium">{tr("rb.col.provider")}</th>
                          <th className="px-3 py-2 font-medium">{tr("rb.col.wins")}</th>
                          <th className="px-3 py-2 font-medium">{tr("rb.col.winRate")}</th>
                          <th className="px-3 py-2 font-medium">{tr("rb.col.avgOutput")}</th>
                          <th className="px-3 py-2 font-medium">{tr("rb.col.avgEta")}</th>
                        </tr>
                      </thead>
                      <tbody className="divide-y divide-white/[0.05]">
                        {pairStats.providers.map((provider) => (
                          <tr key={provider.provider} className="text-slate-300">
                            <td className="px-3 py-2 font-mono text-white">{provider.provider}</td>
                            <td className="px-3 py-2">{provider.wins}</td>
                            <td className="px-3 py-2">{provider.win_rate}%</td>
                            <td className="px-3 py-2">
                              {provider.average_amount_out
                                ? formatAmount(provider.average_amount_out, 6)
                                : "—"}
                            </td>
                            <td className="px-3 py-2 text-slate-400">
                              {provider.average_eta_seconds
                                ? formatEta(provider.average_eta_seconds, locale)
                                : "—"}
                            </td>
                          </tr>
                        ))}
                      </tbody>
                    </table>
                  </div>
                ) : null}
              </>
            ) : (
              <p className="mt-4 rounded-xl border border-dashed border-white/10 bg-white/[0.02] px-4 py-5 text-center text-xs leading-relaxed text-slate-500">
                {tr("rb.empty.prefix")}
                <Link
                  href={localizedHref(locale, swapPairHref(pair.slug))}
                  className="text-slate-300 underline hover:text-white"
                >
                  {tr("rb.empty.link", { from: pair.fromLabel, to: pair.toLabel })}
                </Link>
                {tr("rb.empty.suffix")}
              </p>
            )}
          </article>
        );
      })}
        </section>
      )}
    </div>
  );
}
