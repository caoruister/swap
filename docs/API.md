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
- `sender`, `recipient`: optional addresses validated against the respective
  chain family (EVM hex, Solana base58, or Bitcoin length check).
- `integrator_fee`: ignored by default so clients cannot lower or change
  server-configured provider fees; when ignored it is cleared and surfaced in
  `warnings`. Only accepted in the `0`–`10` percent range when the operator sets
  `SWAP_ALLOW_INTEGRATOR_FEE_OVERRIDE=1`. `GET /v1/config` reports
  `integrator_fee_override_allowed`.

`quotes[]` contains normalized output amounts, fee breakdowns, ETA, route steps,
risk assessment and a stable `id`. Quotes are sorted by executable output;
`best_quote_id` identifies the best executable route. Mock/demo quotes are
marked `executable: false` and are never chosen as best. Pass the selected
`quote.id` as `quote_id` to `/v1/swap/build` to bind execution to the quote.

### Quote history and provider stats

Each successful quote response is stored as a sanitized snapshot for historical
comparison. Sender, recipient and refund addresses and raw provider payloads
are never stored; only normalized amounts, fees, ETA, risk flags, chain/token
references and provider names are kept. Retention is controlled by
`SWAP_QUOTE_HISTORY_FILE`, `SWAP_QUOTE_HISTORY_MAX` (default 5000) and
`SWAP_QUOTE_HISTORY_TTL_HOURS` (default 168; `0` disables age pruning).

```bash
# Recent snapshots for a pair (newest first)
curl -sS "$API/v1/quotes/history?from_chain_id=bitcoin&to_chain_id=eip155:1&from_token=BTC&to_token=USDT&limit=20"

# Provider comparison over recorded snapshots
curl -sS "$API/v1/quotes/stats?from_chain_id=eip155:1&to_chain_id=eip155:1&from_token=ETH&to_token=USDC"
```

`GET /v1/quotes/history` filters: `from_chain_id`, `to_chain_id` (CAIP-2 id,
short name, EVM chain id or alias), `from_token`, `to_token` (symbol or
address), `provider`, `since` (RFC3339) and `limit` (default 50, max 200).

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
returns `409`.

Wallet execution currently supports EVM and Solana source chains; Bitcoin
signing is planned for a later milestone. Solana same-chain swaps use `jupiter`;
Solana-source cross-chain builds support `lifi` and `bungee`.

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

## Provider support

| Provider | Type | Notes |
| --- | --- | --- |
| LI.FI | Cross-chain | Enabled by default; EVM and Solana-source routes |
| Rango | Cross-chain | Requires `SWAP_RANGO_API_KEY`; `provider_request_id` required for tracking |
| Bungee (Socket) | Cross-chain | Requires API key/affiliate; supports EVM and Solana instructions; tracking needs `provider_request_id` |
| Relay | Cross-chain | Requires `SWAP_RELAY_API_KEY`; tracking needs `provider_request_id` |
| Jupiter | Solana same-chain | Enabled by default on the lite API; optional API key, RPC and platform fee |
| 0x / 1inch / ParaSwap / OpenOcean / Odos | EVM same-chain DEX | Configured via `SWAP_QUOTE_PROVIDER` and provider credentials |

`GET /v1/config` returns the active cross-chain/same-chain provider names and
non-secret fee/limit flags. `GET /v1/providers/health` returns observed
operation counters and latency summaries without making external probes.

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
