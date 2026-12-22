"use client";

import { useCallback, useEffect, useMemo, useRef, useState } from "react";
import { ApiError, getQuotes, isAbortError } from "@/lib/api";
import type { QuoteRequest, QuoteResponse } from "@/types/api";

interface UseQuotesOptions {
  debounceMs?: number;
}

interface QuoteState {
  key: string | null;
  data: QuoteResponse | null;
  status: "idle" | "loading" | "ready" | "error";
  error: string | null;
  errorWarnings: string[];
}

const INITIAL_STATE: QuoteState = {
  key: null,
  data: null,
  status: "idle",
  error: null,
  errorWarnings: [],
};

export function useQuotes(
  request: QuoteRequest | null,
  { debounceMs = 500 }: UseQuotesOptions = {},
) {
  const [state, setState] = useState<QuoteState>(INITIAL_STATE);
  const [manualNonce, setManualNonce] = useState(0);

  const requestKey = useMemo(
    () => (request ? JSON.stringify(request) : null),
    [request],
  );
  const requestRef = useRef<QuoteRequest | null>(null);
  const immediateRef = useRef(false);
  const sequenceRef = useRef(0);

  useEffect(() => {
    requestRef.current = request;
  }, [request]);

  useEffect(() => {
    if (!requestKey) return;

    const controller = new AbortController();
    const delay = immediateRef.current ? 0 : debounceMs;
    immediateRef.current = false;
    const sequence = ++sequenceRef.current;

    const timer = window.setTimeout(() => {
      const activeRequest = requestRef.current;
      if (!activeRequest) return;

      getQuotes(activeRequest, controller.signal)
        .then((response) => {
          if (sequence !== sequenceRef.current) return;
          setState({
            key: requestKey,
            data: response,
            status: "ready",
            error: null,
            errorWarnings: [],
          });
        })
        .catch((err: unknown) => {
          if (sequence !== sequenceRef.current || isAbortError(err)) return;
          if (err instanceof ApiError) {
            setState({
              key: requestKey,
              data: null,
              status: "error",
              error: err.message,
              errorWarnings: err.warnings ?? [],
            });
          } else {
            setState({
              key: requestKey,
              data: null,
              status: "error",
              error: err instanceof Error ? err.message : "Failed to fetch quotes",
              errorWarnings: [],
            });
          }
        });
    }, delay);

    return () => {
      window.clearTimeout(timer);
      controller.abort();
    };
  }, [requestKey, manualNonce, debounceMs]);

  const refresh = useCallback(() => {
    if (!requestKey) return;
    immediateRef.current = true;
    setState({
      key: requestKey,
      data: null,
      status: "loading",
      error: null,
      errorWarnings: [],
    });
    setManualNonce((nonce) => nonce + 1);
  }, [requestKey]);

  const current = requestKey && state.key === requestKey ? state : null;

  return {
    data: current?.data ?? null,
    loading: Boolean(requestKey) && (!current || current.status === "loading"),
    error: current?.status === "error" ? current.error : null,
    errorWarnings: current?.errorWarnings ?? [],
    refresh,
  };
}
