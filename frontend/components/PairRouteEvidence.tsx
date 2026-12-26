"use client";

import Link from "next/link";
import { useEffect, useMemo, useState } from "react";
import { useLocale, useT } from "@/components/LocaleProvider";
import { getQuoteCompare } from "@/lib/api";
import { providerLabel } from "@/lib/format";
import { localizedHref } from "@/lib/i18n";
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
  const tr = useT();
  const locale = useLocale();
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
      aria-label={tr("ev.aria")}
      className="mt-6 rounded-2xl border border-white/[0.07] bg-white/[0.025] p-5"
    >
      <div className="flex flex-wrap items-start justify-between gap-3">
        <div>
          <h2 className="text-sm font-semibold text-white">
            {tr("ev.title", { from: fromToken, to: toToken })}
          </h2>
          <p className="mt-1 text-xs leading-relaxed text-slate-500">
            {tr("ev.note", { fromChain: fromChainName, toChain: toChainName })}
          </p>
        </div>
        <div className="flex flex-wrap gap-2">
          <Link
            href={localizedHref(locale, "/compare")}
            className="rounded-xl border border-white/10 bg-white/[0.04] px-3 py-2 text-xs font-medium text-slate-300 transition hover:border-white/20 hover:bg-white/[0.08] hover:text-white"
          >
            {tr("ev.compareBoard")}
          </Link>
          {benchmarkHref ? (
            <Link
              href={localizedHref(locale, benchmarkHref)}
              className="rounded-xl border border-white/10 bg-white/[0.04] px-3 py-2 text-xs font-medium text-slate-300 transition hover:border-white/20 hover:bg-white/[0.08] hover:text-white"
            >
              {tr("ev.compareWallet")}
            </Link>
          ) : null}
        </div>
      </div>

      <div className="mt-4 grid grid-cols-2 gap-2 lg:grid-cols-4">
        <div className="rounded-xl border border-white/[0.06] bg-white/[0.02] px-4 py-3">
          <p className="text-[10px] uppercase tracking-wide text-slate-600">{tr("ev.snapshots")}</p>
          <p className="mt-1 text-lg font-semibold text-white">{pair.summary.samples}</p>
        </div>
        <div className="rounded-xl border border-white/[0.06] bg-white/[0.02] px-4 py-3">
          <p className="text-[10px] uppercase tracking-wide text-slate-600">{tr("ev.providers")}</p>
          <p className="mt-1 text-lg font-semibold text-white">{pair.providers?.length ?? 0}</p>
        </div>
        <div className="rounded-xl border border-white/[0.06] bg-white/[0.02] px-4 py-3">
          <p className="text-[10px] uppercase tracking-wide text-slate-600">{tr("ev.topWinner")}</p>
          <p className="mt-1 text-sm font-semibold text-white">
            {topProvider ? providerLabel(topProvider.provider) : "—"}
          </p>
          <p className="mt-0.5 text-[10px] text-slate-600">
            {topProvider
              ? `${tr("ev.wins", { wins: topProvider.wins })}${
                  topProvider.win_rate ? ` · ${Number(topProvider.win_rate).toFixed(1)}%` : ""
                }`
              : tr("ev.noExecutable")}
          </p>
        </div>
        <div className="rounded-xl border border-white/[0.06] bg-white/[0.02] px-4 py-3">
          <p className="text-[10px] uppercase tracking-wide text-slate-600">{tr("ev.avgSpread")}</p>
          <p className="mt-1 text-lg font-semibold text-white">
            {Number.isFinite(spread) ? `${spread.toFixed(2)}%` : "—"}
          </p>
          <p className="mt-0.5 text-[10px] text-slate-600">{tr("ev.bestVsWorst")}</p>
        </div>
      </div>
    </section>
  );
}
