export type ChainFamily = "evm" | "solana" | "bitcoin";

export interface Chain {
  id: string;
  name: string;
  family: ChainFamily | string;
  evm_chain_id?: string;
  short_name?: string;
  native_symbol: string;
  native_decimals: number;
  explorer_url?: string;
  confirmations: number;
  logo_uri?: string;
}

export interface Token {
  chain_id: string;
  address: string;
  symbol: string;
  name: string;
  decimals: number;
  coingecko_id?: string;
  logo_uri?: string;
  verified: boolean;
  tags?: string[];
}

export type QuoteSide = "exact_in" | "exact_out";

export interface QuoteRequest {
  from_chain_id: string;
  to_chain_id: string;
  from_token: string;
  to_token: string;
  amount: string;
  side?: QuoteSide;
  slippage?: number;
  sender?: string;
  recipient?: string;
  refund_to?: string;
  integrator_fee?: number;
}

export interface TokenRef {
  chain_id: string;
  address: string;
  symbol: string;
  name?: string;
  decimals: number;
}

export interface FeeBreakdown {
  gas_raw?: string;
  gas_usd?: string;
  bridge_fee_usd?: string;
  protocol_fee_usd?: string;
  integrator_fee_usd?: string;
  total_usd?: string;
}

export interface RouteStep {
  type: string;
  provider?: string;
  from_chain_id: string;
  to_chain_id: string;
  from_token: string;
  to_token: string;
  amount_in?: string;
  amount_out?: string;
  eta_seconds?: number;
}

export interface RiskAssessment {
  level: string;
  flags?: string[];
}

export interface Quote {
  id: string;
  provider: string;
  provider_type: string;
  executable: boolean;
  fixed?: boolean;
  kyc_rating?: string;
  from_chain_id: string;
  to_chain_id: string;
  from_token: TokenRef;
  to_token: TokenRef;
  amount_in: string;
  amount_in_base_units?: string;
  amount_out: string;
  amount_out_base_units?: string;
  amount_in_usd?: string;
  amount_out_usd?: string;
  amount_out_min?: string;
  net_amount_out_usd?: string;
  fees: FeeBreakdown;
  eta_seconds: number;
  price_impact?: string;
  route?: RouteStep[];
  approval_address?: string;
  tx?: unknown;
  risk: RiskAssessment;
  warnings?: string[];
  expires_at?: string;
  raw?: unknown;
}

export interface QuoteResponse {
  request_id?: string;
  from_chain_id: string;
  to_chain_id: string;
  from_token: TokenRef;
  to_token: TokenRef;
  side: QuoteSide;
  quotes: Quote[];
  warnings?: string[];
  best_quote_id?: string;
}

export interface ErrorResponse {
  error: string;
  warnings?: string[];
}

export interface SolanaInstructionKey {
  pubkey: string;
  is_signer: boolean;
  is_writable: boolean;
}

export interface SolanaInstruction {
  program_id: string;
  keys: SolanaInstructionKey[];
  data: string;
}

export interface TransactionPayload {
  type?: string;
  chain_id?: string;
  from?: string;
  to?: string;
  value?: string;
  data?: string;
  encoding?: string;
  last_valid_block_height?: string;
  gas_limit?: string;
  gas_price?: string;
  max_fee_per_gas?: string;
  max_priority_fee_per_gas?: string;
  solana_instructions?: SolanaInstruction[];
  solana_lookup_tables?: string[];
  solana_signers?: string[];
  raw?: unknown;
}

export interface ApprovalPayload {
  token?: string;
  spender?: string;
  transaction: TransactionPayload;
}

export interface SwapBuildRequest extends QuoteRequest {
  provider: string;
  quote_id?: string;
}

export interface SwapBuildResponse {
  request_id?: string;
  provider: string;
  provider_type: string;
  quote_id?: string;
  provider_request_id?: string;
  bridge?: string;
  from_chain_id: string;
  to_chain_id: string;
  from_token: TokenRef;
  to_token: TokenRef;
  sender: string;
  recipient: string;
  amount_in: string;
  amount_out: string;
  amount_out_min?: string;
  approval?: ApprovalPayload;
  transaction: TransactionPayload;
  risk?: RiskAssessment;
  expires_at?: string;
  warnings?: string[];
  raw?: unknown;
}


export type SwapLifecycleStatus =
  | "not_found"
  | "pending"
  | "done"
  | "failed"
  | "unknown";

export interface TransactionStatus {
  chain_id?: string;
  tx_hash?: string;
  tx_link?: string;
  amount?: string;
  amount_base_units?: string;
  token_address?: string;
  token_symbol?: string;
  token_decimals?: number;
  timestamp?: number;
}

export interface ExplorerLink {
  url: string;
  description?: string;
}

export interface OutputStatus {
  amount?: string;
  amount_base_units?: string;
  token_address?: string;
  token_symbol?: string;
  token_decimals?: number;
  chain_id?: string;
  type?: string;
}

export interface SwapStatusResponse {
  id?: string;
  provider: string;
  tx_hash: string;
  provider_request_id?: string;
  bridge?: string;
  from_chain_id?: string;
  to_chain_id?: string;
  status: SwapLifecycleStatus | string;
  substatus?: string;
  substatus_message?: string;
  error?: string;
  tool?: string;
  sending?: TransactionStatus;
  receiving?: TransactionStatus;
  explorer_urls?: ExplorerLink[];
  diagnosis_url?: string;
  output?: OutputStatus;
  updated_at?: string;
}

export interface SwapTrackRequest {
  provider: string;
  tx_hash: string;
  approval_tx_hash?: string;
  provider_request_id?: string;
  bridge?: string;
  sender: string;
  recipient: string;
  from_chain_id: string;
  to_chain_id: string;
  from_token: TokenRef;
  to_token: TokenRef;
  amount_in: string;
  amount_out: string;
  amount_out_min?: string;
}

export interface SwapStatusQuery {
  id?: string;
  provider?: string;
  tx_hash?: string;
  provider_request_id?: string;
  bridge?: string;
  from_chain_id?: string;
  to_chain_id?: string;
}

export interface SwapRecord extends SwapStatusResponse {
  id: string;
  approval_tx_hash?: string;
  sender?: string;
  recipient?: string;
  from_token?: TokenRef;
  to_token?: TokenRef;
  amount_in?: string;
  amount_out?: string;
  amount_out_min?: string;
  created_at?: string;
}

export interface APIKeyInfo {
  label: string;
  fingerprint: string;
  rate_limit_rpm: number;
  source: "env" | "managed" | string;
  created_at?: string;
}

export interface APIKeyListResponse {
  keys: APIKeyInfo[];
}

export interface CreateAPIKeyRequest {
  label: string;
  rate_limit_rpm: number;
}

export interface CreateAPIKeyResponse {
  api_key: APIKeyInfo;
  key: string;
  warning: string;
}

export interface DeleteAPIKeyResponse {
  deleted: string;
}

export interface APIUsageCounts {
  requests: number;
  errors: number;
  quotes: number;
  builds: number;
}

export interface APIUsage extends APIUsageCounts {
  label: string;
  rate_limit_rpm: number;
  last_used_at?: string;
  months?: Record<string, APIUsageCounts>;
}

export interface APIUsageResponse {
  scope: string;
  month?: string;
  keys: APIUsage[];
}

export interface ProviderOperationStats {
  requests: number;
  errors: number;
  duration_sum_seconds: number;
  duration_count: number;
}

export interface ProviderHealthItem {
  name: string;
  kind: string;
  configured: boolean;
  operations?: Record<string, ProviderOperationStats>;
}

export interface ProviderHealthResponse {
  providers: ProviderHealthItem[];
  cross_chain_providers: string[];
  same_chain_providers: string[];
}
