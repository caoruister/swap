"use client";

import { useCallback, useEffect, useMemo, useState } from "react";
import { getSwapHistory, getSwapStatus, isAbortError } from "@/lib/api";
import type { SwapRecord } from "@/types/api";

const ACTIVE_STATUSES = new Set(["pending", "not_found", "unknown"]);
const POLL_INTERVAL_MS = 8000;
const MAX_ACTIVE_AGE_MS = 60 * 60 * 1000;

interface HistoryState {
  address: string;
  records: SwapRecord[];
  loaded: boolean;
  error: string | null;
}

function mergeRecord(list: SwapRecord[], record: SwapRecord): SwapRecord[] {
  const index = list.findIndex((item) => item.id === record.id);
  if (index === -1) return [record, ...list];
  const next = list.slice();
  next[index] = { ...list[index], ...record };
  return next;
}

function isActiveRecord(record: SwapRecord): boolean {
  if (!ACTIVE_STATUSES.has(record.status)) return false;
  if (record.created_at) {
    const created = Date.parse(record.created_at);
    if (Number.isFinite(created) && Date.now() - created > MAX_ACTIVE_AGE_MS) {
      return false;
    }
  }
  return true;
}

export function useSwapHistory(address: string | null) {
  const [state, setState] = useState<HistoryState>({
    address: "",
    records: [],
    loaded: false,
    error: null,
  });
  const [reloadKey, setReloadKey] = useState(0);

  useEffect(() => {
    if (!address) return;
    const controller = new AbortController();
    let active = true;
    getSwapHistory(address, 20, controller.signal)
      .then((records) => {
        if (!active) return;
        setState({ address, records, loaded: true, error: null });
      })
      .catch((err: unknown) => {
        if (!active || isAbortError(err)) return;
        setState({
          address,
          records: [],
          loaded: true,
          error:
            err instanceof Error ? err.message : "Failed to load swap history",
        });
      });
    return () => {
      active = false;
      controller.abort();
    };
  }, [address, reloadKey]);

  const current = address && state.address === address ? state : null;
  const records = useMemo(() => current?.records ?? [], [current]);
  const loading = Boolean(address) && !current?.loaded;
  const error = current?.error ?? null;

  const activeIds = useMemo(
    () =>
      records
        .filter(isActiveRecord)
        .map((record) => record.id)
        .join(","),
    [records],
  );

  useEffect(() => {
    if (!address || !activeIds) return;
    const ids = activeIds.split(",").filter(Boolean);
    if (ids.length === 0) return;
    let cancelled = false;
    let timer: ReturnType<typeof setTimeout> | undefined;

    const poll = async () => {
      const updates = await Promise.all(
        ids.map(async (id) => {
          try {
            return await getSwapStatus({ id });
          } catch {
            // Keep the previous status; the next tick retries transient failures.
            return null;
          }
        }),
      );
      if (cancelled) return;
      const valid = updates.filter(
        (item): item is SwapRecord => item !== null,
      );
      if (valid.length > 0) {
        setState((prev) => {
          if (prev.address !== address) return prev;
          let records = prev.records;
          for (const updated of valid) {
            records = mergeRecord(records, updated);
          }
          return { ...prev, records, loaded: true, error: null };
        });
      }
      if (!cancelled) {
        timer = setTimeout(() => {
          void poll();
        }, POLL_INTERVAL_MS);
      }
    };

    timer = setTimeout(() => {
      void poll();
    }, 150);
    return () => {
      cancelled = true;
      if (timer) clearTimeout(timer);
    };
  }, [address, activeIds]);

  const refresh = useCallback(() => {
    setReloadKey((key) => key + 1);
  }, []);

  const refreshStatus = useCallback(async (id: string) => {
    const updated = await getSwapStatus({ id });
    setState((prev) => {
      if (prev.address === "") return prev;
      return {
        ...prev,
        records: mergeRecord(prev.records, updated),
        error: null,
      };
    });
    return updated;
  }, []);

  const addRecord = useCallback(
    (record: SwapRecord) => {
      setState((prev) => {
        if (address && prev.address !== address) {
          return {
            address,
            records: [record],
            loaded: true,
            error: null,
          };
        }
        return {
          ...prev,
          address: address ?? prev.address,
          records: mergeRecord(prev.records, record),
          loaded: true,
          error: null,
        };
      });
    },
    [address],
  );

  return {
    records,
    loading,
    error,
    refresh,
    refreshStatus,
    addRecord,
  };
}
