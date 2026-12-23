"use client";

import { useEffect, useMemo, useState } from "react";

export interface QuoteExpiry {
  secondsRemaining: number | null;
  expired: boolean;
}

export function parseQuoteExpiry(value?: string | null): number | null {
  if (!value) return null;
  const timestamp = Date.parse(value);
  return Number.isFinite(timestamp) ? timestamp : null;
}

export function useQuoteExpiry(expiresAt?: string | null): QuoteExpiry {
  const target = useMemo(() => parseQuoteExpiry(expiresAt), [expiresAt]);
  const [now, setNow] = useState<number | null>(null);

  useEffect(() => {
    if (target === null) return;
    const tick = () => setNow(Date.now());
    tick();
    if (target <= Date.now()) return;

    const interval = window.setInterval(tick, 1000);
    const timeout = window.setTimeout(() => {
      tick();
      window.clearInterval(interval);
    }, target - Date.now());
    return () => {
      window.clearInterval(interval);
      window.clearTimeout(timeout);
    };
  }, [target]);

  if (target === null || now === null) {
    return { secondsRemaining: null, expired: false };
  }
  const secondsRemaining = Math.max(0, Math.ceil((target - now) / 1000));
  return { secondsRemaining, expired: secondsRemaining <= 0 };
}
