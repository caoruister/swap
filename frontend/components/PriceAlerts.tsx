"use client";

import { useEffect, useMemo, useState, type FormEvent } from "react";
import {
  checkPriceAlerts,
  createPriceAlert,
  deletePriceAlert,
  getPriceAlerts,
  rearmPriceAlert,
} from "@/lib/api";
import { formatAmount, formatEta, formatUsd } from "@/lib/format";
import type {
  AlertConditions,
  PriceAlert,
  Quote,
  QuoteRequest,
} from "@/types/api";

const STORAGE_KEY = "swap:alerts:v1";
const POLL_INTERVAL_MS = 30_000;

interface PriceAlertsProps {
  quoteRequest: QuoteRequest | null;
  selectedQuote: Quote | null;
}

function readStoredIds(): string[] {
  if (typeof window === "undefined") return [];
  try {
    const raw = window.localStorage.getItem(STORAGE_KEY);
    if (!raw) return [];
    const parsed: unknown = JSON.parse(raw);
    if (!Array.isArray(parsed)) return [];
    return parsed.filter((item): item is string => typeof item === "string");
  } catch {
    return [];
  }
}

function alertErrorMessage(error: unknown): string {
  return error instanceof Error ? error.message : "Request failed";
}

function conditionsSummary(conditions: AlertConditions): string {
  const parts: string[] = [];
  if (conditions.min_amount_out) parts.push(`amount out ≥ ${conditions.min_amount_out}`);
  if (conditions.min_rate) parts.push(`rate ≥ ${conditions.min_rate}`);
  if (conditions.max_fee_usd) parts.push(`fee ≤ $${conditions.max_fee_usd}`);
  if (conditions.max_eta_seconds) parts.push(`ETA ≤ ${conditions.max_eta_seconds}s`);
  return parts.join(" · ");
}

function statusClass(status: string): string {
  if (status === "triggered") {
    return "border-emerald-400/30 bg-emerald-400/10 text-emerald-300";
  }
  return "border-white/10 bg-white/[0.04] text-slate-400";
}

function AlertCard({
  alert,
  onRearm,
  onRemove,
  busy,
}: {
  alert: PriceAlert;
  onRearm: (id: string) => void;
  onRemove: (id: string) => void;
  busy: boolean;
}) {
  const triggered = alert.status === "triggered";
  const notification = alert.notifications?.[alert.notifications.length - 1];
  return (
    <article className="rounded-2xl border border-white/[0.07] bg-white/[0.025] p-3.5">
      <div className="flex flex-wrap items-center justify-between gap-2">
        <div className="min-w-0">
          <p className="text-sm font-semibold text-white">
            {alert.from_token.symbol} → {alert.to_token.symbol} · {alert.amount}{" "}
            {alert.from_token.symbol}
          </p>
          <p className="mt-0.5 text-[11px] text-slate-500">
            {conditionsSummary(alert.conditions)}
            {alert.strategy && alert.strategy !== "best_output"
              ? ` · strategy ${alert.strategy}`
              : ""}
          </p>
        </div>
        <span
          className={`shrink-0 rounded-full border px-2 py-0.5 text-[10px] font-semibold uppercase tracking-wide ${statusClass(alert.status)}`}
        >
          {triggered ? "Triggered" : "Active"}
        </span>
      </div>

      {notification ? (
        <p className="mt-2 rounded-lg border border-emerald-400/15 bg-emerald-400/[0.06] px-2.5 py-1.5 text-[11px] leading-relaxed text-emerald-200/90">
          {notification.message}
        </p>
      ) : null}

      {alert.last_quote ? (
        <p className="mt-2 text-[11px] text-slate-400">
          Last check: {alert.last_quote.provider} offers{" "}
          {formatAmount(alert.last_quote.amount_out, 6)} {alert.to_token.symbol}
          {alert.last_quote.rate ? ` at ${alert.last_quote.rate}` : ""}
          {alert.last_quote.fee_usd ? ` · fee ${formatUsd(alert.last_quote.fee_usd)}` : ""}
          {alert.last_quote.eta_seconds
            ? ` · ETA ${formatEta(alert.last_quote.eta_seconds)}`
            : ""}
        </p>
      ) : null}

      {!triggered && alert.last_error ? (
        <p className="mt-1 text-[11px] text-amber-200/80">{alert.last_error}</p>
      ) : null}

      <div className="mt-3 flex items-center justify-between gap-2 text-[11px]">
        <span className="text-slate-600">
          {alert.last_checked_at
            ? `Checked ${new Date(alert.last_checked_at).toLocaleString()}`
            : "Not checked yet"}
        </span>
        <div className="flex items-center gap-2">
          {triggered ? (
            <button
              type="button"
              onClick={() => onRearm(alert.id)}
              disabled={busy}
              className="rounded-lg border border-white/15 px-2.5 py-1 font-medium text-slate-200 transition hover:bg-white/[0.06] disabled:opacity-50"
            >
              Re-arm
            </button>
          ) : null}
          <button
            type="button"
            onClick={() => onRemove(alert.id)}
            disabled={busy}
            className="rounded-lg border border-rose-400/20 px-2.5 py-1 font-medium text-rose-200/90 transition hover:bg-rose-400/10 disabled:opacity-50"
          >
            Remove alert
          </button>
        </div>
      </div>
    </article>
  );
}

export default function PriceAlerts({ quoteRequest, selectedQuote }: PriceAlertsProps) {
  const [hydrated, setHydrated] = useState(false);
  const [alertIds, setAlertIds] = useState<string[]>([]);
  const [alerts, setAlerts] = useState<PriceAlert[]>([]);
  const [minAmountOut, setMinAmountOut] = useState("");
  const [minRate, setMinRate] = useState("");
  const [maxFeeUsd, setMaxFeeUsd] = useState("");
  const [maxEta, setMaxEta] = useState("");
  const [creating, setCreating] = useState(false);
  const [checking, setChecking] = useState(false);
  const [busyId, setBusyId] = useState<string | null>(null);
  const [error, setError] = useState<string | null>(null);
  const [notice, setNotice] = useState<string | null>(null);

  useEffect(() => {
    const timer = window.setTimeout(() => {
      setAlertIds(readStoredIds());
      setHydrated(true);
    }, 0);
    return () => window.clearTimeout(timer);
  }, []);

  useEffect(() => {
    if (!hydrated) return;
    try {
      window.localStorage.setItem(STORAGE_KEY, JSON.stringify(alertIds));
    } catch {
      // Storage may be unavailable (private mode); alerts still work in-memory.
    }
  }, [alertIds, hydrated]);

  useEffect(() => {
    if (!hydrated) return;
    let cancelled = false;
    const load = async () => {
      if (alertIds.length === 0) {
        if (!cancelled) setAlerts([]);
        return;
      }
      try {
        const list = await getPriceAlerts(alertIds);
        if (!cancelled) setAlerts(list);
      } catch {
        // Keep the previous list during background polling failures.
      }
    };
    void load();
    const timer = window.setInterval(() => {
      void load();
    }, POLL_INTERVAL_MS);
    return () => {
      cancelled = true;
      window.clearInterval(timer);
    };
  }, [alertIds, hydrated]);

  const placeholderAmountOut = useMemo(
    () => (selectedQuote ? formatAmount(selectedQuote.amount_out, 6) : undefined),
    [selectedQuote],
  );
  const placeholderFee = selectedQuote?.fees.total_usd
    ? formatUsd(selectedQuote.fees.total_usd)
    : undefined;

  const handleCreate = async (event: FormEvent<HTMLFormElement>) => {
    event.preventDefault();
    setError(null);
    setNotice(null);
    if (!quoteRequest) {
      setError("Enter a valid amount and token pair first.");
      return;
    }
    const conditions: AlertConditions = {};
    if (minAmountOut.trim()) conditions.min_amount_out = minAmountOut.trim();
    if (minRate.trim()) conditions.min_rate = minRate.trim();
    if (maxFeeUsd.trim()) conditions.max_fee_usd = maxFeeUsd.trim();
    if (maxEta.trim()) {
      const eta = Number(maxEta);
      if (!Number.isInteger(eta) || eta <= 0) {
        setError("Maximum ETA must be a positive number of seconds.");
        return;
      }
      conditions.max_eta_seconds = eta;
    }
    if (Object.keys(conditions).length === 0) {
      setError("Set at least one condition: target amount, rate, max fee or ETA.");
      return;
    }
    setCreating(true);
    try {
      const alert = await createPriceAlert({
        from_chain_id: quoteRequest.from_chain_id,
        to_chain_id: quoteRequest.to_chain_id,
        from_token: quoteRequest.from_token,
        to_token: quoteRequest.to_token,
        amount: quoteRequest.amount,
        strategy: quoteRequest.strategy,
        conditions,
      });
      setAlerts((current) => [alert, ...current.filter((item) => item.id !== alert.id)]);
      setAlertIds((current) =>
        current.includes(alert.id) ? current : [alert.id, ...current],
      );
      setMinAmountOut("");
      setMinRate("");
      setMaxFeeUsd("");
      setMaxEta("");
      setNotice("Price alert saved. Keep this browser to see its notifications.");
    } catch (createError) {
      setError(alertErrorMessage(createError));
    } finally {
      setCreating(false);
    }
  };

  const handleCheck = async () => {
    if (alertIds.length === 0) return;
    setChecking(true);
    setError(null);
    setNotice(null);
    try {
      const result = await checkPriceAlerts(alertIds);
      setAlerts(result.alerts);
      setNotice(
        `Checked ${result.checked} ${result.checked === 1 ? "alert" : "alerts"}.`,
      );
    } catch (checkError) {
      setError(alertErrorMessage(checkError));
    } finally {
      setChecking(false);
    }
  };

  const handleRearm = async (id: string) => {
    setBusyId(id);
    setError(null);
    try {
      const alert = await rearmPriceAlert(id);
      setAlerts((current) =>
        current.map((item) => (item.id === id ? alert : item)),
      );
    } catch (rearmError) {
      setError(alertErrorMessage(rearmError));
    } finally {
      setBusyId(null);
    }
  };

  const handleRemove = async (id: string) => {
    setBusyId(id);
    setError(null);
    try {
      await deletePriceAlert(id);
      setAlertIds((current) => current.filter((item) => item !== id));
      setAlerts((current) => current.filter((item) => item.id !== id));
    } catch (removeError) {
      setError(alertErrorMessage(removeError));
    } finally {
      setBusyId(null);
    }
  };

  return (
    <section className="mt-6 rounded-2xl border border-white/[0.07] bg-white/[0.02] p-4 sm:p-5">
      <div className="flex flex-wrap items-start justify-between gap-3">
        <div>
          <h2 className="text-sm font-semibold text-white">Price alerts</h2>
          <p className="mt-0.5 text-xs text-slate-500">
            Save target conditions for the current pair. Alerts are anonymous and tracked by this
            browser only.
          </p>
        </div>
        <button
          type="button"
          onClick={handleCheck}
          disabled={checking || alertIds.length === 0}
          className="rounded-xl border border-white/10 bg-white/[0.04] px-3 py-2 text-xs font-medium text-slate-300 transition hover:border-white/20 hover:bg-white/[0.08] hover:text-white disabled:cursor-not-allowed disabled:opacity-50"
        >
          {checking ? "Checking…" : "Check alerts"}
        </button>
      </div>

      <form onSubmit={handleCreate} className="mt-4 grid gap-3 sm:grid-cols-2 lg:grid-cols-4">
        <label className="block text-[11px] text-slate-500">
          Minimum amount received
          <input
            type="text"
            inputMode="decimal"
            value={minAmountOut}
            onChange={(event) => setMinAmountOut(event.target.value)}
            placeholder={placeholderAmountOut ?? "e.g. 1900"}
            className="mt-1 w-full rounded-xl border border-white/[0.08] bg-white/[0.03] px-3 py-2 font-mono text-xs text-slate-200 placeholder:text-slate-600 focus:border-[var(--brand-accent-border)] focus:outline-none"
          />
        </label>
        <label className="block text-[11px] text-slate-500">
          Minimum rate
          <input
            type="text"
            inputMode="decimal"
            value={minRate}
            onChange={(event) => setMinRate(event.target.value)}
            placeholder="output per input"
            className="mt-1 w-full rounded-xl border border-white/[0.08] bg-white/[0.03] px-3 py-2 font-mono text-xs text-slate-200 placeholder:text-slate-600 focus:border-[var(--brand-accent-border)] focus:outline-none"
          />
        </label>
        <label className="block text-[11px] text-slate-500">
          Maximum fee (USD)
          <input
            type="text"
            inputMode="decimal"
            value={maxFeeUsd}
            onChange={(event) => setMaxFeeUsd(event.target.value)}
            placeholder={placeholderFee ?? "e.g. 5"}
            className="mt-1 w-full rounded-xl border border-white/[0.08] bg-white/[0.03] px-3 py-2 font-mono text-xs text-slate-200 placeholder:text-slate-600 focus:border-[var(--brand-accent-border)] focus:outline-none"
          />
        </label>
        <label className="block text-[11px] text-slate-500">
          Maximum ETA (seconds)
          <input
            type="text"
            inputMode="numeric"
            value={maxEta}
            onChange={(event) => setMaxEta(event.target.value)}
            placeholder="e.g. 600"
            className="mt-1 w-full rounded-xl border border-white/[0.08] bg-white/[0.03] px-3 py-2 font-mono text-xs text-slate-200 placeholder:text-slate-600 focus:border-[var(--brand-accent-border)] focus:outline-none"
          />
        </label>
        <div className="sm:col-span-2 lg:col-span-4">
          <button
            type="submit"
            disabled={creating || !quoteRequest}
            className="brand-gradient brand-shadow rounded-xl px-4 py-2 text-xs font-semibold text-[var(--brand-accent-contrast)] transition hover:brightness-110 disabled:cursor-not-allowed disabled:opacity-50"
          >
            {creating ? "Saving alert…" : "Create price alert"}
          </button>
          {quoteRequest ? (
            <span className="ml-3 text-[11px] text-slate-500">
              {quoteRequest.amount} {quoteRequest.from_token.toUpperCase()} →{" "}
              {quoteRequest.to_token.toUpperCase()}
              {quoteRequest.strategy ? ` · ${quoteRequest.strategy}` : ""}
            </span>
          ) : (
            <span className="ml-3 text-[11px] text-slate-500">
              Enter a valid route to create an alert.
            </span>
          )}
        </div>
      </form>

      {error ? (
        <p
          role="alert"
          className="mt-3 rounded-xl border border-rose-400/20 bg-rose-500/10 px-3 py-2 text-xs text-rose-200"
        >
          {error}
        </p>
      ) : null}
      {notice ? (
        <p className="mt-3 rounded-xl border border-emerald-400/20 bg-emerald-400/10 px-3 py-2 text-xs text-emerald-200">
          {notice}
        </p>
      ) : null}

      <div className="mt-4 space-y-2.5">
        {alerts.length > 0 ? (
          alerts.map((alert) => (
            <AlertCard
              key={alert.id}
              alert={alert}
              onRearm={handleRearm}
              onRemove={handleRemove}
              busy={busyId === alert.id}
            />
          ))
        ) : (
          <p className="rounded-2xl border border-dashed border-white/10 bg-white/[0.02] px-4 py-5 text-center text-xs text-slate-500">
            No price alerts yet. Save one above and check it now or let the platform check it
            in the background.
          </p>
        )}
      </div>
    </section>
  );
}
