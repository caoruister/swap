"use client";

import Link from "next/link";
import { useState } from "react";
import { useWallet } from "@/components/WalletProvider";
import { WalletIcon } from "@/components/icons";
import { shortAddress } from "@/lib/format";
import { chainNameFromId } from "@/lib/wallet";

export default function SiteHeader() {
  const { address, chainId, connecting, error, connect, disconnect, clearError } =
    useWallet();
  const [menuOpen, setMenuOpen] = useState(false);
  const panelOpen = menuOpen || Boolean(error);

  return (
    <header className="mx-auto flex w-full max-w-6xl items-center justify-between gap-4 px-4 pt-5 sm:px-6">
      <Link
        href="/"
        className="flex items-center gap-3 rounded-xl focus:outline-none focus-visible:ring-2 focus-visible:ring-sky-400/60"
      >
        <span className="flex h-10 w-10 items-center justify-center rounded-2xl bg-gradient-to-br from-sky-400 via-indigo-500 to-fuchsia-500 text-base font-black text-white shadow-[0_10px_30px_-8px_rgba(56,189,248,0.8)] ring-1 ring-white/20">
          S
        </span>
        <span className="leading-tight">
          <span className="block text-base font-semibold tracking-tight text-white">
            Swap
          </span>
          <span className="block text-[11px] text-slate-500">
            Cross-chain aggregator
          </span>
        </span>
      </Link>

      <div className="relative">
        <button
          type="button"
          aria-expanded={panelOpen}
          onClick={() => {
            if (address) {
              setMenuOpen((current) => !current);
            } else {
              clearError();
              void connect();
            }
          }}
          className="inline-flex max-w-[15rem] items-center gap-2 rounded-full border border-white/15 bg-white/[0.05] px-4 py-2 text-sm font-medium text-white transition hover:border-sky-400/40 hover:bg-white/[0.09] focus:outline-none focus-visible:ring-2 focus-visible:ring-sky-400/60"
        >
          {address ? (
            <span aria-hidden="true" className="h-2 w-2 shrink-0 rounded-full bg-emerald-400" />
          ) : (
            <WalletIcon className="h-4 w-4 shrink-0" />
          )}
          <span className="truncate">
            {connecting
              ? "Connecting…"
              : address
                ? shortAddress(address)
                : "Connect Wallet"}
          </span>
          {address && chainId ? (
            <span className="hidden truncate text-xs text-slate-400 sm:inline">
              · {chainNameFromId(chainId)}
            </span>
          ) : null}
        </button>

        {panelOpen ? (
          <div
            role="status"
            className="absolute right-0 z-50 mt-2 w-72 rounded-2xl border border-white/10 bg-[#0b1324] p-3 text-xs leading-relaxed text-slate-300 shadow-2xl shadow-black/60"
          >
            {error ? (
              <>
                <p className="font-medium text-rose-200">{error}</p>
                {!address ? (
                  <button
                    type="button"
                    onClick={() => {
                      clearError();
                      void connect();
                    }}
                    className="mt-2 rounded-lg border border-white/15 px-2.5 py-1.5 text-[11px] font-medium text-white transition hover:bg-white/[0.06]"
                  >
                    Try again
                  </button>
                ) : null}
              </>
            ) : address ? (
              <>
                <p className="text-[11px] uppercase tracking-[0.16em] text-slate-500">
                  Connected wallet
                </p>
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
                  Disconnect
                </button>
              </>
            ) : null}
          </div>
        ) : null}
      </div>
    </header>
  );
}
