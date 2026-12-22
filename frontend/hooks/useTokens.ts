"use client";

import { useCallback, useEffect, useState } from "react";
import { getTokens, isAbortError } from "@/lib/api";
import type { Token } from "@/types/api";

const tokenCache = new Map<string, Token[]>();

interface TokenState {
  chainId: string;
  tokens: Token[];
  status: "loading" | "ready" | "error";
  error: string | null;
}

export function useTokens(chainId: string | null | undefined) {
  const [state, setState] = useState<TokenState>({
    chainId: "",
    tokens: [],
    status: "loading",
    error: null,
  });
  const [reloadKey, setReloadKey] = useState(0);

  useEffect(() => {
    if (!chainId || tokenCache.has(chainId)) return;

    const controller = new AbortController();
    let active = true;

    getTokens(chainId, controller.signal)
      .then((list) => {
        if (!active) return;
        tokenCache.set(chainId, list);
        setState({ chainId, tokens: list, status: "ready", error: null });
      })
      .catch((err: unknown) => {
        if (!active || isAbortError(err)) return;
        setState({
          chainId,
          tokens: [],
          status: "error",
          error: err instanceof Error ? err.message : "Failed to load tokens",
        });
      });

    return () => {
      active = false;
      controller.abort();
    };
  }, [chainId, reloadKey]);

  const reload = useCallback(() => {
    if (!chainId) return;
    tokenCache.delete(chainId);
    setState({ chainId: "", tokens: [], status: "loading", error: null });
    setReloadKey((key) => key + 1);
  }, [chainId]);

  const cached = chainId ? tokenCache.get(chainId) : undefined;
  const current = chainId && state.chainId === chainId ? state : null;

  return {
    tokens: cached ?? current?.tokens ?? [],
    loading:
      Boolean(chainId) &&
      !cached &&
      (state.chainId !== chainId || state.status === "loading"),
    error: current?.status === "error" ? current.error : null,
    reload,
  };
}
