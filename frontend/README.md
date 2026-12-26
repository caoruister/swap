# Swap Web Frontend

Next.js 16 (App Router) + TypeScript + Tailwind CSS v4 UI for the cross-chain
swap aggregator.

## Local development

1. Start the Go HTTP API from the repository root on port `8081` (see the root
   `README.md`). For a quick local backend with mock DEX quotes and live LI.FI
   cross-chain quotes:

   ```bash
   SWAP_QUOTE_PROVIDER=mock SWAP_SELF_CHECK=0 SWAP_COINS_SOURCE=static \
     go run ./cmd/httpapi
   ```

2. Install and start the frontend:

   ```bash
   cd frontend
   npm install
   npm run dev
   ```

3. Open <http://localhost:3000>.

Client requests go to `/api/*` and are proxied by `next.config.ts` to
`API_PROXY_TARGET` (default `http://127.0.0.1:8081`). Next.js rewrites are
evaluated during `next build`, so set `API_PROXY_TARGET` before building for a
non-default backend target:

```bash
API_PROXY_TARGET=http://api:8081 npm run build
npm run start
```

Alternatively set `NEXT_PUBLIC_API_BASE_URL` to call the Go API directly (add
the frontend origin to `SWAP_CORS_ORIGINS`).

To enable WalletConnect v2 for mobile wallets, set a Reown/WalletConnect Cloud
project ID before starting or building:

```bash
NEXT_PUBLIC_WALLETCONNECT_PROJECT_ID=your_project_id npm run dev
```

Without it, only injected browser wallets (MetaMask, Phantom, etc.) are offered.

### Home page positioning

The home page presents SwapMesh as **The search engine for crypto swaps** with
the `Compare. Route. Swap.` hero and a `Why open SwapMesh instead of your
wallet?` comparison table covering wallet-free quoting, cross-chain aggregator
comparison, direct transfer, cost transparency, historical evidence and routing
strategies. It links to `/benchmark`, `/compare` and `/providers` as proof
points. The table describes SwapMesh's target workflow and explicitly notes
that wallet capabilities vary by app, version, region and account tier.

### Split route planner

The main widget includes a **Split route planner** panel backed by
`POST /v1/quotes/split`. It plans 2–4 legs for the current route, shows each
leg's provider/amount/ETA, the best direct quote, the combined split total,
any improvement over direct, and explains that split legs are separate
transactions (not atomic). The embed widget hides this panel.

### Multi-hop route planner

The main widget includes a **Multi-hop route planner** panel backed by
`POST /v1/quotes/multihop`. It compares the best direct quote with routes that
hop through intermediate hub assets (one intermediate in automatic mode, or an
explicit `via` list with up to two intermediates), showing the recommendation
and reason, best direct vs best multi-hop output, improvement over direct, and
every candidate path's hop-by-hop providers, amounts, ETAs and errors. The
panel states that multi-hop routes are non-atomic — each hop is a separate swap
and intermediate assets sit in the user's wallet between hops. The embed widget
hides this panel.

### Direct swap page

`/direct` renders `DirectSwapWidget`, a no-wallet-connection flow backed by
`/v1/direct/*`. Users enter an amount, recipient address and optional refund
address, compare direct transfer providers (output, limits, ETA, KYC, refund
policy, third-party custody), create a deposit order, copy the deposit address
and memo/tag, expand a QR code for the deposit address (`DepositAddressQr`), see
the expiry and disclosures, refresh order status and resume the last order
stored in browser `localStorage` (`swap:direct:order:v1`). The right column also
keeps a browser-local list of the five most recent direct orders
(`swap:direct:orders:v1`) with status badges, tracker links and a Clear action.
Direct transfer orders are custodial while in progress and non-atomic. The page
is linked from the header, home page, footer, `/swap/[pair]` and `/rates` entry
links, included in the sitemap and exposes FAQ JSON-LD. `/direct` accepts query
presets (`from_chain`, `to_chain`, `from_token`, `to_token`, `amount`, optional
`recipient`/`refund_to`) so pair pages can open a prefilled direct-transfer flow,
and `?order=dso-...` restores an existing order. The order card can copy or open
a shareable noindex tracking page at `/direct/order/{id}` which loads the order
on another device, refreshes provider status and polls non-terminal orders.
The main `SwapWidget` also calls `useDirectQuotes` alongside `useQuotes` and
renders `DirectSwapPanel` below `QuotePanel` (not in compact embed mode), so
users compare wallet routes and direct transfer providers on one screen before
opening the prefilled `/direct` flow. If wallet routes fail or return no routes
(an empty `quotes` list) while direct quotes are available, the wallet result is
downgraded to a wallet-unavailable notice and `DirectSwapPanel` is promoted
above `QuotePanel` as **Recommended for this pair**. Plain-text gateway error
pages (for example Cloudflare's `error code: 502`) are mapped to a friendly
temporary-outage message in the API client instead of showing the raw gateway
text. Providers that return quote-only estimates
(for example ChangeNOW without an API key) are labelled `Quote only`; `/direct`
keeps the order button disabled and explains that an executable provider should
be selected.

### Compare board

`/compare` renders `CompareBoard` from `GET /v1/quotes/compare`, with a
**Route source** filter for All routes / Wallet routes / Direct transfers and a
24h/7d/All time range. Direct transfer quote snapshots are recorded from
`/v1/direct/quotes` and shown with the same summary cards and provider tables.

### Rates trend charts

`/rates` renders a per-pair SVG trend chart (`RateTrendChart`) from
`GET /v1/quotes/trend`: highest, average and lowest executable output across
providers, spread percent and the most frequent best provider per time bucket.
All tracked swap pairs are listed (featured pairs first) with a 1h/24h/7d/All
time range selector that passes `since` to both `/v1/quotes/stats` and
`/v1/quotes/trend`. Pairs with fewer than two recorded buckets show a
collecting-history message.
History is populated by live quotes and by the server's
`swapmesh-benchmark` systemd timer, which benchmarks the featured pairs every
30 minutes with `scripts/quote-benchmark.sh`.

### Live route comparison

`/compare` renders `CompareBoard`, which calls `GET /v1/quotes/compare` and
groups recorded snapshots by route. It shows summary cards (recorded routes,
snapshots, average spread, top provider), per-route best provider/output metrics
and provider tables with wins, win rate, average output, executable rate and
average ETA. A 24h/7d/All time range selector passes `since` to the API; routes
matching a curated swap pair link to `/swap/[pair]`.

### Price alerts

The main widget includes a **Price alerts** panel backed by `/v1/alerts`. Alert ids are stored in browser `localStorage` (`swap:alerts:v1`); no account, email or wallet identity is sent. Users can save target amount out, minimum rate, maximum fee USD and/or maximum ETA conditions for the current pair/amount, run a manual check, re-arm triggered alerts and remove them. When wallet routes are unavailable and executable direct-transfer quotes exist (for example TON/LTC pages), the panel switches automatically to `source: "direct"` alerts, showing direct transfer quotes with fixed/variable rate, KYC rating and risk context; direct alerts omit the fee threshold because providers do not expose fee data. Statuses are refreshed every 30 seconds; background server checks are controlled by `SWAP_ALERT_CHECK_INTERVAL_SECONDS`. The embed widget hides the alerts panel.

### SEO swap routes

TON and Litecoin coverage includes swap routes such as `btc-to-ton`,
`usdt-to-ton`, `ton-to-usdt`, `eth-to-ton`, plus bridge routes such as
`tron-to-ton`, `ethereum-to-ton`, `bitcoin-to-ton` and
`bitcoin-to-litecoin`; each page renders the preset swap widget and direct
transfer CTA.

`/swap` lists curated swap pairs and `/swap/[pair]` renders a pair page with
preset `SwapWidget` inputs (for example `/swap/btc-to-usdt`, `/swap/eth-to-sol`,
`/swap/usdt-to-usdc`), live provider comparison, recorded provider evidence from
`/v1/quotes/compare` (`PairRouteEvidence`), a prefilled `Compare your wallet
quote` benchmark link for covered routes, network notes, FAQ content and
schema.org `FAQPage`/`BreadcrumbList` JSON-LD. Pair definitions live in
`lib/swapPairs.ts`; adding an entry there also adds the page to
`/sitemap.xml`. Unknown pair slugs return a 404.

`/bridge` and `/bridge/[pair]` provide chain-level bridge landing pages
(`/bridge/ethereum-to-solana`, `/bridge/tron-to-ethereum`, and more) from
`lib/bridgeRoutes.ts`, reusing the same widget, FAQ JSON-LD and sitemap flow.
`/providers` renders evidence-based provider ratings from
`GET /v1/providers/score`, including direct order outcomes (pending/expired/refunded), average quote drift and arrival time,
and shows a live API reliability badge per provider from `GET /v1/providers/health`
(availability, average latency, or `No live samples`). Each configured provider also has a profile page at `/providers/[provider]` from `lib/providers.ts` (for example `/providers/lifi`, `/providers/changenow`, `/providers/thorchain` with quote-only THORChain status) with live score details, a **Live API reliability** section (observed calls, availability, errors, average latency and P50/P95 per operation from `GET /v1/providers/health`, with `observed_since` and explicit insufficient-data states), direct custody/KYC disclosures, per-route historical quote performance from `GET /v1/quotes/compare?provider=...`, related swap/bridge routes and `FAQPage`/`BreadcrumbList` JSON-LD; unknown provider slugs return 404. `/rates` shows recorded quote-history statistics from
`GET /v1/quotes/stats` and highest/average/lowest trend charts from
`GET /v1/quotes/trend` for every tracked swap pair, with a 1h/24h/7d/All time
range selector, without live provider calls; `/compare` renders a live
recorded route comparison from `GET /v1/quotes/compare` with 24h/7d/All filters
and provider tables;
`/benchmark` renders a `Compare your wallet quote` tool (live comparison via
`POST /v1/benchmark/compare`, shareable comparison links, optional anonymous
sample contribution via `POST /v1/benchmark/samples`) plus anonymized
wallet-vs-SwapMesh benchmark samples from `GET /v1/benchmark/summary` with
methodology, P0 route matrix, sample counts and wallet/route tables, plus a
provider-spread evidence panel from recorded quote history (`GET /v1/quotes/compare`);
`/developers` documents the open API endpoints, quickstart
examples and the `/embed.js` widget SDK options, linking to `/openapi.yaml`,
`/embed` and `/admin`.

### White-label embed

`/embed` renders a compact swap widget without site chrome for partner iframes.
Configure it with query parameters:

- `from_chain`, `to_chain` (`eip155:1`, `ethereum`, `1`, `solana`, name, ...)
- `from_token`, `to_token` (symbol or address)
- `amount`, `recipient`
- `strategy` (`best_output`, `fastest`, `lowest_risk`, `fewest_steps`, `fixed_rate`)
- `title` (omit for the configured brand name; use `title=` to hide)
- `brand_name`, `brand_logo` (optional mark/label; logo accepts `https://` or same-origin `/...` paths)
- `accent`, `accent2` (optional hex colors; `accent2` is derived from `accent` when omitted)
- `history=1` (show Recent swaps, hidden by default)
- `transparent=1` (transparent page background)
- `disclaimer=0` (hide the non-custodial disclaimer)
- `parent_origin` (optional postMessage target origin; otherwise `*`)

Example:

```html
<iframe
  id="swap-widget"
  src="http://localhost:3000/embed?from_chain=ethereum&to_chain=solana&from_token=ETH&to_token=USDC&amount=1&parent_origin=https%3A%2F%2Fpartner.example"
  width="100%"
  height="760"
  style="border: 0"
></iframe>
<script>
  window.addEventListener("message", (event) => {
    if (event.origin !== "http://localhost:3000") return;
    if (event.data?.type === "swap:resize") {
      document.getElementById("swap-widget").style.height = `${event.data.height}px`;
    }
  });
</script>
```

Events sent to the parent: `swap:ready`, `swap:quote` (selected quote summary or
`null`), `swap:tracked` (submitted tracking record summary) and `swap:resize`
(`height` in pixels). `/embed` sends `noindex, nofollow`, is disallowed in
`robots.txt`, and uses `Content-Security-Policy: frame-ancestors` from the
build-time `EMBED_FRAME_ANCESTORS` value (default `*`; set space-separated
origins to restrict partners). The main site keeps `X-Frame-Options: DENY`.

Build-time branding for the main site and default embed theme is configured with
`NEXT_PUBLIC_BRAND_NAME`, `NEXT_PUBLIC_BRAND_LOGO`, `NEXT_PUBLIC_BRAND_ACCENT` and
`NEXT_PUBLIC_BRAND_ACCENT_2`. The theme variables and validation live in
`lib/brand.ts`; `accent` is constrained to hex colors and logos to `https://` or
same-origin paths so partner parameters cannot inject markup or scripts.

### Embed SDK

`public/embed.js` (served at `/embed.js`) mounts the widget in an iframe, applies
`swap:resize` heights and forwards callbacks:

```html
<div id="swap-widget"></div>
<script src="/embed.js"></script>
<script>
  const swap = SwapEmbed.mount("#swap-widget", {
    fromChain: "ethereum",
    toChain: "solana",
    fromToken: "ETH",
    toToken: "USDC",
    amount: "1",
    brandName: "Partner",
    accent: "#f97316",
    onReady: () => {},
    onResize: (height) => {},
    onQuote: (quote) => {},
    onTracked: (record) => {},
  });
</script>
```

`baseUrl` defaults to the directory of the loaded `embed.js`, and `parentOrigin`
defaults to `window.location.origin`. Declarative containers marked with
`data-swap-embed` plus option attributes (`data-from-chain`,
`data-brand-name`, `data-accent`, `data-disclaimer="0"`, `data-height`, ...)
auto-mount on script load; call `SwapEmbed.autoMount(root?)` for dynamic markup.
The SDK validates `event.origin` and `event.source`, and `mount()` returns
`{ iframe, element, destroy() }`. `Dockerfile` copies `public/` into the
standalone runtime so `/embed.js` is available in production.

## Scripts

- `npm run dev` — development server
- `npm run build` — production build
- `npm run start` — production server
- `npm run lint` — ESLint
- `npm run typecheck` — TypeScript check
- `npm run test:e2e` — Playwright E2E tests (requires `npm run build` and Chromium)

## Dependency overrides

`package.json` overrides `es-toolkit` to `1.54.0` and `jayson` to `5.1.0` to
clear transitive advisories in WalletConnect and `@solana/web3.js`. After
upgrading those packages, re-check the overrides and run:

```bash
npm ci
npm audit --audit-level=moderate
npm run build
npm run test:e2e
```

## Structure

```
app/             App Router page, /swap and /swap/[pair] SEO routes, /direct, /direct/order/[id], /embed, /admin, layout, robots, sitemap and global styles
components/      SwapWidget, DirectSwapWidget, DirectOrderTracker, DepositAddressQr, PairRouteEvidence, EmbedWidget, BrandMark, AdminConsole, SwapPanel, QuotePanel, ExecuteSwap, TransactionHistory, PriceAlerts, SplitRoutePlanner, MultiHopPlanner, ProviderDirectory, ProviderProfile, BenchmarkWorkspace, WalletQuoteComparator, BenchmarkEvidence, BenchmarkBoard, CompareBoard, RatesBoard, RateTrendChart, WalletProvider, WalletConnectModal, selectors, icons
hooks/           useChains, useTokens, useQuotes (debounced + abortable), useSwapHistory (polling)
lib/             typed API client, swap/bridge pair and routing strategy definitions, brand/theme helpers, EIP-1193/Solana/WalletConnect wallet helpers and formatting helpers
public/          embed.js partner SDK served at /embed.js; openapi.yaml served at /openapi.yaml
types/           backend API models
```

## Admin console

`/admin` (noindex, disallowed in `robots.txt`) provides a token-gated UI for the
Go API's admin endpoints. Enter `SWAP_ADMIN_TOKEN` to load `GET /v1/admin/api-keys`
and `GET /v1/usage`; the token is held only in component state and sent as
`X-Admin-Token`.

The console also renders provider health (`GET /v1/providers/health`),
evidence-based provider credit ratings (`GET /v1/providers/score`), and a
wallet benchmark capture form (`POST /v1/admin/benchmark/samples`), including
rating badges, coverage, sample counts and per-dimension scores. Providers
without enough real observations display as `Unrated`; blocklisted providers
display as `Disabled`. The page supports creating managed keys (plaintext shown once
with copy/dismiss), revoking managed keys with inline confirmation, and
switching usage between all-time and a `YYYY-MM` month. Environment keys are
read-only. A Provider health panel also loads `GET /v1/providers/health`
(with a manual refresh) to show configured cross-chain/same-chain providers,
observed quote/build/status request counts, errors and average latency.

## E2E tests

`e2e/` contains Playwright tests for the home quote comparison, `/embed`
presets/branding, cross-origin `embed.js` SDK mounting/callbacks, `/admin` API
key management, provider health, EVM wallet execution (ERC20 approval, chain switch, transaction
submission, history tracking, expired-quote blocking and refresh, idempotent
tracking retry after a transient error, wallet rejection, reverted transactions,
failed cross-chain status, and Rango/Relay cross-chain quote/build/sign/track
flows) and Solana wallet execution (Jupiter same-chain,
LI.FI cross-chain and Bungee `svm_instructions` compilation/signing, RPC
confirmation, rejection and confirmation failure) using injected mock wallets plus deterministic
quote/LI.FI/Rango/Relay/Bungee/Jupiter/RPC stubs. Tests use a local stub
(`e2e/support/quote-stub.mjs`), start the Go API with test keys/admin token and
serve the built Next.js app on port `3100` (Playwright reuses existing servers
outside CI).

```bash
NEXT_PUBLIC_SOLANA_RPC_URL=http://127.0.0.1:18080/rpc npm run build
npx playwright install chromium
npm run test:e2e
```

The Go API must be available on `127.0.0.1:8081` (Playwright starts it with
`go run ./cmd/httpapi` when not already running) and the stub uses port `18080`.
The Playwright config resets the temporary API key/usage/tracking JSON files
under the OS temp directory before starting the Go API in CI.

## API documentation

The canonical OpenAPI 3.1 contract lives at `public/openapi.yaml` and is served
at `/openapi.yaml`; the human-readable integration guide is
[`../docs/API.md`](../docs/API.md). It covers chains/tokens, quotes, swap
building, tracking/history, usage and admin API key endpoints, including
authentication and error models.

## Scope

The UI shows live quotes and route comparison, connects injected EIP-1193 EVM /
Phantom Solana wallets or optional WalletConnect v2 wallets for EVM and Solana,
switches to the source network, sends an approval transaction when required,
sends the swap transaction for executable cross-chain quotes (LI.FI, Rango,
Bungee, Relay, including Bungee Solana `svm_instructions` compiled into v0
transactions client-side), LI.FI same-chain EVM routes and Jupiter Solana swaps,
surfaces wallet rejections
and reverted transactions inline without creating history records, and tracks delivery status in the
Recent swaps history panel. Active swaps poll `/v1/swap/status` and show
explorer links, failures and recovery guides when available. If tracking
registration fails after a confirmed transaction, the UI offers a Retry
tracking action paired with backend idempotency so retries cannot duplicate
history records. The route comparison panel labels the best executable route (`Best`), the
unique fastest route (`Fastest`) and the unique fewest-steps route when
multiple executable routes are compared, and shows each route's shortfall
against the highest executable output (amount and percent) plus its minimum
received amount when the provider supplies one. Selected quotes show a live
expiry countdown; execution is disabled once a quote expires until
the user refreshes quotes. Quotes with `execution_mode: "indicative"` show an
`Indicative` badge and `Reference only` state instead of an execution button, and
the direct-transfer panel is recommended whenever no wallet-executable route is
available. Build risk flags from the backend are shown before
execution, and Next.js sets security headers
with `X-Powered-By` disabled and a `Content-Security-Policy` (see
`next.config.ts`): `default-src 'self'`, `frame-ancestors 'none'` on main
pages, `frame-src 'none'`, `object-src 'none'`, `base-uri 'self'`,
`form-action 'self'`, `script-src 'self' 'unsafe-inline' https://static.cloudflareinsights.com`,
`style-src 'self' 'unsafe-inline'` and a `connect-src` allowlist covering the
browser wallet RPC endpoints (`lib/wallet.ts`, `NEXT_PUBLIC_SOLANA_RPC_URL`) and
WalletConnect relay/services. `/embed` serves the same policy with
`frame-ancestors` from `EMBED_FRAME_ANCESTORS`. EVM and Solana source signing are supported;
Bitcoin signing is planned for a later milestone. Mock and indicative quotes
are non-executable and never selected as the best route.
