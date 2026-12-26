"use client";

import Link from "next/link";
import { useEffect, useMemo, useRef, useState } from "react";
import {
  ApiError,
  createDirectOrder,
  getDirectOrder,
  getDirectQuotes,
  recordClientEvent,
} from "@/lib/api";
import {
  DIRECT_ORDER_TERMINAL_STATUSES,
  clearDirectOrderHistory,
  directOrderHistoryEntry,
  directOrderStatusClass,
  directOrderStatusLabel,
  directOrderTrackingPath,
  directOrderTrackingUrl,
  loadDirectOrderHistory,
  saveDirectOrderHistoryEntry,
  type DirectOrderHistoryEntry,
} from "@/lib/directOrder";
import { useChains } from "@/hooks/useChains";
import { useTokens } from "@/hooks/useTokens";
import { formatAmount, formatEta, formatUsd, providerLabel } from "@/lib/format";
import { t, type Locale } from "@/lib/i18n";
import { useLocale, useT } from "@/components/LocaleProvider";
import DepositAddressQr from "@/components/DepositAddressQr";
import SwapPanel from "@/components/SwapPanel";
import type {
  Chain,
  DirectSwapOrderResponse,
  DirectSwapQuote,
  DirectSwapQuotesResponse,
  DirectSwapQuoteRequest,
  Token,
} from "@/types/api";

const ORDER_STORAGE_KEY = "swap:direct:order:v1";
const POLL_INTERVAL_MS = 15_000;

const PREFERRED_TO = ["USDT", "USDC", "USDC.e", "DAI", "ETH", "BTC"];

function matchChainId(chains: Chain[], value?: string): string {
  const needle = (value ?? "").trim().toLowerCase();
  if (!needle) return "";
  const match = chains.find((chain) =>
    [chain.id, chain.short_name, chain.evm_chain_id, chain.name]
      .filter(Boolean)
      .some((item) => String(item).toLowerCase() === needle),
  );
  return match?.id ?? "";
}

function matchTokenSymbol(tokens: Token[], value?: string): string {
  const needle = (value ?? "").trim().toLowerCase();
  if (!needle) return "";
  const match = tokens.find(
    (token) => token.symbol.toLowerCase() === needle || token.address.toLowerCase() === needle,
  );
  return match?.symbol ?? "";
}

function pickToken(tokens: Token[], preferred: string[], exclude?: string): string {
  for (const symbol of preferred) {
    const match = tokens.find(
      (token) => token.symbol.toUpperCase() === symbol && token.symbol !== exclude,
    );
    if (match) return match.symbol;
  }
  const fallback = tokens.find((token) => token.symbol !== exclude) ?? tokens[0];
  return fallback?.symbol ?? "";
}

function errorMessage(error: unknown, locale: Locale): string {
  if (error instanceof ApiError) return error.message;
  if (error instanceof Error) return error.message;
  return t(locale, "dt.error.request");
}

function recipientPlaceholder(chain: Chain | undefined, locale: Locale): string {
  switch (chain?.family) {
    case "bitcoin":
      return t(locale, "dt.ph.bitcoin");
    case "litecoin":
      return t(locale, "dt.ph.litecoin");
    case "tron":
      return t(locale, "dt.ph.tron");
    case "solana":
      return t(locale, "dt.ph.solana");
    case "ton":
      return t(locale, "dt.ph.ton");
    default:
      return t(locale, "dt.ph.evm");
  }
}

export default function DirectSwapWidget() {
  const tr = useT();
  const locale = useLocale();
  const { chains, loading: chainsLoading, error: chainsError } = useChains();
  const [selectedFromChainId, setSelectedFromChainId] = useState("");
  const [selectedToChainId, setSelectedToChainId] = useState("");
  const [selectedFromSymbol, setSelectedFromSymbol] = useState("");
  const [selectedToSymbol, setSelectedToSymbol] = useState("");
  const [amount, setAmount] = useState("0.1");
  const [recipient, setRecipient] = useState("");
  const [refundTo, setRefundTo] = useState("");
  const [quotesResponse, setQuotesResponse] = useState<DirectSwapQuotesResponse | null>(null);
  const [selectedProvider, setSelectedProvider] = useState("");
  const [orderResponse, setOrderResponse] = useState<DirectSwapOrderResponse | null>(null);
  const [orderHistory, setOrderHistory] = useState<DirectOrderHistoryEntry[]>([]);
  const [loadingQuotes, setLoadingQuotes] = useState(false);
  const [creatingOrder, setCreatingOrder] = useState(false);
  const [refreshingOrder, setRefreshingOrder] = useState(false);
  const [quotesError, setQuotesError] = useState<string | null>(null);
  const [orderError, setOrderError] = useState<string | null>(null);
  const [copiedField, setCopiedField] = useState<string | null>(null);
  const presetAppliedRef = useRef(false);
  const orderIdempotencyRef = useRef<{ fingerprint: string; key: string } | null>(null);

  useEffect(() => {
    recordClientEvent("direct_open");
  }, []);

  useEffect(() => {
    if (presetAppliedRef.current || chains.length === 0) return;
    presetAppliedRef.current = true;
    const timer = window.setTimeout(() => {
      let params: URLSearchParams;
      try {
        params = new URLSearchParams(window.location.search);
      } catch {
        return;
      }
      const fromChain = matchChainId(chains, params.get("from_chain") ?? undefined);
      const toChain = matchChainId(chains, params.get("to_chain") ?? undefined);
      if (fromChain) setSelectedFromChainId(fromChain);
      if (toChain) setSelectedToChainId(toChain);
      const fromToken = params.get("from_token")?.trim();
      if (fromToken) setSelectedFromSymbol(fromToken);
      const toToken = params.get("to_token")?.trim();
      if (toToken) setSelectedToSymbol(toToken);
      const amountParam = params.get("amount")?.trim();
      if (amountParam && Number.isFinite(Number(amountParam)) && Number(amountParam) > 0) {
        setAmount(amountParam);
      }
      const recipientParam = params.get("recipient")?.trim();
      if (recipientParam) setRecipient(recipientParam);
      const refundParam = params.get("refund_to")?.trim();
      if (refundParam) setRefundTo(refundParam);
    }, 0);
    return () => window.clearTimeout(timer);
  }, [chains]);

  const defaultFromChainId =
    matchChainId(chains, "bitcoin") ||
    matchChainId(chains, "ethereum") ||
    chains[0]?.id ||
    "";
  const defaultToChainId =
    matchChainId(chains, "tron") ||
    matchChainId(chains, "ethereum") ||
    chains[1]?.id ||
    chains[0]?.id ||
    "";
  const fromChainId = chains.some((chain) => chain.id === selectedFromChainId)
    ? selectedFromChainId
    : defaultFromChainId;
  const toChainId = chains.some((chain) => chain.id === selectedToChainId)
    ? selectedToChainId
    : defaultToChainId;
  const fromChain = chains.find((chain) => chain.id === fromChainId);
  const toChain = chains.find((chain) => chain.id === toChainId);

  const fromTokensState = useTokens(fromChainId);
  const toTokensState = useTokens(toChainId);
  const fromTokens = fromTokensState.tokens;
  const toTokens = toTokensState.tokens;

  const fromSymbol = useMemo(() => {
    const selected = matchTokenSymbol(fromTokens, selectedFromSymbol);
    if (selected) return selected;
    const native = matchTokenSymbol(fromTokens, fromChain?.native_symbol);
    if (native) return native;
    return pickToken(fromTokens, ["BTC", "ETH", "SOL", "USDT", "USDC"]);
  }, [fromTokens, selectedFromSymbol, fromChain?.native_symbol]);

  const toSymbol = useMemo(() => {
    const sameChain = fromChainId === toChainId;
    const selected = matchTokenSymbol(toTokens, selectedToSymbol);
    if (selected && !(sameChain && selected === fromSymbol)) {
      return selected;
    }
    return pickToken(toTokens, PREFERRED_TO, sameChain ? fromSymbol : undefined);
  }, [toTokens, selectedToSymbol, fromChainId, toChainId, fromSymbol]);

  const fromToken = fromTokens.find((token) => token.symbol === fromSymbol);
  const toToken = toTokens.find((token) => token.symbol === toSymbol);
  const amountNumber = Number(amount);
  const canQuote = Boolean(
    fromChainId &&
      toChainId &&
      fromToken &&
      toToken &&
      amount.trim() !== "" &&
      Number.isFinite(amountNumber) &&
      amountNumber > 0 &&
      recipient.trim() !== "" &&
      !(fromChainId === toChainId && fromToken.symbol === toToken.symbol),
  );

  const quoteRequest = useMemo<DirectSwapQuoteRequest | null>(() => {
    if (!canQuote || !fromChainId || !toChainId || !fromToken || !toToken) {
      return null;
    }
    const request: DirectSwapQuoteRequest = {
      from_chain_id: fromChainId,
      to_chain_id: toChainId,
      from_token: fromToken.symbol,
      to_token: toToken.symbol,
      amount: amount.trim(),
    };
    const recipientValue = recipient.trim();
    if (recipientValue) request.recipient = recipientValue;
    const refundValue = refundTo.trim();
    if (refundValue) request.refund_to = refundValue;
    return request;
  }, [canQuote, fromChainId, toChainId, fromToken, toToken, amount, recipient, refundTo]);

  const quotes = useMemo(() => quotesResponse?.quotes ?? [], [quotesResponse]);
  const selectedQuote = useMemo<DirectSwapQuote | null>(() => {
    if (quotes.length === 0) return null;
    const selected = quotes.find((quote) => quote.provider === selectedProvider);
    if (selected) return selected;
    return (
      quotes.find((quote) => quote.provider === quotesResponse?.best_provider && quote.executable) ??
      quotes.find((quote) => quote.executable) ??
      quotes[0] ??
      null
    );
  }, [quotes, selectedProvider, quotesResponse?.best_provider]);

  const order = orderResponse?.order ?? null;
  const pollOrderId =
    order && !DIRECT_ORDER_TERMINAL_STATUSES.has(order.status) ? order.id : "";

  useEffect(() => {
    if (!pollOrderId) return;
    let cancelled = false;
    const timer = window.setInterval(() => {
      void getDirectOrder(pollOrderId)
        .then((response) => {
          if (!cancelled) {
            setOrderResponse(response);
            setOrderHistory(saveDirectOrderHistoryEntry(directOrderHistoryEntry(response.order)));
          }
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

  useEffect(() => {
    let cancelled = false;
    const timer = window.setTimeout(() => {
      setOrderHistory(loadDirectOrderHistory());
      let saved = "";
      let fromQuery = false;
      try {
        const orderParam = new URLSearchParams(window.location.search).get("order")?.trim();
        if (orderParam) {
          saved = orderParam;
          fromQuery = true;
        } else {
          saved = window.localStorage.getItem(ORDER_STORAGE_KEY) ?? "";
        }
      } catch {
        saved = "";
      }
      if (!saved) return;
      void getDirectOrder(saved)
        .then((response) => {
          if (cancelled) return;
          setOrderResponse(response);
          setOrderHistory(saveDirectOrderHistoryEntry(directOrderHistoryEntry(response.order)));
          try {
            window.localStorage.setItem(ORDER_STORAGE_KEY, response.order.id);
          } catch {
            // Storage may be unavailable; the order remains tracked in memory.
          }
        })
        .catch(() => {
          if (fromQuery) return;
          try {
            window.localStorage.removeItem(ORDER_STORAGE_KEY);
          } catch {
            // Storage may be unavailable; ignore.
          }
        });
    }, 0);
    return () => {
      cancelled = true;
      window.clearTimeout(timer);
    };
  }, []);

  const handleFromChainChange = (chainId: string) => {
    setSelectedFromChainId(chainId);
    setSelectedFromSymbol("");
  };

  const handleToChainChange = (chainId: string) => {
    setSelectedToChainId(chainId);
    setSelectedToSymbol("");
  };

  const handleFromTokenChange = (symbol: string) => {
    if (fromChainId === toChainId && symbol === toSymbol) {
      setSelectedToSymbol(fromSymbol);
    }
    setSelectedFromSymbol(symbol);
  };

  const handleToTokenChange = (symbol: string) => {
    if (fromChainId === toChainId && symbol === fromSymbol) {
      setSelectedFromSymbol(toSymbol);
    }
    setSelectedToSymbol(symbol);
  };

  const handleGetQuotes = async () => {
    if (!quoteRequest) return;
    setLoadingQuotes(true);
    setQuotesError(null);
    setOrderError(null);
    try {
      const response = await getDirectQuotes(quoteRequest);
      setQuotesResponse(response);
      const executable = response.quotes.find((quote) => quote.executable);
      setSelectedProvider(
        response.best_provider ?? executable?.provider ?? response.quotes[0]?.provider ?? "",
      );
    } catch (error) {
      setQuotesError(errorMessage(error, locale));
    } finally {
      setLoadingQuotes(false);
    }
  };

  const handleCreateOrder = async () => {
    if (!quoteRequest || !selectedQuote || !selectedQuote.executable) return;
    setCreatingOrder(true);
    setOrderError(null);
    // Reuse the same key when a retry has the same order inputs so a double
    // submit or network retry cannot create a second deposit order.
    const fingerprint = JSON.stringify([
      quoteRequest.from_chain_id,
      quoteRequest.to_chain_id,
      quoteRequest.from_token,
      quoteRequest.to_token,
      quoteRequest.amount,
      recipient.trim(),
      refundTo.trim(),
      selectedQuote.provider,
    ]);
    let idempotencyKey = orderIdempotencyRef.current?.fingerprint === fingerprint
      ? orderIdempotencyRef.current.key
      : "";
    if (!idempotencyKey) {
      idempotencyKey =
        typeof crypto !== "undefined" && typeof crypto.randomUUID === "function"
          ? crypto.randomUUID()
          : `order-${Date.now()}-${Math.random().toString(36).slice(2, 12)}`;
      orderIdempotencyRef.current = { fingerprint, key: idempotencyKey };
    }
    try {
      const response = await createDirectOrder({
        ...quoteRequest,
        recipient: recipient.trim(),
        provider: selectedQuote.provider,
        idempotency_key: idempotencyKey,
      });
      orderIdempotencyRef.current = null;
      setOrderResponse(response);
      setOrderHistory(saveDirectOrderHistoryEntry(directOrderHistoryEntry(response.order)));
      try {
        window.localStorage.setItem(ORDER_STORAGE_KEY, response.order.id);
      } catch {
        // Storage may be unavailable; the order is still tracked in memory.
      }
    } catch (error) {
      setOrderError(errorMessage(error, locale));
    } finally {
      setCreatingOrder(false);
    }
  };

  const handleRefreshOrder = async () => {
    if (!order) return;
    setRefreshingOrder(true);
    setOrderError(null);
    try {
      const response = await getDirectOrder(order.id);
      setOrderResponse(response);
      setOrderHistory(saveDirectOrderHistoryEntry(directOrderHistoryEntry(response.order)));
    } catch (error) {
      setOrderError(errorMessage(error, locale));
    } finally {
      setRefreshingOrder(false);
    }
  };

  const handleResetOrder = () => {
    setOrderResponse(null);
    setOrderError(null);
    try {
      window.localStorage.removeItem(ORDER_STORAGE_KEY);
    } catch {
      // Storage may be unavailable; ignore.
    }
  };

  const handleClearHistory = () => {
    clearDirectOrderHistory();
    setOrderHistory([]);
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

  const loadError = chainsError || fromTokensState.error || toTokensState.error;
  const receiveAmount = selectedQuote ? formatAmount(selectedQuote.amount_out, 6) : "";
  const receiveUsd = selectedQuote ? formatUsd(selectedQuote.amount_out_usd) : undefined;
  const disclosures = quotesResponse?.disclosures ?? orderResponse?.disclosures ?? [];
  const responseWarnings = orderResponse?.warnings ?? [];
  const visibleOrderHistory = order
    ? orderHistory.filter((entry) => entry.id !== order.id)
    : orderHistory;

  return (
    <div className="grid grid-cols-1 min-w-0 gap-6 lg:grid-cols-[minmax(0,1.04fr)_minmax(0,0.96fr)] lg:items-start">
      <section className="min-w-0">
        <div className="rounded-[28px] border border-white/10 bg-[#0b1220]/80 p-4 shadow-[0_24px_80px_-28px_rgba(0,0,0,0.9)] backdrop-blur-xl sm:p-5">
          <div className="mb-4 flex items-center justify-between gap-3">
            <div>
              <h2 className="text-sm font-semibold text-white">{tr("dt.heading")}</h2>
              <p className="mt-0.5 text-xs text-slate-500">
                {tr("dt.subheading")}
              </p>
            </div>
            <span className="rounded-full border border-amber-400/25 bg-amber-400/10 px-2.5 py-1 text-[11px] font-medium text-amber-200">
              {tr("dt.thirdPartyBadge")}
            </span>
          </div>

          {loadError ? (
            <p
              role="alert"
              className="mb-3 rounded-xl border border-rose-400/20 bg-rose-500/10 p-3 text-xs text-rose-200"
            >
              {loadError}
            </p>
          ) : null}

          <SwapPanel
            label={tr("widget.send")}
            amount={amount}
            onAmountChange={setAmount}
            chains={chains}
            chainsLoading={chainsLoading}
            chainId={fromChainId}
            onChainChange={handleFromChainChange}
            tokens={fromTokens}
            tokensLoading={fromTokensState.loading}
            tokenSymbol={fromSymbol}
            onTokenChange={handleFromTokenChange}
          />

          <div className="my-2 flex items-center justify-center">
            <span className="text-[11px] uppercase tracking-[0.18em] text-slate-600">
              {tr("dt.between")}
            </span>
          </div>

          <SwapPanel
            label={tr("widget.receive")}
            amount={receiveAmount}
            readOnly
            loadingValue={loadingQuotes}
            usdValue={receiveUsd}
            chains={chains}
            chainsLoading={chainsLoading}
            chainId={toChainId}
            onChainChange={handleToChainChange}
            tokens={toTokens}
            tokensLoading={toTokensState.loading}
            tokenSymbol={toSymbol}
            onTokenChange={handleToTokenChange}
          />

          <div className="mt-3">
            <label
              htmlFor="direct-recipient"
              className="flex items-center justify-between gap-2 text-[11px] text-slate-500"
            >
              <span>{tr("dt.recipient")}</span>
              <span>
                {toChain
                  ? tr("dt.recipientHint", { chain: toChain.name })
                  : tr("dt.destination")}
              </span>
            </label>
            <input
              id="direct-recipient"
              type="text"
              value={recipient}
              onChange={(event) => setRecipient(event.target.value)}
              placeholder={recipientPlaceholder(toChain, locale)}
              spellCheck={false}
              autoComplete="off"
              className="mt-1.5 w-full rounded-xl border border-white/[0.08] bg-white/[0.03] px-3 py-2 font-mono text-xs text-slate-200 placeholder:text-slate-600 focus:border-[var(--brand-accent-border)] focus:outline-none"
            />
          </div>

          <div className="mt-3">
            <label
              htmlFor="direct-refund"
              className="flex items-center justify-between gap-2 text-[11px] text-slate-500"
            >
              <span>{tr("dt.refund")}</span>
              <span>
                {fromChain
                  ? tr("dt.recipientHint", { chain: fromChain.name })
                  : tr("dt.source")}
              </span>
            </label>
            <input
              id="direct-refund"
              type="text"
              value={refundTo}
              onChange={(event) => setRefundTo(event.target.value)}
              placeholder={
                fromChain?.family === "bitcoin"
                  ? tr("dt.refundPlaceholder")
                  : recipientPlaceholder(fromChain, locale)
              }
              spellCheck={false}
              autoComplete="off"
              className="mt-1.5 w-full rounded-xl border border-white/[0.08] bg-white/[0.03] px-3 py-2 font-mono text-xs text-slate-200 placeholder:text-slate-600 focus:border-[var(--brand-accent-border)] focus:outline-none"
            />
          </div>

          <button
            type="button"
            onClick={handleGetQuotes}
            disabled={!quoteRequest || loadingQuotes}
            className="brand-gradient brand-shadow mt-4 flex w-full items-center justify-center gap-2 rounded-2xl px-4 py-3.5 text-sm font-semibold text-[var(--brand-accent-contrast)] transition hover:brightness-110 disabled:cursor-not-allowed disabled:opacity-55 disabled:shadow-none"
          >
            {loadingQuotes ? tr("dt.getQuotes.loading") : tr("dt.getQuotes")}
          </button>

          <button
            type="button"
            onClick={handleCreateOrder}
            disabled={!selectedQuote || !selectedQuote.executable || creatingOrder || loadingQuotes}
            className="mt-2.5 flex w-full items-center justify-center gap-2 rounded-2xl border border-white/12 bg-white/[0.04] px-4 py-3 text-sm font-semibold text-slate-200 transition hover:border-[var(--brand-accent-border)] hover:bg-white/[0.08] disabled:cursor-not-allowed disabled:opacity-50"
          >
            {creatingOrder ? tr("dt.createOrder.loading") : tr("dt.createOrder")}
          </button>
          {selectedQuote && !selectedQuote.executable ? (
            <p className="mt-3 rounded-xl border border-amber-400/20 bg-amber-400/[0.06] px-3 py-2 text-xs text-amber-200/85">
              {tr("dt.quoteOnlyHint")}
            </p>
          ) : null}

          {quotesError ? (
            <p
              role="alert"
              className="mt-3 rounded-xl border border-rose-400/20 bg-rose-500/10 px-3 py-2 text-xs text-rose-200"
            >
              {quotesError}
            </p>
          ) : null}
          {orderError ? (
            <p
              role="alert"
              className="mt-3 rounded-xl border border-rose-400/20 bg-rose-500/10 px-3 py-2 text-xs text-rose-200"
            >
              {orderError}
            </p>
          ) : null}

          <p className="mt-4 text-center text-[11px] leading-relaxed text-slate-600">
            {tr("dt.orderNote")}
          </p>
        </div>
      </section>

      <section className="min-w-0 space-y-4">
        {order ? (
          <div className="rounded-2xl border border-white/[0.07] bg-white/[0.02] p-4 sm:p-5">
            <div className="flex flex-wrap items-start justify-between gap-2">
              <div>
                <h3 className="text-sm font-semibold text-white">{tr("dt.order.title")}</h3>
                <p className="mt-0.5 break-all font-mono text-[11px] text-slate-500">
                  {order.id}
                </p>
              </div>
              <span
                className={`rounded-full border px-2.5 py-0.5 text-[11px] font-semibold ${directOrderStatusClass(order.status)}`}
              >
                {directOrderStatusLabel(order.status, locale)}
              </span>
            </div>

            {order.status === "awaiting_deposit" ? (
              <div className="mt-3 rounded-xl border border-amber-400/20 bg-amber-400/[0.06] p-3">
                <p className="text-[11px] text-amber-100/90">
                  {tr("dt.deposit.prefix")}
                  <strong className="text-white">
                    {formatAmount(order.deposit.amount, 8)} {order.deposit.asset}
                  </strong>
                  {tr("dt.deposit.suffix", { network: order.deposit.network ?? "" })}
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
                    {copiedField === "address" ? tr("dt.copied") : tr("dt.copy")}
                  </button>
                </div>
                {order.deposit.memo ? (
                  <div className="mt-2 flex items-center gap-2">
                    <span className="shrink-0 text-[11px] text-amber-100/80">{tr("dt.memo")}</span>
                    <code className="min-w-0 flex-1 break-all rounded-lg border border-white/10 bg-black/30 px-2 py-1.5 font-mono text-[11px] text-slate-100">
                      {order.deposit.memo}
                    </code>
                    <button
                      type="button"
                      onClick={() => void copyValue("memo", order.deposit.memo ?? "")}
                      className="shrink-0 rounded-lg border border-white/15 px-2.5 py-1.5 text-[11px] font-medium text-slate-200 transition hover:bg-white/[0.06]"
                    >
                      {copiedField === "memo" ? tr("dt.copied") : tr("dt.copy")}
                    </button>
                  </div>
                ) : null}
                <DepositAddressQr
                  value={order.deposit.address}
                  network={order.deposit.network}
                  memo={order.deposit.memo}
                />
                {order.deposit.memo_required ? (
                  <p className="mt-2 text-[11px] text-amber-200/80">
                    {tr("dt.memo.required")}
                  </p>
                ) : null}
                {order.expires_at ? (
                  <p className="mt-2 text-[11px] text-slate-500">
                    {tr("dt.expires", {
                      time: new Date(order.expires_at).toLocaleString(locale),
                    })}
                  </p>
                ) : null}
                <p className="mt-2 text-[11px] leading-relaxed text-slate-500">
                  {tr("dt.custodyNote", { provider: providerLabel(order.provider) })}
                </p>
              </div>
            ) : null}

            <dl className="mt-3 grid grid-cols-1 gap-2 text-[11px] sm:grid-cols-2">
              <div>
                <dt className="text-slate-500">{tr("widget.send")}</dt>
                <dd className="text-slate-200">
                  {formatAmount(order.amount_in, 8)} {order.from_token.symbol}
                </dd>
              </div>
              <div>
                <dt className="text-slate-500">{tr("widget.receive")}</dt>
                <dd className="text-slate-200">
                  {formatAmount(order.amount_out, 6)} {order.to_token.symbol}
                  {order.amount_out_usd ? ` (${formatUsd(order.amount_out_usd)})` : ""}
                </dd>
              </div>
              <div>
                <dt className="text-slate-500">{tr("dt.field.recipient")}</dt>
                <dd className="break-all font-mono text-slate-300">{order.recipient}</dd>
              </div>
              <div>
                <dt className="text-slate-500">{tr("dt.field.provider")}</dt>
                <dd className="text-slate-300">{providerLabel(order.provider)}</dd>
              </div>
              {order.refund_to ? (
                <div>
                  <dt className="text-slate-500">{tr("dt.field.refund")}</dt>
                  <dd className="break-all font-mono text-slate-300">{order.refund_to}</dd>
                </div>
              ) : null}
              {order.eta_seconds ? (
                <div>
                  <dt className="text-slate-500">{tr("dt.field.eta")}</dt>
                  <dd className="text-slate-300">{formatEta(order.eta_seconds, locale)}</dd>
                </div>
              ) : null}
            </dl>

            {order.payout_tx_hash ? (
              <p className="mt-2 break-all text-[11px] text-slate-400">
                {tr("dt.payoutTx")}{" "}
                <span className="font-mono text-slate-200">{order.payout_tx_hash}</span>
              </p>
            ) : null}
            {order.refund_tx_hash ? (
              <p className="mt-2 break-all text-[11px] text-slate-400">
                {tr("dt.refundTx")}{" "}
                <span className="font-mono text-slate-200">{order.refund_tx_hash}</span>
              </p>
            ) : null}
            {order.failure_reason ? (
              <p
                role="alert"
                className="mt-2 rounded-xl border border-rose-400/20 bg-rose-500/10 px-3 py-2 text-[11px] text-rose-200"
              >
                {order.failure_reason}
              </p>
            ) : null}
            {order.refund_policy ? (
              <p className="mt-2 text-[11px] text-slate-500">
                {tr("dt.refundPolicy", { policy: order.refund_policy })}
              </p>
            ) : null}
            {order.last_error ? (
              <p className="mt-2 text-[11px] text-amber-200/80">
                {tr("dt.lastError", { detail: order.last_error })}
              </p>
            ) : null}

            <div className="mt-3 flex flex-wrap gap-2">
              <button
                type="button"
                onClick={handleRefreshOrder}
                disabled={refreshingOrder}
                className="rounded-xl border border-white/10 bg-white/[0.04] px-3 py-2 text-xs font-medium text-slate-300 transition hover:border-white/20 hover:bg-white/[0.08] hover:text-white disabled:cursor-not-allowed disabled:opacity-50"
              >
                {refreshingOrder ? tr("dt.refreshing") : tr("dt.refresh")}
              </button>
              <Link
                href={directOrderTrackingPath(order.id)}
                target="_blank"
                rel="noreferrer"
                className="rounded-xl border border-white/10 bg-white/[0.04] px-3 py-2 text-xs font-medium text-slate-300 transition hover:border-white/20 hover:bg-white/[0.08] hover:text-white"
              >
                {tr("dt.openTracking")}
              </Link>
              <button
                type="button"
                onClick={() => void copyValue("tracking-link", directOrderTrackingUrl(order.id))}
                className="rounded-xl border border-white/10 bg-white/[0.04] px-3 py-2 text-xs font-medium text-slate-300 transition hover:border-white/20 hover:bg-white/[0.08] hover:text-white"
              >
                {copiedField === "tracking-link" ? tr("dt.copyTracking.done") : tr("dt.copyTracking")}
              </button>
              <button
                type="button"
                onClick={handleResetOrder}
                className="rounded-xl border border-white/10 bg-white/[0.04] px-3 py-2 text-xs font-medium text-slate-300 transition hover:border-white/20 hover:bg-white/[0.08] hover:text-white"
              >
                {tr("dt.newOrder")}
              </button>
              {order.terms_url ? (
                <a
                  href={order.terms_url}
                  target="_blank"
                  rel="noreferrer"
                  className="rounded-xl border border-white/10 bg-white/[0.04] px-3 py-2 text-xs font-medium text-slate-300 transition hover:border-white/20 hover:bg-white/[0.08] hover:text-white"
                >
                  {tr("dt.providerTerms")}
                </a>
              ) : null}
            </div>

            {responseWarnings.length > 0 ? (
              <ul className="mt-3 list-disc space-y-1 rounded-xl border border-amber-400/10 bg-amber-400/[0.05] px-4 py-2.5 text-[11px] text-amber-200/80">
                {responseWarnings.map((warning) => (
                  <li key={warning}>{warning}</li>
                ))}
              </ul>
            ) : null}
          </div>
        ) : null}

        {visibleOrderHistory.length > 0 ? (
          <div className="rounded-2xl border border-white/[0.07] bg-white/[0.02] p-4 sm:p-5">
            <div className="flex flex-wrap items-start justify-between gap-2">
              <div>
                <h3 className="text-sm font-semibold text-white">{tr("dt.history.title")}</h3>
                <p className="mt-0.5 text-[11px] text-slate-500">
                  {tr("dt.history.note")}
                </p>
              </div>
              <button
                type="button"
                onClick={handleClearHistory}
                className="rounded-lg border border-white/10 bg-white/[0.04] px-2.5 py-1.5 text-[11px] font-medium text-slate-400 transition hover:border-white/20 hover:text-white"
              >
                {tr("dt.history.clear")}
              </button>
            </div>
            <ul className="mt-3 space-y-2">
              {visibleOrderHistory.map((entry) => (
                <li key={entry.id}>
                  <Link
                    href={directOrderTrackingPath(entry.id)}
                    className="flex flex-wrap items-center justify-between gap-2 rounded-xl border border-white/[0.06] bg-white/[0.02] p-3 transition hover:border-white/15 hover:bg-white/[0.04]"
                  >
                    <span className="min-w-0">
                      <span className="block text-xs font-medium text-slate-200">
                        {formatAmount(entry.amountIn, 8)} {entry.fromSymbol} →{" "}
                        {formatAmount(entry.amountOut, 6)} {entry.toSymbol}
                      </span>
                      <span className="mt-0.5 block break-all font-mono text-[10px] text-slate-500">
                        {entry.id}
                      </span>
                    </span>
                    <span className="flex shrink-0 items-center gap-2">
                      <span
                        className={`rounded-full border px-2 py-0.5 text-[10px] font-semibold ${directOrderStatusClass(entry.status)}`}
                      >
                        {directOrderStatusLabel(entry.status, locale)}
                      </span>
                      <span className="text-[11px] text-slate-400">{tr("dt.history.track")}</span>
                    </span>
                  </Link>
                </li>
              ))}
            </ul>
          </div>
        ) : null}

        <div className="rounded-2xl border border-white/[0.07] bg-white/[0.02] p-4 sm:p-5">
          <div className="flex flex-wrap items-center justify-between gap-2">
            <h3 className="text-sm font-semibold text-white">{tr("dt.quotes.title")}</h3>
            <span className="text-[11px] text-slate-500">
              {quotesResponse
                ? tr(
                    quotes.length === 1
                      ? "dt.quotes.count.one"
                      : "dt.quotes.count.other",
                    { count: quotes.length },
                  )
                : tr("dt.quotes.none")}
            </span>
          </div>
          <p className="mt-0.5 text-xs leading-relaxed text-slate-500">
            {tr("dt.quotes.intro")}
          </p>

          {quotesResponse?.warnings && quotesResponse.warnings.length > 0 ? (
            <ul className="mt-3 list-disc space-y-1 rounded-xl border border-amber-400/10 bg-amber-400/[0.05] px-4 py-2.5 text-[11px] text-amber-200/80">
              {quotesResponse.warnings.map((warning) => (
                <li key={warning}>{warning}</li>
              ))}
            </ul>
          ) : null}

          {quotes.length === 0 ? (
            <p className="mt-3 text-xs text-slate-500">
              {quotesResponse
                ? tr("dt.quotes.empty.loaded")
                : tr("dt.quotes.empty.initial")}
            </p>
          ) : (
            <div role="radiogroup" aria-label={tr("dt.quotes.aria")} className="mt-3 space-y-2">
              {quotes.map((quote) => {
                const isSelected = selectedQuote?.provider === quote.provider;
                const isBest = quotesResponse?.best_provider === quote.provider;
                return (
                  <button
                    key={quote.provider}
                    type="button"
                    role="radio"
                    aria-checked={isSelected}
                    onClick={() => setSelectedProvider(quote.provider)}
                    className={`w-full rounded-xl border p-3 text-left transition focus:outline-none focus-visible:ring-2 focus-visible:ring-[var(--brand-accent-border-strong)] ${
                      isSelected
                        ? "border-[var(--brand-accent-border-strong)] bg-[var(--brand-accent-soft)]"
                        : "border-white/[0.07] bg-white/[0.02] hover:border-white/20 hover:bg-white/[0.04]"
                    }`}
                  >
                    <div className="flex flex-wrap items-center justify-between gap-2">
                      <span className="flex items-center gap-2 text-sm font-semibold text-white">
                        {providerLabel(quote.provider)}
                        {isBest ? (
                          <span className="rounded-full border border-emerald-400/30 bg-emerald-400/10 px-2 py-0.5 text-[10px] font-semibold text-emerald-300">
                            {tr("direct.bestOutput")}
                          </span>
                        ) : null}
                        {quote.fixed ? (
                          <span className="rounded-full border border-sky-400/30 bg-sky-400/10 px-2 py-0.5 text-[10px] font-semibold text-sky-300">
                            {tr("direct.fixedRate")}
                          </span>
                        ) : null}
                        {!quote.executable ? (
                          <span className="rounded-full border border-amber-400/30 bg-amber-400/10 px-2 py-0.5 text-[10px] font-semibold text-amber-200">
                            {tr("direct.quoteOnly")}
                          </span>
                        ) : null}
                        {isSelected ? (
                          <span className="rounded-full border border-white/15 bg-white/[0.06] px-2 py-0.5 text-[10px] font-semibold text-slate-300">
                            {tr("dt.quotes.selected")}
                          </span>
                        ) : null}
                      </span>
                      <span className="text-sm font-semibold text-white">
                        {formatAmount(quote.amount_out, 6)} {quote.to_token.symbol}
                      </span>
                    </div>
                    <p className="mt-1 text-[11px] text-slate-500">
                      {quote.amount_out_usd ? `${formatUsd(quote.amount_out_usd)} · ` : ""}
                      {quote.rate
                        ? `1 ${quote.from_token.symbol} ≈ ${formatAmount(quote.rate, 8)} ${quote.to_token.symbol} · `
                        : ""}
                      {quote.eta_seconds
                        ? tr("dt.quotes.eta", { eta: formatEta(quote.eta_seconds, locale) })
                        : tr("dt.quotes.etaNone")}
                    </p>
                    {quote.min_amount || quote.max_amount ? (
                      <p className="mt-1 text-[11px] text-slate-500">
                        {quote.min_amount
                          ? tr("dt.quotes.min", {
                            amount: formatAmount(quote.min_amount, 8),
                            symbol: quote.from_token.symbol,
                          })
                          : ""}
                        {quote.min_amount && quote.max_amount ? " · " : ""}
                        {quote.max_amount
                          ? tr("dt.quotes.max", {
                              amount: formatAmount(quote.max_amount, 8),
                              symbol: quote.from_token.symbol,
                            })
                          : ""}
                      </p>
                    ) : null}
                    <div className="mt-1.5 flex flex-wrap gap-1.5 text-[10px] text-slate-400">
                      <span className="rounded-full border border-amber-400/20 bg-amber-400/[0.07] px-2 py-0.5 text-amber-200/90">
                        {tr("dt.quotes.custody")}
                      </span>
                      {quote.kyc_required ? (
                        <span className="rounded-full border border-rose-400/25 bg-rose-400/[0.08] px-2 py-0.5 text-rose-200">
                          {tr("dt.quotes.kycRequired")}
                        </span>
                      ) : quote.kyc_rating ? (
                        <span className="rounded-full border border-white/10 bg-white/[0.04] px-2 py-0.5">
                          {tr("dt.quotes.kycRating", { rating: quote.kyc_rating })}
                        </span>
                      ) : null}
                    </div>
                    {quote.refund_policy ? (
                      <p className="mt-1.5 text-[11px] text-slate-500">
                        {tr("dt.quotes.refundPolicy", { policy: quote.refund_policy })}
                      </p>
                    ) : null}
                    {quote.warnings && quote.warnings.length > 0 ? (
                      <p className="mt-1.5 text-[11px] text-amber-200/80">
                        {quote.warnings.join(" ")}
                      </p>
                    ) : null}
                  </button>
                );
              })}
            </div>
          )}
        </div>

        {disclosures.length > 0 ? (
          <div className="rounded-2xl border border-amber-400/15 bg-amber-400/[0.04] p-4 sm:p-5">
            <h3 className="text-sm font-semibold text-amber-100/90">
              {tr("dt.disclosures.title")}
            </h3>
            <ul className="mt-2 list-disc space-y-1 pl-4 text-[11px] leading-relaxed text-amber-200/75">
              {disclosures.map((disclosure) => (
                <li key={disclosure}>{disclosure}</li>
              ))}
            </ul>
          </div>
        ) : null}
      </section>
    </div>
  );
}
