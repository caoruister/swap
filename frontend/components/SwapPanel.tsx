"use client";

import type { Chain, Token } from "@/types/api";
import { useT } from "@/components/LocaleProvider";
import ChainSelect from "@/components/ChainSelect";
import TokenSelect from "@/components/TokenSelect";

interface SwapPanelProps {
  label: string;
  amount: string;
  onAmountChange?: (value: string) => void;
  readOnly?: boolean;
  loadingValue?: boolean;
  usdValue?: string;
  chains: Chain[];
  chainsLoading?: boolean;
  chainId: string;
  onChainChange: (chainId: string) => void;
  tokens: Token[];
  tokensLoading?: boolean;
  tokenSymbol: string;
  onTokenChange: (symbol: string) => void;
  placeholder?: string;
}

function sanitizeAmount(value: string): string {
  const cleaned = value.replace(/[^\d.]/g, "");
  const parts = cleaned.split(".");
  if (parts.length > 2) {
    return `${parts[0]}.${parts.slice(1).join("")}`;
  }
  return cleaned;
}

export default function SwapPanel({
  label,
  amount,
  onAmountChange,
  readOnly = false,
  loadingValue = false,
  usdValue,
  chains,
  chainsLoading = false,
  chainId,
  onChainChange,
  tokens,
  tokensLoading = false,
  tokenSymbol,
  onTokenChange,
  placeholder = "0.0",
}: SwapPanelProps) {
  const tr = useT();
  const selectedChain = chains.find((chain) => chain.id === chainId);
  const selectedToken = tokens.find((token) => token.symbol === tokenSymbol);

  return (
    <div className="rounded-2xl border border-white/[0.07] bg-white/[0.025] p-4 transition-colors focus-within:border-[var(--brand-accent-border)] sm:p-5">
      <div className="flex items-center justify-between gap-3">
        <span className="text-xs font-medium uppercase tracking-[0.18em] text-slate-400">
          {label}
        </span>
        <ChainSelect
          chains={chains}
          value={chainId}
          onChange={onChainChange}
          label={tr("widget.networkAria", { label })}
          disabled={chainsLoading || chains.length === 0}
        />
      </div>

      <div className="mt-4 flex items-center gap-3">
        <div className="min-w-0 flex-1">
          {readOnly ? (
            loadingValue ? (
              <div
                className="h-10 w-44 animate-pulse rounded-lg bg-white/10"
                aria-label={tr("widget.loadingQuote")}
              />
            ) : (
              <div className="truncate text-2xl font-semibold tracking-tight text-white sm:text-[2rem]">
                {amount || "—"}
              </div>
            )
          ) : (
            <input
              type="text"
              inputMode="decimal"
              autoComplete="off"
              spellCheck={false}
              aria-label={tr("widget.amountAria", { label })}
              value={amount}
              placeholder={placeholder}
              onChange={(event) => onAmountChange?.(sanitizeAmount(event.target.value))}
              className="w-full bg-transparent text-2xl font-semibold tracking-tight text-white placeholder:text-slate-600 focus:outline-none sm:text-[2rem]"
            />
          )}
        </div>

        <TokenSelect
          tokens={tokens}
          value={tokenSymbol}
          onChange={onTokenChange}
          label={tr("widget.tokenAria", { label })}
          chainName={selectedChain?.name}
          loading={tokensLoading}
          disabled={!chainId}
        />
      </div>

      <div className="mt-3 flex items-center justify-between gap-3 text-xs text-slate-500">
        <span>
          {usdValue
            ? `≈ ${usdValue}`
            : readOnly && loadingValue
              ? tr("widget.fetchingRoute")
              : readOnly
                ? tr("widget.chooseRoute")
                : tr("widget.enterAmountHint")}
        </span>
        <span className="truncate text-right">
          {selectedToken ? `${selectedToken.name}` : selectedChain ? selectedChain.name : ""}
        </span>
      </div>
    </div>
  );
}
