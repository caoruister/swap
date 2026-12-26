import { DEFAULT_LOCALE, t, type Locale, type MessageKey } from "@/lib/i18n";
import type { DirectSwapOrder } from "@/types/api";

export const DIRECT_ORDER_TERMINAL_STATUSES = new Set([
  "completed",
  "failed",
  "expired",
  "refunded",
]);

const DIRECT_ORDER_STATUS_KEYS: Record<string, MessageKey> = {
  awaiting_deposit: "directStatus.awaiting_deposit",
  confirming: "directStatus.confirming",
  processing: "directStatus.processing",
  sending: "directStatus.sending",
  completed: "directStatus.completed",
  failed: "directStatus.failed",
  expired: "directStatus.expired",
  refunded: "directStatus.refunded",
};

export function directOrderStatusLabel(
  status: string,
  locale: Locale = DEFAULT_LOCALE,
): string {
  const key = DIRECT_ORDER_STATUS_KEYS[status];
  if (!key) {
    return status.replaceAll("_", " ");
  }
  return t(locale, key);
}

export function directOrderStatusClass(status: string): string {
  switch (status) {
    case "completed":
      return "border-emerald-400/30 bg-emerald-400/10 text-emerald-300";
    case "failed":
    case "expired":
      return "border-rose-400/30 bg-rose-400/10 text-rose-300";
    case "refunded":
      return "border-sky-400/30 bg-sky-400/10 text-sky-300";
    default:
      return "border-amber-400/30 bg-amber-400/10 text-amber-200";
  }
}

export function directOrderTrackingPath(orderId: string): string {
  return `/direct/order/${encodeURIComponent(orderId)}`;
}

export function directOrderTrackingUrl(orderId: string): string {
  if (typeof window === "undefined") {
    return directOrderTrackingPath(orderId);
  }
  return `${window.location.origin}${directOrderTrackingPath(orderId)}`;
}

export interface DirectOrderHistoryEntry {
  id: string;
  createdAt: string;
  fromSymbol: string;
  toSymbol: string;
  amountIn: string;
  amountOut: string;
  provider: string;
  status: string;
}

const ORDER_HISTORY_STORAGE_KEY = "swap:direct:orders:v1";
const MAX_DIRECT_ORDER_HISTORY = 5;

function isHistoryEntry(value: unknown): value is DirectOrderHistoryEntry {
  if (!value || typeof value !== "object") return false;
  const entry = value as Record<string, unknown>;
  return [
    "id",
    "createdAt",
    "fromSymbol",
    "toSymbol",
    "amountIn",
    "amountOut",
    "provider",
    "status",
  ].every((key) => typeof entry[key] === "string");
}

export function directOrderHistoryEntry(order: DirectSwapOrder): DirectOrderHistoryEntry {
  return {
    id: order.id,
    createdAt: order.created_at,
    fromSymbol: order.from_token.symbol,
    toSymbol: order.to_token.symbol,
    amountIn: order.amount_in,
    amountOut: order.amount_out,
    provider: order.provider,
    status: order.status,
  };
}

export function loadDirectOrderHistory(): DirectOrderHistoryEntry[] {
  if (typeof window === "undefined") return [];
  try {
    const raw = window.localStorage.getItem(ORDER_HISTORY_STORAGE_KEY);
    if (!raw) return [];
    const parsed: unknown = JSON.parse(raw);
    if (!Array.isArray(parsed)) return [];
    return parsed.filter(isHistoryEntry).slice(0, MAX_DIRECT_ORDER_HISTORY);
  } catch {
    return [];
  }
}

export function saveDirectOrderHistoryEntry(
  entry: DirectOrderHistoryEntry,
): DirectOrderHistoryEntry[] {
  const next = [
    entry,
    ...loadDirectOrderHistory().filter((item) => item.id !== entry.id),
  ].slice(0, MAX_DIRECT_ORDER_HISTORY);
  if (typeof window !== "undefined") {
    try {
      window.localStorage.setItem(ORDER_HISTORY_STORAGE_KEY, JSON.stringify(next));
    } catch {
      // Storage may be unavailable; keep the in-memory list.
    }
  }
  return next;
}

export function clearDirectOrderHistory(): void {
  if (typeof window === "undefined") return;
  try {
    window.localStorage.removeItem(ORDER_HISTORY_STORAGE_KEY);
  } catch {
    // Storage may be unavailable; ignore.
  }
}
