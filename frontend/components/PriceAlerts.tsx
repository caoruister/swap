"use client";

import { useEffect, useMemo, useState, type FormEvent } from "react";
import { useLocale, useT } from "@/components/LocaleProvider";
import {
  checkPriceAlerts,
  createPriceAlert,
  deletePriceAlert,
  getPriceAlerts,
  rearmPriceAlert,
} from "@/lib/api";
import { formatAmount, formatEta, formatUsd } from "@/lib/format";
import { t, type Locale } from "@/lib/i18n";
import type {
  AlertConditions,
  CreatePriceAlertRequest,
  DirectSwapQuote,
  DirectSwapQuoteRequest,
  PriceAlert,
  Quote,
  QuoteRequest,
} from "@/types/api";

const STORAGE_KEY = "swap:alerts:v1";
const POLL_INTERVAL_MS = 30_000;

interface PriceAlertsProps {
  quoteRequest: QuoteRequest | null;
  selectedQuote: Quote | null;
  source?: "wallet" | "direct";
  directQuoteRequest?: DirectSwapQuoteRequest | null;
  directQuote?: DirectSwapQuote | null;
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

function alertErrorMessage(error: unknown, locale: Locale): string {
  if (error instanceof Error) return error.message;
  return t(locale, "dt.error.request");
}

function conditionsSummary(conditions: AlertConditions, locale: Locale): string {
  const parts: string[] = [];
  if (conditions.min_amount_out) {
    parts.push(t(locale, "pa.cond.amountOut", { value: conditions.min_amount_out }));
  }
  if (conditions.min_rate) {
    parts.push(t(locale, "pa.cond.rate", { value: conditions.min_rate }));
  }
  if (conditions.max_fee_usd) {
    parts.push(t(locale, "pa.cond.fee", { value: conditions.max_fee_usd }));
  }
  if (conditions.max_eta_seconds) {
    parts.push(t(locale, "pa.cond.eta", { value: conditions.max_eta_seconds }));
  }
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
  const tr = useT();
  const locale = useLocale();
  const triggered = alert.status === "triggered";
  const notification = alert.notifications?.[alert.notifications.length - 1];
  const quoteSource =
    notification?.quote?.source ?? alert.last_quote?.source ?? alert.source ?? "wallet";
  const isDirect = quoteSource === "direct";
  const lastQuoteSource = alert.last_quote?.source ?? alert.source ?? "wallet";
  return (
    <article className="rounded-2xl border border-white/[0.07] bg-white/[0.025] p-3.5">
      <div className="flex flex-wrap items-center justify-between gap-2">
        <div className="min-w-0">
          <p className="text-sm font-semibold text-white">
            {alert.from_token.symbol} → {alert.to_token.symbol} · {alert.amount}{" "}
            {alert.from_token.symbol}
          </p>
          <p className="mt-0.5 text-[11px] text-slate-500">
            {isDirect ? tr("pa.source.direct") : tr("pa.source.wallet")} ·{" "}
            {conditionsSummary(alert.conditions, locale)}
            {alert.strategy && alert.strategy !== "best_output"
              ? tr("pa.strategy", { strategy: alert.strategy })
              : ""}
          </p>
        </div>
        <span
          className={`shrink-0 rounded-full border px-2 py-0.5 text-[10px] font-semibold uppercase tracking-wide ${statusClass(alert.status)}`}
        >
          {triggered ? tr("pa.status.triggered") : tr("pa.status.active")}
        </span>
      </div>

      {notification ? (
        <p className="mt-2 rounded-lg border border-emerald-400/15 bg-emerald-400/[0.06] px-2.5 py-1.5 text-[11px] leading-relaxed text-emerald-200/90">
          {notification.message}
        </p>
      ) : null}

      {alert.last_quote ? (
        <p className="mt-2 text-[11px] text-slate-400">
          {tr("pa.lastCheck.prefix", {
            source:
              lastQuoteSource === "direct"
                ? tr("pa.source.direct")
                : tr("pa.source.wallet"),
          })}
          {tr("pa.lastCheck.offer", {
            provider: alert.last_quote.provider,
            amount: formatAmount(alert.last_quote.amount_out, 6),
            symbol: alert.to_token.symbol,
          })}
          {alert.last_quote.rate ? tr("pa.at", { rate: alert.last_quote.rate }) : ""}
          {alert.last_quote.fee_usd
            ? tr("pa.fee", { fee: formatUsd(alert.last_quote.fee_usd) })
            : ""}
          {alert.last_quote.fixed !== undefined
            ? alert.last_quote.fixed
              ? tr("pa.fixedRate")
              : tr("pa.variableRate")
            : ""}
          {alert.last_quote.kyc_rating
            ? tr("pa.kyc", { rating: alert.last_quote.kyc_rating })
            : ""}
          {alert.last_quote.eta_seconds
            ? tr("pa.eta", { eta: formatEta(alert.last_quote.eta_seconds, locale) })
            : ""}
        </p>
      ) : null}

      {!triggered && alert.last_error ? (
        <p className="mt-1 text-[11px] text-amber-200/80">{alert.last_error}</p>
      ) : null}

      <div className="mt-3 flex items-center justify-between gap-2 text-[11px]">
        <span className="text-slate-600">
          {alert.last_checked_at
            ? tr("pa.checkedAt", {
                time: new Date(alert.last_checked_at).toLocaleString(locale),
              })
            : tr("pa.notChecked")}
        </span>
        <div className="flex items-center gap-2">
          {triggered ? (
            <button
              type="button"
              onClick={() => onRearm(alert.id)}
              disabled={busy}
              className="rounded-lg border border-white/15 px-2.5 py-1 font-medium text-slate-200 transition hover:bg-white/[0.06] disabled:opacity-50"
            >
              {tr("pa.rearm")}
            </button>
          ) : null}
          <button
            type="button"
            onClick={() => onRemove(alert.id)}
            disabled={busy}
            className="rounded-lg border border-rose-400/20 px-2.5 py-1 font-medium text-rose-200/90 transition hover:bg-rose-400/10 disabled:opacity-50"
          >
            {tr("pa.remove")}
          </button>
        </div>
      </div>
    </article>
  );
}

export default function PriceAlerts({
  quoteRequest,
  selectedQuote,
  source = "wallet",
  directQuoteRequest = null,
  directQuote = null,
}: PriceAlertsProps) {
  const tr = useT();
  const locale = useLocale();
  const alertSource = source === "direct" && directQuoteRequest ? "direct" : "wallet";
  const isDirect = alertSource === "direct";
  const activeRequest = isDirect ? directQuoteRequest : quoteRequest;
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

  const placeholderAmountOut = useMemo(() => {
    if (isDirect) {
      return directQuote ? formatAmount(directQuote.amount_out, 6) : undefined;
    }
    return selectedQuote ? formatAmount(selectedQuote.amount_out, 6) : undefined;
  }, [directQuote, isDirect, selectedQuote]);
  const placeholderFee =
    !isDirect && selectedQuote?.fees.total_usd
      ? formatUsd(selectedQuote.fees.total_usd)
      : undefined;

  const handleCreate = async (event: FormEvent<HTMLFormElement>) => {
    event.preventDefault();
    setError(null);
    setNotice(null);
    if (!activeRequest) {
      setError(tr("pa.err.noRequest"));
      return;
    }
    const conditions: AlertConditions = {};
    if (minAmountOut.trim()) conditions.min_amount_out = minAmountOut.trim();
    if (minRate.trim()) conditions.min_rate = minRate.trim();
    if (!isDirect && maxFeeUsd.trim()) conditions.max_fee_usd = maxFeeUsd.trim();
    if (maxEta.trim()) {
      const eta = Number(maxEta);
      if (!Number.isInteger(eta) || eta <= 0) {
        setError(tr("pa.err.maxEta"));
        return;
      }
      conditions.max_eta_seconds = eta;
    }
    if (Object.keys(conditions).length === 0) {
      setError(
        isDirect ? tr("pa.err.atLeastOne.direct") : tr("pa.err.atLeastOne.wallet"),
      );
      return;
    }
    setCreating(true);
    try {
      const strategy = isDirect ? undefined : quoteRequest?.strategy;
      const createRequest: CreatePriceAlertRequest = {
        from_chain_id: activeRequest.from_chain_id,
        to_chain_id: activeRequest.to_chain_id ?? activeRequest.from_chain_id,
        from_token: activeRequest.from_token,
        to_token: activeRequest.to_token,
        amount: activeRequest.amount,
        source: alertSource,
        conditions,
      };
      if (strategy) createRequest.strategy = strategy;
      const alert = await createPriceAlert(createRequest);
      setAlerts((current) => [alert, ...current.filter((item) => item.id !== alert.id)]);
      setAlertIds((current) =>
        current.includes(alert.id) ? current : [alert.id, ...current],
      );
      setMinAmountOut("");
      setMinRate("");
      setMaxFeeUsd("");
      setMaxEta("");
      setNotice(tr("pa.notice.saved"));
    } catch (createError) {
      setError(alertErrorMessage(createError, locale));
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
        tr("pa.checkedNotice", {
          count: result.checked,
          unit: tr(result.checked === 1 ? "pa.checkedAlert.one" : "pa.checkedAlert.other"),
        }),
      );
    } catch (checkError) {
      setError(alertErrorMessage(checkError, locale));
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
      setError(alertErrorMessage(rearmError, locale));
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
      setError(alertErrorMessage(removeError, locale));
    } finally {
      setBusyId(null);
    }
  };

  return (
    <section className="mt-6 rounded-2xl border border-white/[0.07] bg-white/[0.02] p-4 sm:p-5">
      <div className="flex flex-wrap items-start justify-between gap-3">
        <div>
          <div className="flex flex-wrap items-center gap-2">
            <h2 className="text-sm font-semibold text-white">{tr("pa.title")}</h2>
            <span className="rounded-full border border-white/10 bg-white/[0.04] px-2 py-0.5 text-[10px] font-semibold uppercase tracking-wide text-slate-400">
              {isDirect ? tr("pa.source.direct") : tr("pa.source.wallet")}
            </span>
          </div>
          <p className="mt-0.5 text-xs text-slate-500">
            {isDirect ? tr("pa.note.direct") : tr("pa.note.wallet")}
            {tr("pa.note.tail")}
          </p>
        </div>
        <button
          type="button"
          onClick={handleCheck}
          disabled={checking || alertIds.length === 0}
          className="rounded-xl border border-white/10 bg-white/[0.04] px-3 py-2 text-xs font-medium text-slate-300 transition hover:border-white/20 hover:bg-white/[0.08] hover:text-white disabled:cursor-not-allowed disabled:opacity-50"
        >
          {checking ? tr("pa.checking") : tr("pa.check")}
        </button>
      </div>

      <form onSubmit={handleCreate} className="mt-4 grid grid-cols-1 gap-3 sm:grid-cols-2 lg:grid-cols-4">
        <label className="block text-[11px] text-slate-500">
          {tr("pa.f.minAmount")}
          <input
            type="text"
            inputMode="decimal"
            value={minAmountOut}
            onChange={(event) => setMinAmountOut(event.target.value)}
            placeholder={placeholderAmountOut ?? tr("pa.f.placeholderAmount")}
            className="mt-1 w-full rounded-xl border border-white/[0.08] bg-white/[0.03] px-3 py-2 font-mono text-xs text-slate-200 placeholder:text-slate-600 focus:border-[var(--brand-accent-border)] focus:outline-none"
          />
        </label>
        <label className="block text-[11px] text-slate-500">
          {tr("pa.f.minRate")}
          <input
            type="text"
            inputMode="decimal"
            value={minRate}
            onChange={(event) => setMinRate(event.target.value)}
            placeholder={tr("pa.f.placeholderRate")}
            className="mt-1 w-full rounded-xl border border-white/[0.08] bg-white/[0.03] px-3 py-2 font-mono text-xs text-slate-200 placeholder:text-slate-600 focus:border-[var(--brand-accent-border)] focus:outline-none"
          />
        </label>
        {isDirect ? (
          <div className="flex items-end text-[11px] leading-relaxed text-slate-500">
            {tr("pa.directNote")}
          </div>
        ) : (
          <label className="block text-[11px] text-slate-500">
            {tr("pa.f.maxFee")}
            <input
              type="text"
              inputMode="decimal"
              value={maxFeeUsd}
              onChange={(event) => setMaxFeeUsd(event.target.value)}
              placeholder={placeholderFee ?? tr("pa.f.placeholderFee")}
              className="mt-1 w-full rounded-xl border border-white/[0.08] bg-white/[0.03] px-3 py-2 font-mono text-xs text-slate-200 placeholder:text-slate-600 focus:border-[var(--brand-accent-border)] focus:outline-none"
            />
          </label>
        )}
        <label className="block text-[11px] text-slate-500">
          {tr("pa.f.maxEta")}
          <input
            type="text"
            inputMode="numeric"
            value={maxEta}
            onChange={(event) => setMaxEta(event.target.value)}
            placeholder={tr("pa.f.placeholderEta")}
            className="mt-1 w-full rounded-xl border border-white/[0.08] bg-white/[0.03] px-3 py-2 font-mono text-xs text-slate-200 placeholder:text-slate-600 focus:border-[var(--brand-accent-border)] focus:outline-none"
          />
        </label>
        <div className="sm:col-span-2 lg:col-span-4">
          <button
            type="submit"
            disabled={creating || !activeRequest}
            className="brand-gradient brand-shadow rounded-xl px-4 py-2 text-xs font-semibold text-[var(--brand-accent-contrast)] transition hover:brightness-110 disabled:cursor-not-allowed disabled:opacity-50"
          >
            {creating ? tr("pa.creating") : tr("pa.create")}
          </button>
          {activeRequest ? (
            <span className="ml-3 text-[11px] text-slate-500">
              {activeRequest.amount} {activeRequest.from_token.toUpperCase()} →{" "}
              {activeRequest.to_token.toUpperCase()}
              {isDirect
                ? tr("pa.directTag")
                : quoteRequest?.strategy
                  ? tr("pa.strategy", { strategy: quoteRequest.strategy })
                  : ""}
            </span>
          ) : (
            <span className="ml-3 text-[11px] text-slate-500">
              {tr("pa.enterRoute")}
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
            {tr("pa.empty")}
          </p>
        )}
      </div>
    </section>
  );
}
