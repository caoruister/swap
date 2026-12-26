"use client";

import { useMemo, useState, type FormEvent } from "react";
import {
  ApiError,
  createAdminAPIKey,
  createBenchmarkSample,
  deleteAdminAPIKey,
  getAdminAPIKeys,
  getAdminDirectOrders,
  getAdminUsage,
  getFunnel,
  getProviderHealth,
  getRevenue,
  getProviderScores,
} from "@/lib/api";
import type {
  APIKeyInfo,
  APIUsage,
  AdminDirectOrdersResponse,
  CreateAPIKeyResponse,
  FunnelResponse,
  ProviderHealthResponse,
  RevenueResponse,
  ProviderScoreItem,
  ProviderScoreResponse,
} from "@/types/api";

function adminErrorMessage(error: unknown): string {
  if (error instanceof ApiError) {
    if (error.status === 401) return "Invalid admin token.";
    if (error.status === 403) {
      return error.message || "Admin API is disabled. Set SWAP_ADMIN_TOKEN on the API server.";
    }
    return error.message;
  }
  return error instanceof Error ? error.message : "Request failed";
}

function formatTimestamp(value?: string): string {
  if (!value) return "—";
  const date = new Date(value);
  if (Number.isNaN(date.getTime())) return value;
  return date.toLocaleString(undefined, {
    year: "numeric",
    month: "short",
    day: "numeric",
    hour: "2-digit",
    minute: "2-digit",
  });
}

function limitLabel(rpm: number): string {
  return rpm > 0 ? `${rpm} req/min` : "Unlimited";
}

function formatLatency(seconds: number, count: number): string {
  if (!Number.isFinite(seconds) || !Number.isFinite(count) || count <= 0) {
    return "—";
  }
  const ms = (seconds / count) * 1000;
  if (ms < 1000) return `${Math.round(ms)} ms`;
  return `${(ms / 1000).toFixed(2)} s`;
}

function ratingBadgeClass(rating: string): string {
  switch (rating) {
    case "A":
      return "border-emerald-400/30 bg-emerald-400/10 text-emerald-300";
    case "B":
      return "border-sky-400/30 bg-sky-400/10 text-sky-300";
    case "C":
      return "border-amber-400/30 bg-amber-400/10 text-amber-300";
    case "D":
    case "E":
      return "border-rose-400/30 bg-rose-400/10 text-rose-300";
    case "disabled":
      return "border-rose-400/40 bg-rose-500/15 text-rose-200";
    default:
      return "border-white/10 bg-white/[0.04] text-slate-400";
  }
}

function ratingLabel(item: ProviderScoreItem): string {
  if (item.rating === "disabled") return "Disabled";
  if (!item.rated) return "Unrated";
  return item.rating;
}

const PRIMARY_BUTTON =
  "inline-flex items-center justify-center gap-2 rounded-xl border border-[var(--brand-accent-border)] bg-[var(--brand-accent-soft)] px-3.5 py-2 text-xs font-semibold text-[var(--brand-accent)] transition hover:bg-[var(--brand-accent-soft-strong)] focus:outline-none focus-visible:ring-2 focus-visible:ring-[var(--brand-accent-border-strong)] disabled:cursor-not-allowed disabled:opacity-50";

const SECONDARY_BUTTON =
  "inline-flex items-center justify-center rounded-xl border border-white/10 bg-white/[0.04] px-3 py-2 text-xs font-medium text-slate-300 transition hover:border-white/20 hover:bg-white/[0.08] hover:text-white focus:outline-none focus-visible:ring-2 focus-visible:ring-[var(--brand-accent-border-strong)] disabled:cursor-not-allowed disabled:opacity-50";

const INPUT_CLASS =
  "w-full rounded-xl border border-white/[0.08] bg-white/[0.03] px-3 py-2 text-xs text-slate-100 placeholder:text-slate-600 focus:border-[var(--brand-accent-border)] focus:outline-none";

export default function AdminConsole() {
  const [tokenInput, setTokenInput] = useState("");
  const [token, setToken] = useState("");
  const [unlocking, setUnlocking] = useState(false);
  const [authError, setAuthError] = useState<string | null>(null);

  const [keys, setKeys] = useState<APIKeyInfo[]>([]);
  const [keysLoading, setKeysLoading] = useState(false);
  const [keysError, setKeysError] = useState<string | null>(null);

  const [label, setLabel] = useState("");
  const [rpm, setRpm] = useState("");
  const [creating, setCreating] = useState(false);
  const [createError, setCreateError] = useState<string | null>(null);
  const [createdKey, setCreatedKey] = useState<CreateAPIKeyResponse | null>(null);
  const [copied, setCopied] = useState(false);

  const [revokeLabel, setRevokeLabel] = useState<string | null>(null);
  const [revoking, setRevoking] = useState<string | null>(null);
  const [revokeError, setRevokeError] = useState<string | null>(null);
  const [notice, setNotice] = useState<string | null>(null);

  const [usage, setUsage] = useState<APIUsage[]>([]);
  const [usageLoading, setUsageLoading] = useState(false);
  const [usageError, setUsageError] = useState<string | null>(null);
  const [usageScope, setUsageScope] = useState("");
  const [monthInput, setMonthInput] = useState("");

  const [providerHealth, setProviderHealth] = useState<ProviderHealthResponse | null>(
    null,
  );
  const [providersLoading, setProvidersLoading] = useState(false);
  const [providersError, setProvidersError] = useState<string | null>(null);
  const [providerScores, setProviderScores] = useState<ProviderScoreResponse | null>(null);
  const [scoresLoading, setScoresLoading] = useState(false);
  const [scoresError, setScoresError] = useState<string | null>(null);

  const [benchmarkWallet, setBenchmarkWallet] = useState("okx");
  const [benchmarkFromChain, setBenchmarkFromChain] = useState("bitcoin");
  const [benchmarkFromToken, setBenchmarkFromToken] = useState("BTC");
  const [benchmarkToChain, setBenchmarkToChain] = useState("tron");
  const [benchmarkToToken, setBenchmarkToToken] = useState("USDT");
  const [benchmarkAmount, setBenchmarkAmount] = useState("0.1");
  const [funnel, setFunnel] = useState<FunnelResponse | null>(null);
  const [funnelWindow, setFunnelWindow] = useState("24h");
  const [funnelLoading, setFunnelLoading] = useState(false);
  const [funnelError, setFunnelError] = useState<string | null>(null);
  const [revenue, setRevenue] = useState<RevenueResponse | null>(null);
  const [revenueWindow, setRevenueWindow] = useState("30d");
  const [revenueLoading, setRevenueLoading] = useState(false);
  const [revenueError, setRevenueError] = useState<string | null>(null);
  const [directOrders, setDirectOrders] = useState<AdminDirectOrdersResponse | null>(null);
  const [directOrdersWindow, setDirectOrdersWindow] = useState("7d");
  const [directOrdersStatus, setDirectOrdersStatus] = useState("expired");
  const [directOrdersLoading, setDirectOrdersLoading] = useState(false);
  const [directOrdersError, setDirectOrdersError] = useState<string | null>(null);
  const [benchmarkWalletAmount, setBenchmarkWalletAmount] = useState("");
  const [benchmarkSaving, setBenchmarkSaving] = useState(false);
  const [benchmarkError, setBenchmarkError] = useState<string | null>(null);
  const [benchmarkNotice, setBenchmarkNotice] = useState<string | null>(null);

  const activeLabels = useMemo(
    () => new Set(keys.map((item) => item.label)),
    [keys],
  );

  const totals = useMemo(
    () =>
      usage.reduce(
        (sum, item) => ({
          requests: sum.requests + item.requests,
          quotes: sum.quotes + item.quotes,
          builds: sum.builds + item.builds,
          errors: sum.errors + item.errors,
        }),
        { requests: 0, quotes: 0, builds: 0, errors: 0 },
      ),
    [usage],
  );

  const refreshKeys = async (activeToken: string) => {
    setKeysLoading(true);
    setKeysError(null);
    try {
      setKeys(await getAdminAPIKeys(activeToken));
    } catch (error) {
      setKeysError(adminErrorMessage(error));
    } finally {
      setKeysLoading(false);
    }
  };

  const refreshUsage = async (activeToken: string, month: string) => {
    setUsageLoading(true);
    setUsageError(null);
    try {
      const response = await getAdminUsage(activeToken, month.trim());
      setUsage(response.keys ?? []);
      setUsageScope(response.month ?? "");
    } catch (error) {
      setUsageError(adminErrorMessage(error));
    } finally {
      setUsageLoading(false);
    }
  };

  const refreshProviders = async () => {
    setProvidersLoading(true);
    setProvidersError(null);
    try {
      setProviderHealth(await getProviderHealth());
    } catch (error) {
      setProvidersError(adminErrorMessage(error));
    } finally {
      setProvidersLoading(false);
    }
    setScoresLoading(true);
    setScoresError(null);
    try {
      setProviderScores(await getProviderScores());
    } catch (error) {
      setScoresError(adminErrorMessage(error));
    } finally {
      setScoresLoading(false);
    }
  };

  const refreshFunnel = async (activeToken: string, window: string) => {
    setFunnelLoading(true);
    setFunnelError(null);
    try {
      setFunnel(await getFunnel(activeToken, window));
    } catch (error) {
      setFunnelError(adminErrorMessage(error));
    } finally {
      setFunnelLoading(false);
    }
  };

  const refreshRevenue = async (activeToken: string, window: string) => {
    setRevenueLoading(true);
    setRevenueError(null);
    try {
      setRevenue(await getRevenue(activeToken, window));
    } catch (error) {
      setRevenueError(adminErrorMessage(error));
    } finally {
      setRevenueLoading(false);
    }
  };

  const refreshDirectOrders = async (
    activeToken: string,
    window: string,
    status: string,
  ) => {
    setDirectOrdersLoading(true);
    setDirectOrdersError(null);
    try {
      setDirectOrders(
        await getAdminDirectOrders(activeToken, {
          window,
          status: status.trim() || undefined,
          limit: 25,
        }),
      );
    } catch (error) {
      setDirectOrdersError(adminErrorMessage(error));
    } finally {
      setDirectOrdersLoading(false);
    }
  };

  const handleUnlock = async (event: FormEvent<HTMLFormElement>) => {
    event.preventDefault();
    const candidate = tokenInput.trim();
    if (!candidate) {
      setAuthError("Enter the admin token to continue.");
      return;
    }
    setUnlocking(true);
    setAuthError(null);
    setNotice(null);
    try {
      const loadedKeys = await getAdminAPIKeys(candidate);
      setToken(candidate);
      setKeys(loadedKeys);
      setMonthInput("");
      await Promise.all([
        refreshUsage(candidate, ""),
        refreshProviders(),
        refreshFunnel(candidate, funnelWindow),
        refreshRevenue(candidate, revenueWindow),
        refreshDirectOrders(candidate, directOrdersWindow, directOrdersStatus),
      ]);
    } catch (error) {
      setAuthError(adminErrorMessage(error));
    } finally {
      setUnlocking(false);
    }
  };

  const handleLock = () => {
    setToken("");
    setTokenInput("");
    setKeys([]);
    setUsage([]);
    setUsageScope("");
    setMonthInput("");
    setProviderHealth(null);
    setProvidersError(null);
    setProviderScores(null);
    setScoresError(null);
    setBenchmarkWalletAmount("");
    setBenchmarkError(null);
    setBenchmarkNotice(null);
    setFunnel(null);
    setFunnelError(null);
    setRevenue(null);
    setRevenueError(null);
    setDirectOrders(null);
    setDirectOrdersError(null);
    setCreatedKey(null);
    setCopied(false);
    setCreateError(null);
    setKeysError(null);
    setUsageError(null);
    setRevokeError(null);
    setRevokeLabel(null);
    setAuthError(null);
    setNotice(null);
  };

  const handleCreate = async (event: FormEvent<HTMLFormElement>) => {
    event.preventDefault();
    setCreateError(null);
    setCopied(false);
    setNotice(null);
    const parsedRPM = rpm.trim() === "" ? 0 : Number(rpm.trim());
    if (!Number.isInteger(parsedRPM) || parsedRPM < 0 || parsedRPM > 1_000_000) {
      setCreateError("Rate limit must be a whole number between 0 and 1000000 (0 uses the server default).");
      return;
    }
    setCreating(true);
    try {
      const created = await createAdminAPIKey(token, {
        label: label.trim(),
        rate_limit_rpm: parsedRPM,
      });
      setCreatedKey(created);
      setLabel("");
      setRpm("");
      setKeys((current) =>
        [...current, created.api_key].sort((a, b) => a.label.localeCompare(b.label)),
      );
      setNotice(`Created API key "${created.api_key.label}".`);
    } catch (error) {
      setCreateError(adminErrorMessage(error));
    } finally {
      setCreating(false);
    }
  };

  const handleCopy = async () => {
    if (!createdKey) return;
    try {
      await navigator.clipboard.writeText(createdKey.key);
      setCopied(true);
    } catch {
      setCopied(false);
      setCreateError("Clipboard unavailable; select and copy the key manually.");
    }
  };

  const handleRevoke = async (targetLabel: string) => {
    setRevoking(targetLabel);
    setRevokeError(null);
    setNotice(null);
    try {
      await deleteAdminAPIKey(token, targetLabel);
      setKeys((current) => current.filter((item) => item.label !== targetLabel));
      setRevokeLabel(null);
      if (createdKey?.api_key.label === targetLabel) {
        setCreatedKey(null);
        setCopied(false);
      }
      setNotice(`Revoked API key "${targetLabel}". Historical usage is retained.`);
      await refreshUsage(token, usageScope);
    } catch (error) {
      setRevokeError(adminErrorMessage(error));
    } finally {
      setRevoking(null);
    }
  };

  const handleUsageSubmit = async (event: FormEvent<HTMLFormElement>) => {
    event.preventDefault();
    await refreshUsage(token, monthInput);
  };

  const handleAllTimeUsage = async () => {
    setMonthInput("");
    await refreshUsage(token, "");
  };

  const handleBenchmarkSubmit = async (event: FormEvent<HTMLFormElement>) => {
    event.preventDefault();
    setBenchmarkError(null);
    setBenchmarkNotice(null);
    const wallet = benchmarkWallet.trim();
    const fromChain = benchmarkFromChain.trim();
    const fromToken = benchmarkFromToken.trim();
    const toChain = benchmarkToChain.trim();
    const toToken = benchmarkToToken.trim();
    const amount = benchmarkAmount.trim();
    const walletAmountOut = benchmarkWalletAmount.trim();
    if (!wallet || !fromChain || !fromToken || !toChain || !toToken || !amount || !walletAmountOut) {
      setBenchmarkError("Fill in the wallet label, route, amount and observed wallet output.");
      return;
    }
    setBenchmarkSaving(true);
    try {
      const response = await createBenchmarkSample(token, {
        wallet,
        from_chain_id: fromChain,
        to_chain_id: toChain,
        from_token: fromToken,
        to_token: toToken,
        amount,
        wallet_amount_out: walletAmountOut,
        method: "manual",
      });
      const warningText =
        response.warnings && response.warnings.length > 0
          ? ` Warnings: ${response.warnings.join("; ")}`
          : "";
      setBenchmarkNotice(
        `Stored anonymous benchmark sample ${response.sample.id} for ${response.sample.wallet} ${response.sample.from_token} → ${response.sample.to_token}.${warningText}`,
      );
      setBenchmarkWalletAmount("");
    } catch (error) {
      setBenchmarkError(adminErrorMessage(error));
    } finally {
      setBenchmarkSaving(false);
    }
  };

  return (
    <div className="mt-6 space-y-5">
      <section className="rounded-[28px] border border-white/10 bg-[#0b1220]/80 p-4 shadow-[0_24px_80px_-28px_rgba(0,0,0,0.9)] backdrop-blur-xl sm:p-5">
        <h2 className="text-sm font-semibold text-white">Admin token</h2>
        <p className="mt-1 text-xs text-slate-500">
          Provide the server&apos;s <code className="font-mono text-slate-400">SWAP_ADMIN_TOKEN</code> to
          manage API keys and inspect usage. The token stays in this tab&apos;s memory and is sent as
          the <code className="font-mono text-slate-400">X-Admin-Token</code> header.
        </p>
        {token ? (
          <div className="mt-3 flex flex-wrap items-center justify-between gap-2 rounded-xl border border-emerald-400/20 bg-emerald-400/[0.06] px-3 py-2">
            <span className="text-xs text-emerald-200">Admin session unlocked</span>
            <button type="button" onClick={handleLock} className={SECONDARY_BUTTON}>
              Lock
            </button>
          </div>
        ) : (
          <form onSubmit={handleUnlock} className="mt-3 flex flex-col gap-2 sm:flex-row">
            <label htmlFor="admin-token" className="sr-only">
              Admin token
            </label>
            <input
              id="admin-token"
              type="password"
              autoComplete="off"
              spellCheck={false}
              value={tokenInput}
              onChange={(event) => setTokenInput(event.target.value)}
              placeholder="SWAP_ADMIN_TOKEN"
              className={INPUT_CLASS}
            />
            <button type="submit" disabled={unlocking} className={`${PRIMARY_BUTTON} shrink-0`}>
              {unlocking ? "Unlocking…" : "Unlock admin"}
            </button>
          </form>
        )}
        {authError ? (
          <p role="alert" className="mt-3 rounded-xl border border-rose-400/20 bg-rose-500/10 px-3 py-2 text-xs text-rose-200">
            {authError}
          </p>
        ) : null}
      </section>

      {token ? (
        <>
          {notice ? (
            <p role="status" className="rounded-xl border border-emerald-400/20 bg-emerald-400/[0.06] px-3 py-2 text-xs text-emerald-200">
              {notice}
            </p>
          ) : null}

          <section className="rounded-[28px] border border-white/10 bg-[#0b1220]/80 p-4 shadow-[0_24px_80px_-28px_rgba(0,0,0,0.9)] backdrop-blur-xl sm:p-5">
            <div className="flex flex-wrap items-start justify-between gap-3">
              <div>
                <h2 className="text-sm font-semibold text-white">API keys</h2>
                <p className="mt-0.5 text-xs text-slate-500">
                  Environment keys are read-only; managed keys are stored as SHA-256 hashes.
                </p>
              </div>
              <button
                type="button"
                onClick={() => void refreshKeys(token)}
                disabled={keysLoading}
                className={SECONDARY_BUTTON}
              >
                {keysLoading ? "Refreshing…" : "Refresh keys"}
              </button>
            </div>

            <form onSubmit={handleCreate} className="mt-4 grid grid-cols-1 gap-2 sm:grid-cols-[minmax(0,1fr)_10rem_auto]">
              <div>
                <label htmlFor="new-key-label" className="sr-only">
                  Key label
                </label>
                <input
                  id="new-key-label"
                  type="text"
                  autoComplete="off"
                  spellCheck={false}
                  value={label}
                  onChange={(event) => setLabel(event.target.value)}
                  placeholder="Label (optional, e.g. partner-acme)"
                  maxLength={64}
                  className={INPUT_CLASS}
                />
              </div>
              <div>
                <label htmlFor="new-key-rpm" className="sr-only">
                  Rate limit RPM
                </label>
                <input
                  id="new-key-rpm"
                  type="number"
                  min={0}
                  max={1000000}
                  step={1}
                  value={rpm}
                  onChange={(event) => setRpm(event.target.value)}
                  placeholder="Rate limit RPM (default)"
                  className={INPUT_CLASS}
                />
              </div>
              <button type="submit" disabled={creating} className={PRIMARY_BUTTON}>
                {creating ? "Creating…" : "Create key"}
              </button>
            </form>
            <p className="mt-2 text-[11px] text-slate-600">
              Leave rate limit empty or 0 to use the server default; allowed labels contain letters,
              digits, <code className="font-mono">-</code>, <code className="font-mono">_</code> and{" "}
              <code className="font-mono">.</code>.
            </p>
            {createError ? (
              <p role="alert" className="mt-3 rounded-xl border border-rose-400/20 bg-rose-500/10 px-3 py-2 text-xs text-rose-200">
                {createError}
              </p>
            ) : null}
            {keysError ? (
              <p role="alert" className="mt-3 rounded-xl border border-rose-400/20 bg-rose-500/10 px-3 py-2 text-xs text-rose-200">
                {keysError}
              </p>
            ) : null}
            {revokeError ? (
              <p role="alert" className="mt-3 rounded-xl border border-rose-400/20 bg-rose-500/10 px-3 py-2 text-xs text-rose-200">
                {revokeError}
              </p>
            ) : null}

            {createdKey ? (
              <div
                role="status"
                className="mt-4 rounded-2xl border border-[var(--brand-accent-border)] bg-[var(--brand-accent-soft)] p-4"
              >
                <p className="text-xs font-semibold text-[var(--brand-accent)]">
                  New API key: {createdKey.api_key.label}
                </p>
                <p className="mt-1 text-[11px] text-slate-300">{createdKey.warning}</p>
                <div className="mt-3 flex flex-col gap-2 sm:flex-row">
                  <code className="min-w-0 flex-1 break-all rounded-xl border border-white/10 bg-black/30 px-3 py-2 font-mono text-xs text-white">
                    {createdKey.key}
                  </code>
                  <div className="flex shrink-0 gap-2">
                    <button type="button" onClick={() => void handleCopy()} className={PRIMARY_BUTTON}>
                      {copied ? "Copied" : "Copy key"}
                    </button>
                    <button
                      type="button"
                      onClick={() => {
                        setCreatedKey(null);
                        setCopied(false);
                      }}
                      className={SECONDARY_BUTTON}
                    >
                      Dismiss
                    </button>
                  </div>
                </div>
              </div>
            ) : null}

            <div className="mt-4 divide-y divide-white/[0.06] border-t border-white/[0.06]">
              {keys.length === 0 ? (
                <p className="py-5 text-center text-xs text-slate-500">
                  {keysLoading ? "Loading API keys…" : "No API keys configured."}
                </p>
              ) : (
                keys.map((item) => (
                  <div
                    key={item.label}
                    className="flex flex-col gap-3 py-3 sm:flex-row sm:items-center sm:justify-between"
                  >
                    <div className="min-w-0">
                      <div className="flex flex-wrap items-center gap-2">
                        <span className="break-all font-mono text-sm text-white">
                          {item.label}
                        </span>
                        <span
                          className={`rounded-full border px-2 py-0.5 text-[10px] font-medium uppercase tracking-wide ${
                            item.source === "managed"
                              ? "border-[var(--brand-accent-border)] bg-[var(--brand-accent-soft)] text-[var(--brand-accent)]"
                              : "border-white/10 bg-white/[0.04] text-slate-400"
                          }`}
                        >
                          {item.source}
                        </span>
                      </div>
                      <p className="mt-1 text-[11px] text-slate-500">
                        Fingerprint{" "}
                        <span className="font-mono text-slate-300">{item.fingerprint}</span> · Limit{" "}
                        {limitLabel(item.rate_limit_rpm)}
                        {item.created_at ? ` · Created ${formatTimestamp(item.created_at)}` : ""}
                      </p>
                    </div>
                    <div className="flex shrink-0 items-center gap-2">
                      {item.source === "managed" ? (
                        revokeLabel === item.label ? (
                          <>
                            <button
                              type="button"
                              onClick={() => void handleRevoke(item.label)}
                              disabled={revoking === item.label}
                              aria-label={`Confirm revoke ${item.label}`}
                              className="rounded-xl border border-rose-400/30 bg-rose-500/10 px-3 py-2 text-xs font-medium text-rose-200 transition hover:bg-rose-500/20 focus:outline-none focus-visible:ring-2 focus-visible:ring-rose-300/50 disabled:cursor-not-allowed disabled:opacity-50"
                            >
                              {revoking === item.label ? "Revoking…" : "Confirm revoke"}
                            </button>
                            <button
                              type="button"
                              onClick={() => setRevokeLabel(null)}
                              disabled={revoking === item.label}
                              className={SECONDARY_BUTTON}
                            >
                              Cancel
                            </button>
                          </>
                        ) : (
                          <button
                            type="button"
                            onClick={() => {
                              setRevokeLabel(item.label);
                              setRevokeError(null);
                            }}
                            aria-label={`Revoke ${item.label}`}
                            className="rounded-xl border border-rose-400/20 bg-rose-500/[0.06] px-3 py-2 text-xs font-medium text-rose-200 transition hover:bg-rose-500/15 focus:outline-none focus-visible:ring-2 focus-visible:ring-rose-300/50"
                          >
                            Revoke
                          </button>
                        )
                      ) : (
                        <span className="text-[11px] text-slate-500">
                          Set via <code className="font-mono">SWAP_API_KEYS</code>
                        </span>
                      )}
                    </div>
                  </div>
                ))
              )}
            </div>
          </section>

          <section className="rounded-[28px] border border-white/10 bg-[#0b1220]/80 p-4 shadow-[0_24px_80px_-28px_rgba(0,0,0,0.9)] backdrop-blur-xl sm:p-5">
            <div className="flex flex-wrap items-start justify-between gap-3">
              <div>
                <h2 className="text-sm font-semibold text-white">Provider health</h2>
                <p className="mt-0.5 text-xs text-slate-500">
                  Configured v2 providers and observed quote, build and status calls.
                </p>
              </div>
              <button
                type="button"
                onClick={() => void refreshProviders()}
                disabled={providersLoading}
                className={SECONDARY_BUTTON}
              >
                {providersLoading ? "Refreshing…" : "Refresh providers"}
              </button>
            </div>

            {providersError ? (
              <p
                role="alert"
                className="mt-3 rounded-xl border border-rose-400/20 bg-rose-500/10 px-3 py-2 text-xs text-rose-200"
              >
                {providersError}
              </p>
            ) : null}

            {providerHealth ? (
              <>
                <div className="mt-3 flex flex-wrap gap-2 text-[11px] text-slate-400">
                  <span className="rounded-full border border-white/10 bg-white/[0.04] px-2.5 py-1">
                    Cross-chain:{" "}
                    {providerHealth.cross_chain_providers.length > 0
                      ? providerHealth.cross_chain_providers.join(", ")
                      : "none"}
                  </span>
                  <span className="rounded-full border border-white/10 bg-white/[0.04] px-2.5 py-1">
                    Same-chain:{" "}
                    {providerHealth.same_chain_providers.length > 0
                      ? providerHealth.same_chain_providers.join(", ")
                      : "none"}
                  </span>
                </div>

                {providerHealth.providers.length === 0 ? (
                  <p className="mt-4 rounded-2xl border border-white/[0.06] bg-white/[0.02] px-4 py-5 text-center text-xs text-slate-500">
                    No v2 providers configured.
                  </p>
                ) : (
                  <div className="mt-4 grid grid-cols-1 gap-3 lg:grid-cols-2">
                    {providerHealth.providers.map((provider) => {
                      const operations = Object.entries(provider.operations ?? {});
                      return (
                        <article
                          key={`${provider.kind}:${provider.name}`}
                          className="rounded-2xl border border-white/[0.07] bg-white/[0.025] p-3.5"
                        >
                          <div className="flex flex-wrap items-center gap-2">
                            <span className="font-mono text-sm font-semibold text-white">
                              {provider.name}
                            </span>
                            <span className="rounded-full border border-white/10 bg-white/[0.04] px-2 py-0.5 text-[10px] font-medium uppercase tracking-wide text-slate-400">
                              {provider.kind === "crosschain"
                                ? "Cross-chain"
                                : provider.kind === "same_chain"
                                  ? "Same-chain"
                                  : provider.kind === "direct"
                                    ? "Direct transfer"
                                    : provider.kind}
                            </span>
                            <span
                              className={`rounded-full border px-2 py-0.5 text-[10px] font-medium ${
                                provider.configured
                                  ? "border-emerald-400/20 bg-emerald-400/10 text-emerald-300"
                                  : "border-white/10 bg-white/[0.04] text-slate-400"
                              }`}
                            >
                              {provider.configured ? "Configured" : "Not configured"}
                            </span>
                          </div>

                          {operations.length === 0 ? (
                            <p className="mt-2 text-[11px] text-slate-500">
                              No observed calls yet.
                            </p>
                          ) : (
                            <div className="mt-3 overflow-x-auto rounded-xl border border-white/[0.06]">
                              <table className="w-full min-w-[22rem] text-left text-xs">
                                <thead className="border-b border-white/[0.06] bg-white/[0.02] text-[10px] uppercase tracking-wide text-slate-500">
                                  <tr>
                                    <th className="px-3 py-2 font-medium">Operation</th>
                                    <th className="px-3 py-2 font-medium">Requests</th>
                                    <th className="px-3 py-2 font-medium">Errors</th>
                                    <th className="px-3 py-2 font-medium">Avg latency</th>
                                  </tr>
                                </thead>
                                <tbody className="divide-y divide-white/[0.05]">
                                  {operations.map(([operation, stats]) => (
                                    <tr key={operation} className="text-slate-300">
                                      <td className="px-3 py-2 font-mono text-white">
                                        {operation}
                                      </td>
                                      <td className="px-3 py-2">{stats.requests}</td>
                                      <td
                                        className={
                                          stats.errors > 0
                                            ? "px-3 py-2 text-rose-300"
                                            : "px-3 py-2"
                                        }
                                      >
                                        {stats.errors}
                                      </td>
                                      <td className="px-3 py-2 text-slate-400">
                                        {formatLatency(
                                          stats.duration_sum_seconds,
                                          stats.duration_count,
                                        )}
                                      </td>
                                    </tr>
                                  ))}
                                </tbody>
                              </table>
                            </div>
                          )}
                        </article>
                      );
                    })}
                  </div>
                )}
              </>
            ) : providersLoading ? (
              <p className="mt-4 text-center text-xs text-slate-500">
                Loading provider health…
              </p>
            ) : null}
          </section>

          <section className="rounded-[28px] border border-white/10 bg-[#0b1220]/80 p-4 shadow-[0_24px_80px_-28px_rgba(0,0,0,0.9)] backdrop-blur-xl sm:p-5">
            <div>
              <h2 className="text-sm font-semibold text-white">Provider scores</h2>
              <p className="mt-0.5 text-xs text-slate-500">
                Evidence-based credit ratings from tracked swap outcomes, quote risk signals and
                API stability. Providers without enough real data stay unrated.
              </p>
            </div>

            {scoresError ? (
              <p
                role="alert"
                className="mt-3 rounded-xl border border-rose-400/20 bg-rose-500/10 px-3 py-2 text-xs text-rose-200"
              >
                {scoresError}
              </p>
            ) : null}

            {providerScores ? (
              <>
                <div className="mt-3 flex flex-wrap gap-2 text-[11px] text-slate-400">
                  <span className="rounded-full border border-white/10 bg-white/[0.04] px-2.5 py-1">
                    Weights: success{" "}
                    {Math.round(providerScores.weights.transaction_success * 100)}% · safety{" "}
                    {Math.round(providerScores.weights.safety * 100)}% · accuracy{" "}
                    {Math.round(providerScores.weights.output_accuracy * 100)}% · exceptions{" "}
                    {Math.round(providerScores.weights.exception_handling * 100)}% · speed{" "}
                    {Math.round(providerScores.weights.arrival_speed * 100)}% · stability{" "}
                    {Math.round(providerScores.weights.api_stability * 100)}%
                  </span>
                  <span className="rounded-full border border-white/10 bg-white/[0.04] px-2.5 py-1">
                    Rated coverage ≥{" "}
                    {providerScores.minimum_samples.rated_coverage_percent}%
                  </span>
                </div>

                {providerScores.providers.length === 0 ? (
                  <p className="mt-4 rounded-2xl border border-white/[0.06] bg-white/[0.02] px-4 py-5 text-center text-xs text-slate-500">
                    No providers to score.
                  </p>
                ) : (
                  <div className="mt-4 grid grid-cols-1 gap-3 lg:grid-cols-2">
                    {providerScores.providers.map((item) => (
                      <article
                        key={item.provider}
                        className="rounded-2xl border border-white/[0.07] bg-white/[0.025] p-3.5"
                      >
                        <div className="flex flex-wrap items-center gap-2">
                          <span className="font-mono text-sm font-semibold text-white">
                            {item.provider}
                          </span>
                          {item.kind ? (
                            <span className="rounded-full border border-white/10 bg-white/[0.04] px-2 py-0.5 text-[10px] font-medium uppercase tracking-wide text-slate-400">
                              {item.kind === "crosschain"
                                ? "Cross-chain"
                                : item.kind === "same_chain"
                                  ? "Same-chain"
                                  : item.kind === "direct"
                                    ? "Direct transfer"
                                    : item.kind}
                            </span>
                          ) : null}
                          <span
                            className={`rounded-full border px-2 py-0.5 text-[10px] font-semibold ${ratingBadgeClass(item.rating)}`}
                          >
                            {ratingLabel(item)}
                          </span>
                          {item.rated && item.score !== undefined ? (
                            <span className="text-xs text-slate-300">
                              Score {item.score.toFixed(1)}
                            </span>
                          ) : null}
                        </div>

                        <p className="mt-2 text-[11px] text-slate-500">
                          Coverage {item.coverage_percent.toFixed(0)}% · {item.quote_samples}{" "}
                          executable quotes · {item.tracked_swaps} tracked swaps (
                          {item.completed_swaps} completed, {item.failed_swaps} failed)
                        </p>
                        {item.reason ? (
                          <p className="mt-1 text-[11px] text-amber-200/80">{item.reason}</p>
                        ) : null}

                        <div className="mt-3 grid grid-cols-1 gap-1.5">
                          {item.dimensions.map((dim) => (
                            <div
                              key={dim.key}
                              className="flex items-center justify-between gap-3 rounded-lg border border-white/[0.05] bg-white/[0.02] px-2.5 py-1.5 text-[11px]"
                            >
                              <span className="min-w-0">
                                <span className="block truncate text-slate-300">
                                  {dim.label}
                                </span>
                                <span className="block truncate text-slate-600">
                                  {dim.detail || `${dim.samples} samples`}
                                </span>
                              </span>
                              <span className="shrink-0 text-right">
                                <span className="block font-mono text-slate-200">
                                  {dim.rated && dim.score !== undefined
                                    ? dim.score.toFixed(0)
                                    : "—"}
                                </span>
                                <span className="block text-[10px] text-slate-600">
                                  {Math.round(dim.weight * 100)}%
                                </span>
                              </span>
                            </div>
                          ))}
                        </div>
                      </article>
                    ))}
                  </div>
                )}
              </>
            ) : scoresLoading ? (
              <p className="mt-4 text-center text-xs text-slate-500">
                Loading provider scores…
              </p>
            ) : null}
          </section>

          <section className="rounded-[28px] border border-white/10 bg-[#0b1220]/80 p-4 shadow-[0_24px_80px_-28px_rgba(0,0,0,0.9)] backdrop-blur-xl sm:p-5">
            <div className="flex flex-wrap items-start justify-between gap-3">
              <div>
                <h2 className="text-sm font-semibold text-white">Swap funnel</h2>
                <p className="mt-0.5 text-xs text-slate-500">
                  Quote → route selected → signed or deposit seen → settled, plus wallet and
                  direct-transfer order outcomes for the selected window.
                </p>
              </div>
              <div className="flex flex-wrap items-center gap-2">
                {["24h", "7d", "30d", "all"].map((option) => (
                  <button
                    key={option}
                    type="button"
                    onClick={() => {
                      setFunnelWindow(option);
                      if (token) void refreshFunnel(token, option);
                    }}
                    className={option === funnelWindow ? PRIMARY_BUTTON : SECONDARY_BUTTON}
                  >
                    {option}
                  </button>
                ))}
                <button
                  type="button"
                  onClick={() => {
                    if (token) void refreshFunnel(token, funnelWindow);
                  }}
                  disabled={funnelLoading}
                  className={SECONDARY_BUTTON}
                >
                  {funnelLoading ? "Refreshing…" : "Refresh"}
                </button>
              </div>
            </div>

            {funnelError ? (
              <p
                role="alert"
                className="mt-3 rounded-xl border border-rose-400/20 bg-rose-500/10 px-3 py-2 text-xs text-rose-200"
              >
                {funnelError}
              </p>
            ) : null}

            {funnel ? (
              <>
                <div className="mt-3 flex flex-wrap gap-2 text-[11px] text-slate-400">
                  <span className="rounded-full border border-white/10 bg-white/[0.04] px-2.5 py-1">
                    Window {funnel.window}
                  </span>
                  <span className="rounded-full border border-white/10 bg-white/[0.04] px-2.5 py-1">
                    Generated {formatTimestamp(funnel.generated_at)}
                  </span>
                </div>
                {(funnel.warnings ?? []).length > 0 ? (
                  <p className="mt-2 text-[11px] text-amber-300">
                    {(funnel.warnings ?? []).join(" · ")}
                  </p>
                ) : null}
                <div className="mt-4 overflow-x-auto rounded-xl border border-white/[0.06]">
                  <table className="w-full min-w-[28rem] text-left text-xs">
                    <thead className="border-b border-white/[0.06] bg-white/[0.02] text-[10px] uppercase tracking-wide text-slate-500">
                      <tr>
                        <th className="px-3 py-2 font-medium">Stage</th>
                        <th className="px-3 py-2 font-medium">Wallet</th>
                        <th className="px-3 py-2 font-medium">Direct</th>
                        <th className="px-3 py-2 font-medium">Total</th>
                        <th className="px-3 py-2 font-medium">Conversion</th>
                      </tr>
                    </thead>
                    <tbody className="divide-y divide-white/[0.05]">
                      {funnel.stages.map((stage) => (
                        <tr key={stage.stage} className="text-slate-300">
                          <td className="px-3 py-2">
                            <span className="font-medium text-white">{stage.stage}</span>
                            <span className="ml-2 text-[10px] text-slate-500">{stage.label}</span>
                          </td>
                          <td className="px-3 py-2">{stage.wallet}</td>
                          <td className="px-3 py-2">{stage.direct}</td>
                          <td className="px-3 py-2">{stage.total}</td>
                          <td className="px-3 py-2">
                            {stage.conversion_percent ? `${stage.conversion_percent}%` : "—"}
                          </td>
                        </tr>
                      ))}
                    </tbody>
                  </table>
                </div>
                <div className="mt-3 grid grid-cols-1 gap-2 sm:grid-cols-2">
                  <div className="rounded-xl border border-white/[0.06] bg-white/[0.02] px-3 py-2 text-[11px] leading-relaxed text-slate-400">
                    <span className="font-medium text-slate-200">Wallet outcomes</span> · tracked{" "}
                    {funnel.wallet.tracked} · pending {funnel.wallet.pending} · done{" "}
                    {funnel.wallet.done} · failed {funnel.wallet.failed}
                  </div>
                  <div className="rounded-xl border border-white/[0.06] bg-white/[0.02] px-3 py-2 text-[11px] leading-relaxed text-slate-400">
                    <span className="font-medium text-slate-200">Direct outcomes</span> · orders{" "}
                    {funnel.direct.orders} · awaiting deposit {funnel.direct.awaiting_deposit} ·
                    expired unpaid {funnel.direct.expired_unpaid} · paid in progress{" "}
                    {funnel.direct.paid_in_progress} · completed {funnel.direct.completed} · failed{" "}
                    {funnel.direct.failed} · refunded {funnel.direct.refunded}
                  </div>
                </div>
              </>
            ) : funnelLoading ? (
              <p className="mt-4 text-center text-xs text-slate-500">Loading funnel…</p>
            ) : null}
          </section>

          <section className="rounded-[28px] border border-white/10 bg-[#0b1220]/80 p-4 shadow-[0_24px_80px_-28px_rgba(0,0,0,0.9)] backdrop-blur-xl sm:p-5">
            <div className="flex flex-wrap items-start justify-between gap-3">
              <div>
                <h2 className="text-sm font-semibold text-white">Platform fee revenue</h2>
                <p className="mt-0.5 text-xs text-slate-500">
                  Fees recorded from the quote that built each tracked wallet swap, plus direct
                  order volume and API usage. Pending fees cover swaps not settled yet.
                </p>
              </div>
              <div className="flex flex-wrap items-center gap-2">
                {["24h", "7d", "30d", "all"].map((option) => (
                  <button
                    key={option}
                    type="button"
                    onClick={() => {
                      setRevenueWindow(option);
                      if (token) void refreshRevenue(token, option);
                    }}
                    className={option === revenueWindow ? PRIMARY_BUTTON : SECONDARY_BUTTON}
                  >
                    {option}
                  </button>
                ))}
                <button
                  type="button"
                  onClick={() => {
                    if (token) void refreshRevenue(token, revenueWindow);
                  }}
                  disabled={revenueLoading}
                  className={SECONDARY_BUTTON}
                >
                  {revenueLoading ? "Refreshing…" : "Refresh"}
                </button>
              </div>
            </div>

            {revenueError ? (
              <p
                role="alert"
                className="mt-3 rounded-xl border border-rose-400/20 bg-rose-500/10 px-3 py-2 text-xs text-rose-200"
              >
                {revenueError}
              </p>
            ) : null}

            {revenue ? (
              <>
                <div className="mt-3 flex flex-wrap gap-2 text-[11px] text-slate-400">
                  <span className="rounded-full border border-white/10 bg-white/[0.04] px-2.5 py-1">
                    Window {revenue.window}
                  </span>
                  <span className="rounded-full border border-white/10 bg-white/[0.04] px-2.5 py-1">
                    Generated {formatTimestamp(revenue.generated_at)}
                  </span>
                  <span className="rounded-full border border-emerald-400/20 bg-emerald-400/10 px-2.5 py-1 text-emerald-200">
                    Settled fees ${revenue.totals.completed_fee_usd}
                  </span>
                  <span className="rounded-full border border-white/10 bg-white/[0.04] px-2.5 py-1">
                    Pending fees ${revenue.totals.pending_fee_usd}
                  </span>
                  <span className="rounded-full border border-white/10 bg-white/[0.04] px-2.5 py-1">
                    Wallet volume ${revenue.totals.completed_volume_usd}
                  </span>
                </div>
                {(revenue.warnings ?? []).length > 0 ? (
                  <p className="mt-2 text-[11px] text-amber-300">
                    {(revenue.warnings ?? []).join(" · ")}
                  </p>
                ) : null}
                <div className="mt-4 overflow-x-auto rounded-xl border border-white/[0.06]">
                  <table className="w-full min-w-[30rem] text-left text-xs">
                    <thead className="border-b border-white/[0.06] bg-white/[0.02] text-[10px] uppercase tracking-wide text-slate-500">
                      <tr>
                        <th className="px-3 py-2 font-medium">Wallet provider</th>
                        <th className="px-3 py-2 font-medium">Tracked</th>
                        <th className="px-3 py-2 font-medium">Settled</th>
                        <th className="px-3 py-2 font-medium">Volume</th>
                        <th className="px-3 py-2 font-medium">Settled fees</th>
                        <th className="px-3 py-2 font-medium">Pending fees</th>
                      </tr>
                    </thead>
                    <tbody className="divide-y divide-white/[0.05]">
                      {revenue.wallet.length === 0 ? (
                        <tr className="text-slate-500">
                          <td className="px-3 py-2" colSpan={6}>
                            No tracked wallet swaps in this window.
                          </td>
                        </tr>
                      ) : (
                        revenue.wallet.map((row) => (
                          <tr key={row.provider} className="text-slate-300">
                            <td className="px-3 py-2 font-medium text-white">{row.provider}</td>
                            <td className="px-3 py-2">
                              {row.tracked}
                              <span className="ml-1 text-[10px] text-slate-500">
                                ({row.completed} settled · {row.pending} pending · {row.failed} failed
                                {row.unpriced > 0 ? ` · ${row.unpriced} unpriced` : ""})
                              </span>
                            </td>
                            <td className="px-3 py-2">{row.completed}</td>
                            <td className="px-3 py-2">${row.completed_volume_usd}</td>
                            <td className="px-3 py-2 text-emerald-300">${row.completed_fee_usd}</td>
                            <td className="px-3 py-2">${row.pending_fee_usd}</td>
                          </tr>
                        ))
                      )}
                    </tbody>
                  </table>
                </div>
                <div className="mt-3 grid grid-cols-1 gap-2 sm:grid-cols-2">
                  <div className="rounded-xl border border-white/[0.06] bg-white/[0.02] px-3 py-2 text-[11px] leading-relaxed text-slate-400">
                    <span className="font-medium text-slate-200">Direct transfer</span> · orders{" "}
                    {revenue.direct.reduce((sum, row) => sum + row.orders, 0)} · settled{" "}
                    {revenue.totals.direct_completed_orders} · volume $
                    {revenue.totals.direct_completed_volume_usd}
                    {revenue.direct.length > 0
                      ? ` · ${revenue.direct
                          .map(
                            (row) =>
                              `${row.provider}${row.affiliate_configured ? "" : " (no affiliate)"}`,
                          )
                          .join(", ")}`
                      : ""}
                  </div>
                  <div className="rounded-xl border border-white/[0.06] bg-white/[0.02] px-3 py-2 text-[11px] leading-relaxed text-slate-400">
                    <span className="font-medium text-slate-200">API keys</span> · {revenue.api.keys}{" "}
                    keys · {revenue.api.requests} requests · {revenue.api.quotes} quotes ·{" "}
                    {revenue.api.builds} builds · {revenue.api.errors} errors
                  </div>
                </div>
                <div className="mt-3 flex flex-wrap gap-2 text-[11px] text-slate-400">
                  {revenue.fee_config
                    .filter((row) => row.fee_percent > 0 || row.referrer_configured)
                    .map((row) => (
                      <span
                        key={row.provider}
                        className="rounded-full border border-white/10 bg-white/[0.04] px-2.5 py-1"
                      >
                        {row.provider} {row.fee_percent}%{row.fee_side ? ` (${row.fee_side})` : ""}
                        {row.referrer_configured ? "" : " · no payout configured"}
                      </span>
                    ))}
                </div>
              </>
            ) : revenueLoading ? (
              <p className="mt-4 text-center text-xs text-slate-500">Loading revenue…</p>
            ) : null}
          </section>

          <section className="rounded-[28px] border border-white/10 bg-[#0b1220]/80 p-4 shadow-[0_24px_80px_-28px_rgba(0,0,0,0.9)] backdrop-blur-xl sm:p-5">
            <div className="flex flex-wrap items-start justify-between gap-3">
              <div>
                <h2 className="text-sm font-semibold text-white">Direct transfer orders</h2>
                <p className="mt-0.5 text-xs text-slate-500">
                  Deposit-address orders without wallet addresses. Expired test orders can be
                  removed with POST /v1/admin/direct/orders/purge.
                </p>
              </div>
              <div className="flex flex-wrap items-center gap-2">
                <select
                  aria-label="Direct order window"
                  value={directOrdersWindow}
                  onChange={(event) => {
                    const value = event.target.value;
                    setDirectOrdersWindow(value);
                    if (token) void refreshDirectOrders(token, value, directOrdersStatus);
                  }}
                  className={`${INPUT_CLASS} w-auto`}
                >
                  <option value="24h">Last 24h</option>
                  <option value="7d">Last 7d</option>
                  <option value="30d">Last 30d</option>
                  <option value="all">All</option>
                </select>
                <select
                  aria-label="Direct order status"
                  value={directOrdersStatus}
                  onChange={(event) => {
                    const value = event.target.value;
                    setDirectOrdersStatus(value);
                    if (token) void refreshDirectOrders(token, directOrdersWindow, value);
                  }}
                  className={`${INPUT_CLASS} w-auto`}
                >
                  <option value="">All statuses</option>
                  <option value="awaiting_deposit">Awaiting deposit</option>
                  <option value="expired">Expired</option>
                  <option value="completed">Completed</option>
                  <option value="failed">Failed</option>
                  <option value="refunded">Refunded</option>
                </select>
                <button
                  type="button"
                  onClick={() => {
                    if (token) {
                      void refreshDirectOrders(token, directOrdersWindow, directOrdersStatus);
                    }
                  }}
                  disabled={directOrdersLoading}
                  className={SECONDARY_BUTTON}
                >
                  {directOrdersLoading ? "Refreshing…" : "Refresh"}
                </button>
              </div>
            </div>

            {directOrdersError ? (
              <p
                role="alert"
                className="mt-3 rounded-xl border border-rose-400/20 bg-rose-500/10 px-3 py-2 text-xs text-rose-200"
              >
                {directOrdersError}
              </p>
            ) : null}

            {directOrders ? (
              <>
                <div className="mt-3 flex flex-wrap gap-2 text-[11px] text-slate-400">
                  <span className="rounded-full border border-white/10 bg-white/[0.04] px-2.5 py-1">
                    {directOrders.matched} matching / {directOrders.total} in {directOrders.window}
                  </span>
                  {Object.entries(directOrders.counts)
                    .sort(([a], [b]) => a.localeCompare(b))
                    .map(([status, count]) => (
                      <span
                        key={status}
                        className="rounded-full border border-white/10 bg-white/[0.04] px-2.5 py-1"
                      >
                        {status}: {count}
                      </span>
                    ))}
                </div>
                {directOrders.orders.length === 0 ? (
                  <p className="mt-4 rounded-2xl border border-white/[0.06] bg-white/[0.02] px-4 py-5 text-center text-xs text-slate-500">
                    No direct transfer orders match these filters.
                  </p>
                ) : (
                  <div className="mt-4 overflow-x-auto rounded-xl border border-white/[0.06]">
                    <table className="w-full min-w-[40rem] text-left text-xs">
                      <thead className="border-b border-white/[0.06] bg-white/[0.02] text-[10px] uppercase tracking-wide text-slate-500">
                        <tr>
                          <th className="px-3 py-2 font-medium">Created</th>
                          <th className="px-3 py-2 font-medium">Provider</th>
                          <th className="px-3 py-2 font-medium">Status</th>
                          <th className="px-3 py-2 font-medium">Route</th>
                          <th className="px-3 py-2 font-medium">Amounts</th>
                          <th className="px-3 py-2 font-medium">Expires</th>
                        </tr>
                      </thead>
                      <tbody className="divide-y divide-white/[0.05]">
                        {directOrders.orders.map((order) => (
                          <tr key={order.id} className="text-slate-300">
                            <td className="px-3 py-2">{formatTimestamp(order.created_at)}</td>
                            <td className="px-3 py-2">{order.provider}</td>
                            <td className="px-3 py-2">
                              {order.status}
                              {order.last_error ? (
                                <span
                                  className="ml-1 text-[10px] text-rose-300"
                                  title={order.last_error}
                                >
                                  ⚠
                                </span>
                              ) : null}
                            </td>
                            <td className="px-3 py-2">
                              {order.from_token} → {order.to_token}
                            </td>
                            <td className="px-3 py-2 font-mono">
                              {order.amount_in} → {order.amount_out}
                            </td>
                            <td className="px-3 py-2">
                              {order.expires_at ? formatTimestamp(order.expires_at) : "—"}
                            </td>
                          </tr>
                        ))}
                      </tbody>
                    </table>
                  </div>
                )}
              </>
            ) : directOrdersLoading ? (
              <p className="mt-4 text-center text-xs text-slate-500">
                Loading direct orders…
              </p>
            ) : null}
          </section>

          <section className="rounded-[28px] border border-white/10 bg-[#0b1220]/80 p-4 shadow-[0_24px_80px_-28px_rgba(0,0,0,0.9)] backdrop-blur-xl sm:p-5">
            <div className="flex flex-wrap items-start justify-between gap-3">
              <div>
                <h2 className="text-sm font-semibold text-white">Wallet benchmark capture</h2>
                <p className="mt-0.5 text-xs text-slate-500">
                  Record a wallet quote for the same pair and amount. The API fetches the current
                  SwapMesh wallet and direct quotes, stores an anonymous sample and publishes it
                  on the benchmark page.
                </p>
              </div>
              <a
                href="/benchmark"
                target="_blank"
                rel="noopener noreferrer"
                className={SECONDARY_BUTTON}
              >
                Open benchmark page
              </a>
            </div>

            <form
              onSubmit={handleBenchmarkSubmit}
              className="mt-4 grid grid-cols-1 gap-3 sm:grid-cols-2 lg:grid-cols-4"
            >
              <label className="block text-[11px] text-slate-500">
                Wallet label
                <input
                  type="text"
                  value={benchmarkWallet}
                  onChange={(event) => setBenchmarkWallet(event.target.value)}
                  placeholder="okx, metamask, trust, phantom"
                  className={`${INPUT_CLASS} mt-1`}
                />
              </label>
              <label className="block text-[11px] text-slate-500">
                From chain ID
                <input
                  type="text"
                  value={benchmarkFromChain}
                  onChange={(event) => setBenchmarkFromChain(event.target.value)}
                  placeholder="bitcoin"
                  className={`${INPUT_CLASS} mt-1`}
                />
              </label>
              <label className="block text-[11px] text-slate-500">
                From token
                <input
                  type="text"
                  value={benchmarkFromToken}
                  onChange={(event) => setBenchmarkFromToken(event.target.value)}
                  placeholder="BTC"
                  className={`${INPUT_CLASS} mt-1`}
                />
              </label>
              <label className="block text-[11px] text-slate-500">
                Amount
                <input
                  type="text"
                  inputMode="decimal"
                  value={benchmarkAmount}
                  onChange={(event) => setBenchmarkAmount(event.target.value)}
                  placeholder="0.1"
                  className={`${INPUT_CLASS} mt-1`}
                />
              </label>
              <label className="block text-[11px] text-slate-500">
                To chain ID
                <input
                  type="text"
                  value={benchmarkToChain}
                  onChange={(event) => setBenchmarkToChain(event.target.value)}
                  placeholder="tron"
                  className={`${INPUT_CLASS} mt-1`}
                />
              </label>
              <label className="block text-[11px] text-slate-500">
                To token
                <input
                  type="text"
                  value={benchmarkToToken}
                  onChange={(event) => setBenchmarkToToken(event.target.value)}
                  placeholder="USDT"
                  className={`${INPUT_CLASS} mt-1`}
                />
              </label>
              <label className="block text-[11px] text-slate-500">
                Observed wallet output
                <input
                  type="text"
                  inputMode="decimal"
                  value={benchmarkWalletAmount}
                  onChange={(event) => setBenchmarkWalletAmount(event.target.value)}
                  placeholder="e.g. 9842.5"
                  className={`${INPUT_CLASS} mt-1`}
                />
              </label>
              <div className="flex items-end">
                <button type="submit" disabled={benchmarkSaving} className={PRIMARY_BUTTON}>
                  {benchmarkSaving ? "Capturing…" : "Capture benchmark sample"}
                </button>
              </div>
            </form>

            {benchmarkError ? (
              <p
                role="alert"
                className="mt-3 rounded-xl border border-rose-400/20 bg-rose-500/10 px-3 py-2 text-xs text-rose-200"
              >
                {benchmarkError}
              </p>
            ) : null}
            {benchmarkNotice ? (
              <p className="mt-3 rounded-xl border border-emerald-400/20 bg-emerald-400/10 px-3 py-2 text-xs text-emerald-200">
                {benchmarkNotice}
              </p>
            ) : null}
          </section>

          <section className="rounded-[28px] border border-white/10 bg-[#0b1220]/80 p-4 shadow-[0_24px_80px_-28px_rgba(0,0,0,0.9)] backdrop-blur-xl sm:p-5">
            <div className="flex flex-wrap items-start justify-between gap-3">
              <div>
                <h2 className="text-sm font-semibold text-white">Usage</h2>
                <p className="mt-0.5 text-xs text-slate-500">
                  Scope: {usageScope ? usageScope : "All time"} · requests, quotes and builds per key
                </p>
              </div>
              <form onSubmit={handleUsageSubmit} className="flex flex-wrap items-center gap-2">
                <label htmlFor="usage-month" className="sr-only">
                  Usage month
                </label>
                <input
                  id="usage-month"
                  type="month"
                  value={monthInput}
                  onChange={(event) => setMonthInput(event.target.value)}
                  className={`${INPUT_CLASS} w-auto`}
                />
                <button type="submit" disabled={usageLoading} className={SECONDARY_BUTTON}>
                  Load month
                </button>
                <button
                  type="button"
                  onClick={() => void handleAllTimeUsage()}
                  disabled={usageLoading}
                  className={SECONDARY_BUTTON}
                >
                  All time
                </button>
                <button
                  type="button"
                  onClick={() => void refreshUsage(token, usageScope)}
                  disabled={usageLoading}
                  className={SECONDARY_BUTTON}
                >
                  {usageLoading ? "Refreshing…" : "Refresh usage"}
                </button>
              </form>
            </div>

            {usageError ? (
              <p role="alert" className="mt-3 rounded-xl border border-rose-400/20 bg-rose-500/10 px-3 py-2 text-xs text-rose-200">
                {usageError}
              </p>
            ) : null}

            <div className="mt-4 grid grid-cols-2 gap-3 sm:grid-cols-4">
              {[
                { label: "Requests", value: totals.requests },
                { label: "Quotes", value: totals.quotes },
                { label: "Builds", value: totals.builds },
                { label: "Errors", value: totals.errors },
              ].map((stat) => (
                <div
                  key={stat.label}
                  className="rounded-2xl border border-white/[0.07] bg-white/[0.025] p-3"
                >
                  <p className="text-[10px] font-medium uppercase tracking-[0.16em] text-slate-500">
                    {stat.label}
                  </p>
                  <p className="mt-1 text-lg font-semibold text-white">{stat.value}</p>
                </div>
              ))}
            </div>

            <div className="mt-4 overflow-x-auto rounded-2xl border border-white/[0.07]">
              <table className="w-full min-w-[36rem] text-left text-xs">
                <thead className="border-b border-white/[0.06] bg-white/[0.02] text-[10px] uppercase tracking-wide text-slate-500">
                  <tr>
                    <th className="px-3 py-2 font-medium">Key</th>
                    <th className="px-3 py-2 font-medium">Requests</th>
                    <th className="px-3 py-2 font-medium">Quotes</th>
                    <th className="px-3 py-2 font-medium">Builds</th>
                    <th className="px-3 py-2 font-medium">Errors</th>
                    <th className="px-3 py-2 font-medium">Limit</th>
                    <th className="px-3 py-2 font-medium">Last used</th>
                  </tr>
                </thead>
                <tbody className="divide-y divide-white/[0.05]">
                  {usage.length === 0 ? (
                    <tr>
                      <td colSpan={7} className="px-3 py-5 text-center text-slate-500">
                        {usageLoading ? "Loading usage…" : "No usage recorded for this scope."}
                      </td>
                    </tr>
                  ) : (
                    usage.map((item) => (
                      <tr key={item.label} className="text-slate-300">
                        <td className="max-w-[12rem] px-3 py-2 font-mono text-white">
                          <span className="block truncate">{item.label}</span>
                        </td>
                        <td className="px-3 py-2">{item.requests}</td>
                        <td className="px-3 py-2">{item.quotes}</td>
                        <td className="px-3 py-2">{item.builds}</td>
                        <td className={item.errors > 0 ? "px-3 py-2 text-rose-300" : "px-3 py-2"}>
                          {item.errors}
                        </td>
                        <td className="px-3 py-2">
                          {activeLabels.has(item.label)
                            ? limitLabel(item.rate_limit_rpm)
                            : "—"}
                        </td>
                        <td className="px-3 py-2 text-slate-500">
                          {formatTimestamp(item.last_used_at)}
                        </td>
                      </tr>
                    ))
                  )}
                </tbody>
              </table>
            </div>
          </section>
        </>
      ) : null}
    </div>
  );
}
