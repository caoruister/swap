# Swap Aggregator Architecture

This document describes the current backend layout after the SWAP-002/SWAP-003
foundation and the planned modules for the Web UI and cross-chain providers.

## Current modules

```
cmd/httpapi/                 HTTP API (package main)
  main.go                    route registration + server entry
  api_v2.go                  /v1/chains, /v1/tokens, /v1/quotes
  swap_build.go              /v1/swap/build transaction construction
  crosschain_hub.go          cross-chain provider selection from env (LI.FI default)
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
  chains/                    canonical chain registry (EVM, Solana, Bitcoin)
  tokens/                    curated token registry per chain
  models/                    unified QuoteRequest / Quote / QuoteResponse
  pricing/                   exact big.Int decimal <-> base-unit helpers
  aggregator/                cross-chain aggregator fan-out + swap build dispatch
  transaction/               EVM transaction/approval normalization helpers
  providers/crosschain/lifi/   LI.FI cross-chain quote + transaction adapter
  providers/crosschain/rango/  Rango Basic API cross-chain quote + swap adapter

frontend/                    Next.js 16 Web UI (App Router, TypeScript, Tailwind v4)
  app/                       page, layout, global styles
  components/                SwapWidget, SwapPanel, QuotePanel, ExecuteSwap, WalletProvider, selectors, icons
  hooks/                     useChains, useTokens, useQuotes (debounce + abort)
  lib/                       typed API client, EIP-1193 wallet helpers, formatting
  types/                     API models
```

The cross-chain providers are registered by `cmd/httpapi/crosschain_hub.go` at
startup. LI.FI is enabled by default; Rango is added when `SWAP_RANGO_API_KEY`
is configured (or when listed in `SWAP_CROSSCHAIN_PROVIDERS`).
`SWAP_CROSSCHAIN_PROVIDERS=none` disables all cross-chain providers.

LI.FI quotes are mapped into the unified `models.Quote` format, including
normalized amounts, fee/gas USD breakdown, route steps from `includedSteps`,
ETA, raw transaction request, risk flags and expiry. When the caller omits
sender/recipient addresses, chain-specific placeholder addresses are used for
quote-only requests and warnings are returned.

Rango quotes are mapped from the Basic API `route` object: output/base-unit
amounts, `feeUsd`, `estimatedTimeInSeconds`, `path` steps, `priceImpact` and
`resultType` (`OK`/`HIGH_IMPACT`; `NO_ROUTE` and `INPUT_LIMIT_ISSUE` become
provider errors). Numeric fields accept both JSON numbers and strings because
Rango returns some numeric values as strings. Rango's Basic quote does not
include a transaction payload; `/v1/swap/build` calls `/basic/swap` with
`disableEstimate=true` to construct it.

## Unified quote flow

1. Client calls `POST /v1/quotes` with chain ids, token symbol/address, decimal
   amount, side, slippage and optional sender/recipient/refund fields.
2. Chains and tokens are resolved through `internal/chains` and
   `internal/tokens`; unsupported chain/token/amount values return HTTP 400
   with a JSON `{ "error": ... }` envelope.
3. Same-chain EVM requests are adapted to the existing `QuoteProvider`
   interface. Provider amounts are normalized into both decimal strings and
   base units using token decimals from the registry. Sorting compares
   normalized outputs; mock quotes are marked `executable: false`.
4. Cross-chain requests go through `internal/aggregator.CrossChainAggregator`,
   which fans out to the configured providers (LI.FI by default, Rango when
   `SWAP_RANGO_API_KEY` is set). If no provider is configured the response is
   `200` with an empty quote list and an explanatory warning.
5. For executable cross-chain quotes, the client calls `POST /v1/swap/build`
   with the selected provider and real sender/recipient. The handler validates
   the request (EVM source chain, destination address family, amount/slippage),
   re-quotes the provider and returns the unsigned transaction plus an optional
   ERC20 approval payload.
6. In the Web UI, the injected EIP-1193 wallet switches to the source chain,
   sends and confirms the approval transaction when present, then sends the swap
   transaction. Signing is non-custodial and keys never reach the backend.
7. The Next.js frontend calls `/api/*`, rewritten to the Go API by
   `frontend/next.config.ts`; same-origin proxy avoids browser CORS and keeps
   provider keys server-side.
8. Responses include `X-Request-Id` for correlation with backend logs.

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
- `models.SwapBuildRequest` / `models.SwapBuildResponse`: provider selection plus
  sender/recipient, returning an unsigned `TransactionPayload` and optional
  `ApprovalPayload`.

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
  `API_PROXY_TARGET=http://api:8081` into the rewrite configuration.
- `docker-compose.yml` runs `api` and `frontend` with healthchecks and
  `depends_on: service_healthy`.
- `.github/workflows/ci.yml` runs Go formatting/vet/tests/build, frontend
  typecheck/lint/build, and `docker compose config -q`.

## Planned modules (not yet implemented)

- `internal/providers/crosschain/relay`, `bungee`, `thorchain`, `chainflip` — future cross-chain providers
- `internal/providers/dex/jupiter` — Solana same-chain aggregation
- `internal/routing`, `internal/risk`, `internal/tracking`
- Solana/Bitcoin wallet signing and WalletConnect support for wallet execution

## Compatibility

- `/v1/swaprate`, `/v1/coins`, `/v1/swaptrade`, `/v1/swapstatus/stream`,
  `/v1/healthz/providers`, `/healthz` are preserved for the TUI and existing
  clients.
- `/v1/swaptrade` and `/v1/swapstatus/stream` remain mock implementations until
  the tracking work (V0.4). EVM transaction execution is available through the
  Web UI and `/v1/swap/build`.
