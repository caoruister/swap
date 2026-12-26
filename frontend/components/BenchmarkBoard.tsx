"use client";

import { useEffect, useState } from "react";
import { getBenchmarkSummary } from "@/lib/api";
import { formatAmount, providerLabel } from "@/lib/format";
import type { BenchmarkSummaryResponse } from "@/types/api";

function formatPercentDiff(value?: string): string {
  if (!value) return "—";
  const numeric = Number(value);
  if (!Number.isFinite(numeric)) return "—";
  const sign = numeric > 0 ? "+" : "";
  return `${sign}${numeric.toFixed(2)}%`;
}

function diffClass(value?: string): string {
  if (!value) return "text-slate-400";
  const numeric = Number(value);
  if (!Number.isFinite(numeric)) return "text-slate-400";
  if (numeric > 0) return "text-emerald-300";
  if (numeric < 0) return "text-rose-300";
  return "text-slate-300";
}

function formatTimestamp(value?: string): string {
  if (!value) return "—";
  const timestamp = Date.parse(value);
  if (!Number.isFinite(timestamp) || timestamp <= 0) return "—";
  return `${new Date(timestamp).toISOString().slice(0, 16).replace("T", " ")} UTC`;
}

function providerWithName(provider?: string): string {
  return provider ? providerLabel(provider) : "—";
}

function captureLabel(method?: string): string {
  if (method === "script") return "script";
  if (method === "community") return "community";
  if (method === "wallet_api") return "wallet API";
  return "manual";
}

export default function BenchmarkBoard({ refreshKey = 0 }: { refreshKey?: number }) {
  const [data, setData] = useState<BenchmarkSummaryResponse | null>(null);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState<string | null>(null);

  useEffect(() => {
    let cancelled = false;
    getBenchmarkSummary(20)
      .then((response) => {
        if (!cancelled) setData(response);
      })
      .catch((fetchError: unknown) => {
        if (!cancelled) {
          setError(
            fetchError instanceof Error
              ? fetchError.message
              : "Unable to load wallet benchmark samples.",
          );
        }
      })
      .finally(() => {
        if (!cancelled) setLoading(false);
      });
    return () => {
      cancelled = true;
    };
  }, [refreshKey]);

  if (loading) {
    return (
      <div className="mt-6 grid grid-cols-1 gap-3 lg:grid-cols-2" aria-label="Loading benchmark data">
        {[0, 1, 2, 3].map((item) => (
          <div
            key={item}
            className="h-32 animate-pulse rounded-2xl border border-white/[0.06] bg-white/[0.03]"
          />
        ))}
      </div>
    );
  }

  if (error) {
    return (
      <p
        role="alert"
        className="mt-6 rounded-2xl border border-rose-400/20 bg-rose-500/10 px-4 py-4 text-sm text-rose-200"
      >
        Benchmark data is temporarily unavailable: {error}
      </p>
    );
  }

  if (!data || data.totals.samples === 0) {
    return (
      <div className="mt-6 rounded-2xl border border-dashed border-white/10 bg-white/[0.02] px-4 py-8 text-center">
        <p className="text-sm font-medium text-slate-300">
          No wallet benchmark samples recorded yet.
        </p>
        <p className="mx-auto mt-2 max-w-2xl text-xs leading-relaxed text-slate-500">
          Use the wallet quote comparator above, the benchmark script or the admin capture form
          to record an anonymous comparison sample. SwapMesh fetches its current best wallet and
          direct routes for the same pair and amount. No addresses or user identifiers are
          stored.
        </p>
      </div>
    );
  }

  const { totals, wallets, pairs, recent } = data;

  return (
    <div className="mt-6 space-y-5">
      <div className="grid grid-cols-2 gap-2 sm:grid-cols-3 lg:grid-cols-5">
        <div className="rounded-2xl border border-white/[0.07] bg-white/[0.025] px-4 py-3">
          <p className="text-[10px] uppercase tracking-wide text-slate-600">Samples</p>
          <p className="mt-1 text-lg font-semibold text-white">{totals.samples}</p>
        </div>
        <div className="rounded-2xl border border-white/[0.07] bg-white/[0.025] px-4 py-3">
          <p className="text-[10px] uppercase tracking-wide text-slate-600">Wallets</p>
          <p className="mt-1 text-lg font-semibold text-white">{totals.wallets}</p>
        </div>
        <div className="rounded-2xl border border-white/[0.07] bg-white/[0.025] px-4 py-3">
          <p className="text-[10px] uppercase tracking-wide text-slate-600">Routes</p>
          <p className="mt-1 text-lg font-semibold text-white">{totals.pairs}</p>
        </div>
        <div className="rounded-2xl border border-white/[0.07] bg-white/[0.025] px-4 py-3">
          <p className="text-[10px] uppercase tracking-wide text-slate-600">
            SwapMesh better
          </p>
          <p className="mt-1 text-lg font-semibold text-white">
            {totals.swapmesh_better_percent
              ? `${Number(totals.swapmesh_better_percent).toFixed(1)}%`
              : "—"}
          </p>
          <p className="mt-0.5 text-[10px] text-slate-600">
            {totals.swapmesh_better} of {totals.samples} samples
          </p>
        </div>
        <div className="rounded-2xl border border-white/[0.07] bg-white/[0.025] px-4 py-3">
          <p className="text-[10px] uppercase tracking-wide text-slate-600">
            Avg best diff
          </p>
          <p
            className={`mt-1 text-lg font-semibold ${diffClass(totals.average_best_diff_percent)}`}
          >
            {formatPercentDiff(totals.average_best_diff_percent)}
          </p>
          <p className="mt-0.5 text-[10px] text-slate-600">Positive = SwapMesh higher</p>
        </div>
      </div>

      <p className="text-[11px] leading-relaxed text-slate-500">
        Differences compare the wallet&apos;s observed output with SwapMesh&apos;s best
        executable quote at the same pair, amount and time. SwapMesh best considers both
        wallet-signed and direct-transfer routes; positive percentages mean SwapMesh showed a
        higher output than the wallet quote.
      </p>

      <section className="rounded-2xl border border-white/[0.07] bg-white/[0.025] p-5">
        <h2 className="text-sm font-semibold text-white">By wallet</h2>
        <div className="mt-3 overflow-x-auto rounded-xl border border-white/[0.06]">
          <table className="w-full min-w-[44rem] text-left text-xs">
            <thead className="border-b border-white/[0.06] bg-white/[0.02] text-[10px] uppercase tracking-wide text-slate-500">
              <tr>
                <th className="px-3 py-2 font-medium">Wallet</th>
                <th className="px-3 py-2 font-medium">Samples</th>
                <th className="px-3 py-2 font-medium">SwapMesh better</th>
                <th className="px-3 py-2 font-medium">vs wallet route</th>
                <th className="px-3 py-2 font-medium">vs direct transfer</th>
                <th className="px-3 py-2 font-medium">Best route diff</th>
                <th className="px-3 py-2 font-medium">Last sample</th>
              </tr>
            </thead>
            <tbody className="divide-y divide-white/[0.05]">
              {wallets.map((wallet) => (
                <tr key={wallet.wallet} className="text-slate-300">
                  <td className="px-3 py-2 font-medium text-white">{wallet.wallet}</td>
                  <td className="px-3 py-2">{wallet.samples}</td>
                  <td className="px-3 py-2">
                    {wallet.swapmesh_better}
                    {wallet.swapmesh_better_percent
                      ? ` (${Number(wallet.swapmesh_better_percent).toFixed(1)}%)`
                      : ""}
                  </td>
                  <td
                    className={`px-3 py-2 ${diffClass(wallet.average_wallet_route_diff_percent)}`}
                  >
                    {formatPercentDiff(wallet.average_wallet_route_diff_percent)}
                  </td>
                  <td
                    className={`px-3 py-2 ${diffClass(wallet.average_direct_route_diff_percent)}`}
                  >
                    {formatPercentDiff(wallet.average_direct_route_diff_percent)}
                  </td>
                  <td
                    className={`px-3 py-2 ${diffClass(wallet.average_best_diff_percent)}`}
                  >
                    {formatPercentDiff(wallet.average_best_diff_percent)}
                  </td>
                  <td className="px-3 py-2 text-slate-500">
                    {formatTimestamp(wallet.last_recorded_at)}
                  </td>
                </tr>
              ))}
            </tbody>
          </table>
        </div>
      </section>

      <section className="rounded-2xl border border-white/[0.07] bg-white/[0.025] p-5">
        <h2 className="text-sm font-semibold text-white">By route and amount</h2>
        <div className="mt-3 overflow-x-auto rounded-xl border border-white/[0.06]">
          <table className="w-full min-w-[52rem] text-left text-xs">
            <thead className="border-b border-white/[0.06] bg-white/[0.02] text-[10px] uppercase tracking-wide text-slate-500">
              <tr>
                <th className="px-3 py-2 font-medium">Route</th>
                <th className="px-3 py-2 font-medium">Amount</th>
                <th className="px-3 py-2 font-medium">Samples</th>
                <th className="px-3 py-2 font-medium">SwapMesh better</th>
                <th className="px-3 py-2 font-medium">Avg best diff</th>
                <th className="px-3 py-2 font-medium">Avg wallet</th>
                <th className="px-3 py-2 font-medium">Avg SwapMesh wallet</th>
                <th className="px-3 py-2 font-medium">Avg SwapMesh direct</th>
                <th className="px-3 py-2 font-medium">Last sample</th>
              </tr>
            </thead>
            <tbody className="divide-y divide-white/[0.05]">
              {pairs.map((pair) => (
                <tr
                  key={`${pair.from_chain_id}-${pair.to_chain_id}-${pair.from_token}-${pair.to_token}-${pair.amount}`}
                  className="text-slate-300"
                >
                  <td className="px-3 py-2">
                    <span className="font-medium text-white">
                      {pair.from_token} → {pair.to_token}
                    </span>
                    <span className="mt-0.5 block text-[10px] text-slate-500">
                      {pair.from_chain_name || pair.from_chain_id} to{" "}
                      {pair.to_chain_name || pair.to_chain_id}
                    </span>
                  </td>
                  <td className="px-3 py-2">{pair.amount}</td>
                  <td className="px-3 py-2">{pair.samples}</td>
                  <td className="px-3 py-2">
                    {pair.swapmesh_better}
                    {pair.swapmesh_better_percent
                      ? ` (${Number(pair.swapmesh_better_percent).toFixed(1)}%)`
                      : ""}
                  </td>
                  <td
                    className={`px-3 py-2 ${diffClass(pair.average_best_diff_percent)}`}
                  >
                    {formatPercentDiff(pair.average_best_diff_percent)}
                  </td>
                  <td className="px-3 py-2">
                    {pair.average_wallet_amount_out
                      ? formatAmount(pair.average_wallet_amount_out, 6)
                      : "—"}
                  </td>
                  <td className="px-3 py-2">
                    {pair.average_swapmesh_wallet_amount_out
                      ? formatAmount(pair.average_swapmesh_wallet_amount_out, 6)
                      : "—"}
                  </td>
                  <td className="px-3 py-2">
                    {pair.average_swapmesh_direct_amount_out
                      ? formatAmount(pair.average_swapmesh_direct_amount_out, 6)
                      : "—"}
                  </td>
                  <td className="px-3 py-2 text-slate-500">
                    {formatTimestamp(pair.last_recorded_at)}
                  </td>
                </tr>
              ))}
            </tbody>
          </table>
        </div>
      </section>

      <section className="rounded-2xl border border-white/[0.07] bg-white/[0.025] p-5">
        <h2 className="text-sm font-semibold text-white">Recent samples</h2>
        <div className="mt-3 overflow-x-auto rounded-xl border border-white/[0.06]">
          <table className="w-full min-w-[62rem] text-left text-xs">
            <thead className="border-b border-white/[0.06] bg-white/[0.02] text-[10px] uppercase tracking-wide text-slate-500">
              <tr>
                <th className="px-3 py-2 font-medium">Time</th>
                <th className="px-3 py-2 font-medium">Wallet</th>
                <th className="px-3 py-2 font-medium">Route</th>
                <th className="px-3 py-2 font-medium">Amount</th>
                <th className="px-3 py-2 font-medium">Wallet quote</th>
                <th className="px-3 py-2 font-medium">SwapMesh wallet</th>
                <th className="px-3 py-2 font-medium">SwapMesh direct</th>
                <th className="px-3 py-2 font-medium">Best diff</th>
                <th className="px-3 py-2 font-medium">Capture</th>
              </tr>
            </thead>
            <tbody className="divide-y divide-white/[0.05]">
              {recent.map((sample) => (
                <tr key={sample.id} className="text-slate-300">
                  <td className="px-3 py-2 text-slate-500">
                    {formatTimestamp(sample.recorded_at)}
                  </td>
                  <td className="px-3 py-2 font-medium text-white">{sample.wallet}</td>
                  <td className="px-3 py-2">
                    {sample.from_token} → {sample.to_token}
                  </td>
                  <td className="px-3 py-2">{sample.amount}</td>
                  <td className="px-3 py-2">
                    {formatAmount(sample.wallet_amount_out, 6)}
                  </td>
                  <td className="px-3 py-2">
                    {sample.swapmesh_wallet_amount_out
                      ? `${formatAmount(sample.swapmesh_wallet_amount_out, 6)} · ${providerWithName(sample.swapmesh_wallet_provider)}`
                      : "—"}
                  </td>
                  <td className="px-3 py-2">
                    {sample.swapmesh_direct_amount_out
                      ? `${formatAmount(sample.swapmesh_direct_amount_out, 6)} · ${providerWithName(sample.swapmesh_direct_provider)}`
                      : "—"}
                  </td>
                  <td className={`px-3 py-2 ${diffClass(sample.best_diff_percent)}`}>
                    {formatPercentDiff(sample.best_diff_percent)}
                  </td>
                  <td className="px-3 py-2 text-slate-500">
                    {captureLabel(sample.method)}
                  </td>
                </tr>
              ))}
            </tbody>
          </table>
        </div>
      </section>
    </div>
  );
}
