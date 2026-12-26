"use client";

import { useEffect, useMemo, useRef, useState } from "react";
import type { Token } from "@/types/api";
import { useT } from "@/components/LocaleProvider";
import TokenIcon from "@/components/TokenIcon";
import { CheckIcon, ChevronDownIcon, SearchIcon } from "@/components/icons";

interface TokenSelectProps {
  tokens: Token[];
  value: string;
  onChange: (symbol: string) => void;
  label: string;
  chainName?: string;
  loading?: boolean;
  disabled?: boolean;
}

export default function TokenSelect({
  tokens,
  value,
  onChange,
  label,
  chainName,
  loading = false,
  disabled = false,
}: TokenSelectProps) {
  const tr = useT();
  const [open, setOpen] = useState(false);
  const [query, setQuery] = useState("");
  const containerRef = useRef<HTMLDivElement>(null);

  const selected =
    tokens.find((token) => token.symbol === value) ?? null;

  const filtered = useMemo(() => {
    const needle = query.trim().toLowerCase();
    if (!needle) return tokens;
    return tokens.filter(
      (token) =>
        token.symbol.toLowerCase().includes(needle) ||
        token.name.toLowerCase().includes(needle) ||
        token.address.toLowerCase().includes(needle),
    );
  }, [tokens, query]);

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

  const disabledButton = disabled || loading;

  return (
    <div ref={containerRef} className="relative shrink-0">
      <button
        type="button"
        aria-label={label}
        aria-haspopup="listbox"
        aria-expanded={open}
        disabled={disabledButton}
        onClick={() => {
          setQuery("");
          setOpen((current) => !current);
        }}
        className="inline-flex items-center gap-2 rounded-full border border-white/10 bg-white/[0.05] py-1.5 pl-2 pr-3 text-sm font-semibold text-white transition hover:border-white/20 hover:bg-white/[0.09] focus:outline-none focus-visible:ring-2 focus-visible:ring-[var(--brand-accent-border-strong)] disabled:cursor-not-allowed disabled:opacity-60"
      >
        {selected ? (
          <TokenIcon symbol={selected.symbol} size="md" />
        ) : (
          <span className="h-8 w-8 rounded-full bg-slate-700" aria-hidden="true" />
        )}
        <span className="min-w-[3.5rem] text-left">
          {loading ? tr("select.loading") : selected?.symbol ?? tr("select.token")}
        </span>
        <ChevronDownIcon
          className={`h-4 w-4 text-slate-400 transition-transform ${open ? "rotate-180" : ""}`}
        />
      </button>

      {open ? (
        <div className="absolute right-0 z-50 mt-2 w-[min(21rem,calc(100vw-3rem))] overflow-hidden rounded-2xl border border-white/10 bg-[#0b1324] shadow-2xl shadow-black/60 backdrop-blur-xl">
          <div className="border-b border-white/[0.06] p-3">
            <div className="flex items-center gap-2 rounded-xl border border-white/10 bg-white/[0.04] px-3 py-2">
              <SearchIcon className="h-4 w-4 text-slate-500" />
              <input
                type="text"
                value={query}
                onChange={(event) => setQuery(event.target.value)}
                placeholder={tr("select.tokenSearch")}
                autoFocus
                className="w-full bg-transparent text-sm text-white placeholder:text-slate-500 focus:outline-none"
              />
            </div>
            {chainName ? (
              <p className="mt-2 px-1 text-[11px] text-slate-500">
                {tr("select.tokensOn", { chain: chainName })}
              </p>
            ) : null}
          </div>

          <div
            role="listbox"
            aria-label={label}
            className="max-h-72 overflow-y-auto p-1.5 scrollbar-thin"
          >
            {filtered.length === 0 ? (
              <p className="px-3 py-6 text-center text-sm text-slate-500">
                {tr("select.noTokens")}
              </p>
            ) : (
              filtered.map((token) => {
                const active = token.symbol === value;
                return (
                  <button
                    key={`${token.chain_id}:${token.address}`}
                    type="button"
                    role="option"
                    aria-selected={active}
                    onClick={() => {
                      onChange(token.symbol);
                      setOpen(false);
                    }}
                    className={`flex w-full items-center gap-3 rounded-xl px-3 py-2.5 text-left transition ${
                      active
                        ? "bg-[var(--brand-accent-soft)]"
                        : "hover:bg-white/[0.06]"
                    }`}
                  >
                    <TokenIcon symbol={token.symbol} size="lg" />
                    <span className="min-w-0 flex-1">
                      <span className="flex items-center gap-2">
                        <span className="truncate text-sm font-semibold text-white">
                          {token.symbol}
                        </span>
                        {token.tags?.includes("bridged") ? (
                          <span className="rounded-full border border-amber-400/20 bg-amber-400/10 px-1.5 py-0.5 text-[9px] font-medium uppercase tracking-wide text-amber-300">
                            Bridged
                          </span>
                        ) : null}
                      </span>
                      <span className="block truncate text-xs text-slate-500">
                        {token.name}
                      </span>
                    </span>
                    {active ? (
                      <CheckIcon className="h-4 w-4 shrink-0 text-[var(--brand-accent)]" />
                    ) : null}
                  </button>
                );
              })
            )}
          </div>
        </div>
      ) : null}
    </div>
  );
}
