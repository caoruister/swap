"use client";

import Link from "next/link";
import { useCallback, useEffect, useRef, useState, type FormEvent } from "react";
import { useLocale, useT } from "@/components/LocaleProvider";
import { ApiError, compareBenchmarkQuote, submitBenchmarkSample } from "@/lib/api";
import { BENCHMARK_ROUTES, getBenchmarkRoute } from "@/lib/benchmarkRoutes";
import { formatAmount, providerLabel } from "@/lib/format";
import { localizedHref, t, type Locale } from "@/lib/i18n";
import { swapPairHref } from "@/lib/swapPairs";
import type { BenchmarkSample, CreateBenchmarkSampleRequest } from "@/types/api";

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

function errorMessage(error: unknown, locale: Locale): string {
  if (error instanceof ApiError) return error.message;
  if (error instanceof Error) return error.message;
  return t(locale, "dt.error.request");
}

const FIELD_CLASS =
  "mt-1 w-full rounded-xl border border-white/[0.08] bg-white/[0.03] px-3 py-2 text-xs text-slate-200 placeholder:text-slate-600 focus:border-[var(--brand-accent-border)] focus:outline-none";

const WALLET_SUGGESTIONS = ["okx", "metamask", "trust", "phantom", "coinbase"];

export default function WalletQuoteComparator({
  onSampleSubmitted,
}: {
  onSampleSubmitted?: () => void;
}) {
  const tr = useT();
  const locale = useLocale();
  const [routeId, setRouteId] = useState(BENCHMARK_ROUTES[0].id);
  const [amount, setAmount] = useState(BENCHMARK_ROUTES[0].defaultAmount);
  const [wallet, setWallet] = useState("okx");
  const [walletAmountOut, setWalletAmountOut] = useState("");
  const [result, setResult] = useState<BenchmarkSample | null>(null);
  const [warnings, setWarnings] = useState<string[]>([]);
  const [comparing, setComparing] = useState(false);
  const [submitting, setSubmitting] = useState(false);
  const [error, setError] = useState<string | null>(null);
  const [submitError, setSubmitError] = useState<string | null>(null);
  const [submitNotice, setSubmitNotice] = useState<string | null>(null);
  const [copiedLink, setCopiedLink] = useState(false);
  const autoRan = useRef(false);

  const route = getBenchmarkRoute(routeId) ?? BENCHMARK_ROUTES[0];
  const canCompare = Boolean(
    wallet.trim() !== "" && amount.trim() !== "" && walletAmountOut.trim() !== "",
  );

  const runCompare = useCallback(async (request: CreateBenchmarkSampleRequest) => {
    setComparing(true);
    setError(null);
    setSubmitError(null);
    setSubmitNotice(null);
    setCopiedLink(false);
    try {
      const response = await compareBenchmarkQuote(request);
      setResult(response.result);
      setWarnings(response.warnings ?? []);
    } catch (compareError) {
      setResult(null);
      setWarnings([]);
      setError(errorMessage(compareError, locale));
    } finally {
      setComparing(false);
    }
  }, [locale]);

  useEffect(() => {
    let cancelled = false;
    const timer = window.setTimeout(() => {
      if (cancelled || autoRan.current) return;
      const params = new URLSearchParams(window.location.search);
      const routeFromUrl = getBenchmarkRoute(params.get("route") ?? "");
      if (!routeFromUrl) return;
      autoRan.current = true;
      const amountFromUrl = params.get("amount")?.trim() || routeFromUrl.defaultAmount;
      const walletFromUrl = params.get("wallet")?.trim() || "okx";
      const walletOutFromUrl = params.get("wallet_amount_out")?.trim() ?? "";
      setRouteId(routeFromUrl.id);
      setAmount(amountFromUrl);
      setWallet(walletFromUrl);
      if (!walletOutFromUrl) return;
      setWalletAmountOut(walletOutFromUrl);
      void runCompare({
        wallet: walletFromUrl,
        from_chain_id: routeFromUrl.fromChain,
        to_chain_id: routeFromUrl.toChain,
        from_token: routeFromUrl.fromToken,
        to_token: routeFromUrl.toToken,
        amount: amountFromUrl,
        wallet_amount_out: walletOutFromUrl,
      });
    }, 0);
    return () => {
      cancelled = true;
      window.clearTimeout(timer);
    };
  }, [runCompare]);

  const handleRouteChange = (nextId: string) => {
    const nextRoute = getBenchmarkRoute(nextId) ?? BENCHMARK_ROUTES[0];
    setRouteId(nextRoute.id);
    setAmount(nextRoute.defaultAmount);
    setResult(null);
    setWarnings([]);
    setError(null);
    setSubmitError(null);
    setSubmitNotice(null);
    setCopiedLink(false);
  };

  const handleSubmit = (event: FormEvent<HTMLFormElement>) => {
    event.preventDefault();
    if (!canCompare) {
      setError(tr("bw.missingInput"));
      return;
    }
    void runCompare({
      wallet: wallet.trim(),
      from_chain_id: route.fromChain,
      to_chain_id: route.toChain,
      from_token: route.fromToken,
      to_token: route.toToken,
      amount: amount.trim(),
      wallet_amount_out: walletAmountOut.trim(),
    });
  };

  const handleSubmitSample = async () => {
    if (!result) return;
    setSubmitting(true);
    setSubmitError(null);
    try {
      const response = await submitBenchmarkSample({
        wallet: result.wallet,
        from_chain_id: result.from_chain_id,
        to_chain_id: result.to_chain_id,
        from_token: result.from_token,
        to_token: result.to_token,
        amount: result.amount,
        wallet_amount_out: result.wallet_amount_out,
      });
      setResult(response.sample);
      setWarnings(response.warnings ?? []);
      setSubmitNotice(tr("bw.sampleNotice", { id: response.sample.id }));
      onSampleSubmitted?.();
    } catch (submitRequestError) {
      setSubmitError(errorMessage(submitRequestError, locale));
    } finally {
      setSubmitting(false);
    }
  };

  const handleCopyLink = async () => {
    if (!result) return;
    const params = new URLSearchParams({
      route: route.id,
      amount: result.amount,
      wallet: result.wallet,
      wallet_amount_out: result.wallet_amount_out,
    });
    const url = `${window.location.origin}/benchmark?${params.toString()}`;
    try {
      await navigator.clipboard.writeText(url);
      setCopiedLink(true);
      window.setTimeout(() => setCopiedLink(false), 1500);
    } catch {
      // Clipboard access may be denied; the comparison link can still be copied from the address bar.
    }
  };

  const bestAmount = Number(result?.swapmesh_best_amount_out ?? "");
  const walletAmount = Number(result?.wallet_amount_out ?? "");
  const bestDiffAmount =
    result && Number.isFinite(bestAmount) && Number.isFinite(walletAmount)
      ? bestAmount - walletAmount
      : null;

  return (
    <section
      aria-label={tr("bw.aria")}
      className="mt-6 rounded-2xl border border-white/[0.07] bg-white/[0.025] p-5 sm:p-6"
    >
      <div className="flex flex-wrap items-start justify-between gap-3">
        <div className="max-w-3xl">
          <h2 className="text-base font-semibold text-white">{tr("bw.title")}</h2>
          <p className="mt-1 text-xs leading-relaxed text-slate-500">
            {tr("bw.note")}
          </p>
        </div>
        <span className="rounded-full border border-[var(--brand-accent-border)] bg-[var(--brand-accent-soft)] px-2.5 py-1 text-[11px] font-medium text-[var(--brand-accent)]">
          {tr("bw.badge")}
        </span>
      </div>

      <form onSubmit={handleSubmit} className="mt-4 grid grid-cols-1 gap-3 sm:grid-cols-2 lg:grid-cols-4">
        <label htmlFor="benchmark-route" className="block text-[11px] text-slate-500">
          {tr("bw.route")}
          <select
            id="benchmark-route"
            value={routeId}
            onChange={(event) => handleRouteChange(event.target.value)}
            className={FIELD_CLASS}
          >
            {BENCHMARK_ROUTES.map((item) => (
              <option key={item.id} value={item.id} className="bg-[#0b1220]">
                {item.label}
              </option>
            ))}
          </select>
        </label>
        <label htmlFor="benchmark-amount" className="block text-[11px] text-slate-500">
          {tr("bw.amount")}
          <input
            id="benchmark-amount"
            type="text"
            inputMode="decimal"
            value={amount}
            onChange={(event) => setAmount(event.target.value)}
            placeholder={route.defaultAmount}
            autoComplete="off"
            className={FIELD_CLASS}
          />
        </label>
        <label htmlFor="benchmark-wallet" className="block text-[11px] text-slate-500">
          {tr("bw.walletLabel")}
          <input
            id="benchmark-wallet"
            type="text"
            list="benchmark-wallet-suggestions"
            value={wallet}
            onChange={(event) => setWallet(event.target.value)}
            placeholder="okx, metamask, trust, phantom"
            autoComplete="off"
            spellCheck={false}
            className={FIELD_CLASS}
          />
          <datalist id="benchmark-wallet-suggestions">
            {WALLET_SUGGESTIONS.map((item) => (
              <option key={item} value={item} />
            ))}
          </datalist>
        </label>
        <label htmlFor="benchmark-wallet-output" className="block text-[11px] text-slate-500">
          {tr("bw.walletOutput")}
          <input
            id="benchmark-wallet-output"
            type="text"
            inputMode="decimal"
            value={walletAmountOut}
            onChange={(event) => setWalletAmountOut(event.target.value)}
            placeholder={tr("bw.walletOutputPlaceholder", {
              amount: "9842.5",
              symbol: route.toToken,
            })}
            autoComplete="off"
            className={FIELD_CLASS}
          />
        </label>
        <div className="flex flex-wrap items-center gap-2 sm:col-span-2 lg:col-span-4">
          <button
            type="submit"
            disabled={!canCompare || comparing}
            className="brand-gradient brand-shadow rounded-xl px-4 py-2.5 text-xs font-semibold text-[var(--brand-accent-contrast)] transition hover:brightness-110 disabled:cursor-not-allowed disabled:opacity-55 disabled:shadow-none"
          >
            {comparing ? tr("bw.comparing") : tr("bw.submit")}
          </button>
          <Link
            href={localizedHref(locale, swapPairHref(route.swapSlug))}
            className="rounded-xl border border-white/10 bg-white/[0.04] px-3 py-2 text-xs font-medium text-slate-300 transition hover:border-white/20 hover:bg-white/[0.08] hover:text-white"
          >
            {tr("bw.openLivePage")}
          </Link>
        </div>
      </form>

      {error ? (
        <p
          role="alert"
          className="mt-4 rounded-xl border border-rose-400/20 bg-rose-500/10 px-3 py-2 text-xs text-rose-200"
        >
          {error}
        </p>
      ) : null}

      {result ? (
        <section
          aria-label={tr("bw.result.aria")}
          className="mt-5 rounded-2xl border border-white/[0.07] bg-white/[0.02] p-4 sm:p-5"
        >
          <div className="flex flex-wrap items-start justify-between gap-3">
            <div>
              <h3 className="text-sm font-semibold text-white">{tr("bw.result.title")}</h3>
              <p className="mt-1 text-[11px] text-slate-500">
                {result.amount} {result.from_token} → {result.to_token} ·{" "}
                {tr("bm.chainTo", {
                  from: result.from_chain_name || result.from_chain_id,
                  to: result.to_chain_name || result.to_chain_id,
                })}
              </p>
            </div>
            <span
              className={`rounded-full border border-white/10 bg-white/[0.04] px-3 py-1 text-xs font-semibold ${diffClass(result.best_diff_percent)}`}
            >
              {formatPercentDiff(result.best_diff_percent)}
            </span>
          </div>

          <div className="mt-4 grid grid-cols-1 gap-3 sm:grid-cols-3">
            <div className="rounded-xl border border-white/[0.05] bg-white/[0.02] p-3">
              <p className="text-[10px] uppercase tracking-wide text-slate-600">
                {tr("bw.result.yourWallet", { wallet: result.wallet })}
              </p>
              <p className="mt-1 text-sm font-semibold text-white">
                {formatAmount(result.wallet_amount_out, 8)} {result.to_token}
              </p>
            </div>
            <div className="rounded-xl border border-white/[0.05] bg-white/[0.02] p-3">
              <p className="text-[10px] uppercase tracking-wide text-slate-600">
                {tr("bw.result.best")}
              </p>
              <p className="mt-1 text-sm font-semibold text-white">
                {formatAmount(result.swapmesh_best_amount_out, 8)} {result.to_token}
              </p>
              <p className="mt-0.5 text-[11px] text-slate-500">
                {tr("bw.result.via", {
                  provider: result.swapmesh_best_provider
                    ? providerLabel(result.swapmesh_best_provider)
                    : "—",
                })}
              </p>
            </div>
            <div className="rounded-xl border border-white/[0.05] bg-white/[0.02] p-3">
              <p className="text-[10px] uppercase tracking-wide text-slate-600">{tr("bw.result.difference")}</p>
              <p className={`mt-1 text-sm font-semibold ${diffClass(result.best_diff_percent)}`}>
                {bestDiffAmount !== null
                  ? `${bestDiffAmount > 0 ? "+" : ""}${formatAmount(bestDiffAmount, 8)} ${result.to_token}`
                  : "—"}
              </p>
              <p className="mt-0.5 text-[11px] text-slate-500">
                {formatPercentDiff(result.best_diff_percent)}{" "}
                {result.swapmesh_better ? tr("bw.result.better") : tr("bw.result.against")}
              </p>
            </div>
          </div>

          <div className="mt-3 grid grid-cols-1 gap-2 sm:grid-cols-2">
            <div className="rounded-xl border border-white/[0.05] bg-white/[0.02] p-3 text-[11px]">
              <div className="flex items-center justify-between gap-2">
                <span className="font-medium text-slate-300">{tr("bw.result.walletRoute")}</span>
                <span className={diffClass(result.wallet_route_diff_percent)}>
                  {formatPercentDiff(result.wallet_route_diff_percent)}
                </span>
              </div>
              <p className="mt-1 text-slate-500">
                {result.swapmesh_wallet_amount_out
                  ? `${formatAmount(result.swapmesh_wallet_amount_out, 8)} ${result.to_token} · ${tr(
                      "bw.result.via",
                      {
                        provider: result.swapmesh_wallet_provider
                          ? providerLabel(result.swapmesh_wallet_provider)
                          : "—",
                      },
                    )}`
                  : tr("bw.result.walletRouteNone")}
              </p>
            </div>
            <div className="rounded-xl border border-white/[0.05] bg-white/[0.02] p-3 text-[11px]">
              <div className="flex items-center justify-between gap-2">
                <span className="font-medium text-slate-300">{tr("bw.result.directRoute")}</span>
                <span className={diffClass(result.direct_route_diff_percent)}>
                  {formatPercentDiff(result.direct_route_diff_percent)}
                </span>
              </div>
              <p className="mt-1 text-slate-500">
                {result.swapmesh_direct_amount_out
                  ? `${formatAmount(result.swapmesh_direct_amount_out, 8)} ${result.to_token} · ${tr(
                      "bw.result.via",
                      {
                        provider: result.swapmesh_direct_provider
                          ? providerLabel(result.swapmesh_direct_provider)
                          : "—",
                      },
                    )}`
                  : tr("bw.result.directRouteNone")}
              </p>
            </div>
          </div>

          {warnings.length > 0 ? (
            <ul className="mt-3 list-disc space-y-1 rounded-xl border border-amber-400/10 bg-amber-400/[0.05] px-4 py-2.5 text-[11px] text-amber-200/80">
              {warnings.map((warning) => (
                <li key={warning}>{warning}</li>
              ))}
            </ul>
          ) : null}

          <div className="mt-4 flex flex-wrap gap-2">
            <button
              type="button"
              onClick={() => void handleSubmitSample()}
              disabled={submitting || Boolean(submitNotice)}
              className="rounded-xl border border-white/15 bg-white/[0.06] px-3 py-2 text-xs font-medium text-slate-100 transition hover:bg-white/[0.1] disabled:cursor-not-allowed disabled:opacity-55"
            >
              {submitting
                ? tr("bw.addingSample")
                : submitNotice
                  ? tr("bw.sampleAdded")
                  : tr("bw.addSample")}
            </button>
            <button
              type="button"
              onClick={() => void handleCopyLink()}
              className="rounded-xl border border-white/10 bg-white/[0.04] px-3 py-2 text-xs font-medium text-slate-300 transition hover:border-white/20 hover:bg-white/[0.08] hover:text-white"
            >
              {copiedLink ? tr("bw.copiedLink") : tr("bw.copyLink")}
            </button>
            <Link
              href={localizedHref(locale, "/developers")}
              className="rounded-xl border border-white/10 bg-white/[0.04] px-3 py-2 text-xs font-medium text-slate-300 transition hover:border-white/20 hover:bg-white/[0.08] hover:text-white"
            >
              {tr("bw.apiDocs")}
            </Link>
          </div>

          {submitNotice ? (
            <p
              role="status"
              className="mt-3 rounded-xl border border-emerald-400/20 bg-emerald-500/10 px-3 py-2 text-xs text-emerald-200"
            >
              {submitNotice}
            </p>
          ) : null}
          {submitError ? (
            <p
              role="alert"
              className="mt-3 rounded-xl border border-rose-400/20 bg-rose-500/10 px-3 py-2 text-xs text-rose-200"
            >
              {submitError}
            </p>
          ) : null}
          <p className="mt-3 text-[11px] leading-relaxed text-slate-600">
            {tr("bw.disclaimer")}
          </p>
        </section>
      ) : null}
    </section>
  );
}
