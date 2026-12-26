"use client";

import Link from "next/link";
import { useState } from "react";
import { useQuoteExpiry } from "@/hooks/useQuoteExpiry";
import { useLocale, useT } from "@/components/LocaleProvider";
import { useWallet } from "@/components/WalletProvider";
import { buildSwap, recordClientEvent, trackSwap } from "@/lib/api";
import { formatAmount, riskFlagsLabel, riskLabel } from "@/lib/format";
import {
  buildSolanaTransactionFromInstructions,
  serializeSolanaTransaction,
} from "@/lib/solana";
import type { MessageKey } from "@/lib/i18n";
import { walletErrorMessage, type WalletTxRequest } from "@/lib/wallet";
import type {
  Chain,
  Quote,
  QuoteRequest,
  RiskAssessment,
  SwapRecord,
  SwapTrackRequest,
  TransactionPayload,
} from "@/types/api";

type BuildStep =
  | "idle"
  | "building"
  | "switching"
  | "approving"
  | "confirming_approval"
  | "signing"
  | "confirming_swap"
  | "success";

const STEP_LABEL_KEYS: Record<BuildStep, MessageKey> = {
  idle: "exec.button.execute",
  building: "exec.step.building",
  switching: "exec.step.switching",
  approving: "exec.step.approving",
  confirming_approval: "exec.step.confirmingApproval",
  signing: "exec.step.signing",
  confirming_swap: "exec.step.confirmingSwap",
  success: "exec.step.success",
};

function toWalletTx(
  tx: TransactionPayload,
  sender: string,
): WalletTxRequest {
  if (!tx.to) {
    throw new Error("Transaction is missing a target address");
  }
  return {
    from: tx.from || sender,
    to: tx.to,
    data: tx.data,
    value: tx.value,
    gas: tx.gas_limit,
    gasPrice: tx.gas_price,
    maxFeePerGas: tx.max_fee_per_gas,
    maxPriorityFeePerGas: tx.max_priority_fee_per_gas,
  };
}

function explorerTxUrl(chain: Chain, hash: string): string | null {
  if (!chain.explorer_url) return null;
  return `${chain.explorer_url.replace(/\/$/, "")}/tx/${hash}`;
}

interface ExecuteSwapProps {
  quote: Quote;
  quoteRequest: QuoteRequest;
  fromChain: Chain;
  toChain: Chain;
  recipient: string;
  directHref?: string;
  onRefresh?: () => void;
  onTracked?: (record: SwapRecord) => void;
}

export default function ExecuteSwap({
  quote,
  quoteRequest,
  fromChain,
  toChain,
  recipient,
  directHref,
  onRefresh,
  onTracked,
}: ExecuteSwapProps) {
  const tr = useT();
  const locale = useLocale();
  const wallet = useWallet();
  const quoteExpiry = useQuoteExpiry(quote.expires_at);
  const [busy, setBusy] = useState(false);
  const [step, setStep] = useState<BuildStep>("idle");
  const [error, setError] = useState<string | null>(null);
  const [trackingError, setTrackingError] = useState<string | null>(null);
  const [pendingTrack, setPendingTrack] = useState<SwapTrackRequest | null>(null);
  const [trackingBusy, setTrackingBusy] = useState(false);
  const [buildRisk, setBuildRisk] = useState<RiskAssessment | null>(null);
  const [buildWarnings, setBuildWarnings] = useState<string[]>([]);
  const [approvalHash, setApprovalHash] = useState("");
  const [swapHash, setSwapHash] = useState("");

  const isJupiterSwap = quote.provider === "jupiter";
  const isSameChainDexSwap =
    quote.provider === "okx" || quote.provider === "paraswap";
  const sameChainDexLabel =
    quote.provider === "okx" ? "OKX" : "ParaSwap";
  const isSolanaSource = fromChain.family === "solana";
  const sameChain = fromChain.id === toChain.id;
  const providerSupported =
    quote.provider === "lifi" ||
    quote.provider === "rango" ||
    quote.provider === "bungee" ||
    quote.provider === "relay" ||
    isJupiterSwap ||
    isSameChainDexSwap;
  const sourceSupported = isJupiterSwap
    ? isSolanaSource && toChain.family === "solana" && sameChain
    : isSameChainDexSwap
      ? fromChain.family === "evm" && toChain.family === "evm" && sameChain
      : isSolanaSource
        ? quote.provider === "lifi" || quote.provider === "bungee"
        : fromChain.family === "evm";
  const sourceAddress = isSolanaSource ? wallet.solanaAddress : wallet.address;
  const walletConnecting = isSolanaSource
    ? wallet.solanaConnecting
    : wallet.connecting;

  const registerTracking = async (payload: SwapTrackRequest) => {
    setTrackingBusy(true);
    setTrackingError(null);
    try {
      const record = await trackSwap(payload);
      setPendingTrack(null);
      onTracked?.(record);
    } catch (trackErr) {
      setTrackingError(walletErrorMessage(trackErr));
    } finally {
      setTrackingBusy(false);
    }
  };

  const execute = async () => {
    if (!sourceAddress) {
      setError(tr(isSolanaSource ? "exec.err.connectSolana" : "exec.err.connect"));
      return;
    }
    if (!quote.executable) {
      setError(tr("exec.err.notExecutable"));
      return;
    }
    if (!providerSupported) {
      setError(tr("exec.err.providerUnsupported", { provider: quote.provider }));
      return;
    }
    if (!sourceSupported) {
      setError(
        tr(isJupiterSwap ? "exec.jupiterNeedsSolana" : "exec.evmOnly"),
      );
      return;
    }
    if (quoteExpiry.expired) {
      setError(tr("exec.expired"));
      return;
    }
    const trimmedRecipient =
      recipient.trim() ||
      (isJupiterSwap || isSameChainDexSwap ? sourceAddress : "");
    if (!trimmedRecipient) {
      setError(
        tr("exec.err.needRecipient", {
          target:
            toChain.family === "evm"
              ? tr("exec.err.recipientEvm")
              : ` ${toChain.name} `,
        }),
      );
      return;
    }
    if (isJupiterSwap && trimmedRecipient !== sourceAddress) {
      setError(tr("exec.err.jupiterRecipient"));
      return;
    }
    if (
      isSameChainDexSwap &&
      trimmedRecipient.toLowerCase() !== sourceAddress.toLowerCase()
    ) {
      setError(tr("exec.err.sameChainRecipient", { label: sameChainDexLabel }));
      return;
    }

    setBusy(true);
    setError(null);
    setTrackingError(null);
    setPendingTrack(null);
    setTrackingBusy(false);
    setBuildRisk(null);
    setBuildWarnings([]);
    setApprovalHash("");
    setSwapHash("");
    setStep("building");

    try {
      const built = await buildSwap({
        ...quoteRequest,
        provider: quote.provider,
        quote_id: quote.id,
        sender: sourceAddress,
        recipient: trimmedRecipient,
      });
      setBuildRisk(built.risk ?? null);
      setBuildWarnings(built.warnings ?? []);
      let approvalTxHash = "";
      let swapTxHash = "";

      if (isSolanaSource) {
        if (built.transaction.type !== "solana") {
          throw new Error("Provider did not return a Solana transaction");
        }
        if (
          built.transaction.chain_id &&
          built.transaction.chain_id !== fromChain.id
        ) {
          throw new Error("Provider transaction chain does not match the source chain");
        }
        let solanaTxBase64 = built.transaction.data ?? "";
        if (!solanaTxBase64 && (built.transaction.solana_instructions?.length ?? 0) > 0) {
          const builtTx = await buildSolanaTransactionFromInstructions({
            instructions: built.transaction.solana_instructions ?? [],
            lookupTables: built.transaction.solana_lookup_tables,
            signers: built.transaction.solana_signers,
            payer: sourceAddress,
          });
          solanaTxBase64 = serializeSolanaTransaction(builtTx.transaction);
        }
        if (!solanaTxBase64) {
          throw new Error("Provider transaction is missing Solana transaction data");
        }
        setStep("signing");
        swapTxHash = await wallet.sendSolanaTransaction(solanaTxBase64);
        setSwapHash(swapTxHash);
        setStep("confirming_swap");
        await wallet.waitForSolanaConfirmation(swapTxHash);
        setStep("success");
      } else {
        const chainId = fromChain.evm_chain_id ?? built.transaction.chain_id ?? "";
        if (!chainId) {
          throw new Error("Source chain id is missing");
        }
        if (built.transaction.chain_id && built.transaction.chain_id !== chainId) {
          throw new Error("Provider transaction chain does not match the source chain");
        }

        if (wallet.chainId !== chainId) {
          setStep("switching");
          await wallet.switchChain(chainId);
        }

        if (built.approval?.transaction) {
          setStep("approving");
          approvalTxHash = await wallet.sendTransaction(
            toWalletTx(built.approval.transaction, sourceAddress),
          );
          setApprovalHash(approvalTxHash);
          setStep("confirming_approval");
          const approvalReceipt = await wallet.waitForReceipt(approvalTxHash);
          if (approvalReceipt.status !== "0x1") {
            throw new Error("Approval transaction failed");
          }
        }

        setStep("signing");
        swapTxHash = await wallet.sendTransaction(
          toWalletTx(built.transaction, sourceAddress),
        );
        setSwapHash(swapTxHash);
        setStep("confirming_swap");
        const swapReceipt = await wallet.waitForReceipt(swapTxHash);
        if (swapReceipt.status !== "0x1") {
          throw new Error("Swap transaction failed");
        }
        setStep("success");
      }

      const trackPayload: SwapTrackRequest = {
        provider: built.provider || quote.provider,
        tx_hash: swapTxHash,
        approval_tx_hash: approvalTxHash || undefined,
        provider_request_id: built.provider_request_id,
        bridge: built.bridge,
        sender: sourceAddress,
        recipient: trimmedRecipient,
        from_chain_id: built.from_chain_id,
        to_chain_id: built.to_chain_id,
        from_token: built.from_token,
        to_token: built.to_token,
        amount_in: built.amount_in,
        amount_out: built.amount_out,
        amount_out_min: built.amount_out_min,
      };
      setPendingTrack(trackPayload);
      await registerTracking(trackPayload);
    } catch (err) {
      setError(walletErrorMessage(err));
      setStep("idle");
    } finally {
      setBusy(false);
    }
  };

  const handleClick = () => {
    if (!sourceAddress) {
      recordClientEvent("wallet_connect");
      if (isSolanaSource) {
        void wallet.connectSolana();
      } else {
        void wallet.connect();
      }
      return;
    }
    void execute();
  };

  const approvalUrl = approvalHash ? explorerTxUrl(fromChain, approvalHash) : null;
  const swapUrl = swapHash ? explorerTxUrl(fromChain, swapHash) : null;

  return (
    <div className="mt-4 rounded-2xl border border-white/[0.07] bg-white/[0.03] p-4">
      <div className="flex items-start justify-between gap-3">
        <div>
          <p className="text-xs font-medium uppercase tracking-[0.16em] text-slate-500">
            {tr("exec.title")}
          </p>
          <p className="mt-1 text-xs text-slate-400">
            {quote.executable
              ? `${quote.provider.toUpperCase()} · ${formatAmount(quote.amount_out, 6)} ${quote.to_token.symbol}`
              : tr("exec.notExecutable")}
          </p>
        </div>
        {sourceAddress ? (
          <span className="inline-flex items-center gap-1.5 rounded-full border border-emerald-400/20 bg-emerald-400/10 px-2.5 py-1 text-[10px] font-medium text-emerald-300">
            <span className="h-1.5 w-1.5 rounded-full bg-emerald-400" />
            {tr(isSolanaSource ? "exec.solanaConnected" : "exec.walletConnected")}
          </span>
        ) : null}
      </div>

      <button
        type="button"
        onClick={handleClick}
        disabled={
          busy ||
          (quoteExpiry.expired && Boolean(sourceAddress)) ||
          !quote.executable ||
          !providerSupported ||
          !sourceSupported
        }
        className="mt-3 flex w-full items-center justify-center gap-2 rounded-2xl border border-[var(--brand-accent-border)] bg-[var(--brand-accent-soft)] px-4 py-3 text-sm font-semibold text-[var(--brand-accent)] transition hover:bg-[var(--brand-accent-soft-strong)] focus:outline-none focus-visible:ring-2 focus-visible:ring-[var(--brand-accent-border-strong)] disabled:cursor-not-allowed disabled:opacity-50"
      >
        {busy ? (
          <>
            <span
              aria-hidden="true"
              className="h-4 w-4 animate-spin rounded-full border-2 border-[var(--brand-accent-border)] border-t-[var(--brand-accent)]"
            />
            {tr(STEP_LABEL_KEYS[step])}
          </>
        ) : !providerSupported || !sourceSupported ? (
          tr("exec.button.unavailable")
        ) : !sourceAddress ? (
          walletConnecting
            ? tr("wallet.connecting")
            : tr(isSolanaSource ? "exec.button.connectSolana" : "exec.button.connect")
        ) : (
          tr("exec.button.execute")
        )}
      </button>

      {!sourceAddress && directHref ? (
        <p className="mt-2 text-[11px] leading-relaxed text-slate-500">
          {tr("exec.directPrompt")}{" "}
          <Link
            href={directHref}
            className="text-slate-300 underline decoration-slate-600 underline-offset-2 transition hover:text-white"
          >
            {tr("exec.directLink")}
          </Link>
          {tr("exec.directAfter")}
        </p>
      ) : null}
      {!providerSupported ? (
        <p className="mt-2 text-[11px] text-slate-500">{tr("exec.providerUnsupported")}</p>
      ) : null}
      {!sourceSupported ? (
        <p className="mt-2 text-[11px] text-amber-300/80">
          {isJupiterSwap
            ? tr("exec.jupiterNeedsSolana")
            : isSolanaSource
              ? tr("exec.solanaProviders")
              : tr("exec.evmOnly")}
        </p>
      ) : null}
      {quoteExpiry.expired && !busy && step !== "success" ? (
        <div
          role="alert"
          className="mt-3 flex items-start justify-between gap-3 rounded-xl border border-amber-400/20 bg-amber-400/[0.08] px-3 py-2 text-xs leading-relaxed text-amber-200"
        >
          <span>{tr("exec.expired")}</span>
          {onRefresh ? (
            <button
              type="button"
              onClick={onRefresh}
              className="shrink-0 rounded-lg border border-amber-300/30 px-2 py-1 text-[11px] font-medium text-amber-100 transition hover:bg-amber-400/10"
            >
              {tr("exec.refresh")}
            </button>
          ) : null}
        </div>
      ) : null}
      {providerSupported && sourceSupported && sourceAddress && !recipient.trim() ? (
        <p className="mt-2 text-[11px] text-amber-300/80">{tr("exec.needRecipient")}</p>
      ) : null}
      {buildRisk && buildRisk.level !== "low" ? (
        <p
          className={`mt-2 rounded-xl border px-3 py-2 text-[11px] leading-relaxed ${
            buildRisk.level === "high"
              ? "border-rose-400/20 bg-rose-500/10 text-rose-200"
              : "border-amber-400/20 bg-amber-400/[0.08] text-amber-200"
          }`}
        >
          {riskLabel(buildRisk.level, locale)}
          {riskFlagsLabel(buildRisk.flags, locale)
            ? ` · ${riskFlagsLabel(buildRisk.flags, locale)}`
            : ""}
        </p>
      ) : null}

      {buildWarnings.length > 0 ? (
        <ul
          role="status"
          className="mt-2 list-disc space-y-1 rounded-xl border border-amber-400/15 bg-amber-400/[0.06] px-4 py-2 text-[11px] leading-relaxed text-amber-200/80"
        >
          {buildWarnings.map((warning) => (
            <li key={warning}>{warning}</li>
          ))}
        </ul>
      ) : null}

      {error ? (
        <p
          role="alert"
          className="mt-3 rounded-xl border border-rose-400/20 bg-rose-500/10 px-3 py-2 text-xs leading-relaxed text-rose-200"
        >
          {error}
        </p>
      ) : null}

      {approvalHash ? (
        <p className="mt-2 break-all text-[11px] text-slate-400">
          {tr("exec.tx.approval")}{" "}
          {approvalUrl ? (
            <a
              href={approvalUrl}
              target="_blank"
              rel="noreferrer"
              className="font-mono text-[var(--brand-accent)] transition hover:opacity-80"
            >
              {approvalHash}
            </a>
          ) : (
            <span className="font-mono text-slate-300">{approvalHash}</span>
          )}
        </p>
      ) : null}

      {swapHash ? (
        <p className="mt-1 break-all text-[11px] text-slate-400">
          {tr("exec.tx.swap")}{" "}
          {swapUrl ? (
            <a
              href={swapUrl}
              target="_blank"
              rel="noreferrer"
              className="font-mono text-[var(--brand-accent)] transition hover:opacity-80"
            >
              {swapHash}
            </a>
          ) : (
            <span className="font-mono text-slate-300">{swapHash}</span>
          )}
        </p>
      ) : null}

      {step === "success" ? (
        <p
          role="status"
          className="mt-3 rounded-xl border border-emerald-400/20 bg-emerald-400/[0.08] px-3 py-2 text-xs leading-relaxed text-emerald-200"
        >
          {isSolanaSource && sameChain
            ? tr("exec.success.solana")
            : tr("exec.success.crossChain")}
        </p>
      ) : null}

      {trackingError ? (
        <div
          role="alert"
          className="mt-2 flex items-start justify-between gap-3 rounded-xl border border-amber-400/20 bg-amber-400/[0.08] px-3 py-2 text-xs leading-relaxed text-amber-200"
        >
          <span className="break-words">
            {tr("exec.trackingFailed", { error: trackingError })}
          </span>
          {pendingTrack ? (
            <button
              type="button"
              onClick={() => void registerTracking(pendingTrack)}
              disabled={trackingBusy}
              className="shrink-0 rounded-lg border border-amber-300/30 px-2 py-1 text-[11px] font-medium text-amber-100 transition hover:bg-amber-400/10 disabled:cursor-not-allowed disabled:opacity-50"
            >
              {trackingBusy ? tr("exec.tracking.retrying") : tr("exec.tracking.retry")}
            </button>
          ) : null}
        </div>
      ) : null}

      <p className="mt-3 text-[11px] leading-relaxed text-slate-600">
        {tr("exec.disclaimer")}
      </p>
    </div>
  );
}
