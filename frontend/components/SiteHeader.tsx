"use client";

import Link from "next/link";
import { useState } from "react";
import { WalletIcon } from "@/components/icons";

export default function SiteHeader() {
  const [noticeOpen, setNoticeOpen] = useState(false);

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
          aria-expanded={noticeOpen}
          onClick={() => setNoticeOpen((current) => !current)}
          className="inline-flex items-center gap-2 rounded-full border border-white/15 bg-white/[0.05] px-4 py-2 text-sm font-medium text-white transition hover:border-sky-400/40 hover:bg-white/[0.09] focus:outline-none focus-visible:ring-2 focus-visible:ring-sky-400/60"
        >
          <WalletIcon className="h-4 w-4" />
          Connect Wallet
        </button>
        {noticeOpen ? (
          <p
            role="status"
            className="absolute right-0 z-50 mt-2 w-64 rounded-2xl border border-white/10 bg-[#0b1324] p-3 text-xs leading-relaxed text-slate-300 shadow-2xl shadow-black/60"
          >
            Wallet connection, quote re-validation and transaction signing are planned
            for V0.3. Quotes shown here are read-only.
          </p>
        ) : null}
      </div>
    </header>
  );
}
