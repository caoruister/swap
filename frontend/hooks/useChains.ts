"use client";

import { useCallback, useEffect, useState } from "react";
import { getChains, isAbortError } from "@/lib/api";
import type { Chain } from "@/types/api";

type LoadStatus = "loading" | "ready" | "error";

export function useChains() {
  const [chains, setChains] = useState<Chain[]>([]);
  const [status, setStatus] = useState<LoadStatus>("loading");
  const [error, setError] = useState<string | null>(null);
  const [reloadKey, setReloadKey] = useState(0);

  useEffect(() => {
    const controller = new AbortController();
    let active = true;

    getChains(controller.signal)
      .then((list) => {
        if (!active) return;
        setChains(list);
        setError(null);
        setStatus("ready");
      })
      .catch((err: unknown) => {
        if (!active || isAbortError(err)) return;
        setError(err instanceof Error ? err.message : "Failed to load chains");
        setStatus("error");
      });

    return () => {
      active = false;
      controller.abort();
    };
  }, [reloadKey]);

  const reload = useCallback(() => {
    setStatus("loading");
    setError(null);
    setReloadKey((key) => key + 1);
  }, []);

  return {
    chains,
    loading: status === "loading",
    error: status === "error" ? error : null,
    reload,
  };
}
