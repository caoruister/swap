"use client";

import { useEffect, useMemo, useState } from "react";
import { useChains } from "@/hooks/useChains";
import { useQuotes } from "@/hooks/useQuotes";
import { useDirectQuotes } from "@/hooks/useDirectQuotes";
import { useTokens } from "@/hooks/useTokens";
import { useSwapHistory } from "@/hooks/useSwapHistory";
import type { Chain, DirectSwapQuoteRequest, Quote, QuoteRequest, SwapRecord, Token } from "@/types/api";
import { formatAmount, formatUsd } from "@/lib/format";
import QuotePanel from "@/components/QuotePanel";
import DirectSwapPanel from "@/components/DirectSwapPanel";
import SwapPanel from "@/components/SwapPanel";
import ExecuteSwap from "@/components/ExecuteSwap";
import TransactionHistory from "@/components/TransactionHistory";
import PriceAlerts from "@/components/PriceAlerts";
import SplitRoutePlanner from "@/components/SplitRoutePlanner";
import MultiHopPlanner from "@/components/MultiHopPlanner";
import { useLocale, useT } from "@/components/LocaleProvider";
import { useWallet } from "@/components/WalletProvider";
import BrandMark from "@/components/BrandMark";
import { DEFAULT_BRAND_NAME } from "@/lib/brand";
import { directSwapHref } from "@/lib/directSwap";
import { localizedHref } from "@/lib/i18n";
import { normalizeStrategy, routingStrategies, type RoutingStrategy } from "@/lib/routing";
import { ChevronDownIcon, SwapVerticalIcon } from "@/components/icons";

interface SwapWidgetProps {
  initialFromChain?: string;
  initialToChain?: string;
  initialFromToken?: string;
  initialToToken?: string;
  initialAmount?: string;
  initialRecipient?: string;
  initialStrategy?: string;
  compact?: boolean;
  showHistory?: boolean;
  showAlerts?: boolean;
  showSplitPlanner?: boolean;
  showMultiHopPlanner?: boolean;
  /**
   * Collapses the secondary tools (price alerts, split and multi-hop planners)
   * behind a disclosure so the home page leads with quote, compare and execute.
   */
  advancedToolsCollapsed?: boolean;
  showDirectSwap?: boolean;
  showDisclaimer?: boolean;
  title?: string;
  brandName?: string;
  brandLogo?: string;
  onQuoteChange?: (quote: Quote | null) => void;
  onTracked?: (record: SwapRecord) => void;
}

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
    (token) =>
      token.symbol.toLowerCase() === needle || token.address.toLowerCase() === needle,
  );
  return match?.symbol ?? "";
}

const PREFERRED_FROM = ["ETH", "USDC", "USDT", "BNB", "POL", "AVAX", "SOL", "BTC"];
const PREFERRED_TO = ["USDC", "USDT", "ETH", "SOL", "BTC"];

function pickToken(tokens: Token[], preferred: string[], exclude?: string): string {
  for (const symbol of preferred) {
    const match = tokens.find(
      (token) =>
        token.symbol.toUpperCase() === symbol && token.symbol !== exclude,
    );
    if (match) return match.symbol;
  }
  const fallback = tokens.find((token) => token.symbol !== exclude) ?? tokens[0];
  return fallback?.symbol ?? "";
}

export default function SwapWidget({
  initialFromChain,
  initialToChain,
  initialFromToken,
  initialToToken,
  initialAmount,
  initialRecipient,
  initialStrategy,
  compact = false,
  showHistory = true,
  showAlerts = true,
  showSplitPlanner = true,
  showMultiHopPlanner = true,
  advancedToolsCollapsed = false,
  showDirectSwap = true,
  showDisclaimer = true,
  title = DEFAULT_BRAND_NAME,
  brandName,
  brandLogo,
  onQuoteChange,
  onTracked,
}: SwapWidgetProps) {
  const tr = useT();
  const locale = useLocale();
  const strategies = routingStrategies(locale);
  const {
    chains,
    loading: chainsLoading,
    error: chainsError,
    reload: reloadChains,
  } = useChains();
  const [selectedFromChainId, setSelectedFromChainId] = useState("");
  const [selectedToChainId, setSelectedToChainId] = useState("");
  const [selectedFromSymbol, setSelectedFromSymbol] = useState("");
  const [selectedToSymbol, setSelectedToSymbol] = useState("");
  const [amount, setAmount] = useState(initialAmount?.trim() || "0.1");
  const [selectedQuoteId, setSelectedQuoteId] = useState("");
  const [recipient, setRecipient] = useState(initialRecipient ?? "");
  const [strategy, setStrategy] = useState<RoutingStrategy>(() =>
    normalizeStrategy(initialStrategy),
  );
  const wallet = useWallet();
  const history = useSwapHistory([wallet.address ?? "", wallet.solanaAddress ?? ""]);

  const defaultFromChainId =
    chains.find((chain) => chain.short_name === "ethereum")?.id ??
    chains[0]?.id ??
    "";
  const defaultToChainId =
    chains.find((chain) => chain.short_name === "solana")?.id ??
    chains[1]?.id ??
    chains[0]?.id ??
    "";
  const initialFromChainId = useMemo(
    () => matchChainId(chains, initialFromChain),
    [chains, initialFromChain],
  );
  const initialToChainId = useMemo(
    () => matchChainId(chains, initialToChain),
    [chains, initialToChain],
  );
  const fromChainId = chains.some((chain) => chain.id === selectedFromChainId)
    ? selectedFromChainId
    : initialFromChainId || defaultFromChainId;
  const toChainId = chains.some((chain) => chain.id === selectedToChainId)
    ? selectedToChainId
    : initialToChainId || defaultToChainId;
  const fromChain = chains.find((chain) => chain.id === fromChainId);
  const toChain = chains.find((chain) => chain.id === toChainId);

  const fromTokensState = useTokens(fromChainId);
  const toTokensState = useTokens(toChainId);
  const fromTokens = fromTokensState.tokens;
  const toTokens = toTokensState.tokens;

  const nativeFromSymbol = fromChain?.native_symbol ?? "";
  const fromSymbol = useMemo(() => {
    const selected = matchTokenSymbol(fromTokens, selectedFromSymbol);
    if (selected) return selected;
    const initial = matchTokenSymbol(fromTokens, initialFromToken);
    if (initial) return initial;
    const native = matchTokenSymbol(fromTokens, nativeFromSymbol);
    if (native) return native;
    return pickToken(fromTokens, PREFERRED_FROM);
  }, [fromTokens, selectedFromSymbol, initialFromToken, nativeFromSymbol]);

  const toSymbol = useMemo(() => {
    const sameChain = fromChainId === toChainId;
    const selected = matchTokenSymbol(toTokens, selectedToSymbol);
    if (selected && !(sameChain && selected === fromSymbol)) {
      return selected;
    }
    const initial = matchTokenSymbol(toTokens, initialToToken);
    if (initial && !(sameChain && initial === fromSymbol)) {
      return initial;
    }
    return pickToken(toTokens, PREFERRED_TO, sameChain ? fromSymbol : undefined);
  }, [toTokens, selectedToSymbol, initialToToken, fromChainId, toChainId, fromSymbol]);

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
      !(fromChainId === toChainId && fromToken.symbol === toToken.symbol),
  );

  const manualRecipient = recipient.trim();
  const quoteSender =
    fromChain?.family === "evm"
      ? (wallet.address ?? "")
      : fromChain?.family === "solana"
        ? (wallet.solanaAddress ?? "")
        : "";
  const autoRecipient =
    toChain?.family === "evm"
      ? (wallet.address ?? "")
      : toChain?.family === "solana"
        ? (wallet.solanaAddress ?? "")
        : "";
  const quoteRecipient = manualRecipient || autoRecipient;

  const quoteRequest = useMemo<QuoteRequest | null>(() => {
    if (!canQuote || !fromChainId || !toChainId || !fromSymbol || !toSymbol) {
      return null;
    }
    const request: QuoteRequest = {
      from_chain_id: fromChainId,
      to_chain_id: toChainId,
      from_token: fromSymbol,
      to_token: toSymbol,
      amount: amount.trim(),
      side: "exact_in",
      slippage: 0.5,
    };
    if (strategy !== "best_output") {
      request.strategy = strategy;
    }
    if (quoteSender) {
      request.sender = quoteSender;
    }
    if (quoteRecipient) {
      request.recipient = quoteRecipient;
    }
    return request;
  }, [
    canQuote,
    fromChainId,
    toChainId,
    fromSymbol,
    toSymbol,
    amount,
    quoteSender,
    quoteRecipient,
    strategy,
  ]);

  const { data, loading, error, errorWarnings, refresh } = useQuotes(quoteRequest);
  const quotes = useMemo(() => data?.quotes ?? [], [data]);

  const directQuoteRequest = useMemo<DirectSwapQuoteRequest | null>(() => {
    if (!canQuote || !fromChainId || !toChainId || !fromSymbol || !toSymbol) {
      return null;
    }
    return {
      from_chain_id: fromChainId,
      to_chain_id: toChainId,
      from_token: fromSymbol,
      to_token: toSymbol,
      amount: amount.trim(),
    };
  }, [canQuote, fromChainId, toChainId, fromSymbol, toSymbol, amount]);
  const showDirectComparison = showDirectSwap && !compact;
  const directQuotes = useDirectQuotes(showDirectComparison ? directQuoteRequest : null);
  const directQuotesAvailable = (directQuotes.data?.quotes.length ?? 0) > 0;
  const walletHasExecutable = quotes.some((quote) => quote.executable);
  const walletRoutesUnavailable =
    Boolean(error) || (!loading && data !== null && !walletHasExecutable);
  const directFallback =
    showDirectComparison && walletRoutesUnavailable && (directQuotes.loading || directQuotesAvailable);
  const directFirst = directFallback && directQuotesAvailable;
  const walletFallbackNotice = directFallback
    ? directQuotesAvailable
      ? tr("widget.fallback.direct")
      : tr("widget.fallback.checking")
    : null;
  const directHref = useMemo(
    () =>
      localizedHref(
        locale,
        fromChainId && toChainId && fromSymbol && toSymbol
          ? directSwapHref({
              fromChain: fromChainId,
              toChain: toChainId,
              fromToken: fromSymbol,
              toToken: toSymbol,
              amount: amount.trim() || undefined,
            })
          : "/direct",
      ),
    [fromChainId, toChainId, fromSymbol, toSymbol, amount, locale],
  );
  const directPanel = showDirectComparison ? (
    <DirectSwapPanel
      response={directQuotes.data}
      loading={directQuotes.loading}
      error={directQuotes.error}
      fromSymbol={fromSymbol}
      toSymbol={toSymbol}
      fromChainName={fromChain?.name ?? fromChainId}
      toChainName={toChain?.name ?? toChainId}
      href={directHref}
      recommended={directFirst}
    />
  ) : null;

  const directBestQuote = useMemo(() => {
    const directList = directQuotes.data?.quotes ?? [];
    return directList.find((quote) => quote.executable) ?? directList[0] ?? null;
  }, [directQuotes.data]);
  const directExecutable = Boolean(
    directQuotes.data?.quotes.some((quote) => quote.executable),
  );
  const alertSource: "wallet" | "direct" =
    showDirectComparison && directExecutable && !loading && !walletHasExecutable
      ? "direct"
      : "wallet";

  const selectedQuote = useMemo(() => {
    const current = quotes.find((quote) => quote.id === selectedQuoteId);
    if (current?.executable) return current;
    return (
      quotes.find((quote) => quote.id === data?.best_quote_id && quote.executable) ??
      quotes.find((quote) => quote.executable) ??
      null
    );
  }, [quotes, selectedQuoteId, data?.best_quote_id]);

  useEffect(() => {
    onQuoteChange?.(selectedQuote);
  }, [selectedQuote, onQuoteChange]);

  const handleStrategyChange = (next: RoutingStrategy) => {
    if (next === strategy) return;
    setSelectedQuoteId("");
    setStrategy(next);
  };

  const handleFromChainChange = (chainId: string) => {
    setSelectedFromChainId(chainId);
    setSelectedFromSymbol("");
  };

  const handleToChainChange = (chainId: string) => {
    const nextChain = chains.find((chain) => chain.id === chainId);
    if (nextChain && toChain && nextChain.family !== toChain.family) {
      setRecipient("");
    }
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

  const handleFlip = () => {
    if (!fromChainId || !toChainId) return;
    if (fromChain && toChain && fromChain.family !== toChain.family) {
      setRecipient("");
    }
    setSelectedFromChainId(toChainId);
    setSelectedToChainId(fromChainId);
    setSelectedFromSymbol(toSymbol);
    setSelectedToSymbol(fromSymbol);
  };

  const receiveAmount = selectedQuote
    ? formatAmount(selectedQuote.amount_out, 6)
    : "";
  const receiveUsd = selectedQuote
    ? formatUsd(selectedQuote.amount_out_usd)
    : undefined;
  const sendUsd = selectedQuote
    ? formatUsd(selectedQuote.amount_in_usd)
    : undefined;
  const quoteLoading = loading && !selectedQuote;
  const loadError = chainsError || fromTokensState.error || toTokensState.error;
  const recipientAutoFilled = Boolean(autoRecipient);
  const recipientHint =
    toChain?.family === "evm"
      ? recipientAutoFilled
        ? tr("widget.recipientHint.evmDefault")
        : tr("widget.recipientHint.evm")
      : toChain?.family === "solana"
        ? recipientAutoFilled
          ? tr("widget.recipientHint.solanaDefault")
          : tr("widget.recipientHint.solana")
        : toChain?.family === "bitcoin"
          ? tr("widget.recipientHint.bitcoin")
          : toChain?.family === "litecoin"
            ? tr("widget.recipientHint.litecoin")
            : toChain?.family === "tron"
              ? tr("widget.recipientHint.tron")
              : toChain?.family === "ton"
                ? tr("widget.recipientHint.ton")
                : tr("widget.recipientHint.generic", {
                    name: toChain?.name ?? (locale === "zh" ? "目标" : "Destination"),
                  });
  const recipientPlaceholder =
    toChain?.family === "solana"
      ? recipientAutoFilled
        ? tr("widget.recipientPlaceholder.solanaDefault")
        : tr("widget.recipientPlaceholder.solana")
      : toChain?.family === "bitcoin"
        ? tr("widget.recipientPlaceholder.bitcoin")
        : toChain?.family === "litecoin"
          ? tr("widget.recipientPlaceholder.litecoin")
          : toChain?.family === "tron"
            ? tr("widget.recipientPlaceholder.tron")
            : toChain?.family === "ton"
              ? tr("widget.recipientPlaceholder.ton")
              : recipientAutoFilled
                ? tr("widget.recipientPlaceholder.evmDefault")
                : tr("widget.recipientPlaceholder.evm");
  const showBrandMark = Boolean(brandLogo || brandName);
  const headingText = title || brandName || "";
  const brandMarkName = brandName || title || DEFAULT_BRAND_NAME;
  const subtitleText =
    brandName && title && brandName !== title
      ? brandName
      : compact
        ? tr("widget.subtitle.compact")
        : tr("widget.subtitle.full");

  const walletConnected = Boolean(wallet.address || wallet.solanaAddress);
  const hasAdvancedTools = showAlerts || showSplitPlanner || showMultiHopPlanner;
  const advancedTools = (
    <>
      {showAlerts ? (
        <PriceAlerts
          quoteRequest={quoteRequest}
          selectedQuote={selectedQuote}
          source={alertSource}
          directQuoteRequest={directQuoteRequest}
          directQuote={directBestQuote}
        />
      ) : null}
      {showSplitPlanner ? <SplitRoutePlanner quoteRequest={quoteRequest} /> : null}
      {showMultiHopPlanner ? (
        <MultiHopPlanner quoteRequest={quoteRequest} chains={chains} />
      ) : null}
    </>
  );
  const historyPanel = (
    <TransactionHistory
      records={history.records}
      loading={history.loading}
      error={history.error}
      connectedAddress={wallet.address ?? wallet.solanaAddress}
      chains={chains}
      onRefresh={history.refresh}
      onRefreshStatus={history.refreshStatus}
    />
  );

  return (
    <>
      <div
        className={
          compact
            ? "grid min-w-0 gap-4"
            : "grid min-w-0 gap-6 lg:grid-cols-[minmax(0,1.04fr)_minmax(0,0.96fr)] lg:items-start"
        }
      >
      <section className="relative min-w-0">
        <div
          className={`rounded-[28px] border border-white/10 bg-[#0b1220]/80 shadow-[0_24px_80px_-28px_rgba(0,0,0,0.9)] backdrop-blur-xl ${
            compact ? "p-4" : "p-4 sm:p-5"
          }`}
        >
          <div className="mb-4 flex items-center justify-between gap-3">
            {headingText || showBrandMark ? (
              <div className="flex min-w-0 items-center gap-3">
                {showBrandMark ? (
                  <BrandMark
                    logo={brandLogo}
                    name={brandMarkName}
                    size="sm"
                  />
                ) : null}
                <div className="min-w-0">
                  {headingText ? (
                    <h2 className="truncate text-sm font-semibold text-white">
                      {headingText}
                    </h2>
                  ) : null}
                  <p
                    className={`truncate text-xs text-slate-500 ${
                      headingText ? "mt-0.5" : ""
                    }`}
                  >
                    {subtitleText}
                  </p>
                </div>
              </div>
            ) : (
              <span />
            )}
            <span className="rounded-full border border-white/10 bg-white/[0.04] px-2.5 py-1 text-[11px] font-medium text-slate-400">
              {tr("widget.slippage")}
            </span>
          </div>

          {loadError ? (
            <div
              role="alert"
              className="mb-3 flex items-start justify-between gap-3 rounded-xl border border-rose-400/20 bg-rose-500/10 p-3 text-xs text-rose-200"
            >
              <span className="break-words">{loadError}</span>
              <button
                type="button"
                onClick={() => {
                  if (chainsError) reloadChains();
                  if (fromTokensState.error) fromTokensState.reload();
                  if (toTokensState.error) toTokensState.reload();
                }}
                className="shrink-0 rounded-lg border border-rose-300/30 px-2 py-1 text-[11px] font-medium text-rose-100 transition hover:bg-rose-400/10"
              >
                Retry
              </button>
            </div>
          ) : null}

          <SwapPanel
            label={tr("widget.send")}
            amount={amount}
            onAmountChange={setAmount}
            usdValue={sendUsd}
            chains={chains}
            chainsLoading={chainsLoading}
            chainId={fromChainId}
            onChainChange={handleFromChainChange}
            tokens={fromTokens}
            tokensLoading={fromTokensState.loading}
            tokenSymbol={fromSymbol}
            onTokenChange={handleFromTokenChange}
          />

          <div className="relative flex items-center justify-center py-2">
            <div className="absolute inset-x-4 top-1/2 h-px bg-white/[0.06]" />
            <button
              type="button"
              onClick={handleFlip}
              aria-label="Switch send and receive"
              className="relative z-10 flex h-10 w-10 items-center justify-center rounded-full border border-white/15 bg-[#101a2e] text-slate-300 shadow-lg transition hover:scale-105 hover:border-[var(--brand-accent-border)] hover:text-[var(--brand-accent)] focus:outline-none focus-visible:ring-2 focus-visible:ring-[var(--brand-accent-border-strong)]"
            >
              <SwapVerticalIcon className="h-4 w-4" />
            </button>
          </div>

          <SwapPanel
            label={tr("widget.receive")}
            amount={receiveAmount}
            readOnly
            loadingValue={quoteLoading}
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
              htmlFor="recipient-address"
              className="flex items-center justify-between gap-2 text-[11px] text-slate-500"
            >
              <span>{tr("widget.recipient")}</span>
              <span>{recipientHint}</span>
            </label>
            <input
              id="recipient-address"
              type="text"
              value={recipient}
              onChange={(event) => setRecipient(event.target.value)}
              placeholder={recipientPlaceholder}
              spellCheck={false}
              autoComplete="off"
              className="mt-1.5 w-full rounded-xl border border-white/[0.08] bg-white/[0.03] px-3 py-2 font-mono text-xs text-slate-200 placeholder:text-slate-600 focus:border-[var(--brand-accent-border)] focus:outline-none"
            />
          </div>

          <div className="mt-3">
            <div className="flex items-center justify-between gap-2">
              <span className="text-[11px] text-slate-500">{tr("widget.strategy")}</span>
              <span className="text-right text-[11px] text-slate-600">
                {strategies.find((option) => option.value === strategy)?.description}
              </span>
            </div>
            <div
              role="radiogroup"
              aria-label={tr("widget.strategy")}
              className="mt-1.5 flex flex-wrap gap-1.5"
            >
              {strategies.map((option) => {
                const active = strategy === option.value;
                return (
                  <button
                    key={option.value}
                    type="button"
                    role="radio"
                    aria-checked={active}
                    aria-label={option.label}
                    title={option.description}
                    onClick={() => handleStrategyChange(option.value)}
                    className={`rounded-full border px-2.5 py-1 text-[11px] font-medium transition focus:outline-none focus-visible:ring-2 focus-visible:ring-[var(--brand-accent-border-strong)] ${
                      active
                        ? "border-[var(--brand-accent-border-strong)] bg-[var(--brand-accent-soft)] text-[var(--brand-accent)]"
                        : "border-white/10 bg-white/[0.03] text-slate-400 hover:border-white/20 hover:text-white"
                    }`}
                  >
                    {option.label}
                  </button>
                );
              })}
            </div>
          </div>

          <button
            type="button"
            onClick={refresh}
            disabled={!quoteRequest || loading}
            className="brand-gradient brand-shadow mt-4 flex w-full items-center justify-center gap-2 rounded-2xl px-4 py-3.5 text-sm font-semibold text-[var(--brand-accent-contrast)] transition hover:brightness-110 focus:outline-none focus-visible:ring-2 focus-visible:ring-[var(--brand-accent-border-strong)] focus-visible:ring-offset-2 focus-visible:ring-offset-[#0b1220] disabled:cursor-not-allowed disabled:opacity-55 disabled:shadow-none"
          >
            {loading ? (
              <>
                <span
                  aria-hidden="true"
                  className="h-4 w-4 animate-spin rounded-full border-2 border-[var(--brand-contrast-soft)] border-t-[var(--brand-accent-contrast)]"
                />
                {tr("widget.getQuotes.loading")}
              </>
            ) : (
              tr("widget.getQuotes")
            )}
          </button>

          <div className="mt-3 flex items-center justify-between gap-3 text-[11px] text-slate-500">
            <span>
              {!quoteRequest
                ? tr("widget.status.invalid")
                : loading
                  ? tr("widget.status.comparing")
                  : directFallback
                    ? directQuotesAvailable
                      ? tr("widget.status.directFallback")
                      : tr("widget.status.checkingDirect")
                    : quotes.length > 0
                      ? tr(
                          quotes.length === 1
                            ? "widget.status.routes.one"
                            : "widget.status.routes.other",
                          { count: quotes.length },
                        )
                      : data
                        ? tr("widget.status.none")
                        : tr("widget.status.idle")}
            </span>
            {selectedQuote ? (
              <span className="whitespace-nowrap text-slate-400">
                {selectedQuote.to_token.symbol} on{" "}
                {chains.find((chain) => chain.id === selectedQuote.to_chain_id)?.name ??
                  selectedQuote.to_chain_id}
              </span>
            ) : null}
          </div>

          {selectedQuote && fromChain && toChain && quoteRequest ? (
            <ExecuteSwap
              quote={selectedQuote}
              quoteRequest={quoteRequest}
              fromChain={fromChain}
              toChain={toChain}
              recipient={quoteRecipient}
              directHref={directHref}
              onRefresh={refresh}
              onTracked={(record) => {
                history.addRecord(record);
                onTracked?.(record);
              }}
            />
          ) : null}

          {showDisclaimer ? (
            <p className="mt-4 text-center text-[11px] leading-relaxed text-slate-600">
              {tr("widget.disclaimer")}
            </p>
          ) : null}
        </div>
      </section>

      <div className="grid grid-cols-1 min-w-0 gap-4">
        {directFirst ? directPanel : null}
        <QuotePanel
          quotes={quotes}
          response={data}
          selectedQuote={selectedQuote}
          onSelect={(quote) => setSelectedQuoteId(quote.id)}
          loading={loading}
          error={error}
          errorWarnings={errorWarnings}
          fallbackNotice={walletFallbackNotice}
          chains={chains}
          fromSymbol={fromSymbol}
          toSymbol={toSymbol}
        />
        {!directFirst ? directPanel : null}
      </div>
      </div>

      {advancedToolsCollapsed ? (
        <>
          {showHistory && walletConnected ? historyPanel : null}
          {hasAdvancedTools ? (
            <details className="group mt-6 rounded-2xl border border-white/[0.07] bg-white/[0.02] p-4 sm:p-5">
              <summary className="flex cursor-pointer list-none items-center justify-between gap-3 focus:outline-none focus-visible:ring-2 focus-visible:ring-[var(--brand-accent-border-strong)] [&::-webkit-details-marker]:hidden">
                <span className="min-w-0">
                  <span className="block text-sm font-semibold text-white">
                    {tr("widget.moreTools")}
                  </span>
                  <span className="mt-0.5 block text-[11px] text-slate-500">
                    {tr("widget.moreTools.hint")}
                  </span>
                </span>
                <ChevronDownIcon className="h-4 w-4 shrink-0 text-slate-500 transition group-open:rotate-180" />
              </summary>
              <div className="mt-4 flex flex-col gap-4 [&>section]:mt-0">{advancedTools}</div>
            </details>
          ) : null}
        </>
      ) : (
        <>
          {advancedTools}
          {showHistory ? historyPanel : null}
        </>
      )}
    </>
  );
}
