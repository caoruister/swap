import type {
  APIKeyInfo,
  APIKeyListResponse,
  APIUsage,
  APIUsageResponse,
  ProviderHealthResponse,
  ProviderScoreResponse,
  AlertCheckResponse,
  AlertListResponse,
  AdminDirectOrdersResponse,
  CreatePriceAlertRequest,
  PriceAlert,
  QuoteStatsResponse,
  QuoteTrendResponse,
  QuoteCompareResponse,
  SplitQuoteResponse,
  MultiHopQuoteResponse,
  DirectSwapQuoteRequest,
  DirectSwapOrderRequest,
  DirectSwapQuotesResponse,
  DirectSwapOrderResponse,
  DirectProvidersResponse,
  Chain,
  FunnelResponse,
  RevenueResponse,
  BenchmarkCompareResponse,
  BenchmarkSummaryResponse,
  CreateAPIKeyRequest,
  CreateAPIKeyResponse,
  CreateBenchmarkSampleRequest,
  CreateBenchmarkSampleResponse,
  DeleteAPIKeyResponse,
  QuoteRequest,
  QuoteResponse,
  SwapBuildRequest,
  SwapBuildResponse,
  SwapRecord,
  SwapStatusQuery,
  SwapTrackRequest,
  Token,
} from "@/types/api";

const API_BASE =
  process.env.NEXT_PUBLIC_API_BASE_URL?.replace(/\/$/, "") || "/api";

export class ApiError extends Error {
  status: number;
  warnings?: string[];

  constructor(message: string, status: number, warnings?: string[]) {
    super(message);
    this.name = "ApiError";
    this.status = status;
    this.warnings = warnings;
  }
}

async function request<T>(path: string, init?: RequestInit): Promise<T> {
  const response = await fetch(`${API_BASE}${path}`, {
    ...init,
    cache: "no-store",
    headers: {
      Accept: "application/json",
      ...(init?.headers ?? {}),
    },
  });

  const text = await response.text();
  let data: unknown = null;
  if (text) {
    try {
      data = JSON.parse(text);
    } catch {
      data = null;
    }
  }

  if (!response.ok) {
    const body = (data ?? {}) as {
      error?: string;
      warnings?: string[];
      message?: string;
      title?: string;
      detail?: string;
      cloudflare_error?: boolean;
    };
    const cdnErrorPage = !data && /^error code: 5\d\d$/i.test(text.trim());
    let message =
      body.error?.trim() ||
      (body.cloudflare_error ? body.title?.trim() : "") ||
      body.message?.trim() ||
      [body.title?.trim(), body.detail?.trim()].filter(Boolean).join(": ") ||
      (cdnErrorPage ? "The swap API is temporarily unavailable. Please try again shortly." : text.trim()) ||
      `Request failed with status ${response.status}`;
    if (message.length > 300) {
      message = `${message.slice(0, 300)}…`;
    }
    throw new ApiError(message, response.status, body.warnings);
  }

  if (data === null) {
    throw new ApiError("Server returned an invalid JSON response", response.status);
  }
  return data as T;
}

export type ClientEventName = "wallet_connect" | "direct_open";

// recordClientEvent reports execution intent for the funnel. It is best effort:
// failures are swallowed so analytics can never interrupt a swap.
export function recordClientEvent(event: ClientEventName): void {
  if (typeof window === "undefined") return;
  const url = `${API_BASE}/v1/events`;
  const body = JSON.stringify({ event });
  try {
    if (typeof navigator !== "undefined" && typeof navigator.sendBeacon === "function") {
      const blob = new Blob([body], { type: "application/json" });
      if (navigator.sendBeacon(url, blob)) return;
    }
    void fetch(url, {
      method: "POST",
      headers: { "Content-Type": "application/json" },
      body,
      keepalive: true,
    }).catch(() => {});
  } catch {
    // ignore: intent reporting is optional
  }
}

export async function getChains(signal?: AbortSignal): Promise<Chain[]> {
  const data = await request<{ chains: Chain[] }>("/v1/chains", { signal });
  return data.chains ?? [];
}

export async function getTokens(
  chainId: string,
  signal?: AbortSignal,
): Promise<Token[]> {
  const params = new URLSearchParams({ chain_id: chainId });
  const data = await request<{ tokens: Token[] }>(
    `/v1/tokens?${params.toString()}`,
    { signal },
  );
  return data.tokens ?? [];
}

export async function getQuotes(
  quoteRequest: QuoteRequest,
  signal?: AbortSignal,
): Promise<QuoteResponse> {
  return request<QuoteResponse>("/v1/quotes", {
    method: "POST",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify(quoteRequest),
    signal,
  });
}

export async function buildSwap(
  buildRequest: SwapBuildRequest,
  signal?: AbortSignal,
): Promise<SwapBuildResponse> {
  return request<SwapBuildResponse>("/v1/swap/build", {
    method: "POST",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify(buildRequest),
    signal,
  });
}

export async function trackSwap(
  trackRequest: SwapTrackRequest,
  signal?: AbortSignal,
): Promise<SwapRecord> {
  return request<SwapRecord>("/v1/swap/track", {
    method: "POST",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify(trackRequest),
    signal,
  });
}

export async function getSwapStatus(
  query: SwapStatusQuery,
  signal?: AbortSignal,
): Promise<SwapRecord> {
  const params = new URLSearchParams();
  for (const [key, value] of Object.entries(query)) {
    if (typeof value === "string" && value.trim() !== "") {
      params.set(key, value.trim());
    }
  }
  return request<SwapRecord>(`/v1/swap/status?${params.toString()}`, { signal });
}

export async function getProviderHealth(
  signal?: AbortSignal,
): Promise<ProviderHealthResponse> {
  return request<ProviderHealthResponse>("/v1/providers/health", { signal });
}

export async function getProviderScores(
  signal?: AbortSignal,
): Promise<ProviderScoreResponse> {
  return request<ProviderScoreResponse>("/v1/providers/score", { signal });
}

export async function getSplitQuotePlan(
  quoteRequest: QuoteRequest & { legs?: number },
  signal?: AbortSignal,
): Promise<SplitQuoteResponse> {
  return request<SplitQuoteResponse>("/v1/quotes/split", {
    method: "POST",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify(quoteRequest),
    signal,
  });
}

export async function getMultiHopQuotePlan(
  quoteRequest: QuoteRequest & {
    via?: { chain_id: string; token: string }[];
    max_candidates?: number;
  },
  signal?: AbortSignal,
): Promise<MultiHopQuoteResponse> {
  return request<MultiHopQuoteResponse>("/v1/quotes/multihop", {
    method: "POST",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify(quoteRequest),
    signal,
  });
}

export async function getQuoteTrend(
  params: {
    from_chain_id: string;
    to_chain_id: string;
    from_token: string;
    to_token: string;
    provider?: string;
    since?: string;
    bucket?: string;
  },
  signal?: AbortSignal,
): Promise<QuoteTrendResponse> {
  const query = new URLSearchParams(params);
  return request<QuoteTrendResponse>(`/v1/quotes/trend?${query.toString()}`, {
    signal,
  });
}

export async function getQuoteCompare(
  params: {
    since?: string;
    provider?: string;
    source?: string;
  } = {},
  signal?: AbortSignal,
): Promise<QuoteCompareResponse> {
  const query = new URLSearchParams();
  if (params.since) query.set("since", params.since);
  if (params.provider) query.set("provider", params.provider);
  if (params.source) query.set("source", params.source);
  const suffix = query.toString();
  return request<QuoteCompareResponse>(
    `/v1/quotes/compare${suffix ? `?${suffix}` : ""}`,
    { signal },
  );
}

export async function getDirectQuotes(
  directRequest: DirectSwapQuoteRequest,
  signal?: AbortSignal,
): Promise<DirectSwapQuotesResponse> {
  return request<DirectSwapQuotesResponse>("/v1/direct/quotes", {
    method: "POST",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify(directRequest),
    signal,
  });
}

export async function createDirectOrder(
  directRequest: DirectSwapOrderRequest,
  signal?: AbortSignal,
): Promise<DirectSwapOrderResponse> {
  return request<DirectSwapOrderResponse>("/v1/direct/orders", {
    method: "POST",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify(directRequest),
    signal,
  });
}

export async function getDirectOrder(
  id: string,
  signal?: AbortSignal,
): Promise<DirectSwapOrderResponse> {
  const params = new URLSearchParams({ id });
  return request<DirectSwapOrderResponse>(`/v1/direct/orders?${params.toString()}`, {
    signal,
  });
}

export async function getDirectProviders(
  signal?: AbortSignal,
): Promise<DirectProvidersResponse> {
  return request<DirectProvidersResponse>("/v1/direct/providers", { signal });
}

export async function getQuoteStats(
  params: {
    from_chain_id: string;
    to_chain_id: string;
    from_token: string;
    to_token: string;
    provider?: string;
    since?: string;
  },
  signal?: AbortSignal,
): Promise<QuoteStatsResponse> {
  const query = new URLSearchParams(params);
  return request<QuoteStatsResponse>(`/v1/quotes/stats?${query.toString()}`, {
    signal,
  });
}

export async function createPriceAlert(
  createRequest: CreatePriceAlertRequest,
  signal?: AbortSignal,
): Promise<PriceAlert> {
  const data = await request<{ alert: PriceAlert }>("/v1/alerts", {
    method: "POST",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify(createRequest),
    signal,
  });
  return data.alert;
}

export async function getPriceAlerts(
  ids: string[],
  signal?: AbortSignal,
): Promise<PriceAlert[]> {
  const normalized = ids.map((id) => id.trim()).filter(Boolean);
  if (normalized.length === 0) return [];
  const params = new URLSearchParams({ ids: normalized.join(",") });
  const data = await request<AlertListResponse>(`/v1/alerts?${params.toString()}`, {
    signal,
  });
  return data.alerts ?? [];
}

export async function checkPriceAlerts(
  ids: string[],
  signal?: AbortSignal,
): Promise<AlertCheckResponse> {
  return request<AlertCheckResponse>("/v1/alerts/check", {
    method: "POST",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify({ ids }),
    signal,
  });
}

export async function rearmPriceAlert(
  id: string,
  signal?: AbortSignal,
): Promise<PriceAlert> {
  const data = await request<{ alert: PriceAlert }>("/v1/alerts/rearm", {
    method: "POST",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify({ id }),
    signal,
  });
  return data.alert;
}

export async function deletePriceAlert(
  id: string,
  signal?: AbortSignal,
): Promise<void> {
  const params = new URLSearchParams({ id });
  await request<{ id: string; deleted: boolean }>(`/v1/alerts?${params.toString()}`, {
    method: "DELETE",
    signal,
  });
}

export async function getSwapHistory(
  address: string,
  limit = 20,
  signal?: AbortSignal,
): Promise<SwapRecord[]> {
  const params = new URLSearchParams({ address, limit: String(limit) });
  const data = await request<{ swaps: SwapRecord[] }>(
    `/v1/swap/history?${params.toString()}`,
    { signal },
  );
  return data.swaps ?? [];
}

export function isAbortError(error: unknown): boolean {
  return (
    (error instanceof DOMException && error.name === "AbortError") ||
    (error instanceof Error && error.name === "AbortError")
  );
}

async function adminRequest<T>(
  path: string,
  token: string,
  init?: RequestInit,
): Promise<T> {
  return request<T>(path, {
    ...init,
    headers: {
      "X-Admin-Token": token,
      ...(init?.headers ?? {}),
    },
  });
}

export async function getAdminAPIKeys(
  token: string,
  signal?: AbortSignal,
): Promise<APIKeyInfo[]> {
  const data = await adminRequest<APIKeyListResponse>(
    "/v1/admin/api-keys",
    token,
    { signal },
  );
  return data.keys ?? [];
}

export async function getBenchmarkSummary(
  limit = 20,
  signal?: AbortSignal,
): Promise<BenchmarkSummaryResponse> {
  return request<BenchmarkSummaryResponse>(
    `/v1/benchmark/summary?limit=${encodeURIComponent(String(limit))}`,
    { signal },
  );
}

export async function compareBenchmarkQuote(
  input: CreateBenchmarkSampleRequest,
  signal?: AbortSignal,
): Promise<BenchmarkCompareResponse> {
  return request<BenchmarkCompareResponse>("/v1/benchmark/compare", {
    method: "POST",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify(input),
    signal,
  });
}

export async function submitBenchmarkSample(
  input: CreateBenchmarkSampleRequest,
  signal?: AbortSignal,
): Promise<CreateBenchmarkSampleResponse> {
  return request<CreateBenchmarkSampleResponse>("/v1/benchmark/samples", {
    method: "POST",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify(input),
    signal,
  });
}

export async function createBenchmarkSample(
  token: string,
  input: CreateBenchmarkSampleRequest,
  signal?: AbortSignal,
): Promise<CreateBenchmarkSampleResponse> {
  return adminRequest<CreateBenchmarkSampleResponse>(
    "/v1/admin/benchmark/samples",
    token,
    {
      method: "POST",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify(input),
      signal,
    },
  );
}

export async function getFunnel(
  token: string,
  window = "7d",
  signal?: AbortSignal,
): Promise<FunnelResponse> {
  const params = new URLSearchParams({ window });
  return adminRequest<FunnelResponse>(`/v1/admin/funnel?${params.toString()}`, token, {
    signal,
  });
}

export async function getRevenue(
  token: string,
  window = "30d",
  signal?: AbortSignal,
): Promise<RevenueResponse> {
  const params = new URLSearchParams({ window });
  return adminRequest<RevenueResponse>(`/v1/admin/revenue?${params.toString()}`, token, {
    signal,
  });
}

export async function getAdminDirectOrders(
  token: string,
  options: { window?: string; status?: string; provider?: string; limit?: number } = {},
  signal?: AbortSignal,
): Promise<AdminDirectOrdersResponse> {
  const params = new URLSearchParams();
  if (options.window) params.set("window", options.window);
  if (options.status) params.set("status", options.status);
  if (options.provider) params.set("provider", options.provider);
  if (options.limit) params.set("limit", String(options.limit));
  const query = params.toString();
  return adminRequest<AdminDirectOrdersResponse>(
    `/v1/admin/direct/orders${query ? `?${query}` : ""}`,
    token,
    { signal },
  );
}

export async function createAdminAPIKey(
  token: string,
  input: CreateAPIKeyRequest,
  signal?: AbortSignal,
): Promise<CreateAPIKeyResponse> {
  return adminRequest<CreateAPIKeyResponse>("/v1/admin/api-keys", token, {
    method: "POST",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify(input),
    signal,
  });
}

export async function deleteAdminAPIKey(
  token: string,
  label: string,
  signal?: AbortSignal,
): Promise<DeleteAPIKeyResponse> {
  const params = new URLSearchParams({ label });
  return adminRequest<DeleteAPIKeyResponse>(
    `/v1/admin/api-keys?${params.toString()}`,
    token,
    { method: "DELETE", signal },
  );
}

export async function getAdminUsage(
  token: string,
  month?: string,
  signal?: AbortSignal,
): Promise<APIUsageResponse> {
  const params = new URLSearchParams();
  if (month?.trim()) {
    params.set("month", month.trim());
  }
  const query = params.toString();
  return adminRequest<APIUsageResponse>(
    `/v1/usage${query ? `?${query}` : ""}`,
    token,
    { signal },
  );
}

export type { APIKeyInfo, APIUsage };
