"use client";

import Link from "next/link";
import { useEffect, useMemo, useState } from "react";
import { getQuoteStats, getQuoteTrend } from "@/lib/api";
import { formatAmount, formatEta } from "@/lib/format";
import { SWAP_PAIRS, swapPairHref, type SwapPair } from "@/lib/swapPairs";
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

function featuredPairs(): SwapPair[] {
  const bySlug = new Map(SWAP_PAIRS.map((pair) => [pair.slug, pair]));
  return FEATURED_SLUGS.map((slug) => bySlug.get(slug)).filter(
    (pair): pair is SwapPair => Boolean(pair),
  );
}

interface PairHistory {
  stats: QuoteStatsResponse;
  trend: QuoteTrendResponse | null;
}

export default function RatesBoard() {
  const pairs = useMemo(() => featuredPairs(), []);
  const [history, setHistory] = useState<Record<string, PairHistory>>({});
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState<string | null>(null);

  useEffect(() => {
    let cancelled = false;
    Promise.all(
      pairs.map(async (pair) => {
        const query = {
          from_chain_id: pair.fromChain,
          to_chain_id: pair.toChain,
          from_token: pair.fromToken,
          to_token: pair.toToken,
        };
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
        if (failures === pairs.length) {
          setError("Unable to load recorded quote statistics.");
        }
      })
      .finally(() => {
        if (!cancelled) setLoading(false);
      });
    return () => {
      cancelled = true;
    };
  }, [pairs]);

  if (loading) {
    return (
      <div className="mt-8 grid gap-3 lg:grid-cols-2" aria-label="Loading quote rates">
        {[0, 1, 2, 3].map((item) => (
          <div
            key={item}
            className="h-44 animate-pulse rounded-2xl border border-white/[0.06] bg-white/[0.03]"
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
        {error}
      </p>
    );
  }

  return (
    <section className="mt-8 grid gap-4 lg:grid-cols-2">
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
                  {pair.fromChainName} to {pair.toChainName}
                </p>
              </div>
              <Link
                href={swapPairHref(pair.slug)}
                className="rounded-full border border-white/10 bg-white/[0.04] px-2.5 py-1 text-[11px] font-medium text-slate-300 transition hover:border-white/20 hover:text-white"
              >
                Compare live
              </Link>
            </div>

            {hasSamples && summary ? (
              <>
                <div className="mt-4 grid grid-cols-2 gap-2 text-xs sm:grid-cols-4">
                  <div className="rounded-xl border border-white/[0.05] bg-white/[0.02] px-3 py-2">
                    <p className="text-[10px] uppercase tracking-wide text-slate-600">Samples</p>
                    <p className="mt-0.5 font-medium text-slate-200">{summary.samples}</p>
                  </div>
                  <div className="rounded-xl border border-white/[0.05] bg-white/[0.02] px-3 py-2">
                    <p className="text-[10px] uppercase tracking-wide text-slate-600">Best provider</p>
                    <p className="mt-0.5 font-medium text-slate-200">
                      {summary.best_provider || "—"}
                    </p>
                  </div>
                  <div className="rounded-xl border border-white/[0.05] bg-white/[0.02] px-3 py-2">
                    <p className="text-[10px] uppercase tracking-wide text-slate-600">
                      Avg best output
                    </p>
                    <p className="mt-0.5 font-medium text-slate-200">
                      {summary.average_best_amount_out
                        ? formatAmount(summary.average_best_amount_out, 6)
                        : "—"}
                    </p>
                  </div>
                  <div className="rounded-xl border border-white/[0.05] bg-white/[0.02] px-3 py-2">
                    <p className="text-[10px] uppercase tracking-wide text-slate-600">Avg spread</p>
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
                          <th className="px-3 py-2 font-medium">Provider</th>
                          <th className="px-3 py-2 font-medium">Wins</th>
                          <th className="px-3 py-2 font-medium">Win rate</th>
                          <th className="px-3 py-2 font-medium">Avg output</th>
                          <th className="px-3 py-2 font-medium">Avg ETA</th>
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
                                ? formatEta(provider.average_eta_seconds)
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
                No recorded quote history for this route yet. Compare live routes on the{" "}
                <Link
                  href={swapPairHref(pair.slug)}
                  className="text-slate-300 underline hover:text-white"
                >
                  {pair.fromLabel} to {pair.toLabel} page
                </Link>
                ; recorded snapshots will appear here over time.
              </p>
            )}
          </article>
        );
      })}
    </section>
  );
}
