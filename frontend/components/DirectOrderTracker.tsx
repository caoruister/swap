"use client";

import Link from "next/link";
import { useEffect, useState } from "react";
import { ApiError, getDirectOrder } from "@/lib/api";
import {
  DIRECT_ORDER_TERMINAL_STATUSES,
  directOrderHistoryEntry,
  directOrderStatusClass,
  directOrderStatusLabel,
  directOrderTrackingUrl,
  saveDirectOrderHistoryEntry,
} from "@/lib/directOrder";
import { formatAmount, formatEta, formatUsd, providerLabel } from "@/lib/format";
import DepositAddressQr from "@/components/DepositAddressQr";
import type { DirectSwapOrderResponse } from "@/types/api";

const POLL_INTERVAL_MS = 15_000;

function errorMessage(error: unknown): string {
  if (error instanceof ApiError) {
    if (error.status === 404) {
      return "Direct order not found. Check the tracking id or create a new order from the direct swap page.";
    }
    return error.message;
  }
  return error instanceof Error ? error.message : "Request failed";
}

function formatTimestamp(value?: string): string {
  if (!value) return "—";
  const timestamp = Date.parse(value);
  if (!Number.isFinite(timestamp) || timestamp <= 0) return "—";
  return new Date(timestamp).toLocaleString();
}

export default function DirectOrderTracker({ orderId }: { orderId: string }) {
  const [response, setResponse] = useState<DirectSwapOrderResponse | null>(null);
  const [loading, setLoading] = useState(true);
  const [refreshing, setRefreshing] = useState(false);
  const [error, setError] = useState<string | null>(null);
  const [copiedField, setCopiedField] = useState<string | null>(null);

  useEffect(() => {
    let cancelled = false;
    getDirectOrder(orderId)
      .then((loaded) => {
        if (!cancelled) {
          setResponse(loaded);
          saveDirectOrderHistoryEntry(directOrderHistoryEntry(loaded.order));
        }
      })
      .catch((loadError: unknown) => {
        if (!cancelled) setError(errorMessage(loadError));
      })
      .finally(() => {
        if (!cancelled) setLoading(false);
      });
    return () => {
      cancelled = true;
    };
  }, [orderId]);

  const order = response?.order ?? null;
  const pollOrderId =
    order && !DIRECT_ORDER_TERMINAL_STATUSES.has(order.status) ? order.id : "";

  useEffect(() => {
    if (!pollOrderId) return;
    let cancelled = false;
    const timer = window.setInterval(() => {
      void getDirectOrder(pollOrderId)
        .then((updated) => {
          if (cancelled) return;
          setResponse(updated);
          saveDirectOrderHistoryEntry(directOrderHistoryEntry(updated.order));
          setError(null);
        })
        .catch(() => {
          // Keep the last known status during background polling failures.
        });
    }, POLL_INTERVAL_MS);
    return () => {
      cancelled = true;
      window.clearInterval(timer);
    };
  }, [pollOrderId]);

  const handleRefresh = async () => {
    if (!order) return;
    setRefreshing(true);
    setError(null);
    try {
      const updated = await getDirectOrder(order.id);
      setResponse(updated);
      saveDirectOrderHistoryEntry(directOrderHistoryEntry(updated.order));
    } catch (refreshError) {
      setError(errorMessage(refreshError));
    } finally {
      setRefreshing(false);
    }
  };

  const copyValue = async (field: string, value: string) => {
    try {
      await navigator.clipboard.writeText(value);
      setCopiedField(field);
      window.setTimeout(() => {
        setCopiedField((current) => (current === field ? null : current));
      }, 1500);
    } catch {
      // Clipboard access may be denied; the value remains visible for manual copy.
    }
  };

  if (loading) {
    return (
      <div className="mt-6 grid grid-cols-1 gap-4 lg:grid-cols-2" aria-label="Loading direct order">
        <div className="h-48 animate-pulse rounded-2xl border border-white/[0.06] bg-white/[0.03]" />
        <div className="h-48 animate-pulse rounded-2xl border border-white/[0.06] bg-white/[0.03]" />
      </div>
    );
  }

  if (!order) {
    return (
      <div className="mt-6 rounded-2xl border border-rose-400/20 bg-rose-500/10 p-5">
        <p role="alert" className="text-sm text-rose-200">
          {error ?? "Direct order not found."}
        </p>
        <div className="mt-3 flex flex-wrap gap-2 text-xs">
          <Link
            href="/direct"
            className="rounded-xl border border-white/15 bg-white/[0.04] px-3 py-2 font-medium text-slate-200 transition hover:bg-white/[0.08]"
          >
            Create a direct order
          </Link>
          <Link
            href="/developers"
            className="rounded-xl border border-white/10 px-3 py-2 text-slate-400 transition hover:text-white"
          >
            Direct API docs
          </Link>
        </div>
      </div>
    );
  }

  const warnings = response?.warnings ?? [];
  const disclosures = response?.disclosures ?? [];

  return (
    <div className="mt-6 space-y-4">
      <section className="rounded-2xl border border-white/[0.07] bg-white/[0.025] p-5 sm:p-6">
        <div className="flex flex-wrap items-start justify-between gap-3">
          <div className="min-w-0">
            <h2 className="text-base font-semibold text-white">Transfer order</h2>
            <p className="mt-1 break-all font-mono text-xs text-slate-500">{order.id}</p>
          </div>
          <span
            className={`rounded-full border px-3 py-1 text-xs font-semibold ${directOrderStatusClass(order.status)}`}
          >
            {directOrderStatusLabel(order.status)}
          </span>
        </div>

        {order.status === "awaiting_deposit" || order.status === "confirming" ? (
          <div className="mt-4 rounded-xl border border-amber-400/20 bg-amber-400/[0.06] p-4">
            <p className="text-xs text-amber-100/90">
              {order.status === "confirming" ? (
                <>
                  Deposit detected and confirming. The deposit was sent as{" "}
                </>
              ) : (
                <>Send exactly </>
              )}
              <strong className="text-white">
                {formatAmount(order.deposit.amount, 8)} {order.deposit.asset}
              </strong>{" "}
              on {order.deposit.network}
              {order.status === "confirming" ? " to:" : " to the deposit address:"}
            </p>
            <div className="mt-2 flex items-center gap-2">
              <code className="min-w-0 flex-1 break-all rounded-lg border border-white/10 bg-black/30 px-2 py-1.5 font-mono text-[11px] text-slate-100">
                {order.deposit.address}
              </code>
              <button
                type="button"
                onClick={() => void copyValue("address", order.deposit.address)}
                className="shrink-0 rounded-lg border border-white/15 px-2.5 py-1.5 text-[11px] font-medium text-slate-200 transition hover:bg-white/[0.06]"
              >
                {copiedField === "address" ? "Copied" : "Copy"}
              </button>
            </div>
            {order.deposit.memo ? (
              <div className="mt-2 flex items-center gap-2">
                <span className="shrink-0 text-[11px] text-amber-100/80">Memo / tag</span>
                <code className="min-w-0 flex-1 break-all rounded-lg border border-white/10 bg-black/30 px-2 py-1.5 font-mono text-[11px] text-slate-100">
                  {order.deposit.memo}
                </code>
                <button
                  type="button"
                  onClick={() => void copyValue("memo", order.deposit.memo ?? "")}
                  className="shrink-0 rounded-lg border border-white/15 px-2.5 py-1.5 text-[11px] font-medium text-slate-200 transition hover:bg-white/[0.06]"
                >
                  {copiedField === "memo" ? "Copied" : "Copy"}
                </button>
              </div>
            ) : null}
            {order.status === "awaiting_deposit" ? (
              <DepositAddressQr
                value={order.deposit.address}
                network={order.deposit.network}
                memo={order.deposit.memo}
              />
            ) : null}
            {order.deposit.memo_required ? (
              <p className="mt-2 text-[11px] text-amber-200/80">
                A memo/tag is required for this deposit. Omitting it can result in lost funds.
              </p>
            ) : null}
            {order.expires_at ? (
              <p className="mt-2 text-[11px] text-slate-500">
                Complete the transfer before {new Date(order.expires_at).toLocaleString()}. Expired
                orders can&apos;t be resumed; create a new order for a fresh quote.
              </p>
            ) : null}
            <p className="mt-2 text-[11px] leading-relaxed text-slate-500">
              This address is controlled by {providerLabel(order.provider)} until the swap
              completes. Send only the asset and network shown above.
            </p>
          </div>
        ) : null}

        <div className="mt-4 grid grid-cols-1 gap-3 text-xs sm:grid-cols-2">
          <div className="rounded-xl border border-white/[0.05] bg-white/[0.02] p-3">
            <p className="text-[10px] uppercase tracking-wide text-slate-600">You send</p>
            <p className="mt-1 text-slate-200">
              {formatAmount(order.amount_in, 8)} {order.from_token.symbol}
            </p>
          </div>
          <div className="rounded-xl border border-white/[0.05] bg-white/[0.02] p-3">
            <p className="text-[10px] uppercase tracking-wide text-slate-600">You receive</p>
            <p className="mt-1 text-slate-200">
              {formatAmount(order.amount_out, 6)} {order.to_token.symbol}
              {order.amount_out_usd ? ` (${formatUsd(order.amount_out_usd)})` : ""}
            </p>
          </div>
          <div className="rounded-xl border border-white/[0.05] bg-white/[0.02] p-3">
            <p className="text-[10px] uppercase tracking-wide text-slate-600">Recipient</p>
            <p className="mt-1 break-all font-mono text-slate-300">{order.recipient}</p>
          </div>
          <div className="rounded-xl border border-white/[0.05] bg-white/[0.02] p-3">
            <p className="text-[10px] uppercase tracking-wide text-slate-600">Provider</p>
            <p className="mt-1 text-slate-300">{providerLabel(order.provider)}</p>
          </div>
          {order.refund_to ? (
            <div className="rounded-xl border border-white/[0.05] bg-white/[0.02] p-3">
              <p className="text-[10px] uppercase tracking-wide text-slate-600">
                Refund address
              </p>
              <p className="mt-1 break-all font-mono text-slate-300">{order.refund_to}</p>
            </div>
          ) : null}
          {order.eta_seconds ? (
            <div className="rounded-xl border border-white/[0.05] bg-white/[0.02] p-3">
              <p className="text-[10px] uppercase tracking-wide text-slate-600">
                Estimated time
              </p>
              <p className="mt-1 text-slate-300">{formatEta(order.eta_seconds)}</p>
            </div>
          ) : null}
        </div>

        <dl className="mt-4 grid grid-cols-1 gap-2 text-[11px] text-slate-500 sm:grid-cols-3">
          <div>
            <dt>Created</dt>
            <dd className="mt-0.5 text-slate-400">{formatTimestamp(order.created_at)}</dd>
          </div>
          <div>
            <dt>Updated</dt>
            <dd className="mt-0.5 text-slate-400">{formatTimestamp(order.updated_at)}</dd>
          </div>
          <div>
            <dt>Last status check</dt>
            <dd className="mt-0.5 text-slate-400">
              {formatTimestamp(order.last_checked_at)}
            </dd>
          </div>
        </dl>

        {order.payout_tx_hash ? (
          <p className="mt-3 break-all text-[11px] text-slate-400">
            Payout transaction:{" "}
            <span className="font-mono text-slate-200">{order.payout_tx_hash}</span>
          </p>
        ) : null}
        {order.refund_tx_hash ? (
          <p className="mt-2 break-all text-[11px] text-slate-400">
            Refund transaction:{" "}
            <span className="font-mono text-slate-200">{order.refund_tx_hash}</span>
          </p>
        ) : null}
        {order.failure_reason ? (
          <p
            role="alert"
            className="mt-3 rounded-xl border border-rose-400/20 bg-rose-500/10 px-3 py-2 text-xs text-rose-200"
          >
            {order.failure_reason}
          </p>
        ) : null}
        {order.refund_policy ? (
          <p className="mt-3 text-[11px] leading-relaxed text-slate-500">
            Refund policy: {order.refund_policy}
          </p>
        ) : null}
        {order.last_error ? (
          <p className="mt-2 text-[11px] text-amber-200/80">
            Last status check failed: {order.last_error}
          </p>
        ) : null}
        {error ? (
          <p
            role="alert"
            className="mt-3 rounded-xl border border-rose-400/20 bg-rose-500/10 px-3 py-2 text-xs text-rose-200"
          >
            {error}
          </p>
        ) : null}

        <div className="mt-4 flex flex-wrap gap-2">
          <button
            type="button"
            onClick={handleRefresh}
            disabled={refreshing}
            className="rounded-xl border border-white/10 bg-white/[0.04] px-3 py-2 text-xs font-medium text-slate-300 transition hover:border-white/20 hover:bg-white/[0.08] hover:text-white disabled:cursor-not-allowed disabled:opacity-50"
          >
            {refreshing ? "Checking…" : "Refresh status"}
          </button>
          <button
            type="button"
            onClick={() => void copyValue("tracking-link", directOrderTrackingUrl(order.id))}
            className="rounded-xl border border-white/10 bg-white/[0.04] px-3 py-2 text-xs font-medium text-slate-300 transition hover:border-white/20 hover:bg-white/[0.08] hover:text-white"
          >
            {copiedField === "tracking-link" ? "Tracking link copied" : "Copy tracking link"}
          </button>
          <Link
            href="/direct"
            className="rounded-xl border border-white/10 bg-white/[0.04] px-3 py-2 text-xs font-medium text-slate-300 transition hover:border-white/20 hover:bg-white/[0.08] hover:text-white"
          >
            New direct order
          </Link>
          {order.terms_url ? (
            <a
              href={order.terms_url}
              target="_blank"
              rel="noreferrer"
              className="rounded-xl border border-white/10 bg-white/[0.04] px-3 py-2 text-xs font-medium text-slate-300 transition hover:border-white/20 hover:bg-white/[0.08] hover:text-white"
            >
              Provider terms
            </a>
          ) : null}
        </div>
        <p className="mt-3 text-[11px] leading-relaxed text-slate-600">
          This page refreshes the order from the provider when opened, polls every 15 seconds
          while the order is non-terminal, and SwapMesh also reconciles open orders in the
          background. Anyone with this unguessable link can view the order; share it only with
          people you trust.
        </p>
      </section>

      {warnings.length > 0 ? (
        <ul className="list-disc space-y-1 rounded-xl border border-amber-400/10 bg-amber-400/[0.05] px-4 py-2.5 text-[11px] text-amber-200/80">
          {warnings.map((warning) => (
            <li key={warning}>{warning}</li>
          ))}
        </ul>
      ) : null}

      {disclosures.length > 0 ? (
        <section className="rounded-2xl border border-amber-400/15 bg-amber-400/[0.04] p-4 sm:p-5">
          <h2 className="text-sm font-semibold text-amber-100/90">Direct transfer disclosures</h2>
          <ul className="mt-2 list-disc space-y-1 pl-4 text-[11px] leading-relaxed text-amber-200/80">
            {disclosures.map((item) => (
              <li key={item}>{item}</li>
            ))}
          </ul>
        </section>
      ) : null}
    </div>
  );
}
