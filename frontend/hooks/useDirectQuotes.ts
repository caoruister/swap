"use client";

import { useEffect, useMemo, useRef, useState } from "react";
import { ApiError, getDirectQuotes, isAbortError } from "@/lib/api";
import type { DirectSwapQuoteRequest, DirectSwapQuotesResponse } from "@/types/api";

interface UseDirectQuotesOptions {
  debounceMs?: number;
}

interface DirectQuoteState {
  key: string | null;
  data: DirectSwapQuotesResponse | null;
  status: "idle" | "loading" | "ready" | "error";
  error: string | null;
}

const INITIAL_STATE: DirectQuoteState = {
  key: null,
  data: null,
  status: "idle",
  error: null,
};

export function useDirectQuotes(
  request: DirectSwapQuoteRequest | null,
  { debounceMs = 500 }: UseDirectQuotesOptions = {},
) {
  const [state, setState] = useState<DirectQuoteState>(INITIAL_STATE);

  const requestKey = useMemo(
    () => (request ? JSON.stringify(request) : null),
    [request],
  );
  const requestRef = useRef<DirectSwapQuoteRequest | null>(null);
  const sequenceRef = useRef(0);

  useEffect(() => {
    requestRef.current = request;
  }, [request]);

  useEffect(() => {
    if (!requestKey) return;

    const controller = new AbortController();
    const sequence = ++sequenceRef.current;
    const timer = window.setTimeout(() => {
      const activeRequest = requestRef.current;
      if (!activeRequest) return;
      getDirectQuotes(activeRequest, controller.signal)
        .then((response) => {
          if (sequence !== sequenceRef.current) return;
          setState({
            key: requestKey,
            data: response,
            status: "ready",
            error: null,
          });
        })
        .catch((err: unknown) => {
          if (sequence !== sequenceRef.current || isAbortError(err)) return;
          setState({
            key: requestKey,
            data: null,
            status: "error",
            error:
              err instanceof ApiError
                ? err.message
                : err instanceof Error
                  ? err.message
                  : "Failed to fetch direct transfer quotes",
          });
        });
    }, debounceMs);

    return () => {
      window.clearTimeout(timer);
      controller.abort();
    };
  }, [requestKey, debounceMs]);

  const current = requestKey && state.key === requestKey ? state : null;

  return {
    data: current?.data ?? null,
    loading: Boolean(requestKey) && (!current || current.status === "loading"),
    error: current?.status === "error" ? current.error : null,
  };
}
