# Swap Aggregator Architecture

This document describes the current backend layout after the SWAP-002/SWAP-003
foundation and the planned modules for the Web UI and cross-chain providers.

## Current modules

```
cmd/httpapi/                 HTTP API (package main)
  main.go                    route registration + server entry
  api_v2.go                  /v1/chains, /v1/tokens, /v1/quotes
  quote_history.go           /v1/quotes/history, /v1/quotes/stats + snapshot recording
  quote_trend.go             /v1/quotes/trend time-bucketed output trend handler
  quote_compare.go           /v1/quotes/compare per-route comparison across recorded snapshots
  quote_split.go             /v1/quotes/split non-atomic split route planning
  quote_multihop.go          /v1/quotes/multihop non-atomic multi-hop route planning
  quote_plan_input.go        shared split/multihop request validation
  direct_swap.go             /v1/direct/* direct transfer quotes, orders and status refresh
  direct_order_checker.go    background direct order reconciliation + retry backoff
  benchmark.go               /v1/benchmark/* live comparison, public/admin sample capture, summary
  quote_fetch.go             shared provider fan-out helper (quotes, risk, blocklist)
  provider_score.go          /v1/providers/score, provider blocklist env parsing
  alerts.go                  /v1/alerts CRUD, /v1/alerts/check, /v1/alerts/rearm
  alert_checker.go           background alert evaluation + request grouping
  alert_quotes.go            alert quote fan-out using configured providers
  swap_build.go              /v1/swap/build transaction construction
  swap_status.go             /v1/swap/track, /v1/swap/status, /v1/swap/history
  observability.go           security headers, rate limit, metrics middleware/handler
  config.go                  /v1/config public platform configuration
  quote_cache.go             short-lived selected quote cache for build binding
  provider_health.go         /v1/providers/health configured provider stats
  api_keys.go                API key auth, per-key quotas and /v1/usage
  crosschain_hub.go          cross-chain provider selection from env (LI.FI default)
  dex_hub.go                 same-chain DEX provider selection from env (Jupiter default)
  http_middleware.go         optional CORS allowlist + quote headers
  types.go                   legacy quote/trade models + provider interfaces
  globals.go                 shared configuration, caches, circuit state
  handlers_legacy.go         legacy /v1/swaprate, /v1/swaptrade, /v1/swapstatus/stream
  coins.go                   CoinGecko coin list, network expansion, chain mapping
  providers.go               provider factory + env configuration
  provider_*.go              dex provider implementations (0x, 1inch, paraswap, openocean, odos, external)
  provider_circuit.go        circuit breaker for generic external adapters
  provider_multiquote.go     concurrent MultiQuoteProvider + sorting/debug helpers
  pricing_legacy.go          USD pricing cache and legacy decimal helpers
  selfcheck.go               startup provider self-check
  tokens_legacy.go           legacy symbol -> token address maps
  api_v2_test.go             handler tests for the unified API

internal/
  chains/                    canonical chain registry (EVM, Solana, Bitcoin, Tron, Litecoin, TON)
  tokens/                    curated token registry per chain
  models/                    unified QuoteRequest / Quote / QuoteResponse
  pricing/                   exact big.Int decimal <-> base-unit helpers
  aggregator/                cross-chain aggregator fan-out + build/status dispatch
  alerts/                    anonymous price alert store, condition validation and evaluation
  quotehistory/              sanitized quote snapshot store, provider stats and trend buckets
  routeplan/                 non-atomic route planning (split legs, multi-hop hubs, totals, comparison)
  directswap/                direct transfer provider adapters (generic HTTP + SideShift), quote normalization and deposit order store
  routing/                   quote ranking strategies (output, speed, risk, steps, fixed rate)
  providerscore/             evidence-based provider credit rating (quote, tracking, ops inputs)
  transaction/               EVM transaction/approval normalization + validation
  risk/                      quote/build risk flag evaluation
  ratelimit/                 in-memory fixed-window rate limiter
  apikeys/                   API key registry, per-key quotas, monthly usage and JSON persistence
  metrics/                   Prometheus-style counters/duration summaries
  tracking/                  swap record store (memory/JSON file) + status service
  providers/crosschain/lifi/   LI.FI quote, transaction and status adapter
  providers/crosschain/rango/  Rango Basic API quote, swap and status adapter
  providers/crosschain/bungee/ Bungee (Socket Swap V3) quote, swap and status adapter
  providers/crosschain/relay/  Relay v3 quote, step-building and status adapter
  providers/crosschain/thorchain/ THORChain quote-only native cross-chain adapter
  providers/dex/jupiter/       Jupiter Solana quote, swap and status adapter
  providers/dex/okx/           OKX DEX same-chain EVM quote, approval/swap and status adapter
  providers/dex/paraswap/      ParaSwap (Velora Market API) same-chain EVM quote, approval/swap and receipt status adapter

frontend/                    Next.js 16 Web UI (App Router, TypeScript, Tailwind v4)
  app/                       robots/sitemap/manifest/icon plus two root-layout route groups: (en) with the English pages (/, /swap, /swap/[pair], /bridge, /bridge/[pair], /coins, /coins/[coin], /direct, /direct/order/[id], /providers, /providers/[provider], /rates, /compare, /benchmark, /developers, /embed, /admin) and (zh) with the Simplified Chinese pages under /zh (/zh, /zh/direct, /zh/swap, /zh/swap/[pair], /zh/bridge, /zh/bridge/[pair], /zh/coins, /zh/coins/[coin], /zh/benchmark, /zh/providers, /zh/providers/[provider], /zh/rates, /zh/compare, /zh/direct/order/[id])
  components/                HomePage, DirectPage, SwapRoutesPage, SwapPairPage, BridgeRoutesPage, BridgeRoutePage, CoinsPage, CoinPage, BenchmarkPage, ProvidersPage, ProviderProfilePage, RatesPage, ComparePage and DirectOrderTrackingPage (shared English/Chinese pages), LocaleProvider (locale context + useT), LocaleSwitch (per-page language switcher), SwapWidget, DirectSwapWidget, DirectOrderTracker, DepositAddressQr, PairRouteEvidence, EmbedWidget, BrandMark, AdminConsole, SwapPanel, QuotePanel, ExecuteSwap, TransactionHistory, PriceAlerts, SplitRoutePlanner, MultiHopPlanner, ProviderDirectory, ProviderProfile, BenchmarkWorkspace, WalletQuoteComparator, BenchmarkEvidence, BenchmarkBoard, RatesBoard, RateTrendChart, WalletProvider, WalletConnectModal, selectors, icons
  e2e/                       Playwright specs + deterministic quote stub and cross-origin SDK host page
  playwright.config.ts       starts stub, Go API and built Next.js app for E2E
  hooks/                     useChains, useTokens, useQuotes (debounce + abort), useSwapHistory (polling)
  lib/                       typed API client, i18n dictionaries + localized href helpers, swap/bridge pair definitions, routing strategy definitions, brand/theme helpers, EIP-1193/Solana wallet helpers, WalletConnect EVM/Solana adapters, formatting
  public/                    embed.js partner SDK and openapi.yaml machine-readable API contract
  types/                     API models

scripts/
  preflight.sh               post-deploy API/header/SEO/embed/admin verification checks
```

The cross-chain providers are registered by `cmd/httpapi/crosschain_hub.go` at
startup. LI.FI is enabled by default; Rango is added when `SWAP_RANGO_API_KEY`
is configured, Bungee when `SWAP_BUNGEE_API_KEY` or `SWAP_BUNGEE_AFFILIATE` is
configured, and Relay when `SWAP_RELAY_API_KEY` is configured (or providers can
be listed explicitly in `SWAP_CROSSCHAIN_PROVIDERS`). THORChain is an explicit
opt-in quote-only provider (`SWAP_CROSSCHAIN_PROVIDERS=...,thorchain`) backed by
the public THORNode gateway; its quotes are marked non-executable and skipped for
halted pools or unsupported assets. OKX DEX (`SWAP_CROSSCHAIN_PROVIDERS=...,okx`
or auto-enabled with `OKX_API_KEY`/`OKX_SECRET_KEY`/`OKX_PASSPHRASE`) and
ParaSwap (`SWAP_CROSSCHAIN_PROVIDERS=...,paraswap` or auto-enabled when
`SWAP_PARASWAP_PARTNER` is set) implement `SameChainQuoter` +
`SameChainOnlyQuoter`: they serve wallet-executable EVM same-chain
quotes/builds and are skipped for cross-chain fan-out.
`SWAP_CROSSCHAIN_PROVIDERS=none` disables all cross-chain providers.

Same-chain Solana support is registered by `cmd/httpapi/dex_hub.go`. Jupiter is
enabled by default (`SWAP_DEX_PROVIDERS=jupiter`); set `SWAP_DEX_PROVIDERS=none`
to disable it. `SWAP_JUPITER_RPC_URL` configures the Solana JSON-RPC endpoint
used for status tracking. Optional Jupiter platform fees use
`SWAP_JUPITER_FEE_BPS` + `SWAP_JUPITER_FEE_ACCOUNT`; quote requests pass
`platformFeeBps`, swap builds pass `feeAccount`, and quote responses map
`platformFee.amount` to `fees.integrator_fee_usd`.

LI.FI maps Tron (`tron:728126428` → LI.FI chain `728126428`), using the native
TRX address `T9yD14Nj9j7xAB4dbGeiX9h8unkKHxuWwb` for native quotes and a
Base58Check placeholder address for quote-only requests. Tron USDT TRC20
(`TR7NHqjeKQxGTCi8q8ZY4pL8otSzgjLj6t`) and TRX are registered in
`internal/tokens`.

LI.FI quotes are mapped into the unified `models.Quote` format, including
normalized amounts, fee/gas USD breakdown, route steps from `includedSteps`,
ETA, raw transaction request, risk flags and expiry. When the caller omits
sender/recipient addresses, chain-specific placeholder addresses are used for
quote-only requests and warnings are returned. Placeholders must be valid wallet
addresses (LI.FI rejects token mints as recipients and skips routes for empty
addresses), so the Solana placeholder is a wallet address rather than wrapped
SOL and the Bitcoin placeholder has on-chain history.

Routing gaps are separated from provider outages through `models.ErrNoRoute`.
LI.FI/Rango/Bungee/Relay mark unsupported chains, HTTP 4xx route failures and
no-route results with `models.NoRoute(...)`; the cross-chain aggregator keeps
these out of its failure list and returns `ErrNoRoute` when no provider quoted
the pair. `/v1/quotes` answers such routing gaps with `200`, an empty `quotes`
list and the provider reasons in `warnings`, so proxies and CDNs do not replace
the body with an opaque error page; `502` is reserved for genuine upstream
provider failures.

Each provider's quote response is cached by the cross-chain aggregator for
`SWAP_QUOTE_CACHE_TTL` (default `8s`, capped at `60s`, `0`/`off` disables) keyed
by provider, resolved chains/tokens, amount, side, slippage, fee and
sender/recipient/refund addresses. Concurrent identical requests share a single
in-flight provider call; failures are never cached; a cached window is clipped
to the earliest quote expiry minus five seconds. Cached responses are deep-copied
before being returned and bypass the provider health observer, so reliability
metrics only reflect real upstream calls. This keeps quote-only bursts from
consuming provider quotas such as Relay's default 50 requests/minute per app.

Providers signal HTTP 429 responses with `models.RateLimited(...)` /
`models.ErrRateLimited`. When the cross-chain aggregator sees that error it
pauses the provider for `SWAP_PROVIDER_RATELIMIT_COOLDOWN` (default `60s`, max
`30m`, `0`/`off` disables) and the following quote requests skip the provider
with a cooldown warning instead of calling the throttled API again. Cached
quotes are still served during a cooldown, and the pause is applied only to the
quote fan-out; build and status calls keep their own `429` handling.

Rango maps Tron (`tron:728126428` → Rango `TRON`, asset `TRON` or
`TRON--<trc20-address>`) in addition to EVM chains, Solana and Bitcoin.

Rango quotes are mapped from the Basic API `route` object: output/base-unit
amounts, `feeUsd`, `estimatedTimeInSeconds`, `path` steps, `priceImpact` and
`resultType` (`OK`/`HIGH_IMPACT`; `NO_ROUTE` and `INPUT_LIMIT_ISSUE` are marked
as `models.ErrNoRoute` routing gaps). Numeric fields accept both JSON numbers and strings because
Rango returns some numeric values as strings. Rango's Basic quote does not
include a transaction payload; `/v1/swap/build` calls `/basic/swap` with
`disableEstimate=true` to construct it. The raw Rango `requestId` is preserved
as `provider_request_id` so `/basic/status` can poll it later.

Bungee maps Socket Swap V3 routes (EVM and Solana source/destination): the best
route by output amount becomes a normalized quote with gas/protocol fees, ETA,
approval target and an `evm_tx`, `svm_instructions`/`svm_tx` or
`svm_versioned_tx` payload. For EVM origins `/v1/swap/build` re-quotes, builds
the ERC20 approval transaction when needed and returns the swap transaction; for
Solana origins it normalizes and validates instruction arrays/lookup tables or
returns a base64 v0 transaction for browser-side compilation and signing. The
Socket `quoteId` is preserved as `provider_request_id` for `/v3/swap/status`
polling.

Relay v3 maps `details.currencyIn/currencyOut`, fees, ETA and quote steps.
`approve` and `deposit`/`swap` transaction steps become the optional approval
and main transaction; signature-based steps are marked non-executable and
rejected during build. Relay's `requestId` is preserved as
`provider_request_id` for `/intents/status/v3` polling.

## Unified quote flow

1. Client calls `POST /v1/quotes` with chain ids, token symbol/address, decimal
   amount, side, slippage and optional sender/recipient/refund fields.
2. Chains and tokens are resolved through `internal/chains` and
   `internal/tokens`; unsupported chain/token/amount/strategy values return
   HTTP 400 with a JSON `{ "error": ... }` envelope. Quote ranking is delegated
   to `internal/routing.Sort`, which applies the requested strategy
   (`best_output` default, `fastest`, `lowest_risk`, `fewest_steps`,
   `fixed_rate`) and returns a `strategy_reason`. The `lowest_risk` strategy
   uses `currentProviderScoreMap()` (rated Provider Scores only) as a
   tie-breaker after risk level and flags. `strategy` and `strategy_reason` are
   echoed in the response and stored in the quote snapshot.
3. Same-chain EVM requests merge two sources: the legacy `QuoteProvider`
   DEX aggregator adapter (0x/1inch/ParaSwap/OpenOcean/Odos) and same-chain
   quotes from `CrossChainAggregator.GetSameChainQuotes`, which queries only
   providers implementing `SameChainQuoter` (LI.FI, OKX DEX and ParaSwap).
   Legacy quotes for a provider the aggregator already builds (for example the
   legacy ParaSwap adapter while `paraswap` is enabled) are dropped so the
   wallet-executable quote is the only one returned. Solana same-chain requests
   go to Jupiter (`/swap/v1/quote`), mapping native SOL to wrapped SOL and
   converting `priceImpactPct` and `routePlan` into the unified quote model.
   Provider amounts are normalized into both decimal strings and base units
   using token decimals from the registry.
4. Cross-chain requests go through `internal/aggregator.CrossChainAggregator`,
   which fans out to the configured providers (LI.FI by default, Rango, Bungee
   and Relay when their credentials are configured). If no provider is
   configured the response is `200` with an empty quote list and an explanatory
   warning.
5. Before risk evaluation and ranking, `classifyQuoteExecution` checks every
   quote against the same source-chain/provider rules enforced by the build
   handler (`walletExecutionSupported`). Quotes the wallet flow cannot build
   are downgraded to `executable: false` / `execution_mode: "indicative"` with
   a warning (for example Bitcoin-source LI.FI quotes and legacy same-chain DEX
   aggregator quotes), while buildable quotes get `execution_mode: "wallet"`.
   This guarantees `best_quote_id` and the Web recommendation only select
   routes the user can actually execute; when a pair has no executable wallet
   route the Web widget recommends direct transfer instead.
6. For executable quotes, the client calls `POST /v1/swap/build` with the
   selected `quote_id`, provider and real sender/recipient. Returned quotes are
   cached briefly by id; the build handler verifies provider/chains/tokens and
   rejects re-quotes whose `amount_out_min` is worse than the selected quote.
   When a fresh quote drifts only slightly (its minimum dips below the displayed
   quote) but its expected output still meets the displayed minimum, the build
   succeeds with a `quote drifted during build` warning instead of failing on
   market noise. Providers that cannot execute in the wallet flow (same-chain
   DEX aggregators) return `400`; provider rate limits return `429`.
   The handler validates the request (source chain family, destination address
   family, amount/slippage). EVM cross-chain routes call the selected aggregator
   provider and return an unsigned EVM transaction plus optional ERC20 approval;
   EVM same-chain OKX DEX swaps call `/api/v6/dex/aggregator/swap` (and
   `/approve-transaction` for ERC20 sources) and return the router transaction;
   EVM same-chain ParaSwap swaps re-quote and post the fresh priceRoute to
   Velora `POST /transactions/:chainId` and return the Augustus router
   transaction (with an ERC20 `approve` for non-native sources);
   Solana same-chain routes call Jupiter `/swap/v1/swap` and return a base64
   serialized `VersionedTransaction` with `last_valid_block_height`;
   Solana-source cross-chain routes through LI.FI return its base64
   `transactionRequest.data` as a Solana `TransactionPayload`; Bungee Solana
   routes return either a base64 `svm_versioned_tx` or normalized
   `solana_instructions` (with optional lookup tables and ephemeral signers)
   for browser-side compilation.
7. Before returning built transactions, the handler validates payload structure
   (EVM chain, non-zero target, calldata selector/hex, quantity fields; or
   Solana chain/addresses, base64 payload size and block-height integer) and
   attaches a merged risk assessment (slippage, price impact, missing min output,
   long ETA, placeholder/mock flags). Malformed provider transactions return 502.
8. In the Web UI, selected quotes display a live expiry countdown and block
   execution once expired until quotes are refreshed. The active EVM provider
   (injected EIP-1193 or WalletConnect v2) switches to the source chain, sends
   and confirms the approval transaction when present, then sends the swap
   transaction. For Solana-source routes (Jupiter same-chain, LI.FI/Bungee
   cross-chain), an injected Solana wallet
   (`window.phantom.solana`/`window.solana`) or a WalletConnect v2 Solana
   session deserializes the versioned transaction, signs and broadcasts it
   (`solana_signAndSendTransaction`, falling back to `solana_signTransaction` +
   Solana RPC `sendTransaction`), then polls Solana RPC for confirmation. When
   the build returns `solana_instructions`, the browser fetches the latest
   blockhash and address lookup tables over `NEXT_PUBLIC_SOLANA_RPC_URL`,
   compiles a v0 `TransactionMessage`, and signs/broadcasts the result.
   Wallet rejections, failed receipts and Solana confirmation failures return
   the UI to an executable state with an inline error and explorer links; failed
   source transactions are not registered as pending tracking records.
   WalletConnect is enabled when `NEXT_PUBLIC_WALLETCONNECT_PROJECT_ID` is baked
   into the frontend build; both EVM and Solana use
   `@walletconnect/universal-provider` with a shared in-app QR/copy-URI modal.
   The EVM adapter implements EIP-1193 `request` (accounts, chain id, chain
   switch/add, `eth_sendTransaction`, receipt lookup via the EVM RPC map), and
   the Solana adapter handles session accounts, signing and optional RPC
   broadcast fallback. Signing is non-custodial and keys never reach the backend.
8. After source confirmation the UI calls `POST /v1/swap/track`; the backend
   stores a pending record keyed by sender address (optionally persisted to
   `SWAP_TRACKING_FILE`). Repeated registrations for the same sender, provider
   and transaction hash return the existing record, and the UI keeps the
   tracking payload so a failed registration can be retried without duplicates.
   `GET /v1/swap/status` maps LI.FI `/v1/status`, Rango
   `/basic/status` and Solana RPC `getSignatureStatuses` into a normalized
   lifecycle (`not_found`, `pending`, `done`, `failed`, `unknown`), preserving
   source/destination tx details, explorer links and diagnosis URLs. Bungee
   status uses Socket `/v3/swap/status` and Relay uses `/intents/status/v3`,
   both keyed by `provider_request_id`. Active records are polled until final or
   until the bounded retry window; failures stop polling and surface recovery
   details.
9. `GET /v1/swap/history?address=...` returns recent records for the connected
   wallet address (the UI queries both connected EVM and Solana addresses).
   Records contain public addresses, hashes and route metadata only.
10. `/v1/*` requests pass through security headers, CORS, request metrics and
    per-client rate limiting (`SWAP_RATE_LIMIT_RPM`). Optional API keys
    (`SWAP_API_KEYS`) are validated via `X-API-Key` or `Authorization: Bearer`;
    valid keys receive their own quota bucket and usage counters (optionally
    persisted to `SWAP_USAGE_FILE` with monthly buckets), and
    `GET /v1/usage` returns key or admin-scoped usage with optional `?month=YYYY-MM`.
    Admin endpoints (`/v1/admin/api-keys`) create/revoke managed keys stored as
    SHA-256 hashes in `SWAP_API_KEYS_FILE` and require `X-Admin-Token`.
    Provider quote/build/status
    calls are observed (counts, errors, duration, plus bounded recent latency
    samples for P50/P95) and exposed in `/metrics`; `GET /v1/providers/health`
    returns configured cross-chain, same-chain and direct-transfer providers with
    operation statistics and `observed_since`, and `GET /v1/config` exposes
    non-secret platform configuration. `models.ErrNoRoute` routing gaps are not
    counted as provider errors; the public `/providers` and provider profile pages
    render the health counters as live API reliability.
11. The Next.js frontend calls `/api/*`, rewritten to the Go API by
    `frontend/next.config.ts`; same-origin proxy avoids browser CORS and keeps
    provider keys server-side. The token-gated `/admin` console manages API keys,
    reads usage and renders provider operation stats from
    `GET /v1/providers/health`.
12. `/embed` mounts `EmbedWidget`, which configures `SwapWidget` from query
    parameters (including validated `brand_name`/`brand_logo` and hex `accent`
    palette overrides), sends
    `swap:ready`/`swap:quote`/`swap:tracked`/`swap:resize` messages to the parent
    frame and uses `EMBED_FRAME_ANCESTORS` for
    `Content-Security-Policy: frame-ancestors`; the main site keeps
    `X-Frame-Options: DENY`. Main site and embed share `--brand-*` CSS theme
    variables from `lib/brand.ts`. `public/embed.js` wraps `/embed` for
    partners: `SwapEmbed.mount`/`data-swap-embed` create the iframe, default
    `parent_origin` to the host origin, auto-resize on `swap:resize` and forward
    `swap:ready`/`swap:quote`/`swap:tracked` callbacks after checking message
    origin and source.
13. Responses include `X-Request-Id` for correlation with backend logs.
14. `GET /v1/providers/score` builds Provider Scores from three observed data
    sources: `quotehistory` provider stats (including risky executable quote
    counts), tracked swap records (`tracking.Store.All()`, summarized into
    completion, output-drift, refund and arrival-speed metrics) and provider
    operation counters from `metrics`. `internal/providerscore` applies the six
    weighted dimensions and only assigns a numeric grade when at least 60% of
    the weight is backed by real samples; otherwise the provider is `unrated`
    with per-dimension evidence. `SWAP_PROVIDER_BLOCKLIST` disables providers
    at startup (skipped in provider hubs), filters any remaining blocked quotes
    with a warning, and is reported as `disabled` in `/v1/config` and
    `/v1/providers/score`.
15. Price alerts (`internal/alerts`) store only chain/token references, amount,
    source (`wallet` default or `direct`), strategy and conditions (no user
    identifiers). Direct alerts evaluate executable direct-transfer quotes via
    `alert_quotes.fetchBestDirectQuoteForAlert` using the same blocked-provider
    filter, risk metadata and routing strategy as `/v1/direct/quotes`; they
    reject `max_fee_usd` because direct providers do not expose fee data. The
    Web UI keeps `alt-...` ids in localStorage and calls `GET /v1/alerts?ids=...`
    to poll status. `POST /v1/alerts/check` and the background checker
    (`SWAP_ALERT_CHECK_INTERVAL_SECONDS`, default 300s) call
    `alert_quotes.fetchBestQuoteForAlert`, which selects wallet or direct quote
    fetching from the alert source. `checkAlerts` groups identical
    source/pair/amount/strategy alerts so one quote request serves multiple
    alerts; `alerts.Apply` records `last_quote`/`last_error` and appends a
    notification on active->triggered transitions. Direct snapshots include
    source, fixed/variable rate, KYC rating and risk flags. Storage is bounded
    by `SWAP_ALERTS_MAX` and optionally persisted atomically to
    `SWAP_ALERTS_FILE`.
16. `POST /v1/quotes/split` plans a non-atomic split route via
    `internal/routeplan.Plan`. The amount is split at source base-unit precision
    into 2-4 legs; the direct quote and each leg quote are fetched concurrently
    through the shared `quote_fetch` helper (`fetchQuotesForRequest`, used by
    both the split planner and alert checks). Each leg selects the best
    executable quote under the requested routing strategy, leg outputs are
    summed exactly using destination decimals, and the result is compared with
    the direct quote. Plan outputs `atomic: false`, explicit `recommended`
    (`split`/`direct`/`none`) and per-leg summaries; leg/direct quote ids get a
    request-scoped prefix and are stored in the quote cache so each leg can be
    bound with `/v1/swap/build`. Small amounts that cannot form two positive
    legs return `400`.
17. `POST /v1/quotes/multihop` plans non-atomic multi-hop routes via
    `internal/routeplan.PlanMultiHop`. Automatic mode builds single-intermediate
    paths from curated stablecoin/native hubs (local hubs on the source and
    destination chains plus global bridge hubs, capped by `max_candidates`);
    an explicit `via` list evaluates one ordered path with up to two
    intermediates. Each hop reuses the resolved token/chain fan-out
    (`fetchQuotesForRequest`) sequentially because each hop's input amount is
    the previous hop's quoted output. Every hop and the direct quote select the
    best executable quote under the requested strategy; paths are compared with
    the direct quote with hop-aware `fastest`, `lowest_risk`, `fewest_steps` and
    best-output ranking and aggregated `multi_hop`/`non_atomic` risk flags.
    Feasible hop/direct quote ids are prefixed `mh-<request>-p<path>-h<hop>` and
    stored in the quote cache so each hop can be bound with `/v1/swap/build`.
    Plans are always `atomic: false` and warn that intermediate assets sit in
    the user's wallet between hops.
18. After a successful quote response, the API appends a sanitized snapshot to
    `internal/quotehistory` (retention via `SWAP_QUOTE_HISTORY_FILE`,
    `SWAP_QUOTE_HISTORY_MAX` and `SWAP_QUOTE_HISTORY_TTL_HOURS`). Snapshots
    exclude sender/recipient/refund addresses and raw provider payloads.
    `GET /v1/quotes/history` returns recent snapshots and `GET /v1/quotes/stats`
    aggregates per-provider wins, win rates, average output/ETA and output
    spread for a filtered pair. `scripts/quote-benchmark.sh` quotes a fixed
    route matrix and prints the same comparison for wallet-vs-SwapMesh
    benchmarking. `GET /v1/quotes/trend` buckets the same snapshots
    (auto 1m-1d resolution) into highest/average/lowest executable output,
    average spread and top provider points, rendered as SVG charts on `/rates`.
    `GET /v1/quotes/compare` groups snapshots by chain/token route and returns
    per-route summary/provider stats, rendered as the live `/compare` board.
    Snapshots carry `source: "wallet"` or `source: "direct"`; successful
    `/v1/direct/quotes` requests are recorded with source `direct` (never
    recipient/refund addresses), and `?source=direct` filters `/v1/quotes/*`
    for direct-provider comparison. Direct providers (`kind: "direct"`) are
    included in `/v1/providers/score` using direct quote history, direct order
    outcomes and `quoted_amount_out` drift, plus observed direct API metrics.
    `deploy/systemd/swapmesh-benchmark.service` + `.timer` run
    `scripts/quote-benchmark.sh` against the local API every 30 minutes for the
    tracked rates pairs to accumulate history continuously.

19. `POST /v1/direct/quotes`, `POST /v1/direct/orders` and
    `GET /v1/direct/orders?id=...` implement Direct Swap deposit-address orders
    via `internal/directswap`, the generic HTTP provider adapter configured by
    `SWAP_DIRECT_PROVIDERS` / `SWAP_DIRECT_URL_<NAME>`, and the built-in
    SideShift fixed/variable-rate provider (`SWAP_SIDESHIFT_AFFILIATE_ID` /
    `SWAP_SIDESHIFT_SECRET_KEY`, Ed25519 signed requests with `x-user-ip`; fixed quotes fall back to `/v2/pair` + `/v2/shifts/variable` when required), and a built-in ChangeNOW provider (`SWAP_CHANGENOW_API_KEY` for v2 fixed/standard quotes, orders and status; public v1 quote-only estimates when no key is configured). Quotes are fanned out
    concurrently, normalized with `custodial: true` and risk flags
    (`third_party_custody`, `non_atomic`, KYC/floating-rate flags) and sorted by
    output. Order creation re-quotes, validates min/max limits, calls the
    provider to obtain a deposit address/memo and persists a random `dso-...`
    order (in memory or `SWAP_DIRECT_ORDERS_FILE`, bounded by
    `SWAP_DIRECT_ORDERS_MAX` and `SWAP_DIRECT_ORDER_TTL_HOURS`). Status reads
    refresh non-terminal orders, normalize provider statuses, apply local expiry
    and keep the last known status on refresh failures. `direct_order_checker.go`
    runs the same refresh in the background every
    `SWAP_DIRECT_ORDER_CHECK_INTERVAL_SECONDS` (default 300s, 0 disables) with
    concurrency cap 5 and one-interval failure backoff, so direct order outcomes
    accumulate for Provider Score even when no browser is polling. Blocklisted
    providers are excluded. The `/direct` page renders `DirectSwapWidget`, which stores the
    last order id in browser `localStorage` and polls non-terminal orders. Each
    order also has a shareable noindex status page at `/direct/order/{id}`
    (`DirectOrderTracker`) that loads the order on another device, refreshes
    provider status and polls non-terminal orders; `/direct?order=...` restores
    the same order id from a query parameter. The
    main `SwapWidget` also requests `/v1/direct/quotes` in parallel through
    `useDirectQuotes` and shows `DirectSwapPanel` beneath `QuotePanel` (except
    compact embeds), with an **Open direct transfer** link that presets `/direct`
    with the active chain/token pair and amount. If wallet quote providers fail
    while direct quotes are present, `QuotePanel` shows a wallet-unavailable
    notice instead of the raw error and `DirectSwapPanel` moves above it marked
    as recommended (used for TON/LTC pairs unsupported by wallet providers).

## Models

- `models.QuoteRequest`: `from_chain_id`, `to_chain_id`, `from_token`,
  `to_token`, `amount`, `side`, `slippage`, `sender`, `recipient`, `refund_to`,
  `integrator_fee` (+ legacy fallback fields).
- `models.Quote`: provider and provider type (`dex`/`crosschain`/`mock`),
  executable flag, resolved token refs, decimal and base-unit amounts, USD
  amounts, fee breakdown, ETA in seconds, route steps, risk flags, expiry and
  raw payload.
- `models.QuoteResponse`: echoes request context, quotes sorted best-first and
  `best_quote_id` pointing at the best executable quote.
- `models.SwapBuildRequest` / `models.SwapBuildResponse`: provider selection,
  optional `quote_id` binding plus sender/recipient, returning an unsigned
  `TransactionPayload` (EVM, base64 Solana or structured Solana instructions)
  and optional `ApprovalPayload` (plus `provider_request_id`/`bridge` for
  tracking).
- `models.SwapTrackRequest`, `models.SwapStatusRequest`, `models.SwapStatusResponse`,
  `models.SwapRecord`: normalized tracking/history models with sending/receiving
  transaction details, explorer links, output info and diagnosis URL.
- `models.SwapBuildResponse.Risk`: layered provider/platform risk signals for the
  built transaction.

## Chain and token registry

- `internal/chains` stores CAIP-2 ids, optional EVM chain ids, family
  (`evm`/`solana`/`bitcoin`), native symbol/decimals, explorer URL, confirmation
  counts and aliases.
- `internal/tokens` stores per-chain tokens with contract address (`native` for
  the native asset), symbol, name, decimals, CoinGecko id, verified flag and
  tags (for example `bridged`).
- Legacy provider token maps in `cmd/httpapi/tokens_legacy.go` were aligned to
  the registry for the canonical USDC/USDT/ARB/UNI addresses. BSC decimals are
  handled via chain-aware decimal lookup (`tokenDecimalsForChain`).

## Deployment and CI

- `Dockerfile.api` builds a static Go `httpapi` binary into an Alpine runtime image.
- `frontend/Dockerfile` builds Next.js with `output: "standalone"` and bakes
  `API_PROXY_TARGET=http://api:8081`, `NEXT_PUBLIC_SITE_URL`,
  `NEXT_PUBLIC_SOLANA_RPC_URL`, optional `NEXT_PUBLIC_WALLETCONNECT_PROJECT_ID`,
  optional `NEXT_PUBLIC_BRAND_NAME`/`NEXT_PUBLIC_BRAND_LOGO`/
  `NEXT_PUBLIC_BRAND_ACCENT`/`NEXT_PUBLIC_BRAND_ACCENT_2` and
  `EMBED_FRAME_ANCESTORS` into the build.
- `docker-compose.yml` runs `api` and `frontend` with healthchecks and
  `depends_on: service_healthy`.
- `.github/workflows/ci.yml` runs Go formatting/vet/tests/build, frontend
  typecheck/lint/build, Playwright E2E tests against deterministic quote/LI.FI/
  Rango/Relay/Bungee/Jupiter/RPC stubs and injected EVM/Phantom wallets (home,
  `/embed`, SDK, `/admin` keys/usage/provider health, EVM approval + network
  switch + swap submission + tracking, expired-quote blocking/refresh,
  idempotent tracking retry,
  EVM/Solana wallet rejection and reverted-transaction handling, failed
  cross-chain status polling, Rango/Relay cross-chain quote-build-sign-track
  flows, Solana Jupiter same-chain, LI.FI cross-chain and Bungee
  `svm_instructions` compilation/signing/confirmation/tracking) and
  `docker compose config -q`.
- API documentation: `frontend/public/openapi.yaml` is the OpenAPI 3.1 contract
  served at `/openapi.yaml`; `docs/API.md` is the integrator guide covering auth,
  quotes, builds, tracking, usage and admin key lifecycle.
- Deployment verification: `scripts/preflight.sh` checks the deployed API,
  security headers, embed/OpenAPI/SEO endpoints, external metrics blocking and
  optional admin endpoints; CI validates its shell syntax.

## Planned modules (not yet implemented)

- `internal/providers/crosschain/thorchain` inbound execution + status tracking, and `chainflip` — future native-asset cross-chain execution
- Bitcoin wallet signing
- Server-side authentication/retention policies for shared history deployments
- External security audit and production TLS/edge rate-limit configuration

## Compatibility

- `/v1/swaprate`, `/v1/coins`, `/v1/swaptrade`, `/v1/swapstatus/stream`,
  `/v1/healthz/providers`, `/healthz` are preserved for the TUI and existing
  clients.
- `/v1/swaptrade` and `/v1/swapstatus/stream` remain legacy mock implementations;
  EVM transaction execution is available through the Web UI and `/v1/swap/build`,
  and cross-chain delivery tracking is available through `/v1/swap/track`,
  `/v1/swap/status` and `/v1/swap/history`.
