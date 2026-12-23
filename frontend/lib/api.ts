import type {
  APIKeyInfo,
  APIKeyListResponse,
  APIUsage,
  APIUsageResponse,
  ProviderHealthResponse,
  Chain,
  CreateAPIKeyRequest,
  CreateAPIKeyResponse,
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
    let message =
      body.error?.trim() ||
      (body.cloudflare_error ? body.title?.trim() : "") ||
      body.message?.trim() ||
      [body.title?.trim(), body.detail?.trim()].filter(Boolean).join(": ") ||
      text.trim() ||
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
