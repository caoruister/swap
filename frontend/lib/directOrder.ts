export const DIRECT_ORDER_TERMINAL_STATUSES = new Set([
  "completed",
  "failed",
  "expired",
  "refunded",
]);

const DIRECT_ORDER_STATUS_LABELS: Record<string, string> = {
  awaiting_deposit: "Awaiting deposit",
  confirming: "Confirming deposit",
  processing: "Processing exchange",
  sending: "Sending to recipient",
  completed: "Completed",
  failed: "Failed",
  expired: "Expired",
  refunded: "Refunded",
};

export function directOrderStatusLabel(status: string): string {
  return DIRECT_ORDER_STATUS_LABELS[status] ?? status.replaceAll("_", " ");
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
