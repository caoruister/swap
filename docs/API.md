# Swap Aggregator API Guide

The Go HTTP API provides non-custodial cross-chain and same-chain swap quotes,
unsigned transaction building, swap tracking/history, API-key usage and admin
key management. The canonical machine-readable contract is
[`frontend/public/openapi.yaml`](../frontend/public/openapi.yaml), also served
at `/openapi.yaml` by the deployed Web frontend.

- Local Go API base: `http://localhost:8081`
- Bundled Web proxy base: `https://<your-domain>/api` (Next.js rewrites `/api/*` to the Go API)
- OpenAPI file: `/openapi.yaml`

The backend never receives private keys, seed phrases or signatures. Build
responses contain unsigned payloads that must be reviewed and signed in the
user's wallet.

## Authentication and rate limits

API keys are optional for public Web UI traffic by default. If keys are
configured (`SWAP_API_KEYS` and/or `SWAP_API_KEYS_FILE`), clients may send:

- `X-API-Key: <key>`, or
- `Authorization: Bearer <key>`

If `SWAP_API_KEY_REQUIRED=1`, every `/v1/*` request must present a valid key
(except admin-authenticated requests to `/v1/admin/*` and `/v1/usage`). Invalid
keys return `401 Unauthorized`.

Each key has its own requests-per-minute quota. Responses include
`X-RateLimit-Limit` and `X-RateLimit-Remaining`; exceeded requests return `429
Too Many Requests` with `Retry-After`. Anonymous requests are limited per client
IP using `SWAP_RATE_LIMIT_RPM`.

Admin operations additionally accept `X-Admin-Token: <SWAP_ADMIN_TOKEN>`:

- `/v1/admin/api-keys` (GET/POST/DELETE) requires the admin token.
- `/v1/usage` accepts either an admin token (all keys) or an API key (that key only).

The bundled admin console is at `/admin`; it keeps the token only in tab memory.
The admin API is disabled (`403`) when `SWAP_ADMIN_TOKEN` is empty.

## Errors and headers

Errors use a JSON envelope:

```json
{
  "error": "human-readable message",
  "warnings": ["optional provider warning"]
}
```

Common status codes: `400` invalid input, `401` missing/invalid credential,
`403` admin disabled or environment key immutable, `404` record not found,
`409` duplicate key label or quote drift on build, `429` rate limited, `500`
tracking service error, `502` provider failure or invalid provider transaction,
`503` admin registry/store not configured.

Quote/build/track/status/history responses include `X-Request-Id` for log
correlation. Request bodies are capped at 64 KiB.

## Quick start

```bash
API=http://127.0.0.1:8081
KEY_HEADER=() # add: -H "X-API-Key: $SWAP_API_KEY" when keys are required

curl -sS "$API/v1/config"
curl -sS "$API/v1/chains"
curl -sS "$API/v1/tokens?chain_id=eip155:1&q=usdc"
```

### Quote

```bash
curl -sS -X POST "$API/v1/quotes" \
  -H 'Content-Type: application/json' \
  "${KEY_HEADER[@]}" \
  -d '{
    "from_chain_id": "eip155:1",
    "to_chain_id": "solana",
    "from_token": "ETH",
    "to_token": "USDC",
    "amount": "0.01",
    "side": "exact_in",
    "slippage": 0.5
  }'
```

Request fields:

- `from_chain_id` (required), `to_chain_id` (defaults to source): chain ID, short
  name, EVM chain ID or alias (`eip155:1`, `ethereum`, `1`, `solana`).
- `from_token`, `to_token`: symbol or contract address on the respective chain.
- `amount`: positive decimal string in human-readable units.
- `side`: currently only `exact_in`.
- `slippage`: `0`–`50` percent (default `0.5`).
- `strategy`: optional quote ranking strategy: `best_output` (default),
  `fastest`, `lowest_risk`, `fewest_steps` or `fixed_rate`. Unknown values
  return `400`.
- `sender`, `recipient`: optional addresses validated against the respective
  chain family (EVM hex, Solana base58, Tron Base58Check `T...` 34 characters,
  or Bitcoin length check).
- `integrator_fee`: ignored by default so clients cannot lower or change
  server-configured provider fees; when ignored it is cleared and surfaced in
  `warnings`. Only accepted in the `0`–`10` percent range when the operator sets
  `SWAP_ALLOW_INTEGRATOR_FEE_OVERRIDE=1`. `GET /v1/config` reports
  `integrator_fee_override_allowed`.

`quotes[]` contains normalized output amounts, fee breakdowns, ETA, route steps,
risk assessment and a stable `id`. Each quote carries `executable` and
`execution_mode`:

- `execution_mode: "wallet"` (`executable: true`) — SwapMesh can build and
  submit the route through `/v1/swap/build`: EVM source chains via LI.FI, Rango,
  Bungee or Relay (cross-chain and LI.FI same-chain DEX routes), OKX DEX or
  ParaSwap same-chain EVM swaps, Solana source cross-chain routes via LI.FI or
  Bungee, and Solana same-chain swaps via Jupiter.
- `execution_mode: "indicative"` (`executable: false`) — comparison-only quote.
  This includes THORChain quote-only routes, mock quotes and legacy same-chain
  DEX aggregators (0x/1inch/ParaSwap without the ParaSwap wallet provider
  enabled/OpenOcean/Odos) that have no wallet build path. Indicative routes are flagged with `not_executable` risk, never chosen as
  `best_quote_id`, and add a warning explaining the downgrade when a provider
  originally reported them as executable.

Quotes are sorted by the requested `strategy` (default: executable output first);
`best_quote_id` identifies the best executable route for that strategy, and
`strategy` / `strategy_reason` echo the effective ranking and its explanation.
`lowest_risk` uses risk level and flags first and rated Provider Scores as a
tie-breaker; `fastest` uses ETA; `fewest_steps` uses route step count;
`fixed_rate` prefers fixed-rate quotes and falls back to best output with an
explanatory reason when none are executable. Pass the selected `quote.id` as
`quote_id` to `/v1/swap/build` to bind execution to the quote.

When no configured cross-chain provider can route the pair (unsupported chains
or assets, no available route, or the amount is outside route limits), the
endpoint returns `200` with an empty `quotes` list and the provider reasons in
`warnings`; `502` is reserved for upstream provider failures. If `sender` or
`recipient` is omitted, providers quote with placeholder wallet addresses.

Cross-chain provider responses are cached for identical requests for a few
seconds (`SWAP_QUOTE_CACHE_TTL`, default `8s`, `0`/`off` disables) and
concurrent identical requests share one upstream call, so repeated quote-only
requests stay within provider rate limits. Each response still carries a fresh
`request_id`; cached quotes never outlive the provider expiry they report in
`expires_at`, and provider failures are never cached.
A provider that answers `429` is paused briefly
(`SWAP_PROVIDER_RATELIMIT_COOLDOWN`, default `60s`); while paused its quotes
are skipped and `warnings` reports `paused after upstream rate limit` with the
remaining cooldown.

### Split route planning

```bash
curl -sS -X POST "$API/v1/quotes/split" \
  -H 'Content-Type: application/json' \
  -d '{
    "from_chain_id": "eip155:1",
    "to_chain_id": "eip155:1",
    "from_token": "ETH",
    "to_token": "USDC",
    "amount": "1",
    "legs": 2
  }'
```

The request accepts `/v1/quotes` fields plus `legs` (`2`–`4`, default `2`). The
response `plan` contains:

- `legs_requested`, `legs_feasible`, `feasible`, `atomic` (always `false`),
  `recommended` (`split`, `direct` or `none`)
- `direct` — best executable direct quote summary (`quote_id`, `provider`,
  `amount_in`, `amount_out`, fees, ETA, risk)
- `legs[]` — per-leg summaries (`index`, `quote_id`, `provider`, `amount_in`,
  `amount_out`, ETA, `error` when a leg has no executable quote)
- `split_amount_out`, `split_amount_out_usd`, `total_eta_seconds`,
  `improvement_amount_out`, `improvement_percent`, `warnings`

Split legs are separate transactions signed individually; they are **not**
atomic and the backend does not bundle them into one transaction. Amounts are
split at the source token's base-unit precision (remainder allocated to the
first legs); amounts too small to produce two positive legs return `400`.
Leg and direct quote ids are cached briefly so each leg can be built with
`POST /v1/swap/build` using that `quote_id` and the leg `amount`.

### Multi-hop route planning

```bash
curl -sS -X POST "$API/v1/quotes/multihop" \
  -H 'Content-Type: application/json' \
  -d '{
    "from_chain_id": "eip155:1",
    "to_chain_id": "eip155:1",
    "from_token": "ETH",
    "to_token": "UNI",
    "amount": "1"
  }'
```

The request accepts `/v1/quotes` fields plus:

- `via` — optional ordered list of up to two intermediate hubs
  (`{"chain_id": "eip155:1", "token": "USDC"}`). When present, automatic hub
  selection is skipped and one ordered path is evaluated.
- `max_candidates` — optional `1`–`8` (default `4`) cap on automatic hubs when
  `via` is omitted. Both `via` and `max_candidates` apply only to this planner
  and do not change `/v1/quotes` behaviour.

Automatic mode tries single-intermediate paths through curated stablecoin and
native hub assets: local hubs on the source chain (for a same-chain first leg)
and destination chain (for a same-chain last leg), plus global bridge hubs
(USDC/USDT/ETH/WBTC/SOL/BTC across Ethereum, Solana, Base, Arbitrum, Tron,
Bitcoin, BSC and Polygon). The direct quote and all candidate paths are
evaluated concurrently; each hop selects the best executable quote under the
requested `strategy`, and paths are ranked with hop-aware ETA, risk and
step-count rules.

The response `plan` contains:

- `amount_in`, `strategy`, `max_hops` (swap legs; `2` in auto mode, up to `3`
  with two explicit intermediates), `atomic` (always `false`)
- `recommended` (`multihop`, `direct` or `none`) and `reason`
- `direct` — best executable direct quote summary
- `paths[]` — each candidate path with `index`, `intermediate_tokens`, `hops[]`
  (`index`, `from_token`, `to_token`, `quote_id`, `provider`, `amount_in`,
  `amount_out`, `eta_seconds`, `risk`, `error`), `feasible`, final `amount_out`,
  `amount_out_usd`, `total_eta_seconds`, `improvement_amount_out`/
  `improvement_percent`, aggregated `risk` (worst hop level, merged flags plus
  `multi_hop` and `non_atomic`) and `error`
- `best_path_index` — `paths[].index` of the best feasible path
- plan-level `improvement_amount_out`/`improvement_percent` and `warnings`

Multi-hop routes are **non-atomic**: each hop is a separate swap that the user
signs or sends individually, and intermediate assets are held in the user's
wallet between hops. Amounts after the first hop are based on quoted outputs;
re-quote each hop with the actual amount received before executing. Feasible
hop and direct quote ids are prefixed (`mh-<request>-p<path>-h<hop>`) and
cached briefly so each hop can be built with `POST /v1/swap/build` using that
`quote_id` and the hop `amount`.

### Direct transfer swaps (deposit address orders)

Direct transfer endpoints implement the no-wallet-connection flow: the user
creates an order and sends funds to a third-party provider's temporary deposit
address, which forwards the converted asset to the recipient. These orders are
**custodial while in progress** and **non-atomic**; responses include explicit
`custodial: true`, risk flags (`third_party_custody`, `non_atomic`, optional
`kyc_required`, `high_kyc`, `floating_rate`) and `disclosures`.

```bash
# Compare direct transfer quotes
curl -sS -X POST "$API/v1/direct/quotes" \
  -H 'Content-Type: application/json' \
  -d '{
    "from_chain_id": "bitcoin",
    "from_token": "BTC",
    "to_chain_id": "tron",
    "to_token": "USDT",
    "amount": "0.1"
  }'

# Create a deposit-address order
curl -sS -X POST "$API/v1/direct/orders" \
  -H 'Content-Type: application/json' \
  -d '{
    "from_chain_id": "bitcoin",
    "from_token": "BTC",
    "to_chain_id": "tron",
    "to_token": "USDT",
    "amount": "0.1",
    "recipient": "T9yD14Nj9j7xAB4dbGeiX9h8unkKHxuWwb",
    "refund_to": "bc1qw508d6qejxtdg4y5r3zarvary0c5xw7kv8f3t4"
  }'

# Get or refresh the order status
curl -sS "$API/v1/direct/orders?id=dso-..."
```

Endpoints:

- Background reconciliation refreshes non-terminal orders every
  `SWAP_DIRECT_ORDER_CHECK_INTERVAL_SECONDS` (default `300`, `0` disables).
  The checker expires elapsed awaiting orders locally, refreshes open orders
  with bounded concurrency, backs off failed orders for one interval and
  records provider `status` calls in provider metrics so direct order outcomes
  continue accumulating without a browser polling. `GET /v1/direct/providers`
  returns configured providers with `name`, `status`
  (`active`/`disabled` when blocklisted), `custodial: true`,
  `direct_transfer: true` and platform `disclosures`.
- `POST /v1/direct/quotes` — request fields: `from_chain_id`, optional
  `to_chain_id` (defaults to source), `from_token`, `to_token`, `amount` and
  optional `recipient`/`refund_to` (validated against the chain family).
  Response: `quotes[]` (sorted by output), `best_provider`, `disclosures` and
  `warnings`. Each quote contains `provider`, `provider_type: "direct"`,
  `quote_id`, `executable`, `execution_mode` (`direct` when executable,
  `indicative` for quote-only estimates), `fixed`, `amount_in`, `amount_out`,
  `rate`, `min_amount`, `max_amount`, `eta_seconds`, `expires_at`, `kyc_rating`,
  `kyc_required`, `custodial`, `refund_policy`, `terms_url`, `risk` and
  `warnings`. Direct providers do not report USD values, so `amount_out_usd`
  is estimated from the most recent recorded quote snapshot for the same pair
  (provider USD amount divided by its output amount), falling back to the
  same output token on other recorded pairs, and is omitted when no recorded
  price exists.
- `POST /v1/direct/orders` — same fields as `/v1/direct/quotes` plus required
  `recipient` and optional `provider` (defaults to the best direct quote). The
  backend re-quotes, validates the amount against provider `min_amount`/
  `max_amount` (`400` when out of range), creates the order and returns `201`
  with `order`: random `dso-...` id, `provider`, `provider_order_id`, `status`,
  `deposit` (`address`, optional `memo`/`memo_required`, `amount`, `asset`,
  `network`), `recipient`, `refund_to`, `amount_in`, `amount_out`,
  `amount_out_usd` (provider value or the same recorded pair-price estimate),
  `rate`, `eta_seconds`, `kyc_rating`, `kyc_required`,
  `custodial`, `refund_policy`, `terms_url`, timestamps and `expires_at`.
  `502` is returned when the provider fails or omits the deposit address/order
  id; `503` when no provider is configured or the order store is full.

  Send `idempotency_key` in the body or an `Idempotency-Key` header (1–128
  characters of letters, digits, `.`, `_`, `:`, `-`) to make creation retry-safe:
  repeating the same request with the same key returns `200` with the original
  `order` and `replayed: true` without creating a second provider deposit
  order, while reusing the key with a different route, amount, recipient,
  refund address or provider returns `409 Conflict`. Requests without a key keep
  the original create behaviour. The Web `/direct` page generates a key per
  order and reuses it when an attempt is retried.
- `GET /v1/direct/orders?id=dso-...` — returns the stored order and refreshes
  non-terminal orders from the provider. Statuses are normalized to
  `awaiting_deposit`, `confirming`, `processing`, `sending`, `completed`,
  `failed`, `expired` or `refunded`; `payout_tx_hash`, `refund_tx_hash` and
  `failure_reason` are filled when available. Refresh failures keep the last
  known status, set `last_error` and add a warning. Orders still awaiting a
  deposit past `expires_at` become `expired`. Unknown ids return `404`.

Built-in ChangeNOW provider (`SWAP_DIRECT_PROVIDERS=changenow`):

- `SWAP_CHANGENOW_API_KEY` — ChangeNOW API v2 key sent as `x-changenow-api-key`. When set, quotes use `/v2/exchange/estimated-amount` (fixed-rate first, standard fallback) plus `/v2/exchange/range`, orders use `POST /v2/exchange` (fixed-rate with `rateId`, or standard without one), and status polling uses `GET /v2/exchange/by-id?id=...`.
- `SWAP_CHANGENOW_BASE_URL` — defaults to `https://api.changenow.io`. Without an API key the provider uses public v1 `/v1/exchange-amount` and `/v1/exchange-range` endpoints to return quote-only (`executable: false`) estimates with a configuration warning; order creation and status refresh require `SWAP_CHANGENOW_API_KEY`.
- Fixed-rate ChangeNOW quotes have `fixed: true` and store `rateId` as `quote_id`; standard-rate fallback quotes have `fixed: false` and a rate-lock warning. ChangeNOW maps major tokens on Bitcoin, Ethereum, Arbitrum, Base, Optimism, Polygon, BSC, Avalanche, Solana, Tron, Litecoin and TON.

Built-in SideShift provider (`SWAP_DIRECT_PROVIDERS=sideshift`):

- `SWAP_SIDESHIFT_AFFILIATE_ID` — SideShift account ID used as `affiliateId`.
- `SWAP_SIDESHIFT_SECRET_KEY` — Ed25519 secret key hex (32-byte seed or 64-byte private key); every request is signed with `x-sideshift-key`, `x-sideshift-timestamp` and `x-sideshift-signature`. The end-user IP is forwarded in `x-user-ip` only when it is a public, routable address; SideShift rejects loopback, private and reserved addresses with `400`, so internal callers (benchmark, localhost) omit the header.
- `SWAP_SIDESHIFT_BASE_URL` — defaults to `https://sideshift.ai`; calls `/api/v2/quotes`, `/api/v2/pair/...`, `/api/v2/shifts/fixed`, `/api/v2/shifts/variable` and `/api/v2/shifts/{id}`. Supported networks include Bitcoin, Ethereum, Arbitrum, Base, Optimism, Polygon, BSC, Avalanche, Solana, Tron, Litecoin and TON (USDT on TON; native TON not currently available on SideShift).
- Fixed-rate quotes are requested first. When SideShift marks a route variable-only, the provider falls back to a signed `GET /api/v2/pair/:from-:network/:to-:network?amount=...` estimate, returns `fixed: false` with min/max/rate and a rate-lock warning, and creates a variable shift through `/api/v2/shifts/variable` (the final output is determined when the deposit is confirmed). Fixed-rate quotes and orders use `/api/v2/quotes` and `/api/v2/shifts/fixed`.

Provider gateway contract (generic HTTP adapter configured with
`SWAP_DIRECT_PROVIDERS` and `SWAP_DIRECT_URL_<NAME>` /
`SWAP_DIRECT_API_KEY_<NAME>`):

- `POST {baseURL}/quote` accepts `from_chain_id`, `to_chain_id`, `from_token`,
  `to_token`, `from_symbol`, `to_symbol`, `from_network`, `to_network`,
  `amount`, optional `recipient`/`refund_to`, and returns `provider_quote_id`,
  `amount_out`, optional `amount_in`, `amount_out_usd`, `rate`, `min_amount`,
  `max_amount`, `eta_seconds`, `expires_at`, `fixed`, `kyc_rating`,
  `kyc_required`, `refund_policy`, `terms_url`, `warnings`.
- `POST {baseURL}/orders` accepts the same fields plus `provider_quote_id` and
  required `recipient`, and returns `provider_order_id`, `status`,
  `deposit_address`, `deposit_memo`, `deposit_memo_required`, amounts, ETA,
  expiry and disclosure fields.
- `GET {baseURL}/orders/{id}` returns the same order shape with `status`,
  `payout_tx_hash`, `refund_tx_hash` and `failure_reason`.

ChangeNOW, SimpleSwap, StealthEX or other instant exchange services can be
integrated by running a small gateway implementing this contract; verify the
current API, commercial authorization and compliance/KYC limits of each
provider before enabling it in production.

### Quote history and provider stats

Each successful `POST /v1/quotes` response and each successful
`POST /v1/direct/quotes` response is stored as a sanitized snapshot for
historical comparison. Snapshots carry `source: "wallet"` or
`source: "direct"`; sender, recipient and refund addresses and raw provider
payloads are never stored. Only normalized amounts, fees, ETA, risk flags,
chain/token references and provider names are kept. Retention is controlled by
`SWAP_QUOTE_HISTORY_FILE`, `SWAP_QUOTE_HISTORY_MAX` (default 5000) and
`SWAP_QUOTE_HISTORY_TTL_HOURS` (default 168; `0` disables age pruning).

```bash
# Recent snapshots for a pair (newest first)
curl -sS "$API/v1/quotes/history?from_chain_id=bitcoin&to_chain_id=eip155:1&from_token=BTC&to_token=USDT&limit=20"

# Provider comparison over recorded snapshots
curl -sS "$API/v1/quotes/stats?from_chain_id=eip155:1&to_chain_id=eip155:1&from_token=ETH&to_token=USDC"

# Time-bucketed quote output trend (auto bucket size)
curl -sS "$API/v1/quotes/trend?from_chain_id=bitcoin&to_chain_id=tron&from_token=BTC&to_token=USDT"

# All recorded routes grouped by chain/token pair
curl -sS "$API/v1/quotes/compare?since=2026-12-01T00:00:00Z"

# Direct-transfer quote comparison (SideShift, ChangeNOW, ...)
curl -sS "$API/v1/quotes/compare?source=direct"
curl -sS "$API/v1/quotes/stats?source=direct&from_chain_id=bitcoin&to_chain_id=tron&from_token=BTC&to_token=USDT"
```

`GET /v1/quotes/history` filters: `from_chain_id`, `to_chain_id` (CAIP-2 id,
short name, EVM chain id or alias), `from_token`, `to_token` (symbol or
address), `provider`, `source` (`wallet` or `direct`; omit or use `all` for
both), `since` (RFC3339) and `limit` (default 50, max 200). Legacy snapshots
without a source are treated as `wallet`.

`GET /v1/quotes/stats` accepts the same filters and returns:

- `summary`: `samples`, `first_recorded_at`, `last_recorded_at`,
  `best_amount_out`, `average_best_amount_out`, `lowest_best_amount_out`,
  `average_spread`, `max_spread`, `average_spread_percent`, `best_provider`.
- `providers[]`: `provider`, `observations`, `quotes` (executable quotes),
  `wins`, `win_rate`, `best_amount_out`, `average_amount_out`,
  `average_eta_seconds`, `executable_rate`, `last_quoted_at`.

Only executable quotes contribute to win, output and spread metrics; ties count
as wins for each tied provider. A snapshot is counted in `summary.samples` when
it has at least one executable quote. For a same-pair, same-amount benchmark
against a live deployment, use `scripts/quote-benchmark.sh` (see the README).

`GET /v1/quotes/trend` accepts the same filters plus optional `bucket`
(`auto`, `1m`, `5m`, `15m`, `30m`, `1h`, `6h`, `1d`; default `auto`) and returns:

- `from_chain_id`, `to_chain_id`, `from_token`, `to_token` — echoed filters
- `bucket_seconds`, `samples`, `first_recorded_at`, `last_recorded_at`
- `points[]`: `bucket_start`, `samples`, `highest_amount_out`,
  `average_amount_out`, `lowest_amount_out`, `average_best_amount_out`,
  `average_spread_percent`, `best_provider`

Each bucket aggregates the executable quotes of the matching snapshots; buckets
with no executable quotes are omitted. `auto` selects 1m/5m/15m/30m/1h/6h/1d
buckets from the observed time span so responses stay compact. The `/rates`
page renders these points as highest/average/lowest charts and the
`deploy/systemd/swapmesh-benchmark.*` timer populates history every 30 minutes.

`GET /v1/quotes/compare` accepts the same filters as `/v1/quotes/stats`
(including `since` and `source`) and groups matching snapshots by chain/token
route. It returns an optional echoed `source` and `pairs[]` ordered by sample
count and most recent snapshot, each with
`from_chain_id`, `to_chain_id`, `from_token`, `to_token`, optional
`from_chain_name`/`to_chain_name`, `summary` and `providers[]`. Routes without
executable quotes are omitted. The `/compare` page renders this as a live
comparison board with All / Wallet routes / Direct transfers source filters,
24h/7d/All time filters and provider tables.

### Price alerts

Alerts are anonymous route conditions. No email, wallet address or IP is stored; the client keeps alert ids in local storage and fetches only those ids. The optional `source` field selects which quote source is evaluated: `wallet` (default; wallet-signable routes) or `direct` (executable direct-transfer provider quotes, useful for TON/LTC and other pairs without wallet routes).

```bash
# Create an alert
curl -sS -X POST "$API/v1/alerts" \
  -H 'Content-Type: application/json' \
  -d '{
    "from_chain_id": "eip155:1",
    "to_chain_id": "eip155:1",
    "from_token": "ETH",
    "to_token": "USDC",
    "amount": "1",
    "source": "wallet",
    "strategy": "fastest",
    "conditions": {
      "min_amount_out": "1900",
      "max_fee_usd": "2",
      "max_eta_seconds": 120
    }
  }'

# Fetch only your alerts
curl -sS "$API/v1/alerts?ids=alt-..."

# Check them now, re-arm a triggered alert, or remove it
curl -sS -X POST "$API/v1/alerts/check" -H 'Content-Type: application/json' -d '{"ids":["alt-..."]}'
curl -sS -X POST "$API/v1/alerts/rearm" -H 'Content-Type: application/json' -d '{"id":"alt-..."}'
curl -sS -X DELETE "$API/v1/alerts?id=alt-..."
```

Request conditions: `min_amount_out` (positive decimal), `min_rate` (positive decimal output per input unit), `max_fee_usd` (positive decimal; quote fee data must be available), `max_eta_seconds` (positive integer). At least one condition is required. `max_fee_usd` is wallet-only and returns `400` for `source=direct` because direct providers do not expose fee data. Supported `strategy` values match `/v1/quotes` (`best_output` default, `fastest`, `lowest_risk`, `fewest_steps`, `fixed_rate`). `source=direct` requires at least one configured direct provider and evaluates only executable direct-transfer quotes.

Response fields: `source`, `status` (`active`/`triggered`), `triggered_at`, `last_checked_at`, `last_error` (for unmet/unavailable conditions), `last_quote` (provider, source, amount/rate/fee/ETA/risk, rounded `fixed` flag and `kyc_rating` for direct quotes, plus `risk_flags`) and `notifications[]` (one entry per trigger with a human-readable message). Direct-triggered messages are prefixed `Direct route via ...`. `GET /v1/alerts` requires one or more `id`/`ids`; requests are limited to 20 ids. `POST /v1/alerts/check` returns `{ "alerts": [...], "checked": n }`. `POST /v1/alerts/rearm` clears notifications and resets the alert to `active`. `DELETE /v1/alerts?id=...` removes it (`404` when missing).

Background checks run every `SWAP_ALERT_CHECK_INTERVAL_SECONDS` (default `300`, `0` disables) and group identical pair/amount/strategy requests into one quote fan-out. Alerts persist to `SWAP_ALERTS_FILE` (JSON) with `SWAP_ALERTS_MAX` (default `500`); creation returns `429` when the limit is reached.

### Wallet vs SwapMesh benchmark

```bash
# Public aggregated benchmark summary
curl -sS "$API/v1/benchmark/summary?limit=20"

# Compare an observed wallet quote with live SwapMesh quotes (not stored)
curl -sS -X POST "$API/v1/benchmark/compare" \
  -H 'Content-Type: application/json' \
  -d '{
    "wallet": "okx",
    "from_chain_id": "bitcoin",
    "from_token": "BTC",
    "to_chain_id": "tron",
    "to_token": "USDT",
    "amount": "0.1",
    "wallet_amount_out": "9842.5"
  }'

# Store an anonymous community sample (no token required)
curl -sS -X POST "$API/v1/benchmark/samples" \
  -H 'Content-Type: application/json' \
  -d '{
    "wallet": "okx",
    "from_chain_id": "bitcoin",
    "from_token": "BTC",
    "to_chain_id": "tron",
    "to_token": "USDT",
    "amount": "0.1",
    "wallet_amount_out": "9842.5"
  }'

# Record an anonymous wallet quote sample (admin token required)
curl -sS -X POST "$API/v1/admin/benchmark/samples" \
  -H "X-Admin-Token: $ADMIN_TOKEN" \
  -H 'Content-Type: application/json' \
  -d '{
    "wallet": "okx",
    "from_chain_id": "bitcoin",
    "from_token": "BTC",
    "to_chain_id": "tron",
    "to_token": "USDT",
    "amount": "0.1",
    "wallet_amount_out": "9842.5",
    "method": "manual"
  }'
```

`POST /v1/admin/benchmark/samples` accepts a generic wallet label (`okx`,
`metamask`, `trust`, `phantom`, etc.), the pair, amount, observed wallet output
and optional precomputed `swapmesh_wallet_amount_out` /
`swapmesh_direct_amount_out` plus provider names. When SwapMesh quote fields are
omitted, the API fetches the current best executable wallet and direct-transfer
quotes for the same route and amount. Samples contain no wallet addresses,
emails, account IDs or IPs; `method` is `manual`, `script`, `community` or
`wallet_api` (quotes read from a wallet's own public swap/bridge API, for
example MetaMask Bridge API).

`POST /v1/benchmark/compare` validates the observed wallet input, fetches the
current best executable wallet-signed and direct-transfer quotes for the same
route and amount, and returns `{ "result": {...}, "warnings": [...] }` without
storing a sample. Client-supplied `swapmesh_*` values and `method` are ignored.
`POST /v1/benchmark/samples` runs the same live comparison, marks the sample
`method: "community"`, rejects obvious typos or outliers more than 80% away from
the live best quote, and stores the anonymized result. The comparator UI never
requests a wallet connection, address or signature.

`GET /v1/benchmark/summary` returns `generated_at`, `totals` (sample counts,
wallet/pair counts, SwapMesh-better counts and percentage, average best
difference, time range), `wallets[]` (per-wallet sample counts, route/direct
comparison counts and average percentage differences), `pairs[]` (per route and
amount: samples, better count, average wallet/SwapMesh outputs, average best
difference, latest sample) and `recent[]` (latest samples with derived best
amount/provider and differences). A positive difference means SwapMesh showed a
higher output than the wallet quote; samples without an executable comparison
quote are excluded from averages. Samples persist to `SWAP_BENCHMARK_FILE`
(JSONL) with `SWAP_BENCHMARK_MAX` (default `5000`).

The Web `/benchmark` page includes a `Compare your wallet quote` tool that
compares an observed wallet quote with live SwapMesh routes, can copy a
shareable comparison URL and can contribute an anonymous sample; the summary
tables refresh after submission.

`scripts/wallet-benchmark.sh` drives bulk capture against the same admin API:

- default discovery mode prints SwapMesh best wallet/direct quotes for the
  benchmark route matrix (BTC→USDT TRON, USDT TRON→BTC, ETH→BTC, USDT TRON→USDC
  Solana, BTC→TON, BTC→LTC, ETH→USDC);
- `WORKSHEET_FILE=bench.tsv` writes a pipe-delimited grid
  (`wallet|from_chain|from_token|to_chain|to_token|amount|wallet_amount_out`)
  covering every route × amount tier (`WORK_MULTIPLIERS`, default
  `0.25,0.5,1,2`) × wallet (`WORK_WALLETS`, default
  `okx,metamask,trust,phantom`) — 112 rows by default, enough to pass the
  100-sample goal with a partially filled sheet;
- `BATCH_FILE=bench.tsv ADMIN_TOKEN=... SUBMIT=1` submits every row with a
  `wallet_amount_out` (empty rows are skipped, invalid rows are reported and
  make the command exit non-zero);
- `SUMMARY=1` prints stored totals, per-wallet coverage and progress toward
  `BENCHMARK_TARGET` (default `100`).

`scripts/wallet-api-benchmark.py` collects wallet quotes straight from a
wallet's swap API instead of a manual worksheet, submitting `method: wallet_api`
samples:

- **MetaMask** (`WALLETS=metamask`, default): MetaMask's public Bridge API
  (`https://bridge.api.cx.metamask.io/getQuote`, no API key needed). The script
  sends `walletAddress` + `destWalletAddress` for non-EVM bridge routes,
  converts `destTokenAmount` with token decimals and submits samples as
  `wallet: metamask`. MetaMask rate-limits its public quote endpoint (about five
  quote requests per ten minutes per client), so the script paces requests
  (`DELAY_SECONDS`, default `130`) and honours `Retry-After` on `429`.
  MetaMask's public endpoint supports same-chain EVM swaps and its supported
  bridge chains (BTC, EVM chains, TRON, Solana).
- **OKX Wallet** (`WALLETS=okx`): OKX Web3 DEX API
  (`https://web3.okx.com/api/v6/dex/aggregator/quote`) with HMAC-SHA256 request
  signing (`OK-ACCESS-KEY`, `OK-ACCESS-SIGN`, `OK-ACCESS-TIMESTAMP`,
  `OK-ACCESS-PASSPHRASE`). Credentials come from the Onchain OS developer
  portal (`https://web3.okx.com/onchainos/dev-portal`): connect a wallet,
  verify address ownership with a signature, create a Web3 DEX API key and set
  `OKX_API_KEY`, `OKX_SECRET_KEY`, `OKX_PASSPHRASE` in the environment (never
  in git). The trial tier allows 1–5 RPS for 60 days, so the default pacing is
  `DELAY_SECONDS=2`. The documented OKX Classic Swap API quotes same-chain
  swaps only (wired for Ethereum, Arbitrum, Base, Optimism, Polygon, BSC,
  Avalanche and Solana token pairs); cross-chain benchmark routes are skipped
  with a message rather than guessed.

TON, Litecoin and other cross-chain wallet routes (and wallets with no public
quote API) still use the manual worksheet (`scripts/wallet-benchmark.sh`).

### Provider credit rating

```bash
curl -sS "$API/v1/providers/score"
```

Returns `providers[]` with `provider`, `kind`, `status` (`active`/`disabled`),
`rating` (`A`–`E`, `unrated` or `disabled`), `rated`, `score` (omitted unless
rated), `coverage_percent`, sample counts (`quote_samples`, `tracked_swaps`,
`completed_swaps`, `failed_swaps`, plus optional `pending_swaps`,
`expired_swaps`, `refunded_swaps`, `average_drift_percent` and
`average_arrival_seconds`), `reason` and `dimensions[]`. Each dimension reports
`key`, `label`, `weight`, `score` (when rated), `rated`, `samples` and `detail`.
The response also includes the `weights` and `minimum_samples` used for
scoring. Direct providers are scored from `source=direct` quote history, direct
order outcomes (completed, failed, refunded, expired, pending), quoted-vs-received
drift (`quoted_amount_out`), arrival timing and provider API metrics. Their
safety dimension separates expected `third_party_custody`/`non_atomic`
disclosures (capped at 75) from provider-specific risk flags such as
`high_kyc`, `kyc_required` and `floating_rate`.

Weights: `transaction_success` 25%, `safety` 25%, `output_accuracy` 20%,
`exception_handling` 15%, `arrival_speed` 10%, `api_stability` 5%. A provider is
rated only when at least 60% of the weight has enough real observations;
otherwise it stays `unrated` with per-dimension evidence so missing data is
explicit.

Providers listed in `SWAP_PROVIDER_BLOCKLIST` (comma-separated) are disabled for
security risks: they are not registered as quote providers, any blocked quotes
are removed with a warning, `GET /v1/config` lists them in `blocked_providers`,
and this endpoint returns them with `status: "disabled"` and no numeric score.

### Build transaction

```bash
curl -sS -X POST "$API/v1/swap/build" \
  -H 'Content-Type: application/json' \
  "${KEY_HEADER[@]}" \
  -d '{
    "provider": "lifi",
    "quote_id": "lifi-...:0",
    "from_chain_id": "eip155:1",
    "to_chain_id": "solana",
    "from_token": "ETH",
    "to_token": "USDC",
    "amount": "0.01",
    "sender": "0xYourEvmAddress",
    "recipient": "YourSolanaAddress",
    "slippage": 0.5
  }'
```

The response contains `transaction` (unsigned EVM or Solana payload) and an
optional `approval` transaction. For EVM sources, send the approval (if present)
first, then the swap transaction. For Solana, the transaction can be a base64
v0 payload or structured `solana_instructions` with optional lookup tables and
ephemeral signers, compiled client-side. Server-side validation checks chain IDs,
target addresses, calldata/instruction structure and quote drift; invalid
provider payloads return `502`, and a re-quote worse than the selected minimum
returns `409`. When a fresh re-quote drifts only slightly (its minimum is below
the displayed quote) but its expected output still meets the displayed minimum,
the build succeeds and includes a `quote drifted during build` warning in
`warnings`. Providers that cannot execute in the wallet flow (for example
same-chain DEX aggregators such as 0x/1inch, or `paraswap`/`okx` when the
provider is not configured) return `400`, and provider rate limits return `429`.

Wallet execution currently supports EVM and Solana source chains; Bitcoin
signing is planned for a later milestone. Solana same-chain swaps use `jupiter`;
EVM same-chain swaps can use `okx` (OKX DEX aggregator; ERC20 approvals are
built server-side via `/approve-transaction`) or `paraswap` (Velora Market API;
ERC20 approvals target the Augustus v6.2 router and `recipient` must match
`sender`); Solana-source cross-chain builds support `lifi` and `bungee`.

### Track, status and history

```bash
curl -sS -X POST "$API/v1/swap/track" \
  -H 'Content-Type: application/json' \
  "${KEY_HEADER[@]}" \
  -d '{
    "provider": "lifi",
    "tx_hash": "0xSourceTransactionHash",
    "sender": "0xYourEvmAddress",
    "recipient": "YourSolanaAddress",
    "from_chain_id": "eip155:1",
    "to_chain_id": "solana",
    "from_token": {"chain_id":"eip155:1","address":"native","symbol":"ETH","decimals":18},
    "to_token": {"chain_id":"solana:5eykt4UsFv8P8NJdTREpY1vzqKqZKvdp","address":"EPjFWdd5AufqSSqeM2qN1xzybapC8G4wEGGkZwyTDt1v","symbol":"USDC","decimals":6},
    "amount_in": "0.01",
    "amount_out": "30.5"
  }'

curl -sS "$API/v1/swap/status?id=<tracking-record-id>"
curl -sS "$API/v1/swap/status?provider=lifi&tx_hash=0xSourceTransactionHash"
curl -sS "$API/v1/swap/history?address=0xYourEvmAddress&limit=20"
```

`POST /v1/swap/track` returns `201` with a `SwapRecord`. Repeating the request
for the same sender, provider and transaction hash returns the existing record
instead of creating a duplicate. Rango, Bungee and Relay
require `provider_request_id` (from the build response) for status tracking.
Normalized status values are `not_found`, `pending`, `done`, `failed` and
`unknown`; provider `substatus`, source/destination transaction details,
explorer links, output amounts and recovery links are included when available.
When the swap was built with a bound quote, the record also carries the
`amount_in_usd` and `platform_fee_usd` quoted for that execution (the fee the
provider route charges SwapMesh on the swap), which is what
`GET /v1/admin/revenue` aggregates.

### Usage and admin keys

```bash
# Admin: all-time or monthly usage for all keys
curl -sS "$API/v1/usage" -H "X-Admin-Token: $SWAP_ADMIN_TOKEN"
curl -sS "$API/v1/usage?month=2026-12" -H "X-Admin-Token: $SWAP_ADMIN_TOKEN"

# API key: own usage
curl -sS "$API/v1/usage" -H "X-API-Key: $SWAP_API_KEY"

# List environment and managed keys (non-secret metadata)
curl -sS "$API/v1/admin/api-keys" -H "X-Admin-Token: $SWAP_ADMIN_TOKEN"

# Create a managed key (plaintext key is returned once)
curl -sS -X POST "$API/v1/admin/api-keys" \
  -H "X-Admin-Token: $SWAP_ADMIN_TOKEN" \
  -H 'Content-Type: application/json' \
  -d '{"label":"partner-acme","rate_limit_rpm":120}'

# Revoke a managed key (historical usage is retained)
curl -sS -X DELETE "$API/v1/admin/api-keys?label=partner-acme" \
  -H "X-Admin-Token: $SWAP_ADMIN_TOKEN"
```

Usage counters track `requests`, `errors`, `quotes` (`POST /v1/quotes`) and
`builds` (`POST /v1/swap/build`), with an effective `rate_limit_rpm` and
optional `last_used_at`. All-time responses include per-month buckets in
`months`. Environment keys are immutable and cannot be deleted through the
admin API.

### Swap funnel

```bash
curl -sS "$API/v1/admin/funnel?window=7d" -H "X-Admin-Token: $SWAP_ADMIN_TOKEN"
```

`GET /v1/admin/funnel` (admin token required) summarizes the swap funnel for
`window=24h|7d|30d|all` (default `7d`) from stores already kept by the backend:

- `stages[]` — `stage`, `label`, `wallet`, `direct`, `total` and
  `conversion_percent` (from the previous stage total, falling back to the
  nearest earlier stage with data when the previous stage has none yet) for:
  - `quotes` — quote responses recorded by `/v1/quotes` (wallet) and
    `/v1/direct/quotes` (direct);
  - `intent` — client-reported execution intent from `/v1/events`: wallet
    connect clicks (`wallet`) and direct transfer flow opens (`direct`);
  - `selected` — wallet transactions built by `/v1/swap/build` and direct
    deposit-address orders created by `/v1/direct/orders`;
  - `submitted` — wallet swaps registered with `/v1/swap/track` and direct
    orders whose deposit has been seen (status past `awaiting_deposit`);
  - `settled` — tracked wallet swaps with status `done` and direct orders with
    status `completed`.
- `wallet` — tracked swap outcomes created in the window: `tracked`, `pending`,
  `done`, `failed`.
- `direct` — deposit-address orders created in the window: `orders`,
  `awaiting_deposit` (unpaid), `expired_unpaid`, `paid_in_progress`
  (`confirming`/`processing`/`sending`), `completed`, `failed`, `refunded`.
- `since` — RFC 3339 window start (omitted for `window=all`).

All live orders are real provider orders; no test flag is inferred. Wallet
"selected" counts successful builds, so a failed build or a user who never
opens the wallet does not increment it. Quote counts are bounded by the
`SWAP_QUOTE_HISTORY_MAX` / `SWAP_QUOTE_HISTORY_TTL_HOURS` retention, and
"selected" wallet counts are bounded by `SWAP_FUNNEL_MAX` /
`SWAP_FUNNEL_TTL_HOURS` (default 30 days).

### Client intent events

```bash
curl -sS -X POST "$API/v1/events" -H 'Content-Type: application/json' \
  -d '{"event":"wallet_connect"}'
```

`POST /v1/events` records best-effort execution intent reported by the web
client for the swap funnel. `event` must be `wallet_connect` (the user clicked
a connect-wallet action) or `direct_open` (the direct-transfer flow was
opened); both map to the funnel `intent` stage with source `wallet` or
`direct`. Unknown event names return `400`; successful calls return `204`.
The endpoint stores no user identifiers — only the stage, source and
timestamp — and is rate limited like every other `/v1/*` route. Client
errors here never block a swap, so counts are attempts rather than
completions.

### Platform fee revenue

```bash
curl -sS "$API/v1/admin/revenue?window=30d" -H "X-Admin-Token: $SWAP_ADMIN_TOKEN"
```

`GET /v1/admin/revenue` (admin token required) reports platform fees and
volumes for `window=24h|7d|30d|all` (default `30d`). Fees are not estimated
from current rates: `/v1/swap/build` records the quoted
`fees.integrator_fee_usd` and `amount_in_usd` of the bound quote, and
`/v1/swap/track` copies them onto the tracked swap once the transaction is
broadcast, so `platform_fee_usd` on a tracked swap is the fee that was quoted
for that execution.

- `wallet[]` — one row per wallet provider: `tracked`, `completed`, `pending`,
  `failed`, `tracked_volume_usd`, `completed_volume_usd`,
  `completed_fee_usd` (settled swaps only), `pending_fee_usd` (quoted fees on
  swaps not settled yet; failed swaps never count) and `unpriced` (tracked
  swaps without recorded fee metadata, for example swaps built before fee
  capture or without a `quote_id`).
- `direct[]` — deposit-address orders per provider: `orders`, `completed`,
  `expired_unpaid`, `paid_in_progress`, `completed_volume_usd` (received value
  of settled orders) and `affiliate_configured` (provider credentials that
  attribute orders to SwapMesh; direct providers pay commission on their side
  rather than an on-chain fee).
- `api` — `keys`, `requests`, `errors`, `quotes`, `builds` from the API key
  usage store, which is what a paid API plan would bill on.
- `fee_config[]` — `provider`, `fee_percent`, `fee_side` and
  `referrer_configured` reflecting the current environment configuration. A
  provider whose payout destination is missing reports `fee_percent: 0`
  because its fee is disabled.
- `totals` — `tracked_swaps`, `completed_swaps`, `unpriced_swaps`,
  `completed_volume_usd`, `completed_fee_usd`, `pending_fee_usd`,
  `direct_completed_orders`, `direct_completed_volume_usd`.
- `since` — RFC 3339 window start (omitted for `window=all`), `warnings[]`
  when stores are missing or tracked swaps are unpriced.

Fee metadata is matched in memory between build and track (two-hour TTL,
`internal/feerecord`), so a backend restart between building a swap and the
user broadcasting it drops the fee for that swap instead of guessing.

### Direct transfer orders (admin)

```bash
# Review orders in a window (no wallet addresses are returned)
curl -sS "$API/v1/admin/direct/orders?window=24h&status=expired&limit=25" \
  -H "X-Admin-Token: $SWAP_ADMIN_TOKEN"

# Remove expired orders (for example unpaid test orders) — dry run first
curl -sS -X POST "$API/v1/admin/direct/orders/purge" \
  -H "X-Admin-Token: $SWAP_ADMIN_TOKEN" -H 'Content-Type: application/json' \
  -d '{"statuses":["expired"],"provider":"changenow","older_than_hours":24,"dry_run":true}'
```

`GET /v1/admin/direct/orders` accepts `window=24h|7d|30d|all` (default `7d`),
optional `status` and `provider` filters and `limit` (1–200, default 50). It
returns `total` (orders in window), `matched` (after filters), `counts` by
status (window + provider), and `orders[]` with `id`, `provider`,
`provider_order_id`, `status`, chain/token ids, amounts, timestamps and
provider error fields. Recipient, refund and deposit addresses are omitted.

`POST /v1/admin/direct/orders/purge` deletes stored orders matching `statuses`
(required; terminal statuses only: `expired`, `failed`, `refunded`,
`completed`), optional `provider`, and optional `older_than_hours` (0 means any
age). It returns `matched`, `removed`, the sorted `ids` and
`remaining_by_status`. With `"dry_run": true` nothing is deleted. Purged orders
are removed from the funnel counts, provider order outcomes and quotes history
retention is unaffected.

## Provider support

| Provider | Type | Notes |
| --- | --- | --- |
| LI.FI | Cross-chain + same-chain | Enabled by default; EVM, Solana and Tron quote routes, plus same-chain EVM DEX routes that are wallet-executable (EVM and Solana-source wallet builds supported; Tron-source signing pending) |
| Rango | Cross-chain | Requires `SWAP_RANGO_API_KEY`; `provider_request_id` required for tracking |
| Bungee (Socket) | Cross-chain | Requires API key/affiliate; supports EVM and Solana instructions; tracking needs `provider_request_id` |
| Relay | Cross-chain | Requires `SWAP_RELAY_API_KEY`; tracking needs `provider_request_id` |
| THORChain | Cross-chain | Opt-in via `SWAP_CROSSCHAIN_PROVIDERS=thorchain`; public THORNode gateway; comparison-only quotes (`executable: false`) until native inbound execution is implemented |
| Jupiter | Solana same-chain | Enabled by default on the lite API; optional API key, RPC and platform fee |
| OKX DEX | EVM same-chain | Requires `OKX_API_KEY`, `OKX_SECRET_KEY` and `OKX_PASSPHRASE` (or list `okx` in `SWAP_CROSSCHAIN_PROVIDERS`); wallet-executable quotes/builds for Ethereum, Arbitrum, Base, Optimism, Polygon, BSC and Avalanche; skipped for cross-chain requests. Optional `SWAP_OKX_FEE_PERCENT` (max 3) + `SWAP_OKX_REFERRER_ADDRESS` collects an OKX partner fee on-chain (`fees.integrator_fee_usd`), with `SWAP_OKX_FEE_SIDE=from|to`; requires OKX Start-up tier or above (OKX retains 20% of collected fees) |
| ParaSwap (Velora) | EVM same-chain | Enabled when `SWAP_PARASWAP_PARTNER` is set (or list `paraswap` in `SWAP_CROSSCHAIN_PROVIDERS`); wallet-executable quotes/builds through Velora's Market API for Ethereum, Arbitrum, Base, Optimism, Polygon, BSC and Avalanche; skipped for cross-chain requests; legacy `paraswap` comparison quotes are dropped while enabled. Optional `SWAP_PARASWAP_PARTNER_FEE_BPS` (max 500) + `SWAP_PARASWAP_PARTNER_ADDRESS` collects a partner fee (`fees.integrator_fee_usd`); status uses EVM JSON-RPC receipts (`SWAP_PARASWAP_RPC_URLS` overrides the default public endpoints) |
| 0x / 1inch / ParaSwap legacy / OpenOcean / Odos | EVM same-chain DEX | Configured via `SWAP_QUOTE_PROVIDER` and provider credentials; quotes are comparison-only (`executable: false`, `execution_mode: "indicative"`) because the wallet flow has no build path (legacy ParaSwap quotes are omitted when the ParaSwap wallet provider is enabled) |

`GET /v1/config` returns the active cross-chain/same-chain provider names and
non-secret fee/limit flags. `GET /v1/providers/health` returns observed
operation counters and latency summaries without making external probes:

- `providers[]` — `name`, `kind` (`crosschain`, `same_chain` or `direct`), `configured`
  and `operations{quote|build|status|order}` with `requests`, `errors`,
  `business_errors`, `duration_sum_seconds`, `duration_count`,
  `duration_p50_seconds` and `duration_p95_seconds` (percentiles over the latest
  512 latency samples per operation).
- `cross_chain_providers`, `same_chain_providers`, `direct_providers` — configured
  provider names by kind.
- `observed_since` — RFC 3339 timestamp when the in-memory counters started;
  counters reset when the API restarts.

Routing gaps (unsupported chains/assets or no available route) are not counted as
provider errors. Request-level rejections from a direct provider — HTTP `400` /
`422` responses such as an amount below the provider minimum or an unsupported
pair, provider error codes/messages that signal amount or pair limits (SideShift
reports minimum-amount rejections as HTTP `500` with code `QUOTE_UNAVAILABLE`),
and local request validation errors — are counted in `requests` and
`business_errors` but not in `errors`, so availability reflects provider health.
Auth failures, rate limits (`429`), timeouts and other `5xx` responses stay
errors. The
public `/providers` and `/providers/[provider]` pages render these counters as
availability, average latency and P50/P95, show excluded request-limit responses
next to the error counts, and show "no live samples" when a provider has no
observations yet.

## Embed widget

The Web frontend exposes `/embed` and `/embed.js` for white-label partners. See
the root [README](../README.md#white-label-embed) and
[`frontend/README.md`](../frontend/README.md) for URL parameters, brand/theme
options, the `SwapEmbed.mount` SDK, `data-swap-embed` auto-mounting and
`postMessage` events.

## Legacy compatibility

The original terminal-oriented endpoints remain available for existing clients:
`GET /v1/coins`, `POST /v1/swaprate`, `POST /v1/swaptrade`,
`GET /v1/swapstatus/stream` (SSE), and `GET /v1/healthz/providers`. New
integrations should use the unified `/v1/chains`, `/v1/tokens`, `/v1/quotes`,
`/v1/swap/*`, `/v1/usage` and `/v1/admin/*` endpoints documented above.
