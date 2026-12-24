"use client";

import Link from "next/link";
import { useEffect, useMemo, useState } from "react";
import { getQuoteCompare } from "@/lib/api";
import { providerLabel } from "@/lib/format";
import type { QuoteComparePair } from "@/types/api";

export default function PairRouteEvidence({
  fromChainName,
  toChainName,
  fromToken,
  toToken,
  benchmarkHref,
}: {
  fromChainName: string;
  toChainName: string;
  fromToken: string;
  toToken: string;
  benchmarkHref?: string;
}) {
  const [pairs, setPairs] = useState<QuoteComparePair[]>([]);
  const [loading, setLoading] = useState(true);

  useEffect(() => {
    let cancelled = false;
    getQuoteCompare()
      .then((response) => {
        if (!cancelled) setPairs(response.pairs ?? []);
      })
      .catch(() => {
        if (!cancelled) setPairs([]);
      })
      .finally(() => {
        if (!cancelled) setLoading(false);
      });
    return () => {
      cancelled = true;
    };
  }, []);

  const pair = useMemo(() => {
    if (pairs.length === 0) return null;
    return (
      pairs.find(
        (item) =>
          (item.from_chain_name ?? "").trim().toLowerCase() ===
            fromChainName.trim().toLowerCase() &&
          (item.to_chain_name ?? "").trim().toLowerCase() === toChainName.trim().toLowerCase() &&
          item.from_token.trim().toLowerCase() === fromToken.trim().toLowerCase() &&
          item.to_token.trim().toLowerCase() === toToken.trim().toLowerCase(),
      ) ?? null
    );
  }, [pairs, fromChainName, toChainName, fromToken, toToken]);

  const topProvider = useMemo(() => {
    if (!pair?.providers?.length) return null;
    return [...pair.providers].sort((a, b) => (b.wins ?? 0) - (a.wins ?? 0))[0] ?? null;
  }, [pair]);

  if (loading || !pair) return null;

  const spread = Number(pair.summary.average_spread_percent);

  return (
    <section
      aria-label="Recorded route evidence"
      className="mt-6 rounded-2xl border border-white/[0.07] bg-white/[0.025] p-5"
    >
      <div className="flex flex-wrap items-start justify-between gap-3">
        <div>
          <h2 className="text-sm font-semibold text-white">
            Recorded provider comparison for {fromToken} → {toToken}
          </h2>
          <p className="mt-1 text-xs leading-relaxed text-slate-500">
            From SwapMesh quote history for {fromChainName} to {toChainName}. See how providers
            differ before choosing a route or checking your wallet quote.
          </p>
        </div>
        <div className="flex flex-wrap gap-2">
          <Link
            href="/compare"
            className="rounded-xl border border-white/10 bg-white/[0.04] px-3 py-2 text-xs font-medium text-slate-300 transition hover:border-white/20 hover:bg-white/[0.08] hover:text-white"
          >
            Compare board
          </Link>
          {benchmarkHref ? (
            <Link
              href={benchmarkHref}
              className="rounded-xl border border-white/10 bg-white/[0.04] px-3 py-2 text-xs font-medium text-slate-300 transition hover:border-white/20 hover:bg-white/[0.08] hover:text-white"
            >
              Compare your wallet quote
            </Link>
          ) : null}
        </div>
      </div>

      <div className="mt-4 grid grid-cols-2 gap-2 lg:grid-cols-4">
        <div className="rounded-xl border border-white/[0.06] bg-white/[0.02] px-4 py-3">
          <p className="text-[10px] uppercase tracking-wide text-slate-600">Snapshots</p>
          <p className="mt-1 text-lg font-semibold text-white">{pair.summary.samples}</p>
        </div>
        <div className="rounded-xl border border-white/[0.06] bg-white/[0.02] px-4 py-3">
          <p className="text-[10px] uppercase tracking-wide text-slate-600">Providers</p>
          <p className="mt-1 text-lg font-semibold text-white">{pair.providers?.length ?? 0}</p>
        </div>
        <div className="rounded-xl border border-white/[0.06] bg-white/[0.02] px-4 py-3">
          <p className="text-[10px] uppercase tracking-wide text-slate-600">Top winner</p>
          <p className="mt-1 text-sm font-semibold text-white">
            {topProvider ? providerLabel(topProvider.provider) : "—"}
          </p>
          <p className="mt-0.5 text-[10px] text-slate-600">
            {topProvider
              ? `${topProvider.wins} wins${
                  topProvider.win_rate ? ` · ${Number(topProvider.win_rate).toFixed(1)}%` : ""
                }`
              : "No executable quotes"}
          </p>
        </div>
        <div className="rounded-xl border border-white/[0.06] bg-white/[0.02] px-4 py-3">
          <p className="text-[10px] uppercase tracking-wide text-slate-600">Avg spread</p>
          <p className="mt-1 text-lg font-semibold text-white">
            {Number.isFinite(spread) ? `${spread.toFixed(2)}%` : "—"}
          </p>
          <p className="mt-0.5 text-[10px] text-slate-600">Best vs worst provider</p>
        </div>
      </div>
    </section>
  );
}
