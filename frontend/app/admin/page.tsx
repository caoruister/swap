import type { Metadata } from "next";
import Link from "next/link";
import AdminConsole from "@/components/AdminConsole";
import { DEFAULT_BRAND_NAME } from "@/lib/brand";

export const metadata: Metadata = {
  title: "Admin",
  robots: {
    index: false,
    follow: false,
  },
};

export default function AdminPage() {
  return (
    <main className="mx-auto w-full max-w-5xl px-4 pb-16 pt-8 sm:px-6">
      <div className="flex items-center justify-between gap-3">
        <Link
          href="/"
          className="rounded-lg text-xs font-medium text-slate-400 transition hover:text-white focus:outline-none focus-visible:ring-2 focus-visible:ring-[var(--brand-accent-border-strong)]"
        >
          ← {DEFAULT_BRAND_NAME}
        </Link>
        <span className="rounded-full border border-white/10 bg-white/[0.04] px-2.5 py-1 text-[10px] font-medium uppercase tracking-wide text-slate-400">
          Admin console
        </span>
      </div>

      <header className="mt-6">
        <h1 className="text-2xl font-semibold tracking-tight text-white sm:text-3xl">
          API key administration
        </h1>
        <p className="mt-2 max-w-2xl text-sm leading-relaxed text-slate-400">
          Create and revoke managed API keys, review environment keys and inspect monthly or all-time
          usage and billing counters.
        </p>
      </header>

      <AdminConsole />
    </main>
  );
}
