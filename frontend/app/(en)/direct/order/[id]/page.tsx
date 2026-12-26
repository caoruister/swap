"use client";

import Link from "next/link";
import { Suspense } from "react";
import { useParams } from "next/navigation";
import DirectOrderTracker from "@/components/DirectOrderTracker";
import SiteHeader from "@/components/SiteHeader";
import { ShieldIcon } from "@/components/icons";

function DirectOrderTrackingContent() {
  const params = useParams<{ id: string }>();
  const rawId = params?.id;
  const orderId = Array.isArray(rawId) ? (rawId[0] ?? "") : (rawId ?? "");

  return (
    <>
      <DirectOrderTracker orderId={orderId} />
      <div className="mt-6 flex flex-wrap gap-2 text-xs">
        <Link
          href="/direct"
          className="rounded-xl border border-white/10 bg-white/[0.04] px-3 py-2 text-slate-300 transition hover:border-white/20 hover:text-white"
        >
          Direct swap
        </Link>
        <Link
          href="/providers"
          className="rounded-xl border border-white/10 bg-white/[0.04] px-3 py-2 text-slate-300 transition hover:border-white/20 hover:text-white"
        >
          Provider ratings
        </Link>
        <Link
          href="/developers"
          className="rounded-xl border border-white/10 bg-white/[0.04] px-3 py-2 text-slate-300 transition hover:border-white/20 hover:text-white"
        >
          Direct API docs
        </Link>
      </div>
    </>
  );
}

export default function DirectOrderTrackingPage() {
  return (
    <div className="min-h-screen">
      <SiteHeader />
      <main className="mx-auto w-full max-w-4xl px-4 pb-16 pt-8 sm:px-6 sm:pt-10">
        <nav aria-label="Breadcrumb" className="text-[11px] text-slate-500">
          <Link href="/" className="transition hover:text-white">
            Home
          </Link>
          <span className="mx-1.5 text-slate-700">/</span>
          <Link href="/direct" className="transition hover:text-white">
            Direct swap
          </Link>
          <span className="mx-1.5 text-slate-700">/</span>
          <span className="text-slate-400">Order tracking</span>
        </nav>

        <header className="mt-6">
          <span className="inline-flex items-center gap-2 rounded-full border border-[var(--brand-accent-border)] bg-[var(--brand-accent-soft)] px-3 py-1 text-[11px] font-medium uppercase tracking-[0.2em] text-[var(--brand-accent)]">
            <ShieldIcon className="h-3.5 w-3.5" />
            Shareable status page
          </span>
          <h1 className="mt-4 text-3xl font-semibold tracking-tight text-white sm:text-4xl">
            Direct order tracking
          </h1>
          <p className="mt-3 max-w-2xl text-sm leading-relaxed text-slate-400">
            Follow a direct transfer order without keeping the original browser open. Deposit
            instructions, provider status, payout or refund details and disclosures are loaded
            from the order id.
          </p>
        </header>

        <Suspense
          fallback={
            <div className="mt-6 h-48 animate-pulse rounded-2xl border border-white/[0.06] bg-white/[0.03]" />
          }
        >
          <DirectOrderTrackingContent />
        </Suspense>
      </main>
      <footer className="mx-auto w-full max-w-6xl border-t border-white/[0.06] px-4 py-6 text-center text-[11px] leading-relaxed text-slate-600 sm:px-6">
        Always verify the deposit address, asset, network, memo, amount and refund policy before
        sending funds. Direct transfer orders are processed by third-party providers.
      </footer>
    </div>
  );
}
