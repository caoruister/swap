import { providerLabel } from "@/lib/format";

function compactWhitespace(value: string): string {
  return value.replace(/\s+/g, " ").trim();
}

function stripProviderPrefix(value: string): string {
  return value.replace(
    /^(lifi|rango|bungee|relay|jupiter|okx|0x|1inch|paraswap|openocean|odos):\s*/i,
    "",
  );
}

function extractJsonMessage(value: string): string | null {
  const start = value.indexOf("{");
  if (start < 0) return null;
  const jsonText = value.slice(start);
  const fields = ["message", "title", "detail", "error"];
  for (const field of fields) {
    const match = jsonText.match(new RegExp(`"${field}"\\s*:\\s*"([^"]+)"`));
    if (match?.[1]) return match[1].replace(/\\"/g, '"');
  }
  return value.slice(0, start).trim() || null;
}

function cleanProviderDetail(raw: string): string {
  const normalized = compactWhitespace(raw);
  const withoutJson = extractJsonMessage(normalized) ?? normalized;
  let detail = stripProviderPrefix(withoutJson).trim();
  if (/rate limit|too many requests|status 429|\b429\b/i.test(normalized)) {
    return "temporarily rate-limited; try again shortly";
  }
  if (/timeout|deadline exceeded/i.test(detail)) {
    return "request timed out";
  }
  if (!detail) {
    return "temporarily unavailable";
  }
  detail = compactWhitespace(detail);
  return detail.length > 140 ? `${detail.slice(0, 140)}…` : detail;
}

/** Converts raw backend provider diagnostics into compact user-facing notices. */
export function formatProviderWarning(warning: string): string | null {
  const trimmed = compactWhitespace(warning);
  if (!trimmed) return null;
  const lower = trimmed.toLowerCase();
  if (
    lower.includes("sender not provided") ||
    lower.includes("recipient not provided")
  ) {
    return null;
  }

  const unavailable = trimmed.match(/^([a-z0-9_.-]+)\s+unavailable:\s*(.*)$/i);
  if (unavailable) {
    return `${providerLabel(unavailable[1])} unavailable: ${cleanProviderDetail(unavailable[2])}`;
  }

  const prefixed = trimmed.match(/^([a-z0-9_.-]+):\s*(.*)$/i);
  if (prefixed) {
    return `${providerLabel(prefixed[1])}: ${cleanProviderDetail(prefixed[2])}`;
  }

  return cleanProviderDetail(trimmed);
}

export function collectProviderNotices(warnings: string[]): string[] {
  const seen = new Set<string>();
  const notices: string[] = [];
  for (const warning of warnings) {
    const formatted = formatProviderWarning(warning);
    if (!formatted || seen.has(formatted)) continue;
    seen.add(formatted);
    notices.push(formatted);
  }
  return notices;
}

export function formatQuoteError(error: string): string {
  const lower = error.toLowerCase();
  if (
    lower.includes("rate limit") ||
    lower.includes("too many requests") ||
    lower.includes("status 429")
  ) {
    return "Quote providers are temporarily rate-limited. Please try again in a few minutes.";
  }
  if (lower.includes("timeout") || lower.includes("deadline exceeded")) {
    return "Quote providers timed out. Please try again.";
  }
  if (lower.includes("all cross-chain providers failed")) {
    return "No quote provider could return a route right now. Please try again shortly.";
  }
  return error.length > 180 ? `${error.slice(0, 180)}…` : error;
}
