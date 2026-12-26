# Swap | the Crypto Swap Terminal

> Exchange crypto assets cross-chain leveraging multiple exchanges.

## Features

- multi-exchange support for best rates
- cross-chain swaps
- no account needed
- privacy-focused: your IP is not sent to exchanges
- simple navigation (esc go back / enter go forward)
- securely save/load your wallet address (sha256/hmac)
- search dozens of assets
- swap or pay (floating/fixed)
- QR code support
- open source
- no logs stored anywhere
- SSH-app (WIP: coming soon)

## Demo

<a href="https://swapcli.com/asset/demo.mp4">
  <img src="asset/demo.gif" alt="Demo GIF" />
</a>

_Click the image above to view the video_

## Installation

> download from [Github Releases](https://github.com/lfaoro/swap/releases) \
> OS [Linux, MacOS, Windows] \
> Arch [x86_64, arm64]

### Bash one-liner

```bash
curl -sSL https://get.swapcli.com | bash
```

### Docker

```bash
docker run -it lfaoro/swap
```

### Go install

```bash
go install github.com/lfaoro/swap/cmd/swap@latest
```

### MacOS (brew)

```bash
brew install lfaoro/tap/swap
```

### Nix (coming soon)

```bash
nix-env -iA swap
```

### Build

> requires [Go](https://go.dev/doc/install)

```bash
git clone https://github.com/lfaoro/swap.git \
  && cd swap \
  && make build \
  && bin/swap
```

### Local Dev (One Command)

To run both the local HTTP API and TUI in one command:

```bash
cd swap
SWAP_0X_API_KEY=your_key_here make run-dev
```

If `make` is unavailable in your environment, use the script directly:

```bash
cd swap
chmod +x misc/run-dev.sh
SWAP_0X_API_KEY=your_key_here ./misc/run-dev.sh
```

When running `misc/run-dev.sh`, explicit environment variables on the command line override values in `.env`.

You can also keep TUI command-line flags in `.env` so local runs stay consistent without typing flags each time:

- `SWAP_DEBUG=1` → same as `swap --debug`
- `SWAP_NO_LOGS=1` → same as `swap --no-logs`
- `SWAP_LEGAL=1` → same as `swap --legal`
- `SWAP_UI_SHOW_WARNING_DETAILS=0|1` → sets initial warnings detail mode in UI

For quote providers, you can aggregate multiple built-ins and multiple external adapters in one run:

- Default: `SWAP_QUOTE_PROVIDER=0x,1inch,paraswap,openocean,odos` aggregates five quote sources.
- `SWAP_QUOTE_PROVIDER=0x,paraswap,external:foo,external:bar`
- `SWAP_QUOTE_URL_FOO=https://your-foo-adapter.example`
- `SWAP_QUOTE_API_KEY_FOO=<optional>`
- `SWAP_QUOTE_PATH_FOO=/quote` (optional; fallback to `SWAP_QUOTE_PATH`, then `/quote`)
- `SWAP_QUOTE_TIMEOUT_MS_FOO=15000` (optional; fallback to `SWAP_QUOTE_TIMEOUT_MS`, then 15000)
- `SWAP_QUOTE_CIRCUIT_FAILS_FOO=3` (optional; fallback to `SWAP_QUOTE_CIRCUIT_FAILS`, then 3)
- `SWAP_QUOTE_CIRCUIT_COOLDOWN_MS_FOO=30000` (optional; fallback to global, then 30000)
- `SWAP_QUOTE_URL_BAR=https://your-bar-adapter.example`
- `SWAP_QUOTE_API_KEY_BAR=<optional>`
- `SWAP_QUOTE_PATH_BAR=/quote` (optional; fallback to `SWAP_QUOTE_PATH`, then `/quote`)
- `SWAP_QUOTE_TIMEOUT_MS_BAR=15000` (optional; fallback to `SWAP_QUOTE_TIMEOUT_MS`, then 15000)
- `SWAP_QUOTE_CIRCUIT_FAILS_BAR=3` (optional; fallback to `SWAP_QUOTE_CIRCUIT_FAILS`, then 3)
- `SWAP_QUOTE_CIRCUIT_COOLDOWN_MS_BAR=30000` (optional; fallback to global, then 30000)

Global external defaults:

- `SWAP_QUOTE_PATH=/quote`
- `SWAP_QUOTE_TIMEOUT_MS=15000`
- `SWAP_QUOTE_CIRCUIT_FAILS=3`
- `SWAP_QUOTE_CIRCUIT_COOLDOWN_MS=30000`

OpenOcean settings:

- `SWAP_OPENOCEAN_URL=https://open-api.openocean.finance/v4`
- `SWAP_OPENOCEAN_CHAIN_ID=1`
- `SWAP_OPENOCEAN_TIMEOUT_MS=15000`

Odos settings:

- `SWAP_ODOS_URL=https://api.odos.xyz`
- `SWAP_ODOS_CHAIN_ID=1`
- `SWAP_ODOS_TIMEOUT_MS=15000`

Circuit behavior: after cooldown, one half-open probe request is allowed. If it succeeds, the provider closes and resumes; if it fails, the circuit reopens immediately.

Alias names in `external:<alias>` map to env suffixes by uppercasing and replacing `-` with `_`.

Additionally, `SWAP_DEBUG=1` enables extra backend trace logs in `httpapi` for canceled/timeout quote branches that are intentionally suppressed in normal mode.
These traces include request fields (`from`, `to`, `amount_from`, `chain_id`, `network_from`, `network_to`) to speed up troubleshooting.
`httpapi` now tags swaprate-related logs with a per-request `request_id` so you can correlate handler and multi-provider log lines for the same request.
The `/v1/swaprate` endpoint also returns this value in the `X-Request-Id` response header so client-side errors can be matched to backend logs quickly.

At startup, `misc/run-dev.sh` prints the effective TUI env flags (`debug`, `no_logs`, `legal`, `warnings_detail`) so you can quickly verify what is active.
It also prints the `.env` source path and counters (`loaded` and `overridden`) to show how many keys came from `.env` vs pre-set shell variables.
Set `SWAP_ENV_DEBUG=1` to additionally print key names loaded from `.env` and key names overridden by your shell.
When `SWAP_SKIP_TUI=1`, if `httpapi` exits with a non-zero code, `run-dev.sh` now prints the exit code and tails the API log automatically.

If port `8081` is already occupied by an old local backend process, force-restart it:

```bash
cd swap
SWAP_FORCE_KILL_PORT=1 SWAP_0X_API_KEY=your_key_here ./misc/run-dev.sh
```

The script now runs a quote self-check before launching the TUI.
You can disable it with:

```bash
SWAP_SELF_CHECK=0 ./misc/run-dev.sh
```

To require at least N distinct providers in self-check results:

```bash
SWAP_SELF_CHECK_MIN_PROVIDERS=2 ./misc/run-dev.sh
```

For backend-only diagnostics (start API + self-check, skip TUI):

```bash
SWAP_SKIP_TUI=1 ./misc/run-dev.sh
```

What `make run-dev` does:

- starts `cmd/httpapi`
- waits for `http://127.0.0.1:8081/healthz`
- runs a `POST /v1/swaprate` self-check (configurable via `SWAP_SELF_CHECK_*`)
- starts `cmd/swap` with `SWAP_API_URL=http://127.0.0.1:8081`
- stops the API process automatically when the TUI exits

## HTTP API Environment Variables

The `swap` backend supports a local HTTP API for quote providers. You can run a single provider or aggregate multiple providers concurrently (e.g. `0x,paraswap`).

- `SWAP_QUOTE_PROVIDER=0x` — single provider mode (0x only).
- `SWAP_QUOTE_PROVIDER=0x,paraswap` — multi-provider aggregation mode (also supports `0x+paraswap`, `0x;paraswap`, or space-separated values).
- `SWAP_0X_API_KEY=<your-0x-api-key>` — required for 0x Permit2 quote endpoints.
- `SWAP_0X_CHAIN_ID=1|10|137|42161|56|8453|43114` — supported chain IDs. Default is `1`.
- `SWAP_PARASWAP_CHAIN_ID=1|10|137|42161|56|8453|43114` — ParaSwap chain ID. Default is `1`.
  - `1` → Ethereum Mainnet
  - `10` → Optimism
  - `137` → Polygon
  - `42161` → Arbitrum One
  - `56` → Binance Smart Chain (BSC)
  - `8453` → Base
  - `43114` → Avalanche C-Chain
- `SWAP_0X_TAKER=0x...` — valid Ethereum address for Permit2 quotes.
  - Default: `0x0000000000000000000000000000000000010000`
- `SWAP_CORS_ORIGINS=<origins>` — optional comma-separated CORS allowlist for browser clients (or `*`). Unset by default.
- `SWAP_COINS_SOURCE=coingecko|static` — source for `/v1/coins`.
  - Default: `coingecko` (dynamic list fetched from CoinGecko)
    - supported tickers are expanded into provider-supported network variants (for example `Bitcoin (Optimism)`, `Ethereum (Base)`)
  - `static` uses the built-in fallback list (multi-network BTC/ETH/USDC/USDT/DAI)
- `SWAP_COINS_LIMIT=1..250` — number of coins fetched from CoinGecko.
  - Default: `100`
- `SWAP_COINS_CACHE_TTL=<duration>` — in-memory cache TTL for coin list.
  - Default: `10m` (examples: `30s`, `5m`, `1h`)
- `SWAP_SELF_CHECK_MIN_PROVIDERS=<n>` — minimum number of distinct providers expected in the startup self-check result.
  - Default: `1`
- `chain_id` — optional request body field for `/v1/swaprate` that overrides `SWAP_0X_CHAIN_ID` when using 0x.
- `taker` — optional request body field for `/v1/swaprate` to override the `SWAP_0X_TAKER` address for Permit2 quotes. Must be a valid 0x-style address (0x... with 40 hex chars).

Network-aware quoting note:

- If `chain_id` is omitted, `/v1/swaprate` derives chain from `network_from`/`network_to` when possible.
- For onchain providers (0x/1inch/paraswap), unknown networks (for example `SOL`) are rejected instead of silently falling back to default EVM chain.
- Unknown-network errors now include supported network names and suggest passing `chain_id` explicitly.

Polygon mapping note:

- On Polygon (`chain_id=137`), ticker `ETH` is mapped to Polygon WETH token (`0x7ceB23fD6bC0adD59E62ac25578270cFf1b9f619`) for quoting.

Supported token symbols for on-chain quote requests:

- `ETH`
- `USDC`
- `DAI`
- `WBTC`
- `USDT`

Example:

```bash
SWAP_QUOTE_PROVIDER=0x \
  SWAP_0X_API_KEY=your_key_here \
  SWAP_0X_CHAIN_ID=1 \
  SWAP_0X_TAKER=0x0000000000000000000000000000000000010000 \
  SWAP_COINS_SOURCE=coingecko \
  SWAP_COINS_LIMIT=100 \
  SWAP_COINS_CACHE_TTL=10m \
  go run ./cmd/httpapi
```

Multi-provider aggregation example:

```bash
SWAP_QUOTE_PROVIDER=0x,paraswap \
  SWAP_0X_API_KEY=your_key_here \
  SWAP_0X_CHAIN_ID=1 \
  SWAP_PARASWAP_CHAIN_ID=1 \
  SWAP_0X_TAKER=0x0000000000000000000000000000000000010000 \
  go run ./cmd/httpapi
```

## Unified v2 API (chains / tokens / quotes)

The HTTP backend exposes a chain-aware API that is the foundation for the Web UI and cross-chain aggregators. See [docs/API.md](docs/API.md) for the full integration guide and [frontend/public/openapi.yaml](frontend/public/openapi.yaml) for the machine-readable OpenAPI 3.1 contract (served at `/openapi.yaml`). Legacy `/v1/swaprate` remains available for the terminal client.

- `GET /v1/chains` — canonical chain registry (CAIP-2 ids, EVM chain ids, families, explorers).
- `GET /v1/tokens?chain_id=eip155:42161&q=usdc` — curated token registry (`chain_id`/`chain`, `q`/`search`, `symbol` filters).
- `POST /v1/quotes` — unified quote request and normalized quote response. Supports user-selected routing `strategy`: `best_output` (default), `fastest`, `lowest_risk`, `fewest_steps`, `fixed_rate`.
- `POST /v1/quotes/split` — non-atomic split route plan: divides the amount into 2–4 legs, picks the best executable quote per leg, and compares the combined output with the best direct quote.
- `POST /v1/quotes/multihop` — non-atomic multi-hop route plan: compares the best direct quote with paths through intermediate hub assets, either auto-selected or given explicitly in `via`.
- `GET /v1/quotes/history` — recent sanitized multi-provider quote snapshots (newest first). Filters: `from_chain_id`, `to_chain_id`, `from_token`, `to_token`, `provider`, `since`, `limit` (default 50, max 200).
- `GET /v1/quotes/stats` — historical provider comparison for a pair: output/spread summary plus per-provider wins, win rate, average output, average ETA and executable rate.
- `GET /v1/quotes/trend` — time-bucketed historical quote output trend for a pair: highest/average/lowest executable output, average spread percent and the most frequent best provider (`bucket=auto` or `1m`/`5m`/`15m`/`30m`/`1h`/`6h`/`1d`).
- `GET /v1/quotes/compare` — all recorded routes grouped by chain/token pair with per-route summary and provider statistics; supports the same filters as `/v1/quotes/stats` including `since`.
- `POST /v1/swap/build` — build an executable transaction (and optional ERC20 approval) for a selected quote provider. Supports EVM cross-chain and LI.FI same-chain providers, OKX DEX and ParaSwap same-chain EVM swaps, Solana-source LI.FI/Bungee cross-chain routes and Jupiter Solana same-chain swaps.
- `POST /v1/swap/track` — register a broadcast swap for status tracking and wallet history.
- `GET /v1/swap/status` — normalized status from the selected provider (LI.FI, Rango, Bungee, Relay, Jupiter, OKX or ParaSwap).
- `GET /v1/swap/history?address=0x...` — recent tracked swaps for a sender address.
- `GET /v1/config` — public non-secret platform configuration (providers, fee settings, limits).
- `GET /v1/providers/health` — configured cross-chain, same-chain and direct-transfer providers with observed operation counts, error counts and latency summaries (average plus P50/P95 of recent samples), `direct_providers` and `observed_since` (when the API counters started). Routing gaps (`models.ErrNoRoute`) are not counted as provider errors.
- `GET /v1/providers/score` — evidence-based provider credit ratings computed from tracked swap outcomes, quote risk signals and API stability, with explicit `unrated` status when data is insufficient.
- `POST /v1/alerts` — create an anonymous price/route alert for a pair and amount with any combination of minimum amount out, minimum rate, maximum fee USD and maximum ETA conditions.
- `GET /v1/alerts?ids=a,b` — fetch alert status, last check result and notifications for the supplied ids.
- `POST /v1/alerts/check` — immediately evaluate the supplied active alerts against current quotes.
- `POST /v1/alerts/rearm` — reactivate a triggered alert and clear its notifications.
- `DELETE /v1/alerts?id=...` — remove an alert.
- `GET /v1/direct/providers` — configured direct transfer (deposit address) providers with custodial and disclosure metadata.
- `POST /v1/direct/quotes` — compare direct transfer quotes without a wallet connection (output, limits, KYC, refund policy, custody risk).
- `POST /v1/direct/orders` — create a custodial direct transfer order and receive the temporary deposit address, memo/tag, exact amount and expiry.
- `GET /v1/direct/orders?id=...` — get or refresh a direct transfer order status (`awaiting_deposit`, `confirming`, `processing`, `sending`, `completed`, `failed`, `expired`, `refunded`).
- `GET /v1/usage` — per-API-key usage (requests, errors, quotes, builds, last used, monthly breakdown). Supports `?month=YYYY-MM` for monthly billing snapshots. Requires a valid API key (`X-API-Key` / `Authorization: Bearer`) or `X-Admin-Token: <SWAP_ADMIN_TOKEN>` for all keys.
- `GET /v1/admin/api-keys` — list configured environment and managed keys (labels, fingerprints, quotas; no secrets). Requires `X-Admin-Token`.
- `POST /v1/admin/api-keys` — create a managed key (`{ "label": "partner", "rate_limit_rpm": 60 }`); the plaintext `key` is returned once and only its SHA-256 hash is persisted.
- `DELETE /v1/admin/api-keys?label=partner` — revoke a managed key (environment keys cannot be deleted); historical usage is retained.
- `POST /v1/events` — best-effort client intent events for the funnel: `{"event":"wallet_connect"}` (wallet connect clicked) or `{"event":"direct_open"}` (direct transfer flow opened). Stores only stage/source/time, returns `204`, and rejects unknown event names with `400`.
- `GET /v1/admin/funnel?window=24h|7d|30d|all` — swap funnel from quote responses through execution intent (wallet connect clicks / direct flow opens), route selection/builds/orders and submissions to settlement, with wallet outcome counts and a direct-order breakdown (unpaid, expired unpaid, paid in progress, completed, failed, refunded). Requires `X-Admin-Token`.
- `GET /v1/admin/revenue?window=24h|7d|30d|all` — platform fee revenue per wallet provider (settled and pending fees recorded from the quote that built each tracked swap), direct-transfer settlement volume, API key usage and the configured fee rates. Requires `X-Admin-Token`.
- `GET /metrics` — Prometheus text metrics for monitoring (disable with `SWAP_METRICS_ENABLED=0`).
- `SWAP_CORS_ORIGINS=http://localhost:3000,https://app.example.com` — optional browser CORS allowlist (comma-separated, or `*`). Not required when the frontend proxies `/api/*` to the Go API.

Example request:

```bash
curl -s http://127.0.0.1:8081/v1/quotes \
  -H 'Content-Type: application/json' \
  -d '{
    "from_chain_id": "eip155:1",
    "to_chain_id": "eip155:1",
    "from_token": "ETH",
    "to_token": "USDC",
    "amount": "0.1",
    "side": "exact_in",
    "slippage": 0.5
  }'
```

Response highlights:

- `quotes[]` — normalized decimal `amount_in`/`amount_out` plus `amount_in_base_units`/`amount_out_base_units`, USD values, fee breakdown, `eta_seconds`, route steps, risk assessment, expiry, `execution_mode` and raw provider payload.
- `execution_mode` — `"wallet"` for routes SwapMesh can build and sign (`executable: true`), or `"indicative"` for comparison-only quotes (`executable: false`, `not_executable` risk flag). Cross-chain quotes are only `"wallet"` when the source chain and provider are supported by `/v1/swap/build` (EVM via LI.FI/Rango/Bungee/Relay, Solana cross-chain via LI.FI/Bungee, Jupiter Solana same-chain, OKX DEX and ParaSwap same-chain EVM). Legacy same-chain DEX aggregators (0x/1inch/ParaSwap without the wallet provider configured/OpenOcean/Odos) and THORChain are `"indicative"`; direct-transfer quotes use `"direct"` or `"indicative"`.
- `best_quote_id` — best **executable** quote for the selected strategy; empty when every quote is indicative.
- `strategy` / `strategy_reason` — effective ranking strategy and a human-readable explanation of the recommendation.

### Routing strategies

Pass `strategy` in the quote request to rank routes according to the user's priority:

| Strategy | Ranking |
| --- | --- |
| `best_output` (default) | Highest executable output amount, then lowest ETA. Preserves the original ordering. |
| `fastest` | Shortest ETA among executable routes, then highest output. Unknown ETAs sort last. |
| `lowest_risk` | Lowest risk level and fewest risk flags first; ties broken by rated Provider Score, then output. |
| `fewest_steps` | Fewest route steps (intermediate assets, bridges, signatures), then highest output. |
| `fixed_rate` | Fixed-rate quotes first, then highest output. Falls back to highest output with an explanatory `strategy_reason` when no fixed-rate quote is executable. |

The Web widget exposes the same five strategies as a selector, resets manual route selection when the strategy changes, and the embed widget accepts it as a `strategy` query parameter / `data-strategy` attribute. Quote snapshots also record the strategy used.
- Mock provider quotes are marked `provider_type: "mock"` and `executable: false` with a risk flag; they are never selected as `best_quote_id`.
- Same-chain EVM quotes merge the legacy DEX aggregator provider with same-chain quotes from same-chain-capable providers: LI.FI, OKX DEX and ParaSwap quotes are wallet-executable (`execution_mode: "wallet"`), while legacy DEX aggregator quotes are comparison-only (`execution_mode: "indicative"`) because the wallet flow cannot build transactions for them. Legacy quotes for a provider the aggregator already builds (for example the legacy ParaSwap provider when `paraswap` is enabled) are dropped so only the wallet-executable quote is shown. When no wallet-executable route exists for a pair, the Web widget recommends direct transfer instead of showing an execution panel for an indicative route.
- Quote ranking and `best_quote_id` use only `executable` quotes: a higher-output route that SwapMesh cannot execute (for example a Bitcoin-source LI.FI route, or a legacy same-chain DEX quote) is listed as indicative with a warning and never selected as best.
- Cross-chain requests are routed through the cross-chain aggregator. LI.FI is enabled by default; Rango, Bungee and Relay are added automatically when their credentials are configured (or list them explicitly). THORChain is available as an explicit opt-in comparison provider. If no provider is configured, or no configured provider can route the pair (unsupported chains/assets, no route or amount outside route limits), the response is `200` with an empty `quotes` list and provider details in `warnings`; `502` is reserved for upstream provider failures. When `sender` or `recipient` is omitted, providers quote with placeholder wallet addresses.

### LI.FI cross-chain quotes

LI.FI is enabled by default (`SWAP_CROSSCHAIN_PROVIDERS=lifi`). Configuration:

- `SWAP_CROSSCHAIN_PROVIDERS=lifi` — comma-separated cross-chain providers (`lifi`, `rango`, `bungee`, `relay`, `thorchain`, `okx`, `paraswap`); set to `none` to disable. `okx` and `paraswap` are same-chain EVM DEX providers: they only serve same-chain quotes/builds; `okx` is auto-enabled when `OKX_API_KEY`, `OKX_SECRET_KEY` and `OKX_PASSPHRASE` are set (see [OKX DEX same-chain EVM swaps](#okx-dex-same-chain-evm-swaps)) and `paraswap` when `SWAP_PARASWAP_PARTNER` is set (see [ParaSwap same-chain EVM swaps](#paraswap-same-chain-evm-swaps)). Default: `lifi` (+ `rango` when `SWAP_RANGO_API_KEY` is set, `bungee` when `SWAP_BUNGEE_API_KEY`/`SWAP_BUNGEE_AFFILIATE` is set, `relay` when `SWAP_RELAY_API_KEY` is set, `okx` when OKX credentials are set, `paraswap` when `SWAP_PARASWAP_PARTNER` is set). `thorchain` is opt-in and comparison-only.
- `SWAP_LIFI_BASE_URL=https://li.quest` — LI.FI API base URL.
- `SWAP_LIFI_API_KEY=<key>` — optional `x-lifi-api-key` header (LI.FI Partner Portal).
- `SWAP_LIFI_INTEGRATOR=<name>` — integrator identifier sent to LI.FI.
- `SWAP_LIFI_FEE_PERCENT=0.2` — integrator fee percent (0.2 = 0.2%). Only applied when `SWAP_LIFI_INTEGRATOR` is set; requests cannot override it unless `SWAP_ALLOW_INTEGRATOR_FEE_OVERRIDE=1`.
- `SWAP_LIFI_ORDER=CHEAPEST|FASTEST` — optional route preference.
- `SWAP_LIFI_TIMEOUT_MS=20000` — request timeout.

Cross-chain example (Arbitrum ETH → Solana USDC):

```bash
curl -s http://127.0.0.1:8081/v1/quotes \
  -H 'Content-Type: application/json' \
  -d '{
    "from_chain_id": "eip155:42161",
    "to_chain_id": "solana",
    "from_token": "ETH",
    "to_token": "USDC",
    "amount": "0.1",
    "slippage": 0.5
  }'
```

LI.FI requires source/destination addresses. If `sender`/`recipient` are omitted, the backend uses chain-specific placeholder addresses for quote-only requests and adds warnings; quotes must be re-requested with the connected wallet address before execution. LI.FI also supports Solana as a source chain; `/v1/swap/build` returns the base64 serialized Solana transaction from `transactionRequest.data` for wallet signing. Tron (`tron:728126428`) is mapped to LI.FI chain `728126428` with native TRX address `T9yD14Nj9j7xAB4dbGeiX9h8unkKHxuWwb` and USDT TRC20 `TR7NHqjeKQxGTCi8q8ZY4pL8otSzgjLj6t` for quoting (for example TRON USDT → Ethereum USDT); LI.FI currently returns no route for BTC ↔ TRON, and Tron-source wallet signing is not implemented yet. Optional live smoke test: `SWAP_LIVE_SMOKE=1 go test ./internal/providers/crosschain/lifi -run TestLiveQuote -v`.

### Rango cross-chain quotes

Rango uses the Basic API (`GET https://api.rango.exchange/basic/quote`) and requires an API key (the public test key from Rango docs is rate-limited and not for production). Configuration:

- `SWAP_RANGO_BASE_URL=https://api.rango.exchange` — Rango API base URL.
- `SWAP_RANGO_API_KEY=<key>` — required for Rango; when set, Rango is auto-enabled unless `SWAP_CROSSCHAIN_PROVIDERS` is explicitly set.
- `SWAP_RANGO_REFERRER_CODE=<code>` — optional referrer code.
- `SWAP_RANGO_REFERRER_ADDRESS=0x...` — optional EVM referrer address passed to `/basic/swap`.
- `SWAP_RANGO_REFERRER_FEE_PERCENT=0.2` — optional referrer fee percent (max 3%); requests cannot override it unless `SWAP_ALLOW_INTEGRATOR_FEE_OVERRIDE=1`.
- `SWAP_RANGO_TIMEOUT_MS=20000` — request timeout.

Rango maps EVM chains, Solana, Bitcoin and Tron (`TRON` blockchain, native TRX and TRC-20 assets such as USDT) into unified quotes, which broadens TRON ↔ BTC/TRON ↔ EVM coverage beyond LI.FI. Rango quotes include normalized output, ETA, route steps, price impact and fee USD. The Basic `/basic/quote` response does not include a transaction payload; `/v1/swap/build` calls `/basic/swap` (with `disableEstimate=true`) to construct the transaction. Optional live smoke test: `SWAP_LIVE_SMOKE=1 SWAP_RANGO_API_KEY=<key> go test ./internal/providers/crosschain/rango -run TestLiveQuote -v`.

### Bungee (Socket Swap V3) cross-chain quotes

Bungee uses the Socket Swap V3 API (`GET /v3/swap/quote`, `GET /v3/swap/status`). It supports EVM and Solana origin/destination routes. EVM routes return `evm_tx` payloads; Solana routes support Socket `svm_instructions`/`svm_tx` (normalized instruction arrays with optional lookup tables and ephemeral signers) and `svm_versioned_tx` (base64 v0 transaction). The public endpoint works without credentials for testing; production should use the dedicated backend with an API key and affiliate ID.

- `SWAP_CROSSCHAIN_PROVIDERS=bungee` — enable explicitly, or auto-enable by setting `SWAP_BUNGEE_API_KEY` / `SWAP_BUNGEE_AFFILIATE`.
- `SWAP_BUNGEE_BASE_URL=https://public-backend.socket.tech` — public test endpoint; use `https://dedicated-backend.socket.tech` in production.
- `SWAP_BUNGEE_API_KEY=<key>` — sent as `x-api-key` (dedicated backend).
- `SWAP_BUNGEE_AFFILIATE=<id>` — sent as `affiliate` header.
- `SWAP_BUNGEE_FEE_TAKER_ADDRESS=0x...` — fee recipient for Socket integrator fees.
- `SWAP_BUNGEE_FEE_BPS=20` — integrator fee in basis points (20 = 0.2%); requires fee taker address. Requests cannot override it unless `SWAP_ALLOW_INTEGRATOR_FEE_OVERRIDE=1`.
- `SWAP_BUNGEE_TIMEOUT_MS=20000` — request timeout.

Bungee routes include normalized output/minimum received, ETA, fees, approval target and transaction payload. `/v1/swap/build` re-quotes and builds the selected Socket route's approval/swap transactions; for Solana origins it validates and returns structured instructions (or a serialized `svm_versioned_tx`) for browser-side v0 compilation; `provider_request_id` carries the Socket `quoteId` for status polling. Optional live smoke test: `SWAP_LIVE_SMOKE=1 go test ./internal/providers/crosschain/bungee -run TestLiveQuote -v`.

### Relay v3 cross-chain quotes

Relay uses `POST https://api.relay.link/quote/v3` and `GET /intents/status/v3`. Relay v3 requires an API key on every quote request and currently supports EVM source/destination chains in this integration.

- `SWAP_CROSSCHAIN_PROVIDERS=relay` — enable explicitly, or auto-enable by setting `SWAP_RELAY_API_KEY`.
- `SWAP_RELAY_API_KEY=<key>` — required; sent as `x-api-key` header.
- `SWAP_RELAY_BASE_URL=https://api.relay.link` — Relay API base URL.
- `SWAP_RELAY_TIMEOUT_MS=20000` — request timeout.

Relay quotes map `details.currencyIn/currencyOut`, fees, ETA and transaction steps. Standard `approve` → `deposit`/`swap` flows are supported; signature-based steps are marked non-executable and rejected at build time. `/v1/swap/build` returns the approval (when present) plus swap transaction and stores Relay `requestId` in `provider_request_id` for status tracking.

### THORChain native cross-chain quotes (comparison-only)

THORChain quotes are fetched from a public THORNode gateway (`GET /thorchain/quote/swap`). The integration is quote-only in SwapMesh today: quotes are marked non-executable with a `quote_only`/`not_executable` risk signal and are never selected as the best executable route. Supported assets include native BTC, LTC, ETH, SOL, BNB, AVAX plus selected assets on Ethereum, BSC, Base and Avalanche when the THORChain pool exists. Halted pools and unsupported assets are skipped without adding provider warnings.

- `SWAP_CROSSCHAIN_PROVIDERS=thorchain` — opt in explicitly (not auto-enabled).
- `SWAP_THORCHAIN_BASE_URL=https://gateway.liquify.com/chain/thorchain_api` — public THORNode gateway base URL.
- `SWAP_THORCHAIN_AFFILIATE=<thorname/address>` — optional affiliate address or THORName.
- `SWAP_THORCHAIN_AFFILIATE_BPS=0` — optional affiliate fee in basis points (max 1000); requires an affiliate.
- `SWAP_THORCHAIN_TIMEOUT_MS=20000` — request timeout.

THORChain quotes include expected output, ETA, expiry and route metadata. Native inbound transaction building and status tracking are not implemented yet; use the quote for comparison only.

### Cross-chain quote cache

The cross-chain aggregator caches each provider's quote response for identical requests for a few seconds and collapses concurrent duplicates into a single upstream call, so quote-only traffic (default amounts on pair pages, repeated refreshes, benchmark collectors) does not burn provider quotas — Relay's default quota is 50 requests/minute per app.

- `SWAP_QUOTE_CACHE_TTL=8s` — cache window per provider response; `0`/`off` disables the cache. Capped at `60s`.
- Only successful provider responses are cached; failures are retried on the next request and never cached.
- The window is capped by the earliest quote `expires_at` minus 5 seconds, so a cached quote never outlives the provider expiry it carries.
- Cached results are deep-copied per response and skipped by the provider health observer, so availability/latency metrics only count real upstream calls.
- When a provider answers with HTTP 429, the aggregator pauses it for `SWAP_PROVIDER_RATELIMIT_COOLDOWN` (default `60s`, max `30m`, `0`/`off` disables) and reports `paused after upstream rate limit` in `warnings` instead of calling the throttled API on every request.

### Jupiter Solana same-chain quotes

Jupiter aggregates Solana DEX liquidity through `GET /swap/v1/quote` and builds serialized Solana transactions through `POST /swap/v1/swap`. Native SOL is mapped automatically to wrapped SOL (`So11111111111111111111111111111111111111112`), and `wrapAndUnwrapSol` is enabled when building. Configuration:

- `SWAP_DEX_PROVIDERS=jupiter` — same-chain DEX providers; Jupiter is enabled by default. Set `none` to disable.
- `SWAP_JUPITER_BASE_URL=https://lite-api.jup.ag` — Jupiter API base URL.
- `SWAP_JUPITER_API_KEY=<key>` — optional `x-api-key` header for higher rate limits.
- `SWAP_JUPITER_RPC_URL=https://api.mainnet-beta.solana.com` — Solana JSON-RPC endpoint used for `getSignatureStatuses` status tracking.
- `SWAP_JUPITER_RPC_ORIGIN=` — optional `Origin` header sent to the RPC endpoint; set to the site origin when using a domain-restricted RPC URL (for example `https://swapmesh.best` with Helius Allowed Domains).
- `SWAP_JUPITER_FEE_BPS=20` — optional Jupiter platform fee in basis points (20 = 0.2%). Requires `SWAP_JUPITER_FEE_ACCOUNT`.
- `SWAP_JUPITER_FEE_ACCOUNT=<solana-token-account>` — initialized Solana token account for the input or output mint that receives platform fees. Requests cannot override the configured bps unless `SWAP_ALLOW_INTEGRATOR_FEE_OVERRIDE=1`.
- `SWAP_JUPITER_TIMEOUT_MS=20000` — request timeout.

Same-chain Solana quote example:

```bash
curl -s http://127.0.0.1:8081/v1/quotes \
  -H 'Content-Type: application/json' \
  -d '{
    "from_chain_id": "solana",
    "to_chain_id": "solana",
    "from_token": "SOL",
    "to_token": "USDC",
    "amount": "0.1",
    "slippage": 0.5
  }'
```

Jupiter quotes include normalized output and minimum received amounts, USD output value, price impact (`priceImpactPct` converted to percent), route hops (`routePlan`) and expiry. Optional live smoke test: `SWAP_LIVE_SMOKE=1 go test ./internal/providers/dex/jupiter -run TestLiveQuote -v`.

### OKX DEX same-chain EVM swaps

OKX's Web3 DEX aggregator API (v6) is enabled as a same-chain EVM provider when its Web3 DEX API credentials are configured. It requests `GET https://web3.okx.com/api/v6/dex/aggregator/quote` with HMAC-SHA256 request signing (`OK-ACCESS-KEY`, `OK-ACCESS-SIGN`, `OK-ACCESS-TIMESTAMP`, `OK-ACCESS-PASSPHRASE`), builds wallet transactions through `/swap`, builds ERC20 approvals through `/approve-transaction` and checks transaction status through `/history`. Supported chains: Ethereum, Arbitrum, Base, Optimism, Polygon, BSC and Avalanche C-Chain. Quotes are wallet-executable (`execution_mode: "wallet"`), ranked alongside LI.FI same-chain quotes, and become `best_quote_id` when they return the highest executable output. Cross-chain requests skip the OKX provider.

Configuration:

- `OKX_API_KEY`, `OKX_SECRET_KEY`, `OKX_PASSPHRASE` — Web3 DEX API credentials created on the Onchain OS developer portal (connect wallet, verify address, create a Web3 DEX API key). Keep them in `.env.production` (0600) or your secret store; never commit them.
- `SWAP_CROSSCHAIN_PROVIDERS=lifi,...,okx` — opt in explicitly, or leave the list empty to auto-enable OKX when credentials are present.
- `SWAP_OKX_BASE_URL=https://web3.okx.com` — optional API base URL override.
- `SWAP_OKX_TIMEOUT_MS=20000` — request timeout.
- `SWAP_OKX_FEE_PERCENT=0.1` — optional OKX partner/referrer fee percentage (default `0`; max `3` on EVM chains). Requires an OKX **Start-up tier or higher** key (OKX retains 20% of collected fees as an infrastructure fee) and a valid fee-receiving wallet.
- `SWAP_OKX_REFERRER_ADDRESS=0x...` — EVM wallet that receives the partner fee on-chain. When empty or invalid the fee is disabled with a log message.
- `SWAP_OKX_FEE_SIDE=from` — which leg pays the fee: `from` (default, `fromTokenReferrerWalletAddress`) or `to` (`toTokenReferrerWalletAddress`); OKX allows only one side per swap.

When a partner fee is configured, `feePercent` + the matching referrer address are sent to OKX on both quote and swap requests, the returned output already reflects the fee, and the quote exposes it as `fees.integrator_fee_usd` (with `fees.total_usd` = gas + fee). Without `SWAP_OKX_FEE_PERCENT`/`SWAP_OKX_REFERRER_ADDRESS`, OKX quotes are passed through with no SwapMesh fee. Optional live smoke test: `SWAP_LIVE_SMOKE=1 OKX_API_KEY=... OKX_SECRET_KEY=... OKX_PASSPHRASE=... go test ./internal/providers/dex/okx -run TestLiveQuote -v` (requires network access).

### ParaSwap same-chain EVM swaps

ParaSwap (now Velora) is enabled as a same-chain EVM provider once `SWAP_PARASWAP_PARTNER` is set or `paraswap` is listed in `SWAP_CROSSCHAIN_PROVIDERS`. Quotes come from Velora's Market API (`GET https://api.velora.xyz/prices`), builds re-quote and post the fresh `priceRoute` verbatim to `POST /transactions/:chainId` for ready-to-send Augustus v6.2 router calldata, ERC20 inputs get an `approve` transaction for the router, and status checks read the transaction receipt through an EVM JSON-RPC endpoint. Supported chains: Ethereum, Arbitrum, Base, Optimism, Polygon, BSC and Avalanche C-Chain. Quotes are wallet-executable (`execution_mode: "wallet"`), ranked alongside LI.FI and OKX DEX same-chain quotes, and become `best_quote_id` when they return the highest executable output. Cross-chain requests skip the ParaSwap provider, and legacy comparison quotes for `paraswap` are dropped while the provider is enabled.

Configuration:

- `SWAP_PARASWAP_PARTNER=swapmesh` — Velora partner id (free, no signup; default `swapmesh` when the provider is enabled). Required to auto-enable the provider when `SWAP_CROSSCHAIN_PROVIDERS` is empty.
- `SWAP_CROSSCHAIN_PROVIDERS=lifi,...,paraswap` — opt in explicitly, or leave the list empty to auto-enable ParaSwap when `SWAP_PARASWAP_PARTNER` is set.
- `SWAP_PARASWAP_BASE_URL=https://api.velora.xyz` — optional API base URL override.
- `SWAP_PARASWAP_TIMEOUT_MS=20000` — request timeout.
- `SWAP_PARASWAP_PARTNER_FEE_BPS=10` — optional partner fee in basis points (`10` = 0.1%, max `500` = 5%). Requires `SWAP_PARASWAP_PARTNER_ADDRESS`; when the address is empty or invalid the fee is disabled with a log message. Fees accrue to the partner address in Velora's Fee Claimer contract and are claimed from Velora's partner dashboard.
- `SWAP_PARASWAP_PARTNER_ADDRESS=0x...` — EVM wallet that receives partner fees.
- `SWAP_PARASWAP_RPC_URLS=1=https://...,42161=https://...` — optional EVM JSON-RPC overrides for status lookups; defaults use `*.publicnode.com` endpoints per chain.

When a partner fee is configured, `partner`, `partnerFeeBps` and `partnerAddress` are sent on quote and build requests, the returned net output (`destAmountAfterFee`) becomes `amount_out`, and the fee is exposed as `fees.integrator_fee_usd` (with `fees.total_usd` = gas + fee). Velora's free partner id is rate limited to about 1 RPS / 5,000 requests per day. Optional live smoke test: `SWAP_LIVE_SMOKE=1 go test ./internal/providers/dex/paraswap -run TestLiveQuote -v` (requires network access).

### Swap execution (`POST /v1/swap/build`)

The build endpoint re-quotes the selected provider with the real sender/recipient, validates the returned transaction and returns the payload for wallet signing. EVM source chains are supported for LI.FI (cross-chain and same-chain), Rango, Bungee and Relay cross-chain swaps and OKX DEX/ParaSwap same-chain swaps; Solana source chains are supported for LI.FI/Bungee cross-chain swaps and Jupiter same-chain swaps. In the Web UI, the caller connects an injected EIP-1193 wallet or WalletConnect for EVM routes (switch network, optional approval, send swap) or an injected Solana wallet such as Phantom / WalletConnect for Solana-source routes. Serialized `VersionedTransaction` payloads are signed directly; Bungee `svm_instructions` payloads are compiled into v0 messages client-side with recent blockhash and address lookup tables before signing.

The request should include `quote_id` from the selected `/v1/quotes` result. The backend binds the build to the cached quote: it verifies provider/chains/tokens match and rejects a re-quoted route whose `amount_out_min` is worse than the selected quote. Unknown/expired quotes return `400`; a worse or missing minimum output returns `409 Conflict` and the UI should refresh quotes. Small re-quote drift (for example market ticks between quote and build) is accepted with a `quote drifted during build` warning when the fresh expected output still meets the displayed minimum, and the `ExecuteSwap` panel surfaces build warnings before the wallet signs. Providers that cannot execute through the wallet flow (same-chain DEX aggregators such as ParaSwap/0x/1inch) return `400` instead of an upstream `502`; provider rate limits return `429 Too Many Requests`. The frontend sends `quote_id` automatically; API clients omitting it remain backward compatible but lose drift protection.

```bash
curl -s http://127.0.0.1:8081/v1/swap/build \
  -H 'Content-Type: application/json' \
  -d '{
    "provider": "lifi",
    "quote_id": "lifi-...",
    "from_chain_id": "eip155:42161",
    "to_chain_id": "solana",
    "from_token": "ETH",
    "to_token": "USDC",
    "amount": "0.01",
    "slippage": 0.5,
    "sender": "0xYourEvmAddress",
    "recipient": "YourSolanaAddress"
  }'
```

Response highlights:

- `transaction` — unsigned EVM transaction (`to`, `value`, `data`, optional gas fields, `chain_id`) or a Solana transaction (`type: "solana"`, base64 `data` under `encoding: "base64"`, optional `last_valid_block_height`; or `solana_instructions` with `solana_lookup_tables`/`solana_signers` for client-side v0 compilation).
- `approval` — present for ERC20 source tokens when the provider requires an allowance; contains `token`, `spender` and an approval `transaction`.
- `amount_out_min` — minimum received after slippage.
- Execution scope: EVM source chains (LI.FI cross-chain and same-chain, Rango, Bungee, Relay, OKX DEX and ParaSwap same-chain), Solana-source cross-chain swaps (LI.FI/Bungee) and Solana same-chain swaps (Jupiter). OKX DEX, ParaSwap and Jupiter same-chain swaps currently send output to the connected sender wallet, so `recipient` must match `sender` (or be omitted for OKX and ParaSwap). WalletConnect v2 mobile wallet execution is available for EVM and Solana when `NEXT_PUBLIC_WALLETCONNECT_PROJECT_ID` is configured; Bitcoin signing is tracked for a later milestone.

### Swap tracking and history (V0.4)

After a swap transaction is confirmed on the source chain, the Web UI registers it with `POST /v1/swap/track`, then polls `GET /v1/swap/status?id=...` while the transfer is active. The backend maps provider-specific responses into one normalized shape (`not_found`, `pending`, `done`, `failed`, `unknown`) with substatus, error, source/destination transaction details, explorer links and recovery/diagnosis URLs. Tracking registration is idempotent for the same sender, provider and transaction hash, and the UI offers a **Retry tracking** action after a transient registration failure without creating duplicate history records.

- **LI.FI**: `GET /v1/status?txHash=...&fromChain=...&toChain=...&bridge=...`; a `404`/`NOT_FOUND` response is treated as `not_found`, not a failure.
- **Rango**: `GET /basic/status?requestId=...&txId=...&apiKey=...`; the raw Rango `requestId` from `/basic/swap` is stored as `provider_request_id` on the build response and tracking record.
- **Bungee**: `GET /v3/swap/status?quoteId=...` maps `PENDING`/`IN_PROGRESS`/`REFUNDING` to `pending`, `COMPLETED` to `done`, and `FAILED`/`EXPIRED`/`REFUNDED`/`REFUND_FAILED` to `failed`; the Socket `quoteId` is stored as `provider_request_id`.
- **Relay**: `GET /intents/status/v3?requestId=...` maps `waiting`/`depositing`/`pending`/`submitted` to `pending`, `success` to `done`, `refund` to `failed`, and non-final `failure` to `pending` until a refund failure is reported.
- **Jupiter**: Solana JSON-RPC `getSignatureStatuses` maps `processed` to `pending`, `confirmed`/`finalized` to `done` and `err` to `failed`; unknown signatures return `not_found`.
- **OKX**: `GET /api/v6/dex/aggregator/history?chainIndex=...&txHash=...` maps `success` to `done`, `fail` to `failed` and `pending` to `pending`; unindexed transactions stay `pending` with an explorer link.
- **ParaSwap**: EVM JSON-RPC `eth_getTransactionReceipt` maps receipt status `0x1` to `done` (after the chain's confirmation count, otherwise `pending`/`confirming`) and `0x0` to `failed`; unmined transactions stay `pending` with an explorer link.
- **History**: records are stored by sender address. Set `SWAP_TRACKING_FILE=/path/to/tracking.json` for file-backed persistence across restarts; leave empty for in-memory storage. Docker Compose sets `/var/lib/swap/tracking.json` on the `swap-tracking` named volume. History contains public wallet addresses and transaction hashes; no private keys or signatures are stored.

Example tracking flow:

```bash
# after broadcasting the swap transaction
curl -s http://127.0.0.1:8081/v1/swap/track \
  -H 'Content-Type: application/json' \
  -d '{
    "provider": "lifi",
    "tx_hash": "0xSourceTxHash",
    "bridge": "mayan",
    "sender": "0xYourEvmAddress",
    "recipient": "YourDestinationAddress",
    "from_chain_id": "eip155:42161",
    "to_chain_id": "solana",
    "from_token": {"chain_id":"eip155:42161","address":"native","symbol":"ETH","decimals":18},
    "to_token": {"chain_id":"solana:5eykt4UsFv8P8NJdTREpY1vzqKqZKvdp","address":"EPjFWdd5AufqSSqeM2qN1xzybapC8G4wEGGkZwyTDt1v","symbol":"USDC","decimals":6},
    "amount_in": "0.1",
    "amount_out": "146.39"
  }'

curl -s 'http://127.0.0.1:8081/v1/swap/status?id=swp-...'
curl -s 'http://127.0.0.1:8081/v1/swap/history?address=0xYourEvmAddress'
```

Status queries are stateless when `id` is omitted (provide `provider` + `tx_hash`, plus `provider_request_id` for Rango). The frontend shows recent swaps, polls active transfers with bounded retries, and displays failure details and recovery links when available.

Chain ids accepted by the API include CAIP-2 (`eip155:1`, `eip155:42161`, `solana:...`, `bip122:...`, `tron:728126428`), numeric EVM/Tron ids (`1`, `42161`, `8453`, ..., `728126428`), and common aliases (`ethereum`, `arbitrum`, `base`, `bsc`, `polygon`, `optimism`, `solana`, `bitcoin`, `tron`, `trx`, `trc20`). Tron addresses are validated as Base58Check (`T...`, 34 characters).

### Split route planning (non-atomic)

`POST /v1/quotes/split` accepts the same fields as `/v1/quotes` plus `legs` (`2`–`4`, default `2`). It fetches the best direct quote and one quote per split leg concurrently, selects the best executable quote per leg (under the requested `strategy`), sums the leg outputs and compares them with the direct quote.

- Response `plan`: `legs_requested`, `legs_feasible`, `feasible`, `atomic` (always `false`), `recommended` (`split`, `direct` or `none`), `direct`, `legs[]` (per-leg `quote_id`, `provider`, `amount_in`, `amount_out`, `eta_seconds`, `error` when unavailable), `split_amount_out`, `split_amount_out_usd`, `total_eta_seconds` (sum of leg ETAs for sequential execution), `improvement_amount_out`/`improvement_percent` and `warnings`.
- Split legs are **separate transactions** signed individually; the API never claims atomic or single-signature execution. Amounts are split at the source token's base-unit precision (remainder goes to the first legs) and amounts too small to split into two positive legs return `400`.
- Leg and direct quote ids are rewritten with a request-scoped prefix and cached briefly so each leg can be bound with `/v1/swap/build` using its `quote_id` (and its leg amount).
- The Web widget includes a **Split route planner** panel (hidden in `/embed`) that lets users plan 2–4 legs and compare the split total against the best direct quote.

### Multi-hop route planning (non-atomic)

`POST /v1/quotes/multihop` accepts the same fields as `/v1/quotes` plus optional `via` (an ordered list of up to two intermediate hubs `{ "chain_id": "eip155:1", "token": "USDC" }`) and `max_candidates` (`1`–`8`, default `4`).

- **Automatic mode** (no `via`) evaluates single-intermediate paths through curated hubs: local stablecoins/natives on the source and destination chains plus global bridge hubs (USDC/USDT/ETH/WBTC/SOL/BTC across Ethereum, Solana, Base, Arbitrum, Tron, Bitcoin, BSC and Polygon), capped by `max_candidates`. Direct quote and every candidate path are evaluated concurrently; each hop selects the best executable quote under the requested `strategy` (hopping strategies such as `fastest` and `lowest_risk` are honoured for both hop selection and path ranking).
- **Explicit mode** (`via`) builds one ordered path with one or two intermediates, enabling routes like `ETH → USDC → WBTC → UNI` or `ETH → USDC (Base) → LINK`.
- Response `plan`: `amount_in`, `strategy`, `max_hops` (swap legs; `2` in auto mode, up to `3` with two intermediates), `atomic` (always `false`), `recommended` (`multihop`, `direct` or `none`), `reason`, `direct`, `paths[]` (each with `index`, `intermediate_tokens`, per-hop `quote_id`/`provider`/`amount_in`/`amount_out`/`risk`/`error`, `feasible`, final `amount_out`/`amount_out_usd`, `total_eta_seconds`, `improvement_amount_out`/`improvement_percent`, aggregated `risk` flags `multi_hop`/`non_atomic` and `error`), `best_path_index`, plan-level improvement and `warnings`.
- **Multi-hop routes are non-atomic**: every hop is a separate swap that the user signs or sends individually, and intermediate assets are held in the user's wallet between hops. Amounts after the first hop are based on quoted outputs; re-quote each hop with the actual amount received before executing.
- Feasible hop and direct quote ids are rewritten with a request-scoped `mh-<request>-p<path>-h<hop>` prefix and cached briefly so each hop can be bound with `/v1/swap/build` using its `quote_id`.
- The Web widget includes a **Multi-hop route planner** panel (hidden in `/embed`) that lets users choose how many candidate hubs to evaluate and compare hop-by-hop details with the best direct quote.

### Quote history, provider stats and benchmarking

Every successful `POST /v1/quotes` fan-out and every successful `POST /v1/direct/quotes` request is recorded as a sanitized snapshot for historical comparison. Snapshots carry `source: "wallet"` or `source: "direct"` and contain normalized quote metrics only (chain/token references, amounts, fees, ETA, risk flags, provider names); sender/recipient/refund addresses and raw provider payloads are never stored.

- `GET /v1/quotes/history` — recent snapshots, newest first. Optional filters: `from_chain_id`, `to_chain_id`, `from_token`, `to_token` (symbol or address), `provider`, `source` (`wallet` or `direct`), `since` (RFC3339) and `limit` (default 50, max 200).
- `GET /v1/quotes/stats` — per-provider comparison for the same filters: `summary` (sample count, best/average/lowest best output, average/max spread and spread percent) and `providers[]` (executable quote count, wins, win rate, best/average output, average ETA, executable rate, last quoted time). Only executable quotes contribute to win and output metrics.
- `GET /v1/quotes/trend` — time-bucketed history for the same filters: `bucket_seconds`, `samples`, `first_recorded_at`/`last_recorded_at` and `points[]` (`bucket_start`, `samples`, `highest_amount_out`, `average_amount_out`, `lowest_amount_out`, `average_best_amount_out`, `average_spread_percent`, `best_provider`). Buckets without executable quotes are omitted; `bucket=auto` picks a resolution from the observed span. The `/rates` page renders these points as highest/average/lowest trend charts for all tracked swap pairs with a 1h/24h/7d/All time range selector.
- `GET /v1/quotes/compare` — groups matching snapshots by route and returns `pairs[]` with `from_chain_id`, `to_chain_id`, `from_token`, `to_token`, optional chain names, `summary` and `providers[]`. Routes with executable quotes are sorted by sample count and most recent snapshot; the `/compare` page renders this as a live recorded comparison with All / Wallet routes / Direct transfers source filters, 24h/7d/All time filters, route summary cards and provider tables. Direct transfer quotes from SideShift, ChangeNOW and other direct providers appear in the direct source view and are recorded automatically from `/v1/direct/quotes` without recipient or refund addresses.

Persistence and retention:

- `SWAP_QUOTE_HISTORY_FILE=/path/to/quote-history.jsonl` — optional newline-delimited JSON store; leave empty for in-memory history. Docker Compose defaults to `/var/lib/swap/quote-history.jsonl` on the `swap-tracking` named volume.
- `SWAP_FUNNEL_FILE=/path/to/funnel.jsonl` — optional newline-delimited JSON store for funnel events (successful wallet builds) used by `GET /v1/admin/funnel`; leave empty for in-memory events. Compose defaults to `/var/lib/swap/funnel.jsonl`; `SWAP_FUNNEL_MAX` (default `10000`) and `SWAP_FUNNEL_TTL_HOURS` (default `720`) bound retention.
- `SWAP_QUOTE_HISTORY_MAX=<n>` — maximum retained snapshots (default `5000`, newest kept).
- `SWAP_QUOTE_HISTORY_TTL_HOURS=<n>` — drop snapshots older than n hours (default `168`; `0` disables age pruning).

Benchmark tooling:

```bash
BASE_URL=https://swapmesh.best/api ./scripts/quote-benchmark.sh
BASE_URL=https://swapmesh.best/api ITERATIONS=3 OUTPUT=bench.jsonl SHOW_STATS=1 ./scripts/quote-benchmark.sh
```

The script quotes a fixed route matrix (BTC, ETH, SOL, USDT and USDC across Bitcoin, Ethereum, Tron, Solana and Arbitrum, including the P0 Tron ↔ Bitcoin/Ethereum routes) with the same amount at the same time, then prints the best provider, per-provider outputs and quote spread. By default it also benchmarks `POST /v1/direct/quotes` for each route (set `DIRECT=0` to skip) so direct-provider quote history and Provider Scores accumulate automatically alongside wallet quotes. Override the matrix with `ROUTES='from_chain|from_token|to_chain|to_token|amount;...'`, use `OUTPUT` to append normalized JSONL lines (`source: "wallet"` or `"direct"`) for trend analysis, and `SHOW_STATS=1` to print recorded wallet and direct provider win rates for each route. Use it to compare wallet quotes and direct transfer channels against SwapMesh on the same pair and amount.

The deployable `deploy/systemd/swapmesh-benchmark.service` + `.timer` run the script against the local API every 30 minutes for the tracked `/rates` pairs, so quote history and trend charts accumulate continuously without extra dependencies. Install instructions are in [docs/DEPLOYMENT.md](docs/DEPLOYMENT.md).

Production also installs `deploy/systemd/swapmesh-edge-repair.service` + `.timer`, which run `scripts/edge-config-repair.sh` every minute to restore the `swapmesh.best` site block in the shared crossflow Caddy config if a crossflow release overwrites it (otherwise Cloudflare returns 525 for the whole site). Once SwapMesh runs its own edge, these become unnecessary: the `isolated-edge` Compose profile starts a dedicated `caddy-edge` container (own Caddyfile, own Cloudflare Origin TLS certificate, ports 8080/8443) that Cloudflare routes to with an origin rule, and the repair timer is disabled. See [docs/DEPLOYMENT.md](docs/DEPLOYMENT.md#edge-isolation-dedicated-swapmesh-edge).

### Price alerts

Anonymous users can save route alerts without an account or wallet identity. An alert stores the pair, amount, optional routing strategy and one or more conditions:

- `min_amount_out` — minimum output amount in the destination token
- `min_rate` — minimum output per 1 input unit
- `max_fee_usd` — maximum estimated total fee in USD (requires fee data from the quote)
- `max_eta_seconds` — maximum estimated arrival time

`POST /v1/alerts` creates an alert and returns its `alt-...` id. `GET /v1/alerts?ids=...` returns only the requested alerts, `POST /v1/alerts/check` evaluates them immediately, `POST /v1/alerts/rearm` resets a triggered alert, and `DELETE /v1/alerts?id=...` removes it. Only `20` ids may be requested or checked per call. Alerts contain only chain/token references, amounts and conditions; no email, wallet address or IP is stored.

The background checker (`SWAP_ALERT_CHECK_INTERVAL_SECONDS`, default `300`, `0` disables) evaluates active alerts, grouping identical source/pair/amount/strategy requests so one quote fan-out serves multiple alerts. Alerts support `source: "wallet"` (default, wallet-signable routes) and `source: "direct"` (executable direct-transfer provider quotes, useful for TON/LTC and other pairs without wallet routes); direct alerts accept amount-out, rate and ETA conditions, record provider, fixed/variable rate, KYC rating and risk flags, and reject `max_fee_usd` because direct providers do not expose fee data. `SWAP_ALERTS_FILE=/path/to/alerts.json` enables atomic JSON persistence (Compose uses `/var/lib/swap/alerts.json` on the `swap-tracking` volume) and `SWAP_ALERTS_MAX` bounds stored alerts (default `500`). The Web UI manages alert ids in browser `localStorage` and exposes a **Price alerts** panel with creation, manual check, re-arm and removal actions; when wallet routes are unavailable and direct quotes are executable (for example TON/LTC pages) the panel switches to direct transfer alerts automatically. Triggered alerts show the source, provider, output, rate, fixed/variable status, KYC rating, fee/ETA and timestamp.

### Wallet vs SwapMesh benchmark

SwapMesh can compare observed wallet quotes (for example OKX Wallet, MetaMask,
Trust Wallet or Phantom) with its own best wallet-signed and direct-transfer
routes for the same pair, amount and time. This validates whether aggregating
multiple liquidity levels actually improves the amount a user receives.

- `scripts/wallet-benchmark.sh` runs the benchmark route matrix (BTC→USDT TRON,
  USDT→BTC, ETH→BTC, USDT TRON→USDC Solana, BTC→TON, BTC→LTC, ETH→USDC) and
  prints the best SwapMesh wallet and direct-transfer quotes. `WORKSHEET_FILE`
  writes a full capture grid (route × amount tier × wallet, 112 rows by
  default), `BATCH_FILE` imports the filled rows with `SUBMIT=1 ADMIN_TOKEN=...`,
  `WALLET_QUOTES='okx=9842.5,metamask=9800'` captures a single route and
  `SUMMARY=1` prints progress toward the 100-sample goal.
- `scripts/wallet-api-benchmark.py` collects wallet quotes from wallet quote
  APIs (`method: wallet_api`). MetaMask's public Bridge API
  (`wallet: metamask`, no key) covers BTC/ETH/TRON/Solana routes and paces
  requests for its rate limit; OKX's Web3 DEX API (`wallet: okx`, needs
  `OKX_API_KEY`/`OKX_SECRET_KEY`/`OKX_PASSPHRASE` from the Onchain OS dev
  portal) covers same-chain quotes on Ethereum, Arbitrum, Base, Optimism,
  Polygon, BSC, Avalanche and Solana token pairs, because the documented OKX
  Classic Swap API does not quote cross-chain routes.
- `POST /v1/admin/benchmark/samples` stores an anonymized sample; if
  SwapMesh amounts are omitted the API fetches current best executable wallet
  and direct quotes. `POST /v1/benchmark/compare` returns the same live
  comparison without storing a sample, and `POST /v1/benchmark/samples` lets
  the public comparator contribute an anonymous community sample after
  validating it against the live quote and rejecting outliers more than 80%
  away. `GET /v1/benchmark/summary` aggregates totals, per-wallet and per-pair
  averages, SwapMesh-better rates and recent samples.
- Samples contain only a generic wallet label, chain/token identifiers, amount,
  outputs, provider names and timestamp; no wallet addresses, emails, account
  IDs or IPs are stored. `SWAP_BENCHMARK_FILE` persists samples as JSONL (Compose
  uses `/var/lib/swap/benchmark.jsonl` on the `swap-tracking` volume) and
  `SWAP_BENCHMARK_MAX` bounds stored samples (default `5000`).
- `/benchmark` is a public SEO/methodology page with a `Compare your wallet
  quote` tool (no wallet connection; copyable comparison links; optional
  anonymous sample contribution), the live sample summary, a provider-spread
  evidence panel computed from recorded quote history (`GET /v1/quotes/compare`)
  and explicit caveats about account tiers, regions, slippage defaults and
  point-in-time observations; the summary refreshes immediately after a
  contribution, and `/admin` still includes a manual capture form.

### Direct transfer swaps (deposit address orders)

`/direct` (and `POST /v1/direct/*`) implements the **Direct Swap** flow: instead of connecting a wallet, the user enters a recipient address, creates an order and sends funds from a hardware wallet, exchange withdrawal or any other wallet to a third-party provider's temporary deposit address. The provider converts the asset and forwards the output to the recipient. This complements wallet-signed swaps for routes where wallet signing is impractical.

- **Custodial while in progress**: direct transfer orders send funds to a temporary third-party deposit address. SwapMesh does not take custody itself, but the provider holds the funds until the swap completes and the order is non-atomic. Responses include explicit `custodial: true`, `risk` flags (`third_party_custody`, `non_atomic`, plus `kyc_required`/`high_kyc`/`floating_rate` when applicable) and `disclosures` covering custody, refund rules, KYC and exact-asset/network warnings.
- `POST /v1/direct/quotes` accepts `from_chain_id`, optional `to_chain_id` (defaults to source), `from_token`, `to_token`, `amount` and optional `recipient`/`refund_to`, validates addresses against the chain family, fans out to all configured providers concurrently and returns normalized quotes sorted by output (`quotes[]`, `best_provider`, `disclosures`, `warnings`). Each quote carries `amount_in`, `amount_out`, `rate`, `min_amount`/`max_amount`, `eta_seconds`, `fixed`, `kyc_rating`/`kyc_required`, `refund_policy`, `terms_url` and `warnings`.
- `POST /v1/direct/orders` re-quotes the pair (or uses the named `provider`), validates the amount against the provider minimum/maximum, creates the order and returns `201` with `order`: random `dso-...` id, `status: "awaiting_deposit"`, `deposit` (`address`, optional `memo`/`memo_required`, `amount`, `asset`, `network`), `recipient`/`refund_to`, `amount_out`, `eta_seconds`, `expires_at`, `kyc_rating`, `refund_policy`, `terms_url` and `disclosures`. Order ids are unguessable and no listing endpoint is exposed. Order creation is retry-safe with a client `idempotency_key` (body field or `Idempotency-Key` header): the same key and payload replay the stored order (`200`, `replayed: true`) without creating a second provider deposit order, a different payload with the same key returns `409`, and requests without a key are unchanged. The `/direct` page generates a key per order and reuses it across retries, so a double submit or network retry cannot open two deposit addresses.
- `GET /v1/direct/orders?id=...` returns the stored order and refreshes non-terminal orders from the provider, normalizing provider statuses into `awaiting_deposit`, `confirming`, `processing`, `sending`, `completed`, `failed`, `expired` or `refunded`. Refresh failures keep the last known status and set `last_error` plus a warning; orders still awaiting a deposit past `expires_at` become `expired`. Each order has a shareable, noindex tracking page at `/direct/order/{dso-...}` (copy/open tracking link from the order card); it loads deposit instructions, status, payout/refund details and disclosures on another device and polls every 15s while non-terminal. `/direct?order={id}` also restores an order from a query parameter.
- Non-terminal orders are also reconciled in the background every `SWAP_DIRECT_ORDER_CHECK_INTERVAL_SECONDS` (default `300`, `0` disables) so statuses, expiry, payout/refund fields and completion/failure/arrival evidence keep updating even if the user closes the browser. Background checks apply local expiry first, cap concurrency at 5, back off failed orders for one interval, record provider `status` calls in provider metrics and persist updates to the order store.
- Blocklisted providers (`SWAP_PROVIDER_BLOCKLIST`) are excluded from quoting and order creation and shown as `disabled` in `GET /v1/direct/providers`.

Provider configuration (disabled by default; the built-in SideShift and ChangeNOW providers are available without a gateway):

- `SWAP_DIRECT_PROVIDERS=sideshift,changenow,acme` — comma-separated provider names. `sideshift` and `changenow` register built-in providers; for every other `<NAME>` (uppercased, non-alphanumerics replaced with `_`) the backend reads `SWAP_DIRECT_URL_<NAME>` (required) and optional `SWAP_DIRECT_API_KEY_<NAME>` (sent as `Authorization: Bearer`). Providers without valid config are skipped with a log line.
- `SWAP_SIDESHIFT_AFFILIATE_ID=<account-id>` — SideShift account ID used as `affiliateId` (required for `sideshift`).
- `SWAP_SIDESHIFT_SECRET_KEY=<hex>` — SideShift Ed25519 secret key (32-byte seed or 64-byte private key, hex encoded). Requests are signed with `x-sideshift-key`, `x-sideshift-timestamp` and `x-sideshift-signature`; `x-user-ip` is forwarded from the end-user request only when it is a public, routable address (private, loopback and reserved ranges are omitted because SideShift rejects them with HTTP 400).
- `SWAP_SIDESHIFT_BASE_URL=https://sideshift.ai` — SideShift API host (paths use `/api/v2/quotes`, `/api/v2/pair/...`, `/api/v2/shifts/fixed`, `/api/v2/shifts/variable`, `/api/v2/shifts/{id}`). Fixed-rate quotes are requested first; variable-only routes fall back to a signed `/api/v2/pair/...` estimate and create a variable shift marked `fixed: false` with a rate-lock warning. Supported assets include major tokens on Bitcoin, Ethereum, Arbitrum, Base, Optimism, Polygon, BSC, Avalanche, Solana, Tron, Litecoin and TON (USDT on TON; native TON is currently unavailable on SideShift).
- `SWAP_CHANGENOW_BASE_URL=https://api.changenow.io` — ChangeNOW API host. `SWAP_CHANGENOW_API_KEY` enables the v2 fixed-rate/standard quote and order API (`/v2/exchange/estimated-amount`, `/v2/exchange/range`, `/v2/exchange`, `/v2/exchange/by-id`) using `x-changenow-api-key`. Without an API key the provider still returns public v1 estimates (`/v1/exchange-amount`, `/v1/exchange-range`) as quote-only (`executable: false`, warning) so comparison remains transparent while orders stay disabled until the key is configured. Fixed-rate quotes carry `fixed: true` and a `rateId`; if fixed rate is unavailable the provider falls back to a standard-rate quote marked `fixed: false` with a rate-lock warning.
- `SWAP_DIRECT_TIMEOUT_SECONDS=15` — per-request provider timeout (`1`–`120`, default `15`).
- `SWAP_DIRECT_ORDERS_FILE=/path/to/direct-orders.json` — optional atomic JSON persistence for orders; leave empty for in-memory orders. `SWAP_DIRECT_ORDERS_MAX` (default `500`) bounds stored orders and `SWAP_DIRECT_ORDER_TTL_HOURS` (default `168`) drops old orders.
- `SWAP_DIRECT_ORDER_CHECK_INTERVAL_SECONDS=300` — background reconciliation interval for non-terminal orders; set `0` to disable.
- Docker Compose passes a fixed environment list; add per-provider `SWAP_DIRECT_URL_*` / `SWAP_DIRECT_API_KEY_*` variables through a compose override or `env_file` when enabling providers.

ChangeNOW provider behavior: with `SWAP_CHANGENOW_API_KEY` set, the provider requests fixed-rate estimates first and falls back to standard-rate when fixed rate is unavailable; fixed quotes store the ChangeNOW `rateId` as `quote_id` and create orders via `POST /v2/exchange` with `flow: "fixed-rate"` (standard orders omit `rateId` and set `flow: "standard"`). Status polling uses `GET /v2/exchange/by-id?id=...` mapping `new`/`waiting` to `awaiting_deposit`, `confirming` to `confirming`, `verifying`/`exchanging` to `processing`, `sending` to `sending`, `finished` to `completed`, and `refunded`/`failed`/`expired` accordingly. Without an API key, only public v1 estimates are returned as `executable: false` quote-only quotes with a configuration warning.

SideShift provider behavior: fixed-rate quotes from `/api/v2/quotes` are normalized with `fixed: true`, expiry, `kyc_rating: "medium"`, refund policy and provider terms. If SideShift rejects a route as variable-only, the provider fetches `GET /api/v2/pair/{fromCoin}-{network}/{toCoin}-{network}?amount=...` for rate/min/max, returns a `fixed: false` quote with a variable-rate warning, and creates orders via `/api/v2/shifts/variable` (the final rate is locked when the deposit is confirmed). Fixed orders call `/api/v2/shifts/fixed` with the recipient as `settleAddress` and optional `refundAddress`, return the deposit address/memo and average shift ETA, and status polling calls `/api/v2/shifts/{id}` mapping `waiting`/`pending`/`processing`/`review`/`settling`/`settled`/`refund*`/`expired`/`multiple` onto canonical direct-order statuses. Non-native assets are sent as token contract addresses with the matching network, and native assets use ticker + network.

Direct provider gateway contract (the generic HTTP adapter): `POST {baseURL}/quote` accepts `from_chain_id`, `to_chain_id`, `from_token`, `to_token`, `from_symbol`, `to_symbol`, `from_network`, `to_network`, `amount`, optional `recipient`/`refund_to` and returns `provider_quote_id`, `amount_out`, optional `amount_in`, `amount_out_usd`, `rate`, `min_amount`, `max_amount`, `eta_seconds`, `expires_at`, `fixed`, `kyc_rating`, `kyc_required`, `refund_policy`, `terms_url`, `warnings`. `POST {baseURL}/orders` accepts the same fields plus `provider_quote_id`/`recipient` and returns `provider_order_id`, `status`, `deposit_address`, optional `deposit_memo`/`deposit_memo_required`, amounts, `eta_seconds`, `expires_at` and disclosure fields. `GET {baseURL}/orders/{id}` returns the same order shape with `status`, `payout_tx_hash`, `refund_tx_hash` and `failure_reason`. Verify each candidate provider's current API, commercial authorization and compliance/KYC requirements before enabling a gateway.

Litecoin and TON chains are supported for direct transfers (LTC native, TON native and TON USDT; SideShift currently supports USDT on TON and ChangeNOW supports both TON native and TON USDT) with family-specific address validation and dedicated SEO routes: `/swap/btc-to-ltc`, `/swap/ltc-to-btc`, `/swap/btc-to-ton`, `/swap/ton-to-btc`, `/swap/usdt-to-ton`, `/swap/ton-to-usdt`, `/swap/eth-to-ton`, `/swap/ton-to-eth`, plus bridge pages such as `/bridge/tron-to-ton`, `/bridge/ethereum-to-ton`, `/bridge/bitcoin-to-ton` and `/bridge/bitcoin-to-litecoin`. The Web UI exposes a **Direct swap** page at `/direct` (linked from the header, home page, footer and `/swap/[pair]`/`/rates` entry links, and included in `sitemap.xml`): it lets users compare providers, select one, create a deposit order, copy the deposit address/memo, expand a scannable QR code for the deposit address, see expiry and disclosures, refresh order status, resume the last order id stored in browser `localStorage` (`swap:direct:order:v1`) and open a browser-local list of the five most recent direct orders (`swap:direct:orders:v1`). `/direct` supports query presets (`from_chain`, `to_chain`, `from_token`, `to_token`, `amount`, optional `recipient`/`refund_to`) so pair pages can open a prefilled direct-transfer flow. Direct quotes and orders estimate `amount_out_usd` from the most recent recorded quote snapshot for the same pair when the provider reports no USD value, so direct volume shows up in dollars on the order screens and in the admin revenue report. When no wallet is connected, the execute block also links to **Swap by direct transfer** (preset with the current pair and amount) so visitors without a wallet can finish without connecting one. The main swap widget also fetches `POST /v1/direct/quotes` in parallel with wallet routes and renders a **Direct transfer (no wallet)** panel below the route comparison (hidden in compact embed mode), showing provider output, fixed/variable rate, limits, ETA, KYC/risk flags and warnings with an **Open direct transfer** link that presets `/direct` for the current pair and amount. When wallet-signed providers cannot return a route for a pair (for example TON/LTC where wallet providers are unsupported) but direct quotes are available, the widget replaces the raw provider error with a wallet-unavailable notice, moves the Direct transfer panel above the route panel and marks it **Recommended for this pair**; TON/LTC SEO pages also show a `Direct transfer available` badge.

### Provider credit rating

`GET /v1/providers/score` returns evidence-based Provider Scores for configured wallet and direct-transfer providers plus any provider seen in quote history, tracking records, direct orders or provider metrics. Direct providers (`kind: "direct"`) use direct quote snapshots, direct order outcomes (completed/failed/refunded/expired), quoted-vs-received drift from `quoted_amount_out` and order tracking, and observed API call metrics. Weights:

- Historical transaction success — 25% (completed vs failed tracked swaps or direct transfer orders)
- Safety record — 25% (share of executable quotes without medium/high risk flags; blocklisted providers are disabled instead of scored). For direct providers, expected custody/non-atomic disclosures cap the dimension at 75 instead of zeroing it, while provider-specific risk flags (`high_kyc`, `kyc_required`, `floating_rate`, etc.) lower the score further.
- Quoted vs received accuracy — 20% (average absolute output deviation on completed tracked swaps or direct orders)
- Refund and exception handling — 15% (failed swaps/orders recovered through a refund)
- Actual arrival speed — 10% (average arrival time from tracked swaps or direct orders; higher score for faster routes)
- API stability — 5% (provider operation error rate from `/v1/providers/health` counters)

A provider receives a numeric score and letter grade (A–E) only when at least 60% of the weight is backed by real observations. Otherwise it is reported as `rating: "unrated"` with per-dimension samples, details and `coverage_percent`, rather than being assigned a high default score. Dimension minimums are exposed in the `minimum_samples` field of the response. Provider Score also exposes `pending_swaps`, `expired_swaps`, `refunded_swaps`, `average_drift_percent` and `average_arrival_seconds` so direct-order outcomes are visible before a provider has enough data to be rated.

Major security risks disable a provider instead of lowering its score:

- `SWAP_PROVIDER_BLOCKLIST=lifi,bungee` (comma-separated) skips those providers when building the cross-chain/same-chain hubs, filters any remaining quotes from them (with a response warning), exposes them in `GET /v1/config` as `blocked_providers`, and reports them with `status: "disabled"` / `rating: "disabled"` in `/v1/providers/score`.
- The bundled `/admin` console displays the scores, coverage, sample counts and dimension breakdown alongside provider health.

## Security, operations and commercialization (V0.5)

### Rate limiting, API keys and usage metering

- `SWAP_RATE_LIMIT_RPM=120` — per-client requests per minute for `/v1/*` endpoints (default `120`, set `0` to disable). Denied requests return `429` with `Retry-After` and `X-RateLimit-Limit` / `X-RateLimit-Remaining` headers.
- `SWAP_API_KEYS=<key>[:<label>[:<rpm>]]` — comma-separated API keys for external/white-label clients. Clients send `X-API-Key: <key>` or `Authorization: Bearer <key>`. Valid keys get their own rate-limit bucket (`rpm` overrides `SWAP_RATE_LIMIT_RPM`) and usage accounting; an invalid supplied key returns `401`. Anonymous traffic remains allowed by default so the bundled Web UI works unchanged.
- `SWAP_API_KEY_REQUIRED=1` — reject `/v1/*` requests without a valid API key (useful for API-only or white-label deployments). Leave `0` for the public web UI.
- `SWAP_ADMIN_TOKEN=<token>` — optional admin token for `GET /v1/usage`, `/v1/admin/api-keys`, `/v1/admin/funnel` and `/v1/admin/revenue` via `X-Admin-Token`. Admin endpoints are disabled when empty. Key usage is also rendered in `/metrics` as `swap_api_key_requests_total`, `swap_api_key_quotes_total` and `swap_api_key_builds_total` (labels only; secret key values are never logged or returned).
- `SWAP_API_KEYS_FILE=/path/to/api-keys.json` — optional atomic JSON store for keys created via `POST /v1/admin/api-keys`; only SHA-256 hashes are stored, never plaintext keys. Compose defaults to `/var/lib/swap/api-keys.json` on the `swap-tracking` volume. Environment keys from `SWAP_API_KEYS` remain immutable and take precedence in the key list.
- `SWAP_USAGE_FILE=/path/to/usage.json` — persist per-key usage counters across restarts (atomic JSON file, mode `0600`, no secret key values). Compose defaults to `/var/lib/swap/usage.json` on the `swap-tracking` volume; leave empty for in-memory counters. `GET /v1/usage?month=YYYY-MM` returns monthly billing snapshots.
- `SWAP_TRUST_PROXY=0` — set to `1` only when running behind a trusted reverse proxy that overwrites `X-Forwarded-For`; otherwise the limiter uses the socket peer address.
- `SWAP_LISTEN_ADDR=:8081` — API listen address (default `:8081`). Set `127.0.0.1:<port>` when running the API with host networking behind Caddy.
- JSON request bodies are capped at 64 KiB; chains, tokens, addresses, amounts, slippage and fee percentages are validated before providers are called.
- Every provider-built transaction is validated before returning it for signing: EVM chain ID must match the source chain, `to` must be a non-zero 20-byte address, calldata must be valid `0x` hex with a function selector, and numeric fields must be valid hex quantities. Solana transactions must use `type: "solana"`, a valid sender address, valid base64 payload within the size limit and an unsigned-integer `last_valid_block_height` when present; structured Solana instruction payloads must contain valid program IDs, account keys, base64 instruction data, lookup tables and 64-byte base64 ephemeral signers within size limits. Invalid provider payloads return `502`.
- API responses include `X-Content-Type-Options: nosniff`, `X-Frame-Options: DENY`, `Referrer-Policy: no-referrer`, `Permissions-Policy`, `Cross-Origin-Resource-Policy: same-site` and `Cache-Control: no-store`. The Next.js frontend disables `X-Powered-By`, sets equivalent security headers on all non-embed pages (`X-Frame-Options: DENY` and `Cross-Origin-Resource-Policy: same-site`) and serves a `Content-Security-Policy` built in `frontend/next.config.ts`: `default-src 'self'`, `object-src 'none'`, `base-uri 'self'`, `form-action 'self'`, `frame-ancestors 'none'`, `frame-src 'none'`, `script-src 'self' 'unsafe-inline' https://static.cloudflareinsights.com` (Cloudflare's edge-injected Web Analytics beacon) and `style-src 'self' 'unsafe-inline'` (inline Next.js RSC scripts and Tailwind style attributes require `'unsafe-inline'` because pages are statically prerendered and edge-cached, so nonces are not available), and an explicit `connect-src` allowlist for browser wallet RPCs (`lib/wallet.ts`, `NEXT_PUBLIC_SOLANA_RPC_URL`) and WalletConnect relay/services. The dedicated `/embed` widget page serves the same policy with `frame-ancestors` controlled by `EMBED_FRAME_ANCESTORS` (default `*`), and `/embed.js` is served with `Cross-Origin-Resource-Policy: cross-origin` so partner sites can load the SDK.

### Risk assessment

Quotes merge provider risk flags with platform checks: high slippage (`>5%`) or elevated slippage (`>2%`), high price impact (`>5%`) or elevated impact (`>1%`), missing minimum output, long ETA, placeholder quote addresses, mock/non-executable routes. The build response includes a `risk` object; the Web UI shows medium/high build risk before execution.

### Monitoring

`GET /metrics` exposes Prometheus text metrics: HTTP request counts by method/path/status, request duration summaries, provider operation counts/errors/duration by provider and operation (`quote`/`build`/`status`), rate-limited request count, stored tracking record count, uptime and configured cross-chain providers. Set `SWAP_METRICS_ENABLED=0` to return `404`; restrict `/metrics` at your reverse proxy in production. `GET /v1/providers/health` exposes configured cross-chain, same-chain and direct-transfer providers with the same observed operation statistics (including P50/P95 latency and `observed_since`), without making external probes; the public `/providers` directory and `/providers/[provider]` profile pages render these live reliability figures with explicit "no live samples" states, and routing gaps are excluded from provider error counts. `GET /v1/config` exposes non-secret public configuration for white-label/API consumers (integrator name, fee percent, enabled providers, Jupiter fee configuration, rate limit, feature flags).

### Integrator fees and audit readiness

Platform fees are configured server-side with `SWAP_LIFI_INTEGRATOR` + `SWAP_LIFI_FEE_PERCENT` (LI.FI), `SWAP_RANGO_REFERRER_CODE` / `SWAP_RANGO_REFERRER_ADDRESS` + `SWAP_RANGO_REFERRER_FEE_PERCENT` (Rango), `SWAP_BUNGEE_FEE_TAKER_ADDRESS` + `SWAP_BUNGEE_FEE_BPS` (Bungee/Socket), and `SWAP_JUPITER_FEE_ACCOUNT` + `SWAP_JUPITER_FEE_BPS` (Jupiter). OKX DEX partner fees are configured with `SWAP_OKX_FEE_PERCENT` + `SWAP_OKX_REFERRER_ADDRESS` (+ optional `SWAP_OKX_FEE_SIDE=from|to`), and ParaSwap partner fees with `SWAP_PARASWAP_PARTNER_FEE_BPS` + `SWAP_PARASWAP_PARTNER_ADDRESS`; when unset, those provider quotes are passed through without a SwapMesh fee. Client-supplied `integrator_fee` values on `/v1/quotes` and `/v1/swap/build` are ignored by default; set `SWAP_ALLOW_INTEGRATOR_FEE_OVERRIDE=1` only for trusted/internal clients. Ignored overrides are cleared before provider calls, return a warning, and `GET /v1/config` publishes `integrator_fee_override_allowed`. No private keys, signatures or wallet secrets are handled by the backend. Before mainnet launch, review `SECURITY.md` reporting contacts, add external security audit coverage for the Go API and frontend dependencies, and configure TLS/rate limiting at the edge.

## Web Frontend (Next.js)

The Web UI lives in `frontend/` (Next.js 16 App Router, TypeScript, Tailwind CSS v4). It is bilingual: English stays at the default paths under the `app/(en)` root-layout route group, and Simplified Chinese is served from `/zh` under `app/(zh)` with `<html lang="zh-Hans">`, reciprocal `hreflang` alternates on `/` and `/zh`, a header language switcher that maps to the same page when a translation exists, and its own sitemap entries with `hreflang` alternates. Covered so far: the home page (`/zh`), the direct transfer swap page (`/zh/direct`) the swap route pages (`/zh/swap`, `/zh/swap/[pair]`) the bridge route pages (`/zh/bridge`, `/zh/bridge/[pair]`) the coin hub (`/zh/coins`, `/zh/coins/[coin]` — Chinese long-form copy lives in `lib/coinsZh.ts`) the wallet benchmark (`/zh/benchmark`, including the comparator, sample board and provider spread panels) and the provider directory (`/zh/providers`, `/zh/providers/[provider]` — Chinese profile copy lives in `lib/providersZh.ts`) the recorded rates page (`/zh/rates`, including the rates board and trend charts) the comparison board (`/zh/compare`) and the direct order tracker (`/zh/direct/order/[id]`); the advanced swap tools (price alerts, split route planner, multi-hop planner) and the WalletConnect modal are localized too — the Chinese pages compose network notes and FAQ from per-chain copy in `lib/zhChainNotes.ts` via `lib/swapPairContent.ts` and `lib/bridgeRouteContent.ts` plus the full swap/compare/execute/direct widget experience: `lib/i18n.ts` holds the typed `en`/`zh` dictionaries (`t(locale, key, vars)`), `components/LocaleProvider.tsx` exposes `useLocale()`/`useT()` to client components, and `localizedHref(locale, path)` prefixes only paths that exist in Chinese so links from `/zh` never 404 while translations roll out (currently `/`, `/benchmark`, `/rates`, `/compare` and the `/direct`, `/swap`, `/bridge`, `/coins` and `/providers` sections; only `/developers` and `/admin` fall back to the English pages). The home page positions SwapMesh as **The search engine for crypto swaps** (`Compare. Route. Swap.`) and includes a `Why open SwapMesh instead of your wallet?` comparison table linking to `/benchmark`, `/compare` and `/providers`. Swap pair pages surface recorded provider evidence from quote history and prefill the wallet quote comparator for covered routes. The app provides public SEO swap routes at `/swap` and `/swap/[pair]` — 37 curated pairs covering BTC/USDT/ETH/SOL/USDC/LTC/TON conversions in both directions (for example `/swap/btc-to-usdt`, `/swap/eth-to-sol`, `/swap/usdt-to-ton`, `/swap/sol-to-btc`, `/swap/usdc-to-sol`, `/swap/ltc-to-usdt`) plus same-chain DEX pairs (`/swap/bnb-to-usdt`, `/swap/eth-to-dai`, `/swap/dai-to-usdt`), coin hub pages at `/coins` and `/coins/[coin]` (`btc`, `eth`, `usdt`, `usdc`, `sol`, `ton`, `ltc`, `dai`, `bnb` — chains the asset runs on, the swap and bridge routes that involve it, checklist and FAQ JSON-LD), chain bridge pages at `/bridge` and `/bridge/[pair]` — 30 chain routes including EVM sidechain and rollup pairs (for example `/bridge/ethereum-to-solana`, `/bridge/tron-to-ethereum`, `/bridge/tron-to-ton`, `/bridge/ethereum-to-bsc`, `/bridge/ethereum-to-polygon`, `/bridge/ethereum-to-optimism`, `/bridge/ethereum-to-avalanche`, `/bridge/arbitrum-to-solana`), a direct transfer swap page at `/direct` (no wallet connection, deposit-address orders), a provider directory at `/providers` with individual provider profile pages at `/providers/[provider]` (ratings, live API reliability with availability/latency and P50/P95, disclosures, historical quote stats and related routes), recorded rate analytics and quote trend charts at `/rates`, a live recorded route comparison board at `/compare`, and a developer API/SDK page at `/developers` — all with preset widgets, network/risk notes, FAQ JSON-LD and sitemap entries — plus a dark swap card, chain/token selectors, debounced quote fetching, a multi-provider route comparison panel (Best/Fastest/Fewest-steps badges, shortfall vs highest output and minimum received per route), quote expiry countdowns that block execution until quotes are refreshed, injected EVM wallet connection (EIP-1193) and injected Solana wallet connection (Phantom/`window.solana`), optional WalletConnect v2 / mobile wallet connection for EVM and Solana, non-custodial transaction execution for cross-chain quotes (LI.FI, Rango, Bungee and Relay, including Solana-source LI.FI/Bungee routes), LI.FI, OKX DEX and ParaSwap same-chain EVM quotes and Jupiter Solana same-chain swaps (indicative-only routes show a reference badge and are never selectable), inline wallet rejection and transaction failure feedback, build risk warnings, and a Recent swaps history panel with live status polling, explorer links and failure/recovery details. EVM destinations default to the connected EVM wallet; Solana destinations default to the connected Solana wallet, and same-chain Jupiter swaps require the recipient to match that wallet.

An admin console is available at `/admin` for deployments with `SWAP_ADMIN_TOKEN` configured: enter the token (kept only in the tab's memory) to list environment and managed API keys, create keys with one-time plaintext reveal, revoke managed keys, inspect all-time or `YYYY-MM` usage counters, and review configured provider health with observed quote/build/status request, error and latency summaries from `GET /v1/providers/health`.

WalletConnect is disabled unless `NEXT_PUBLIC_WALLETCONNECT_PROJECT_ID` is set at build time (create a Reown/WalletConnect Cloud project and add the site origin). Both EVM and Solana WalletConnect sessions use `@walletconnect/universal-provider` with a shared in-app QR/copy-URI modal. EVM requests are adapted to EIP-1193 (including chain switching, approvals and transaction submission); Solana supports both `solana_signAndSendTransaction` and a `solana_signTransaction` + RPC broadcast fallback. Sessions are restored from WalletConnect storage on reload and can be disconnected from the header menu; injected wallet flows remain the default when available.

### White-label embed

The `/embed` route renders a compact, chrome-free swap widget without the site header or footer for iframe embedding on partner sites:

```html
<iframe
  id="swap-widget"
  src="https://swap.example.com/embed?from_chain=ethereum&to_chain=solana&from_token=ETH&to_token=USDC&amount=1&title=Partner%20Swap&parent_origin=https%3A%2F%2Fpartner.example"
  width="100%"
  height="760"
  style="border: 0"
></iframe>
<script>
  window.addEventListener("message", (event) => {
    if (event.origin !== "https://swap.example.com") return;
    const message = event.data;
    if (message?.type === "swap:resize") {
      document.getElementById("swap-widget").style.height = `${message.height}px`;
    }
  });
</script>
```

Supported query parameters (all optional):

- `from_chain`, `to_chain` — chain ID, short name, EVM chain ID or chain name, matched case-insensitively (for example `eip155:1`, `ethereum`, `1`).
- `from_token`, `to_token` — token symbol or address, matched case-insensitively against the selected chain.
- `amount`, `recipient` — initial send amount and destination address.
- `title` — widget heading; omit for the configured brand name (default `Swap`), pass an empty `title=` to hide the heading unless a brand mark is provided.
- `brand_name` — optional partner brand label shown with a logo/monogram and as the header subtitle (or heading when `title=` is hidden).
- `brand_logo` — optional logo URL; only `https://` URLs or same-origin `/path` values are accepted, invalid values fall back to a letter monogram.
- `accent` — optional accent color (`#rgb` or `#rrggbb`); drives buttons, selected routes, focus rings, links and background glows. Invalid values are ignored.
- `accent2` — optional secondary gradient color (`#rgb` or `#rrggbb`); derived from `accent` when omitted.
- `history=1` — show the Recent swaps panel (hidden by default in embeds).
- `transparent=1` — make the page background transparent so the partner page shows through.
- `disclaimer=0` — hide the non-custodial disclaimer under the swap form.
- `parent_origin` — optional allowed parent origin for `postMessage`; messages target that origin, otherwise `*`. Always validate `event.origin` in the parent.

Build-time branding for the main site and default embed theme uses `NEXT_PUBLIC_BRAND_NAME`, `NEXT_PUBLIC_BRAND_LOGO`, `NEXT_PUBLIC_BRAND_ACCENT` and `NEXT_PUBLIC_BRAND_ACCENT_2`. Main site pages and `/embed` share the same CSS theme variables (`--brand-accent`, `--brand-accent-2`, accent soft/border/glow variants), so a single brand palette applies consistently.

#### Embed SDK (`embed.js`)

The frontend serves a small zero-dependency script at `/embed.js` that creates the iframe, applies automatic height resizing and forwards widget events:

```html
<div id="swap-widget"></div>
<script src="https://swap.example.com/embed.js"></script>
<script>
  const swap = SwapEmbed.mount("#swap-widget", {
    fromChain: "ethereum",
    toChain: "solana",
    fromToken: "ETH",
    toToken: "USDC",
    amount: "1",
    title: "Partner Swap",
    brandName: "Partner",
    brandLogo: "https://cdn.partner.example/logo.svg",
    accent: "#f97316",
    history: false,
    disclaimer: false,
    height: 640,
    onReady: () => console.log("swap widget ready"),
    onResize: (height) => console.log("widget height", height),
    onQuote: (quote) => console.log("selected quote", quote),
    onTracked: (record) => console.log("submitted swap", record),
  });
  // swap.destroy() removes the iframe and listeners.
</script>
```

The default origin is taken from the `embed.js` script URL (`baseUrl` can override it for CDN/proxy setups). `parentOrigin` defaults to the host page's origin so widget messages are targeted back to the embedding site; the SDK additionally checks both `event.origin` and `event.source` before acting on messages.

For declarative auto-mounting, add `data-swap-embed` and option attributes to a container; the script scans for containers on load and resizes them automatically:

```html
<div
  data-swap-embed
  data-from-chain="ethereum"
  data-to-chain="solana"
  data-from-token="ETH"
  data-to-token="USDC"
  data-amount="1"
  data-brand-name="Partner"
  data-accent="#f97316"
  data-disclaimer="0"
  data-height="640"
></div>
<script src="https://swap.example.com/embed.js" async></script>
```

Option names map to the query parameters in camelCase (`fromChain` → `from_chain`, `brandLogo` → `brand_logo`, `brandName` → `brand_name`, `accent2` → `accent2`, `disclaimer` → `disclaimer`, etc.). `SwapEmbed.autoMount(root?)` can be called manually for dynamically inserted containers. The controller returned by `mount` exposes `{ iframe, element, destroy() }`.

The embed posts JSON messages to `window.parent`: `swap:ready` once mounted, `swap:quote` when the selected route changes (the quote summary or `null`), `swap:tracked` after a swap is submitted to tracking, and `swap:resize` with the content height in pixels. The route sends `robots noindex, nofollow` and `robots.txt` disallows `/embed`. Main pages keep `X-Frame-Options: DENY`; `/embed` sets `Content-Security-Policy: frame-ancestors` from the build-time `EMBED_FRAME_ANCESTORS` variable (space-separated origins or `*`; restrict it to trusted partner domains in production).

Local run:

```bash
# terminal 1 (repo root): start backend on :8081
SWAP_QUOTE_PROVIDER=mock SWAP_SELF_CHECK=0 SWAP_COINS_SOURCE=static go run ./cmd/httpapi

# terminal 2
cd frontend
npm install
npm run dev
```

Open <http://localhost:3000>. The frontend calls `/api/*`, which is rewritten to `API_PROXY_TARGET` (default `http://127.0.0.1:8081`) by `frontend/next.config.ts`. Because Next.js rewrites are evaluated at build time, set `API_PROXY_TARGET` before `npm run build` when targeting a non-default backend. `NEXT_PUBLIC_API_BASE_URL` can be used to call the Go API directly (with `SWAP_CORS_ORIGINS` configured).

Frontend checks:

```bash
cd frontend
npm run typecheck
npm run lint
npm run build
```

## Docker Compose (API + Web)

Run the Go API and the Next.js frontend together:

```bash
cp .env.example .env   # optional: edit provider keys and settings
docker compose up --build
```

- Web UI: <http://localhost:3000>
- Go API: <http://localhost:8081> (health: `/healthz`)
- The frontend proxies `/api/*` to the `api` service (`http://api:8081`) through the Next.js rewrite baked at image build time.
- Defaults in Compose use `SWAP_QUOTE_PROVIDER=mock` and `SWAP_COINS_SOURCE=static` for an offline-friendly demo with live LI.FI cross-chain quotes. Configure real DEX keys (`SWAP_0X_API_KEY`, `SWAP_1INCH_API_KEY`, ...) and `SWAP_QUOTE_PROVIDER` for real same-chain quotes. Set `SWAP_RANGO_API_KEY` to add Rango.
- Swap history is persisted in the `swap-tracking` named volume at `/var/lib/swap/tracking.json` (`SWAP_TRACKING_FILE` can override it).
- Compose defaults to `SWAP_RATE_LIMIT_RPM=120`, `SWAP_TRUST_PROXY=0` and `SWAP_METRICS_ENABLED=1`; override them in `.env` as needed.
- Override ports with `API_PORT` and `FRONTEND_PORT`. Both services have healthchecks and `restart: unless-stopped`.

## Production deployment

Production uses Caddy for automatic TLS and edge routing (`/api/*` goes directly to the Go API, everything else to Next.js), keeps the API/frontend off the public network, blocks external `/metrics`, and persists swap history in a named volume. Copy `.env.production.example` to `.env.production`, set provider keys/fees and `SWAP_DOMAIN`, then run:

```bash
docker compose --env-file .env.production -f docker-compose.prod.yml up -d --build
```

See [`docs/DEPLOYMENT.md`](docs/DEPLOYMENT.md) for DNS/TLS setup, mainnet small-amount acceptance, backups, monitoring, upgrades, rollback and security checklist. After deployment, run `BASE_URL=https://$SWAP_DOMAIN ADMIN_TOKEN=$SWAP_ADMIN_TOKEN ./scripts/preflight.sh` to verify API health/config/providers, security headers, embed/OpenAPI/SEO endpoints, external `/metrics` blocking and admin endpoints in one pass.

## Continuous Integration

`.github/workflows/ci.yml` runs on pushes to `main` and pull requests:

- Go: `gofmt` check for `cmd/httpapi` and `internal`, `go vet ./...`, `go test ./... -count=1`, `go build ./...`
- Frontend: `npm ci`, `npm run typecheck`, `npm run lint`, `npm run build`
- E2E: Playwright tests against deterministic quote/LI.FI/Rango/Relay/Bungee/Jupiter/RPC stubs, mock API/admin token, injected EVM/Phantom wallets and built Next.js app (home quote comparison, `/embed` presets/branding, cross-origin `embed.js` SDK, `/admin` key lifecycle/usage/provider health, EVM approval + network switch + swap submission, expired-quote blocking and refresh, idempotent tracking retry, EVM/Solana rejection and reverted-transaction handling, failed cross-chain status polling, Rango and Relay cross-chain quote/build/sign/track flows, and Solana Jupiter same-chain, LI.FI cross-chain and Bungee `svm_instructions` compilation/signing/confirmation/tracking)
- Docker: `docker compose config -q` and `bash -n scripts/preflight.sh`

## Storage

- GNU/Linux / MacOS `$HOME/.config/swap/config`
- Windows `%AppData%/swap/config`

## Remote Access

```bash
ssh swap@ssh.swapcli.com #(WIP: coming soon)
```

## Contributing

I love pull requests, don't hesitate.

## Exchanges

You want your exchange on Swapcli?
Send me an [email](exch@swapcli.com) with your API docs.

You want your exchange colorized in the list \
Submit a PR or donate and I will do it for you.

## Support

- [Telegram chat](https://t.me/swapcli)
- [GitHub issues](https://github.com/lfaoro/swap/issues)

## Show support

> If `swap` is useful to you, please consider giving it a ⭐.

- **star the repo**
- **tell your friends**

- [GitHub sponsor](https://github.com/sponsors/lfaoro)
- [BTC sponsor](https://mempool.space/address/bc1qzaqeqwklaq86uz8h2lww87qwfpnyh9fveyh3hs)
- [XMR sponsor](https://xmrchain.net/search?value=89XCyahmZiQgcVwjrSZTcJepPqCxZgMqwbABvzPKVpzC7gi8URDme8H6UThpCqX69y5i1aA81AKq57Wynjovy7g4K9MeY5c)
- [FIAT sponsor](https://checkout.revolut.com/pay/1122870b-1836-42e7-942b-90a99ef5e457)

## Roadmap

- [ ] implement auto clipboard
- [ ] implement birdpay feature
- [ ] create stylish themes
- [ ] add more exchanges

## How Swap works

- two coins and an amount has to be provided, then `swap` sends a request to all exchanges we have integrated and asks for an offer
- the ones that reply with an offer will be shown in the table sorted by `best offer`, their reputation rating (from A to E) and estimated time for completing the transaction
- select the best exchange by your criteria, input a receiving address and `swap` will create a transaction
- send the amount requested by the exchange and the converted amount is sent to your wallet

## Disclaimer

Swapcli.com provides a service (hereinafter referred to as "the Platform") that facilitates the swapping of crypto tokens by integrating third-party services. Please be aware of the following:

- **No Ownership or Custody**: I do not own, hold in custody, or control any of the crypto tokens that are exchanged. All transactions occur directly between users through external services.

- **Third-Party Services**: The Platform merely serves as an interface to external services for token transfers. I am not responsible for the execution, security, or performance of these third-party services.

- **Compliance**: While I strive to maintain compliance with EU regulations, users are personally responsible for adhering to local laws, including tax obligations, anti-money laundering (AML) regulations, and know your customer (KYC) requirements where applicable.

- **Risks Inherent in Crypto Transactions**: Cryptocurrency investments and transactions involve significant risks, such as price volatility, security breaches, and regulatory changes. Users should conduct thorough research and understand these risks before engaging with the Platform.

- **No Financial Advice**: The Platform does not provide financial, legal, or tax advice. Users should consult with professionals for such guidance.

- **Liability Limitation**: I disclaim any liability for any losses, damages, or costs arising from the use or inability to use the Platform, including but not limited to loss of profits, goodwill, or any other intangible losses, to the maximum extent permitted by law.

- **Commission**: A commission is charged on each transaction facilitated through the Platform, solely for the use of the interface. This does not imply involvement in the actual transfer of tokens.

- **Regulatory Changes**: The regulatory environment for cryptocurrencies is rapidly evolving, particularly with the implementation of the EU MiCA regulation. I will attempt to adapt to these changes, but cannot guarantee uninterrupted service or that all aspects of the service will remain compliant under new regulations.

- **Indemnification**: By using this Platform, you agree to indemnify, defend, and hold harmless all developers of this project from and against any claims, liabilities, damages, losses, and expenses, including legal fees, arising from your use of the services or your violation of this disclaimer.

- **Use at Your Own Risk**: All users engage with the Platform at their own risk.

**By using this service, you acknowledge that you have read, understood, and agreed to this disclaimer and the associated risks.**
