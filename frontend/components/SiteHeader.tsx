"use client";

import Link from "next/link";
import { Suspense, useEffect, useRef, useState } from "react";
import LocaleSwitch from "@/components/LocaleSwitch";
import { useLocale, useT } from "@/components/LocaleProvider";
import { useWallet } from "@/components/WalletProvider";
import { WalletIcon } from "@/components/icons";
import { recordClientEvent } from "@/lib/api";
import { shortAddress } from "@/lib/format";
import { localizedHref, type MessageKey } from "@/lib/i18n";
import BrandMark from "@/components/BrandMark";
import { DEFAULT_BRAND_LOGO, DEFAULT_BRAND_NAME } from "@/lib/brand";
import { getSolanaProvider } from "@/lib/solana";
import { chainNameFromId, getEthereumProvider } from "@/lib/wallet";

const MOBILE_NAV_LINKS: ReadonlyArray<{ href: string; label: MessageKey }> = [
  { href: "/swap", label: "nav.swapRoutes" },
  { href: "/direct", label: "nav.direct" },
  { href: "/bridge", label: "nav.bridgeRoutes" },
  { href: "/coins", label: "nav.coins" },
  { href: "/providers", label: "nav.providers" },
  { href: "/benchmark", label: "nav.benchmark" },
];

export default function SiteHeader() {
  const tr = useT();
  const locale = useLocale();
  const switchFallbackHref = locale === "zh" ? "/" : "/zh";
  const {
    address,
    chainId,
    connecting,
    error,
    evmWalletKind,
    evmWalletConnectConnecting,
    walletConnectEnabled,
    connect,
    connectWalletConnectEvm,
    cancelEvmWalletConnect,
    disconnect,
    clearError,
    solanaAddress,
    solanaConnecting,
    solanaError,
    solanaWalletKind,
    connectSolana,
    connectSolanaWalletConnect,
    cancelSolanaWalletConnect,
    disconnectSolana,
  } = useWallet();
  const [menuOpen, setMenuOpen] = useState(false);
  const menuRef = useRef<HTMLDivElement>(null);
  const activeAddress = address ?? solanaAddress;
  const activeConnecting = connecting || solanaConnecting;
  const activeError = error ?? solanaError;
  const panelOpen = menuOpen || Boolean(activeError);

  useEffect(() => {
    if (!panelOpen) return;
    function closePanel() {
      setMenuOpen(false);
      clearError();
    }
    function handlePointerDown(event: PointerEvent) {
      if (!menuRef.current?.contains(event.target as Node)) {
        closePanel();
      }
    }
    function handleKeyDown(event: KeyboardEvent) {
      if (event.key === "Escape") closePanel();
    }
    document.addEventListener("pointerdown", handlePointerDown);
    document.addEventListener("keydown", handleKeyDown);
    return () => {
      document.removeEventListener("pointerdown", handlePointerDown);
      document.removeEventListener("keydown", handleKeyDown);
    };
  }, [panelOpen, clearError]);

  const handlePrimaryClick = () => {
    if (activeAddress) {
      setMenuOpen((current) => !current);
      return;
    }
    recordClientEvent("wallet_connect");
    clearError();
    const hasEvm = Boolean(getEthereumProvider());
    const hasSolana = Boolean(getSolanaProvider());
    if (walletConnectEnabled || (hasEvm && hasSolana)) {
      setMenuOpen(true);
      return;
    }
    if (hasSolana) {
      void connectSolana();
      return;
    }
    void connect();
  };

  return (
    <header className="pt-5">
    <div className="mx-auto flex w-full max-w-6xl items-center justify-between gap-4 px-4 sm:px-6">
      <Link
        href={localizedHref(locale, "/")}
        className="flex items-center gap-3 rounded-xl focus:outline-none focus-visible:ring-2 focus-visible:ring-[var(--brand-accent-border-strong)]"
      >
        <BrandMark logo={DEFAULT_BRAND_LOGO} name={DEFAULT_BRAND_NAME} />
        <span className="leading-tight">
          <span className="block text-base font-semibold tracking-tight text-white">
            {DEFAULT_BRAND_NAME}
          </span>
          <span className="block text-[11px] text-slate-500">
            {tr("brand.subtitle")}
          </span>
        </span>
      </Link>

      <div className="flex items-center gap-2">
        <Link
          href={localizedHref(locale, "/swap")}
          className="hidden rounded-full border border-white/10 bg-white/[0.03] px-3 py-2 text-xs font-medium text-slate-300 transition hover:border-white/20 hover:text-white sm:inline-flex"
        >
          {tr("nav.routes")}
        </Link>
        <Link
          href={localizedHref(locale, "/coins")}
          className="hidden rounded-full border border-white/10 bg-white/[0.03] px-3 py-2 text-xs font-medium text-slate-300 transition hover:border-white/20 hover:text-white sm:inline-flex"
        >
          {tr("nav.coins")}
        </Link>
        <Link
          href={localizedHref(locale, "/direct")}
          className="hidden rounded-full border border-white/10 bg-white/[0.03] px-3 py-2 text-xs font-medium text-slate-300 transition hover:border-white/20 hover:text-white sm:inline-flex"
        >
          {tr("nav.direct")}
        </Link>
        <Link
          href={localizedHref(locale, "/benchmark")}
          className="hidden rounded-full border border-white/10 bg-white/[0.03] px-3 py-2 text-xs font-medium text-slate-300 transition hover:border-white/20 hover:text-white md:inline-flex"
        >
          {tr("nav.benchmark")}
        </Link>
        <Suspense
          fallback={
            <Link
              href={switchFallbackHref}
              aria-label={tr("lang.switchAria")}
              className="hidden rounded-full border border-white/10 bg-white/[0.03] px-3 py-2 text-xs font-medium text-slate-300 transition hover:border-white/20 hover:text-white sm:inline-flex"
            >
              {tr("lang.switch")}
            </Link>
          }
        >
          <LocaleSwitch className="hidden rounded-full border border-white/10 bg-white/[0.03] px-3 py-2 text-xs font-medium text-slate-300 transition hover:border-white/20 hover:text-white sm:inline-flex" />
        </Suspense>
        <div ref={menuRef} className="relative">
        <button
          type="button"
          aria-expanded={panelOpen}
          onClick={handlePrimaryClick}
          className="inline-flex max-w-[15rem] items-center gap-2 rounded-full border border-white/15 bg-white/[0.05] px-4 py-2 text-sm font-medium text-white transition hover:border-[var(--brand-accent-border)] hover:bg-white/[0.09] focus:outline-none focus-visible:ring-2 focus-visible:ring-[var(--brand-accent-border-strong)]"
        >
          {activeAddress ? (
            <span aria-hidden="true" className="h-2 w-2 shrink-0 rounded-full bg-emerald-400" />
          ) : (
            <WalletIcon className="h-4 w-4 shrink-0" />
          )}
          <span className="truncate">
            {activeConnecting
              ? tr("wallet.connecting")
              : activeAddress
                ? shortAddress(activeAddress)
                : tr("wallet.connect")}
          </span>
          {address && chainId ? (
            <span className="hidden truncate text-xs text-slate-400 sm:inline">
              · {chainNameFromId(chainId)}
            </span>
          ) : solanaAddress ? (
            <span className="hidden truncate text-xs text-slate-400 sm:inline">
              · Solana
            </span>
          ) : null}
        </button>

        {panelOpen ? (
          <div
            role="status"
            className="absolute right-0 z-50 mt-2 max-h-[75vh] w-80 overflow-y-auto rounded-2xl border border-white/10 bg-[#0b1324] p-3 text-xs leading-relaxed text-slate-300 shadow-2xl shadow-black/60"
          >
            {activeError ? (
              <div className={activeAddress ? "mb-3" : ""}>
                <p className="font-medium text-rose-200">{activeError}</p>
                <div className="mt-2 flex flex-wrap gap-2">
                  {!address ? (
                    <button
                      type="button"
                      onClick={() => {
                        clearError();
                        void connect();
                      }}
                      className="rounded-lg border border-white/15 px-2.5 py-1.5 text-[11px] font-medium text-white transition hover:bg-white/[0.06]"
                    >
                      {tr("wallet.tryEvm")}
                    </button>
                  ) : null}
                  {!solanaAddress ? (
                    <button
                      type="button"
                      onClick={() => {
                        clearError();
                        void connectSolana();
                      }}
                      className="rounded-lg border border-white/15 px-2.5 py-1.5 text-[11px] font-medium text-white transition hover:bg-white/[0.06]"
                    >
                      {tr("wallet.trySolana")}
                    </button>
                  ) : null}
                </div>
              </div>
            ) : null}

            {address ? (
              <div className="rounded-xl border border-white/[0.07] bg-white/[0.03] p-2.5">
                <div className="flex items-center justify-between gap-2">
                  <p className="text-[11px] uppercase tracking-[0.16em] text-slate-500">
                    {tr("wallet.connectedEvm")}
                  </p>
                  <span className="rounded-full border border-white/10 px-2 py-0.5 text-[10px] text-slate-400">
                    {evmWalletKind === "walletconnect"
                    ? tr("wallet.sourceWalletConnect")
                    : tr("wallet.sourceBrowser")}
                  </span>
                </div>
                <p className="mt-1 break-all font-mono text-[11px] text-slate-200">
                  {address}
                </p>
                <p className="mt-1 text-[11px] text-slate-500">
                  {chainNameFromId(chainId)}
                </p>
                <button
                  type="button"
                  onClick={() => {
                    disconnect();
                    setMenuOpen(false);
                  }}
                  className="mt-3 w-full rounded-lg border border-white/15 px-2.5 py-1.5 text-[11px] font-medium text-slate-200 transition hover:bg-white/[0.06]"
                >
                  {tr("wallet.disconnectEvm")}
                </button>
              </div>
            ) : null}

            {solanaAddress ? (
              <div
                className={`rounded-xl border border-white/[0.07] bg-white/[0.03] p-2.5 ${
                  address ? "mt-2" : ""
                }`}
              >
                <div className="flex items-center justify-between gap-2">
                  <p className="text-[11px] uppercase tracking-[0.16em] text-slate-500">
                    {tr("wallet.connectedSolana")}
                  </p>
                  <span className="rounded-full border border-white/10 px-2 py-0.5 text-[10px] text-slate-400">
                    {solanaWalletKind === "walletconnect"
                    ? tr("wallet.sourceWalletConnect")
                    : tr("wallet.sourceBrowser")}
                  </span>
                </div>
                <p className="mt-1 break-all font-mono text-[11px] text-slate-200">
                  {solanaAddress}
                </p>
                <button
                  type="button"
                  onClick={() => {
                    disconnectSolana();
                    setMenuOpen(false);
                  }}
                  className="mt-3 w-full rounded-lg border border-white/15 px-2.5 py-1.5 text-[11px] font-medium text-slate-200 transition hover:bg-white/[0.06]"
                >
                  {tr("wallet.disconnectSolana")}
                </button>
              </div>
            ) : null}

            {!address ? (
              <div className={`space-y-2 ${solanaAddress && !address ? "mt-2" : ""}`}>
                <p className="text-[11px] uppercase tracking-[0.16em] text-slate-500">
                  {tr("wallet.connectEvm")}
                </p>
                {Boolean(getEthereumProvider()) || !walletConnectEnabled ? (
                  <button
                    type="button"
                    onClick={() => {
                      clearError();
                      void connect();
                    }}
                    className="w-full rounded-lg border border-white/15 px-2.5 py-1.5 text-[11px] font-medium text-white transition hover:bg-white/[0.06]"
                  >
                    {getEthereumProvider()
                      ? tr("wallet.connectEvmBrowser")
                      : tr("wallet.connectEvmWallet")}
                  </button>
                ) : null}
                {walletConnectEnabled ? (
                  <button
                    type="button"
                    onClick={() => {
                      clearError();
                      void connectWalletConnectEvm();
                    }}
                    disabled={evmWalletConnectConnecting}
                    className="w-full rounded-lg border border-[var(--brand-accent-border)] bg-[var(--brand-accent-soft)] px-2.5 py-1.5 text-[11px] font-medium text-[var(--brand-accent)] transition hover:bg-[var(--brand-accent-soft-strong)] disabled:cursor-not-allowed disabled:opacity-50"
                  >
                    {tr("wallet.connectEvmWalletConnect")}
                  </button>
                ) : null}
                {evmWalletConnectConnecting ? (
                  <button
                    type="button"
                    onClick={() => {
                      cancelEvmWalletConnect();
                      clearError();
                    }}
                    className="w-full rounded-lg border border-rose-400/30 bg-rose-400/10 px-2.5 py-1.5 text-[11px] font-medium text-rose-200 transition hover:bg-rose-400/20"
                  >
                    {tr("wallet.cancelEvmWalletConnect")}
                  </button>
                ) : null}
              </div>
            ) : null}

            {!solanaAddress ? (
              <div className={`space-y-2 ${!address ? "mt-3" : "mt-2"}`}>
                <p className="text-[11px] uppercase tracking-[0.16em] text-slate-500">
                  {tr("wallet.connectSolana")}
                </p>
                {Boolean(getSolanaProvider()) || !walletConnectEnabled ? (
                  <button
                    type="button"
                    onClick={() => {
                      clearError();
                      void connectSolana();
                    }}
                    className="w-full rounded-lg border border-white/15 px-2.5 py-1.5 text-[11px] font-medium text-white transition hover:bg-white/[0.06]"
                  >
                    {getSolanaProvider()
                      ? tr("wallet.connectSolanaBrowser")
                      : tr("wallet.connectSolanaWallet")}
                  </button>
                ) : null}
                {walletConnectEnabled ? (
                  <button
                    type="button"
                    onClick={() => {
                      clearError();
                      void connectSolanaWalletConnect();
                    }}
                    disabled={solanaConnecting}
                    className="w-full rounded-lg border border-[var(--brand-accent-border)] bg-[var(--brand-accent-soft)] px-2.5 py-1.5 text-[11px] font-medium text-[var(--brand-accent)] transition hover:bg-[var(--brand-accent-soft-strong)] disabled:cursor-not-allowed disabled:opacity-50"
                  >
                    {tr("wallet.connectSolanaWalletConnect")}
                  </button>
                ) : null}
                {solanaConnecting ? (
                  <button
                    type="button"
                    onClick={() => {
                      cancelSolanaWalletConnect();
                      clearError();
                    }}
                    className="w-full rounded-lg border border-rose-400/30 bg-rose-400/10 px-2.5 py-1.5 text-[11px] font-medium text-rose-200 transition hover:bg-rose-400/20"
                  >
                    {tr("wallet.cancelSolanaWalletConnect")}
                  </button>
                ) : null}
              </div>
            ) : null}
          </div>
        ) : null}
        </div>
      </div>
    </div>
      <nav
        aria-label="Sections"
        className="mx-auto mt-3 flex w-full max-w-6xl gap-2 overflow-x-auto px-4 sm:hidden"
      >
        {MOBILE_NAV_LINKS.map((item) => (
          <Link
            key={item.href}
            href={localizedHref(locale, item.href)}
            className="shrink-0 rounded-full border border-white/10 bg-white/[0.03] px-3 py-1.5 text-xs font-medium text-slate-300 transition hover:border-white/20 hover:text-white"
          >
            {tr(item.label)}
          </Link>
        ))}
        <Suspense
          fallback={
            <Link
              href={switchFallbackHref}
              aria-label={tr("lang.switchAria")}
              className="shrink-0 rounded-full border border-white/10 bg-white/[0.03] px-3 py-1.5 text-xs font-medium text-slate-300 transition hover:border-white/20 hover:text-white"
            >
              {tr("lang.switch")}
            </Link>
          }
        >
          <LocaleSwitch className="shrink-0 rounded-full border border-white/10 bg-white/[0.03] px-3 py-1.5 text-xs font-medium text-slate-300 transition hover:border-white/20 hover:text-white" />
        </Suspense>
      </nav>
    </header>
  );
}
