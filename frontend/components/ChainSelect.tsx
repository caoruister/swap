"use client";

import { useEffect, useRef, useState } from "react";
import type { Chain } from "@/types/api";
import { useT } from "@/components/LocaleProvider";
import { ChevronDownIcon } from "@/components/icons";

const CHAIN_COLORS: Record<string, string> = {
  ethereum: "from-indigo-400 to-blue-600",
  arbitrum: "from-sky-400 to-blue-700",
  base: "from-blue-400 to-indigo-600",
  bsc: "from-amber-300 to-yellow-600",
  polygon: "from-violet-400 to-purple-700",
  optimism: "from-rose-400 to-red-600",
  avalanche: "from-red-400 to-rose-600",
  solana: "from-fuchsia-400 to-purple-600",
  bitcoin: "from-orange-300 to-amber-600",
  tron: "from-red-400 to-rose-600",
};

function ChainDot({ chain }: { chain?: Chain }) {
  if (!chain) {
    return <span className="h-5 w-5 rounded-full bg-slate-700" aria-hidden="true" />;
  }
  const gradient =
    CHAIN_COLORS[chain.short_name ?? chain.id] ?? "from-slate-400 to-slate-600";
  return (
    <span
      aria-hidden="true"
      className={`inline-flex h-5 w-5 shrink-0 items-center justify-center rounded-full bg-gradient-to-br ${gradient} text-[8px] font-bold text-white ring-1 ring-white/20`}
    >
      {chain.native_symbol.slice(0, 2)}
    </span>
  );
}

interface ChainSelectProps {
  chains: Chain[];
  value: string;
  onChange: (chainId: string) => void;
  label: string;
  disabled?: boolean;
}

export default function ChainSelect({
  chains,
  value,
  onChange,
  label,
  disabled = false,
}: ChainSelectProps) {
  const tr = useT();
  const [open, setOpen] = useState(false);
  const containerRef = useRef<HTMLDivElement>(null);
  const selected = chains.find((chain) => chain.id === value);

  useEffect(() => {
    if (!open) return;
    function handlePointerDown(event: PointerEvent) {
      if (!containerRef.current?.contains(event.target as Node)) {
        setOpen(false);
      }
    }
    function handleKeyDown(event: KeyboardEvent) {
      if (event.key === "Escape") setOpen(false);
    }
    document.addEventListener("pointerdown", handlePointerDown);
    document.addEventListener("keydown", handleKeyDown);
    return () => {
      document.removeEventListener("pointerdown", handlePointerDown);
      document.removeEventListener("keydown", handleKeyDown);
    };
  }, [open]);

  return (
    <div ref={containerRef} className="relative">
      <button
        type="button"
        aria-label={label}
        aria-haspopup="listbox"
        aria-expanded={open}
        disabled={disabled}
        onClick={() => setOpen((current) => !current)}
        className="inline-flex max-w-[11rem] items-center gap-2 rounded-full border border-white/10 bg-white/[0.04] px-3 py-1.5 text-xs font-medium text-slate-200 transition hover:border-white/20 hover:bg-white/[0.08] focus:outline-none focus-visible:ring-2 focus-visible:ring-[var(--brand-accent-border-strong)] disabled:cursor-not-allowed disabled:opacity-50 sm:max-w-[13rem]"
      >
        <ChainDot chain={selected} />
        <span className="truncate">{selected?.name ?? tr("select.network")}</span>
        <ChevronDownIcon
          className={`h-3.5 w-3.5 shrink-0 text-slate-400 transition-transform ${open ? "rotate-180" : ""}`}
        />
      </button>

      {open ? (
        <div
          role="listbox"
          aria-label={label}
          className="absolute right-0 z-50 mt-2 w-64 max-h-80 overflow-y-auto rounded-2xl border border-white/10 bg-[#0b1324] p-1.5 shadow-2xl shadow-black/60 backdrop-blur-xl"
        >
          {chains.map((chain) => {
            const active = chain.id === value;
            return (
              <button
                key={chain.id}
                type="button"
                role="option"
                aria-selected={active}
                onClick={() => {
                  onChange(chain.id);
                  setOpen(false);
                }}
                className={`flex w-full items-center gap-3 rounded-xl px-3 py-2.5 text-left text-sm transition ${
                  active
                    ? "bg-[var(--brand-accent-soft)] text-white"
                    : "text-slate-300 hover:bg-white/[0.06] hover:text-white"
                }`}
              >
                <ChainDot chain={chain} />
                <span className="min-w-0 flex-1">
                  <span className="block truncate font-medium">{chain.name}</span>
                  <span className="block text-[11px] text-slate-500">
                    {chain.family.toUpperCase()}
                    {chain.evm_chain_id ? ` · chain ${chain.evm_chain_id}` : ""}
                  </span>
                </span>
                {active ? (
                  <span className="h-1.5 w-1.5 rounded-full bg-[var(--brand-accent)]" />
                ) : null}
              </button>
            );
          })}
        </div>
      ) : null}
    </div>
  );
}
