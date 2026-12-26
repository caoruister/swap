"use client";

import Link from "next/link";
import { useEffect, useMemo, useState } from "react";
import { useLocale, useT } from "@/components/LocaleProvider";
import { getQuoteCompare } from "@/lib/api";
import { providerLabel } from "@/lib/format";
import { localizedHref, t } from "@/lib/i18n";
import type { QuoteComparePair } from "@/types/api";

function routeLabel(pair: QuoteComparePair): string {
  return `${pair.from_token} → ${pair.to_token}`;
}

function chainLabel(pair: QuoteComparePair, toLabel: (from: string, to: string) => string): string {
  const from = pair.from_chain_name || pair.from_chain_id;
  const to = pair.to_chain_name || pair.to_chain_id;
  return toLabel(from, to);
}

export default function BenchmarkEvidence() {
  const tr = useT();
  const locale = useLocale();
  const [pairs, setPairs] = useState<QuoteComparePair[]>([]);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState<string | null>(null);

  useEffect(() => {
    let cancelled = false;
    getQuoteCompare()
      .then((response) => {
        if (cancelled) return;
        setPairs(response.pairs ?? []);
      })
      .catch(() => {
        if (!cancelled) setError(t(locale, "be.error"));
      })
      .finally(() => {
        if (!cancelled) setLoading(false);
      });
    return () => {
      cancelled = true;
    };
  }, [locale]);

  const stats = useMemo(() => {
    let snapshots = 0;
    let weightedSpread = 0;
    const winners = new Set<string>();
    for (const pair of pairs) {
      const samples = pair.summary.samples ?? 0;
      snapshots += samples;
      const spread = Number(pair.summary.average_spread_percent);
      if (Number.isFinite(spread) && samples > 0) {
        weightedSpread += spread * samples;
      }
      if (pair.summary.best_provider) winners.add(pair.summary.best_provider);
    }
    const averageSpread = snapshots > 0 ? weightedSpread / snapshots : null;
    const topPairs = [...pairs]
      .sort((a, b) => {
        const providersDiff = (b.providers?.length ?? 0) - (a.providers?.length ?? 0);
        if (providersDiff !== 0) return providersDiff;
        return (b.summary.samples ?? 0) - (a.summary.samples ?? 0);
      })
      .slice(0, 6);
    return {
      snapshots,
      averageSpread,
      winners: [...winners],
      topPairs,
    };
  }, [pairs]);

  return (
    <section
      aria-label={tr("be.aria")}
      className="mt-6 rounded-2xl border border-white/[0.07] bg-white/[0.025] p-5 sm:p-6"
    >
      <div className="flex flex-wrap items-start justify-between gap-3">
        <div className="max-w-3xl">
          <h2 className="text-base font-semibold text-white">
            {tr("be.title")}
          </h2>
          <p className="mt-1 text-xs leading-relaxed text-slate-500">
            {tr("be.note")}
          </p>
        </div>
        <Link
          href={localizedHref(locale, "/compare")}
          className="rounded-xl border border-white/10 bg-white/[0.04] px-3 py-2 text-xs font-medium text-slate-300 transition hover:border-white/20 hover:bg-white/[0.08] hover:text-white"
        >
          {tr("be.fullComparison")}
        </Link>
      </div>

      {loading ? (
        <div className="mt-4 grid grid-cols-1 gap-3 sm:grid-cols-4" aria-label={tr("be.loading")}>
          {[0, 1, 2, 3].map((item) => (
            <div
              key={item}
              className="h-20 animate-pulse rounded-xl border border-white/[0.06] bg-white/[0.03]"
            />
          ))}
        </div>
      ) : error ? (
        <p
          role="alert"
          className="mt-4 rounded-xl border border-rose-400/20 bg-rose-500/10 px-3 py-2 text-xs text-rose-200"
        >
          {error}
        </p>
      ) : pairs.length === 0 ? (
        <p className="mt-4 rounded-xl border border-dashed border-white/10 bg-white/[0.02] px-4 py-6 text-center text-xs text-slate-500">
          {tr("be.empty")}
        </p>
      ) : (
        <>
          <div className="mt-4 grid grid-cols-2 gap-2 lg:grid-cols-4">
            <div className="rounded-xl border border-white/[0.06] bg-white/[0.02] px-4 py-3">
              <p className="text-[10px] uppercase tracking-wide text-slate-600">{tr("be.tile.routes")}</p>
              <p className="mt-1 text-lg font-semibold text-white">{pairs.length}</p>
            </div>
            <div className="rounded-xl border border-white/[0.06] bg-white/[0.02] px-4 py-3">
              <p className="text-[10px] uppercase tracking-wide text-slate-600">{tr("be.tile.snapshots")}</p>
              <p className="mt-1 text-lg font-semibold text-white">{stats.snapshots}</p>
            </div>
            <div className="rounded-xl border border-white/[0.06] bg-white/[0.02] px-4 py-3">
              <p className="text-[10px] uppercase tracking-wide text-slate-600">
                {tr("be.tile.winners")}
              </p>
              <p className="mt-1 text-lg font-semibold text-white">{stats.winners.length}</p>
              <p className="mt-0.5 truncate text-[10px] text-slate-600">
                {stats.winners.map((provider) => providerLabel(provider)).join(", ") || "—"}
              </p>
            </div>
            <div className="rounded-xl border border-white/[0.06] bg-white/[0.02] px-4 py-3">
              <p className="text-[10px] uppercase tracking-wide text-slate-600">
                {tr("be.tile.spread")}
              </p>
              <p className="mt-1 text-lg font-semibold text-white">
                {stats.averageSpread !== null
                  ? `${stats.averageSpread.toFixed(2)}%`
                  : "—"}
              </p>
              <p className="mt-0.5 text-[10px] text-slate-600">{tr("be.tile.spreadNote")}</p>
            </div>
          </div>

          <div className="mt-4 overflow-x-auto rounded-xl border border-white/[0.06]">
            <table className="w-full min-w-[44rem] text-left text-xs">
              <thead className="border-b border-white/[0.06] bg-white/[0.02] text-[10px] uppercase tracking-wide text-slate-500">
                <tr>
                  <th className="px-3 py-2 font-medium">{tr("be.col.route")}</th>
                  <th className="px-3 py-2 font-medium">{tr("be.col.snapshots")}</th>
                  <th className="px-3 py-2 font-medium">{tr("be.col.providers")}</th>
                  <th className="px-3 py-2 font-medium">{tr("be.col.bestProvider")}</th>
                  <th className="px-3 py-2 font-medium">{tr("be.col.avgSpread")}</th>
                </tr>
              </thead>
              <tbody className="divide-y divide-white/[0.05]">
                {stats.topPairs.map((pair) => (
                  <tr
                    key={`${pair.from_chain_id}-${pair.to_chain_id}-${pair.from_token}-${pair.to_token}`}
                    className="text-slate-300"
                  >
                    <td className="px-3 py-2">
                      <span className="font-medium text-white">{routeLabel(pair)}</span>
                      <span className="mt-0.5 block text-[10px] text-slate-500">
                        {chainLabel(pair, (from, to) => tr("bm.chainTo", { from, to }))}
                      </span>
                    </td>
                    <td className="px-3 py-2">{pair.summary.samples}</td>
                    <td className="px-3 py-2">{pair.providers?.length ?? 0}</td>
                    <td className="px-3 py-2">
                      {pair.summary.best_provider
                        ? providerLabel(pair.summary.best_provider)
                        : "—"}
                    </td>
                    <td className="px-3 py-2">
                      {Number.isFinite(Number(pair.summary.average_spread_percent))
                        ? `${Number(pair.summary.average_spread_percent).toFixed(2)}%`
                        : "—"}
                    </td>
                  </tr>
                ))}
              </tbody>
            </table>
          </div>

          <p className="mt-3 text-[11px] leading-relaxed text-slate-600">
            {tr("be.noteBottom")}
          </p>
        </>
      )}
    </section>
  );
}
