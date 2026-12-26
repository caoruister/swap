"use client";

import Link from "next/link";
import { useLocale, useT } from "@/components/LocaleProvider";
import { COIN_PAGES, coinHref } from "@/lib/coins";
import { localizedHref } from "@/lib/i18n";

// CoinLinks renders the coin hub chips used by route hub pages.
export default function CoinLinks({ className = "" }: { className?: string }) {
  const tr = useT();
  const locale = useLocale();
  return (
    <nav
      aria-label={tr("nav.coins")}
      className={`flex flex-wrap items-center gap-2 text-[11px] text-slate-500 ${className}`}
    >
      <span className="uppercase tracking-[0.18em] text-slate-600">{tr("coins.browse")}</span>
      {COIN_PAGES.map((coin) => (
        <Link
          key={coin.slug}
          href={localizedHref(locale, coinHref(coin.slug))}
          className="rounded-full border border-white/10 bg-white/[0.03] px-2.5 py-1 text-slate-300 transition hover:border-[var(--brand-accent-border)] hover:text-white"
        >
          {coin.symbol}
        </Link>
      ))}
    </nav>
  );
}
