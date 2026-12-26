"use client";

import { useState } from "react";
import { formatAmount, formatUsd, providerLabel, shortAddress } from "@/lib/format";
import type { Chain, SwapRecord } from "@/types/api";

interface TransactionHistoryProps {
  records: SwapRecord[];
  loading: boolean;
  error: string | null;
  connectedAddress: string | null;
  chains: Chain[];
  onRefresh: () => void;
  onRefreshStatus: (id: string) => Promise<SwapRecord>;
}

interface StatusStyle {
  label: string;
  badge: string;
  dot: string;
}

function statusStyle(status: string): StatusStyle {
  switch (status) {
    case "done":
      return {
        label: "Completed",
        badge: "border-emerald-400/20 bg-emerald-400/10 text-emerald-300",
        dot: "bg-emerald-400",
      };
    case "failed":
      return {
        label: "Failed",
        badge: "border-rose-400/20 bg-rose-500/10 text-rose-300",
        dot: "bg-rose-400",
      };
    case "pending":
      return {
        label: "In progress",
        badge:
          "border-[var(--brand-accent-border)] bg-[var(--brand-accent-soft)] text-[var(--brand-accent)]",
        dot: "animate-pulse bg-[var(--brand-accent)]",
      };
    case "not_found":
      return {
        label: "Confirming source",
        badge: "border-amber-400/20 bg-amber-400/10 text-amber-300",
        dot: "animate-pulse bg-amber-400",
      };
    default:
      return {
        label: "Status unknown",
        badge: "border-white/10 bg-white/[0.04] text-slate-300",
        dot: "bg-slate-400",
      };
  }
}

function statusDetail(record: SwapRecord): string {
  if (record.error) return record.error;
  if (record.substatus_message) return record.substatus_message;
  switch (record.status) {
    case "done":
      return record.from_chain_id && record.from_chain_id === record.to_chain_id
        ? "Swap confirmed on the source chain."
        : "Cross-chain delivery completed.";
    case "failed":
      return "Transfer failed. Check the provider explorer or recovery guide if available.";
    case "pending":
      return record.substatus
        ? `Status: ${record.substatus.replaceAll("_", " ").toLowerCase()}`
        : "Swap in progress.";
    case "not_found":
      return "Waiting for the provider to index the source transaction.";
    default:
      return "Status is temporarily unavailable; polling will retry.";
  }
}

function isActive(record: SwapRecord): boolean {
  return record.status === "pending" || record.status === "not_found" || record.status === "unknown";
}

function safeHttpUrl(value: string | undefined): string | null {
  if (!value) return null;
  try {
    const url = new URL(value);
    if (url.protocol === "http:" || url.protocol === "https:") {
      return url.toString();
    }
  } catch {
    return null;
  }
  return null;
}

function explorerTxUrl(
  chains: Chain[],
  chainId: string | undefined,
  hash: string | undefined,
): string | null {
  if (!chainId || !hash) return null;
  const chain = chains.find((item) => item.id === chainId);
  if (!chain?.explorer_url) return null;
  return safeHttpUrl(
    `${chain.explorer_url.replace(/\/$/, "")}/tx/${encodeURIComponent(hash)}`,
  );
}

function chainLabel(chains: Chain[], chainId: string | undefined): string {
  if (!chainId) return "";
  return chains.find((chain) => chain.id === chainId)?.name ?? chainId;
}

function formatTimestamp(value: string | undefined): string {
  if (!value) return "";
  const date = new Date(value);
  if (Number.isNaN(date.getTime())) return "";
  return date.toLocaleString(undefined, {
    month: "short",
    day: "numeric",
    hour: "2-digit",
    minute: "2-digit",
  });
}

function TransactionLinks({
  record,
  chains,
}: {
  record: SwapRecord;
  chains: Chain[];
}) {
  const links: { label: string; url: string }[] = [];
  const seen = new Set<string>();

  const add = (label: string, raw: string | null | undefined) => {
    const url = safeHttpUrl(raw ?? undefined);
    if (!url || seen.has(url)) return;
    seen.add(url);
    links.push({ label, url });
  };

  add(
    "Approval",
    explorerTxUrl(chains, record.from_chain_id, record.approval_tx_hash),
  );
  add(
    "Source tx",
    record.sending?.tx_link ??
      explorerTxUrl(
        chains,
        record.sending?.chain_id ?? record.from_chain_id,
        record.sending?.tx_hash ?? record.tx_hash,
      ),
  );
  add(
    "Destination tx",
    record.receiving?.tx_link ??
      explorerTxUrl(
        chains,
        record.receiving?.chain_id ?? record.to_chain_id,
        record.receiving?.tx_hash,
      ),
  );
  for (const link of record.explorer_urls ?? []) {
    add(link.description || "Explorer", link.url);
  }
  add("Recovery guide", record.diagnosis_url);

  if (links.length === 0) return null;

  return (
    <div className="mt-3 flex flex-wrap gap-x-4 gap-y-2">
      {links.map((link) => (
        <a
          key={`${link.label}:${link.url}`}
          href={link.url}
          target="_blank"
          rel="noreferrer"
          className="text-[11px] font-medium text-[var(--brand-accent)] underline decoration-[var(--brand-accent-border)] underline-offset-2 transition hover:opacity-80"
        >
          {link.label}
        </a>
      ))}
    </div>
  );
}

export default function TransactionHistory({
  records,
  loading,
  error,
  connectedAddress,
  chains,
  onRefresh,
  onRefreshStatus,
}: TransactionHistoryProps) {
  const [busyId, setBusyId] = useState<string | null>(null);
  const [actionError, setActionError] = useState<string | null>(null);

  const handleRefreshStatus = async (id: string) => {
    setBusyId(id);
    setActionError(null);
    try {
      await onRefreshStatus(id);
    } catch (err) {
      setActionError(
        err instanceof Error ? err.message : "Failed to refresh swap status",
      );
    } finally {
      setBusyId(null);
    }
  };

  return (
    <section className="mt-8 rounded-[28px] border border-white/10 bg-[#0b1220]/70 p-4 backdrop-blur-xl sm:p-5">
      <div className="flex flex-wrap items-center justify-between gap-3">
        <div>
          <h2 className="text-sm font-semibold text-white">Recent swaps</h2>
          <p className="mt-0.5 text-xs text-slate-500">
            Live status for swaps executed from this wallet
            {connectedAddress ? ` · ${shortAddress(connectedAddress)}` : ""}
          </p>
        </div>
        {connectedAddress ? (
          <button
            type="button"
            onClick={() => {
              setActionError(null);
              onRefresh();
            }}
            className="rounded-full border border-white/10 bg-white/[0.04] px-3 py-1.5 text-[11px] font-medium text-slate-300 transition hover:border-white/20 hover:bg-white/[0.08] hover:text-white focus:outline-none focus-visible:ring-2 focus-visible:ring-[var(--brand-accent-border-strong)]"
          >
            Refresh history
          </button>
        ) : null}
      </div>

      {!connectedAddress ? (
        <p className="mt-4 rounded-2xl border border-white/[0.06] bg-white/[0.02] px-4 py-5 text-center text-xs text-slate-500">
          Connect a wallet to view recent swaps and track cross-chain delivery.
        </p>
      ) : error ? (
        <div
          role="alert"
          className="mt-4 flex items-start justify-between gap-3 rounded-xl border border-rose-400/20 bg-rose-500/10 p-3 text-xs text-rose-200"
        >
          <span className="break-words">{error}</span>
          <button
            type="button"
            onClick={onRefresh}
            className="shrink-0 rounded-lg border border-rose-300/30 px-2 py-1 text-[11px] font-medium text-rose-100 transition hover:bg-rose-400/10"
          >
            Retry
          </button>
        </div>
      ) : loading && records.length === 0 ? (
        <div className="mt-4 space-y-3">
          {[0, 1].map((item) => (
            <div
              key={item}
              className="h-20 animate-pulse rounded-2xl border border-white/[0.05] bg-white/[0.03]"
            />
          ))}
        </div>
      ) : records.length === 0 ? (
        <p className="mt-4 rounded-2xl border border-white/[0.06] bg-white/[0.02] px-4 py-5 text-center text-xs text-slate-500">
          No swaps yet. Executed swaps appear here with cross-chain status and
          explorer links.
        </p>
      ) : (
        <div className="mt-4 space-y-3">
          {actionError ? (
            <p
              role="alert"
              className="rounded-xl border border-rose-400/20 bg-rose-500/10 px-3 py-2 text-xs text-rose-200"
            >
              {actionError}
            </p>
          ) : null}
          {records.map((record) => {
            const style = statusStyle(record.status);
            const fromChainName = chainLabel(chains, record.from_chain_id);
            const toChainName = chainLabel(chains, record.to_chain_id);
            const fromSymbol =
              record.from_token?.symbol ?? record.from_chain_id ?? "From";
            const toSymbol = record.to_token?.symbol ?? record.to_chain_id ?? "To";
            const fromAmount = formatAmount(record.amount_in, 6);
            const toAmount = formatAmount(record.amount_out, 6);
            const updated = formatTimestamp(record.updated_at);
            const created = formatTimestamp(record.created_at);
            const providerTool = record.tool || record.bridge;
            const showProviderTool = Boolean(
              providerTool &&
                providerTool.toLowerCase() !== record.provider.toLowerCase(),
            );

            return (
              <article
                key={record.id}
                className="rounded-2xl border border-white/[0.07] bg-white/[0.025] p-4"
              >
                <div className="flex flex-wrap items-start justify-between gap-3">
                  <div className="min-w-0">
                    <div className="flex flex-wrap items-center gap-2">
                      <span
                        className={`inline-flex items-center gap-1.5 rounded-full border px-2.5 py-0.5 text-[10px] font-medium ${style.badge}`}
                      >
                        <span
                          aria-hidden="true"
                          className={`h-1.5 w-1.5 rounded-full ${style.dot}`}
                        />
                        {style.label}
                      </span>
                      <span className="text-[11px] font-medium text-slate-300">
                        {providerLabel(record.provider)}
                      </span>
                      {showProviderTool ? (
                        <span className="truncate text-[11px] text-slate-500">
                          · {providerTool}
                        </span>
                      ) : null}
                      {isActive(record) ? (
                        <span className="text-[10px] text-[var(--brand-accent)] opacity-70">
                          auto-updating
                        </span>
                      ) : null}
                    </div>
                    <p className="mt-2 truncate text-sm font-semibold text-white">
                      {fromAmount} {fromSymbol}
                      <span className="mx-1.5 text-slate-600">→</span>
                      {toAmount} {toSymbol}
                    </p>
                    <p className="mt-1 text-[11px] text-slate-500">
                      {fromChainName || "Source"}
                      <span className="mx-1 text-slate-700">→</span>
                      {toChainName || "Destination"}
                      {created ? ` · ${created}` : ""}
                      {record.platform_fee_usd
                        ? ` · platform fee ${formatUsd(record.platform_fee_usd)}`
                        : ""}
                    </p>
                  </div>
                  <div className="flex shrink-0 items-center gap-2">
                    {updated ? (
                      <span className="text-[10px] text-slate-600">
                        Updated {updated}
                      </span>
                    ) : null}
                    {isActive(record) ? (
                      <button
                        type="button"
                        onClick={() => void handleRefreshStatus(record.id)}
                        disabled={busyId === record.id}
                        className="rounded-full border border-white/10 px-2.5 py-1 text-[10px] font-medium text-slate-300 transition hover:border-white/20 hover:text-white disabled:cursor-not-allowed disabled:opacity-50"
                      >
                        {busyId === record.id ? "Checking…" : "Check now"}
                      </button>
                    ) : null}
                  </div>
                </div>

                <p
                  className={`mt-3 text-xs leading-relaxed ${
                    record.status === "failed" ? "text-rose-200" : "text-slate-400"
                  }`}
                >
                  {statusDetail(record)}
                </p>
                {record.output?.amount ? (
                  <p className="mt-1 text-[11px] text-slate-500">
                    Received {formatAmount(record.output.amount, 6)}{" "}
                    {record.output.token_symbol ?? toSymbol}
                  </p>
                ) : null}
                <TransactionLinks record={record} chains={chains} />
              </article>
            );
          })}
        </div>
      )}
    </section>
  );
}
