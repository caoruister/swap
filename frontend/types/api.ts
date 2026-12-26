export type ChainFamily = "evm" | "solana" | "bitcoin" | "tron" | "litecoin" | "ton";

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
  strategy?: string;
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
  execution_mode?: "wallet" | "indicative";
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
  strategy?: string;
  strategy_reason?: string;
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
  amount_in_usd?: string;
  platform_fee_usd?: string;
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
  business_errors?: number;
  duration_sum_seconds: number;
  duration_count: number;
  duration_p50_seconds?: number;
  duration_p95_seconds?: number;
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
  direct_providers?: string[];
  observed_since?: string;
}

export interface ProviderScoreDimension {
  key: string;
  label: string;
  weight: number;
  score?: number;
  rated: boolean;
  samples: number;
  detail?: string;
}

export interface ProviderScoreItem {
  provider: string;
  kind?: string;
  status: string;
  rating: string;
  rated: boolean;
  score?: number;
  coverage_percent: number;
  quote_samples: number;
  tracked_swaps: number;
  completed_swaps: number;
  failed_swaps: number;
  pending_swaps?: number;
  expired_swaps?: number;
  refunded_swaps?: number;
  average_drift_percent?: number;
  average_arrival_seconds?: number;
  dimensions: ProviderScoreDimension[];
  reason?: string;
  evaluated_at: string;
}

export interface ProviderScoreWeights {
  transaction_success: number;
  safety: number;
  output_accuracy: number;
  exception_handling: number;
  arrival_speed: number;
  api_stability: number;
}

export interface ProviderScoreMinimums {
  transaction_success: number;
  safety: number;
  output_accuracy: number;
  exception_handling: number;
  arrival_speed: number;
  api_stability: number;
  rated_coverage_percent: number;
}

export interface ProviderScoreResponse {
  providers: ProviderScoreItem[];
  weights: ProviderScoreWeights;
  minimum_samples: ProviderScoreMinimums;
  generated_at: string;
}

export interface BenchmarkTotals {
  samples: number;
  wallets: number;
  pairs: number;
  swapmesh_better: number;
  swapmesh_better_percent?: string;
  average_best_diff_percent?: string;
  first_recorded_at?: string;
  last_recorded_at?: string;
}

export interface BenchmarkWalletSummary {
  wallet: string;
  samples: number;
  swapmesh_better: number;
  swapmesh_better_percent?: string;
  wallet_route_samples: number;
  direct_route_samples: number;
  average_wallet_route_diff_percent?: string;
  average_direct_route_diff_percent?: string;
  average_best_diff_percent?: string;
  last_recorded_at?: string;
}

export interface BenchmarkPairSummary {
  from_chain_id: string;
  to_chain_id: string;
  from_chain_name?: string;
  to_chain_name?: string;
  from_token: string;
  to_token: string;
  amount: string;
  samples: number;
  swapmesh_better: number;
  swapmesh_better_percent?: string;
  average_wallet_amount_out?: string;
  average_swapmesh_wallet_amount_out?: string;
  average_swapmesh_direct_amount_out?: string;
  average_best_diff_percent?: string;
  last_recorded_at?: string;
}

export interface BenchmarkSample {
  id: string;
  recorded_at: string;
  wallet: string;
  from_chain_id: string;
  to_chain_id: string;
  from_chain_name?: string;
  to_chain_name?: string;
  from_token: string;
  to_token: string;
  amount: string;
  wallet_amount_out: string;
  swapmesh_wallet_amount_out?: string;
  swapmesh_wallet_provider?: string;
  swapmesh_direct_amount_out?: string;
  swapmesh_direct_provider?: string;
  method?: string;
  swapmesh_best_amount_out?: string;
  swapmesh_best_provider?: string;
  wallet_route_diff_percent?: string;
  direct_route_diff_percent?: string;
  best_diff_percent?: string;
  swapmesh_better: boolean;
}

export interface BenchmarkSummaryResponse {
  generated_at: string;
  totals: BenchmarkTotals;
  wallets: BenchmarkWalletSummary[];
  pairs: BenchmarkPairSummary[];
  recent: BenchmarkSample[];
}

export interface CreateBenchmarkSampleRequest {
  wallet: string;
  from_chain_id: string;
  to_chain_id?: string;
  from_token: string;
  to_token: string;
  amount: string;
  wallet_amount_out: string;
  swapmesh_wallet_amount_out?: string;
  swapmesh_wallet_provider?: string;
  swapmesh_direct_amount_out?: string;
  swapmesh_direct_provider?: string;
  method?: string;
}

export interface CreateBenchmarkSampleResponse {
  sample: BenchmarkSample;
  warnings?: string[];
}

export interface BenchmarkCompareResponse {
  result: BenchmarkSample;
  warnings?: string[];
}

export interface AlertConditions {
  min_amount_out?: string;
  min_rate?: string;
  max_fee_usd?: string;
  max_eta_seconds?: number;
}

export interface AlertQuoteSnapshot {
  provider: string;
  quote_id?: string;
  source?: string;
  fixed?: boolean;
  kyc_rating?: string;
  amount_out: string;
  amount_out_usd?: string;
  rate: string;
  fee_usd?: string;
  eta_seconds?: number;
  risk_level?: string;
  risk_flags?: string[];
  observed_at: string;
}

export interface AlertNotification {
  triggered_at: string;
  message: string;
  quote?: AlertQuoteSnapshot;
}

export interface PriceAlert {
  id: string;
  created_at: string;
  updated_at: string;
  from_chain_id: string;
  to_chain_id: string;
  from_token: TokenRef;
  to_token: TokenRef;
  amount: string;
  source?: string;
  strategy?: string;
  conditions: AlertConditions;
  status: string;
  triggered_at?: string;
  last_checked_at?: string;
  last_error?: string;
  last_quote?: AlertQuoteSnapshot;
  notifications?: AlertNotification[];
}

export interface CreatePriceAlertRequest {
  from_chain_id: string;
  to_chain_id: string;
  from_token: string;
  to_token: string;
  amount: string;
  source?: string;
  strategy?: string;
  conditions: AlertConditions;
}

export interface AlertListResponse {
  alerts: PriceAlert[];
}

export interface AlertCheckResponse {
  alerts: PriceAlert[];
  checked: number;
}

export interface QuoteStatsSummary {
  samples: number;
  first_recorded_at?: string;
  last_recorded_at?: string;
  best_amount_out?: string;
  average_best_amount_out?: string;
  lowest_best_amount_out?: string;
  average_spread?: string;
  max_spread?: string;
  average_spread_percent?: string;
  best_provider?: string;
}

export interface ProviderQuoteStats {
  provider: string;
  observations: number;
  quotes: number;
  risky_quotes?: number;
  provider_risk_quotes?: number;
  wins: number;
  win_rate: string;
  best_amount_out?: string;
  average_amount_out?: string;
  average_eta_seconds?: number;
  executable_rate?: string;
  last_quoted_at?: string;
}

export interface QuoteStatsResponse {
  summary: QuoteStatsSummary;
  providers: ProviderQuoteStats[];
}

export interface QuoteComparePair {
  from_chain_id: string;
  to_chain_id: string;
  from_token: string;
  to_token: string;
  from_chain_name?: string;
  to_chain_name?: string;
  summary: QuoteStatsSummary;
  providers: ProviderQuoteStats[];
}

export interface QuoteCompareResponse {
  since?: string;
  source?: string;
  pairs: QuoteComparePair[];
}

export interface SplitQuoteSummary {
  quote_id?: string;
  provider: string;
  amount_in?: string;
  amount_out: string;
  amount_out_usd?: string;
  amount_out_min?: string;
  fee_total_usd?: string;
  eta_seconds?: number;
  risk?: RiskAssessment;
}

export interface SplitQuoteLeg extends SplitQuoteSummary {
  index: number;
  error?: string;
}

export interface SplitQuotePlan {
  amount_in: string;
  strategy: string;
  legs_requested: number;
  legs_feasible: number;
  feasible: boolean;
  atomic: boolean;
  recommended: "split" | "direct" | "none" | string;
  direct?: SplitQuoteSummary;
  legs: SplitQuoteLeg[];
  split_amount_out?: string;
  split_amount_out_usd?: string;
  total_eta_seconds?: number;
  improvement_amount_out?: string;
  improvement_percent?: string;
  warnings?: string[];
}

export interface SplitQuoteResponse {
  request_id?: string;
  from_chain_id: string;
  to_chain_id: string;
  from_token: TokenRef;
  to_token: TokenRef;
  side: QuoteSide;
  plan: SplitQuotePlan;
}

export interface MultiHopHub {
  chain_id: string;
  token: string;
}

export interface MultiHopHop extends SplitQuoteSummary {
  index: number;
  from_token: TokenRef;
  to_token: TokenRef;
  error?: string;
}

export interface MultiHopPath {
  index: number;
  intermediate_tokens?: TokenRef[];
  hops: MultiHopHop[];
  feasible: boolean;
  amount_out?: string;
  amount_out_usd?: string;
  total_eta_seconds?: number;
  improvement_amount_out?: string;
  improvement_percent?: string;
  risk?: RiskAssessment;
  error?: string;
}

export interface MultiHopPlan {
  amount_in: string;
  strategy: string;
  max_hops: number;
  atomic: boolean;
  recommended: "multihop" | "direct" | "none" | string;
  reason?: string;
  direct?: SplitQuoteSummary;
  paths: MultiHopPath[];
  best_path_index?: number;
  improvement_amount_out?: string;
  improvement_percent?: string;
  warnings?: string[];
}

export interface MultiHopQuoteResponse {
  request_id?: string;
  from_chain_id: string;
  to_chain_id: string;
  from_token: TokenRef;
  to_token: TokenRef;
  side: QuoteSide;
  plan: MultiHopPlan;
}

export interface DirectSwapQuoteRequest {
  from_chain_id: string;
  to_chain_id?: string;
  from_token: string;
  to_token: string;
  amount: string;
  recipient?: string;
  refund_to?: string;
}

export interface DirectSwapOrderRequest extends DirectSwapQuoteRequest {
  recipient: string;
  provider?: string;
  idempotency_key?: string;
}

export interface DirectSwapQuote {
  provider: string;
  provider_type: string;
  quote_id?: string;
  executable: boolean;
  execution_mode?: "direct" | "indicative";
  fixed?: boolean;
  from_chain_id: string;
  to_chain_id: string;
  from_token: TokenRef;
  to_token: TokenRef;
  amount_in: string;
  amount_out: string;
  amount_out_usd?: string;
  rate?: string;
  min_amount?: string;
  max_amount?: string;
  eta_seconds?: number;
  expires_at?: string;
  kyc_rating?: string;
  kyc_required?: boolean;
  custodial: boolean;
  refund_policy?: string;
  terms_url?: string;
  risk?: RiskAssessment;
  warnings?: string[];
}

export interface DirectSwapQuotesResponse {
  request_id?: string;
  from_chain_id: string;
  to_chain_id: string;
  from_token: TokenRef;
  to_token: TokenRef;
  amount: string;
  quotes: DirectSwapQuote[];
  best_provider?: string;
  disclosures: string[];
  warnings?: string[];
}

export interface DirectDepositInstructions {
  address: string;
  memo?: string;
  memo_required?: boolean;
  amount: string;
  asset?: string;
  network?: string;
}

export interface DirectSwapOrder {
  id: string;
  provider: string;
  provider_order_id?: string;
  status: string;
  from_chain_id: string;
  to_chain_id: string;
  from_token: TokenRef;
  to_token: TokenRef;
  amount_in: string;
  amount_out: string;
  quoted_amount_out?: string;
  amount_out_usd?: string;
  rate?: string;
  recipient: string;
  refund_to?: string;
  deposit: DirectDepositInstructions;
  eta_seconds?: number;
  kyc_rating?: string;
  kyc_required?: boolean;
  custodial: boolean;
  refund_policy?: string;
  terms_url?: string;
  payout_tx_hash?: string;
  refund_tx_hash?: string;
  failure_reason?: string;
  created_at: string;
  updated_at: string;
  expires_at?: string;
  last_checked_at?: string;
  last_error?: string;
}

export interface DirectSwapOrderResponse {
  request_id?: string;
  order: DirectSwapOrder;
  disclosures: string[];
  warnings?: string[];
}

export interface DirectProviderInfo {
  name: string;
  status: string;
  custodial: boolean;
  direct_transfer: boolean;
}

export interface DirectProvidersResponse {
  providers: DirectProviderInfo[];
  disclosures: string[];
}

export interface QuoteTrendPoint {
  bucket_start: string;
  samples: number;
  highest_amount_out?: string;
  average_amount_out?: string;
  lowest_amount_out?: string;
  average_best_amount_out?: string;
  average_spread_percent?: string;
  best_provider?: string;
}

export interface QuoteTrendResponse {
  from_chain_id?: string;
  to_chain_id?: string;
  from_token?: string;
  to_token?: string;
  bucket_seconds: number;
  samples: number;
  first_recorded_at?: string;
  last_recorded_at?: string;
  points: QuoteTrendPoint[];
}

export interface FunnelStage {
  stage: string;
  label: string;
  wallet: number;
  direct: number;
  total: number;
  conversion_percent?: string;
}

export interface FunnelWalletOutcomes {
  tracked: number;
  pending: number;
  done: number;
  failed: number;
}

export interface FunnelDirectOutcomes {
  orders: number;
  awaiting_deposit: number;
  expired_unpaid: number;
  paid_in_progress: number;
  completed: number;
  failed: number;
  refunded: number;
}

export interface FunnelResponse {
  generated_at: string;
  window: string;
  since?: string;
  stages: FunnelStage[];
  wallet: FunnelWalletOutcomes;
  direct: FunnelDirectOutcomes;
  warnings?: string[];
}

export interface RevenueProviderRow {
  provider: string;
  tracked: number;
  completed: number;
  pending: number;
  failed: number;
  tracked_volume_usd: string;
  completed_volume_usd: string;
  completed_fee_usd: string;
  pending_fee_usd: string;
  unpriced: number;
}

export interface RevenueDirectRow {
  provider: string;
  orders: number;
  completed: number;
  expired_unpaid: number;
  paid_in_progress: number;
  completed_volume_usd: string;
  affiliate_configured: boolean;
}

export interface RevenueAPIUsage {
  keys: number;
  requests: number;
  errors: number;
  quotes: number;
  builds: number;
}

export interface RevenueFeeConfig {
  provider: string;
  fee_percent: number;
  fee_side?: string;
  referrer_configured: boolean;
}

export interface RevenueTotals {
  tracked_swaps: number;
  completed_swaps: number;
  unpriced_swaps: number;
  completed_volume_usd: string;
  completed_fee_usd: string;
  pending_fee_usd: string;
  direct_completed_orders: number;
  direct_completed_volume_usd: string;
}

export interface RevenueResponse {
  generated_at: string;
  window: string;
  since?: string;
  wallet: RevenueProviderRow[];
  direct: RevenueDirectRow[];
  api: RevenueAPIUsage;
  fee_config: RevenueFeeConfig[];
  totals: RevenueTotals;
  warnings?: string[];
}

export interface AdminDirectOrder {
  id: string;
  provider: string;
  provider_order_id?: string;
  status: string;
  from_chain_id: string;
  to_chain_id: string;
  from_token: string;
  to_token: string;
  amount_in: string;
  amount_out: string;
  quoted_amount_out?: string;
  created_at: string;
  updated_at: string;
  expires_at?: string;
  last_checked_at?: string;
  payout_tx_hash?: string;
  refund_tx_hash?: string;
  failure_reason?: string;
  last_error?: string;
}

export interface AdminDirectOrdersResponse {
  generated_at: string;
  window: string;
  since?: string;
  status?: string;
  provider?: string;
  limit: number;
  total: number;
  matched: number;
  counts: Record<string, number>;
  orders: AdminDirectOrder[];
}
