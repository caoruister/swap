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

### White-label embed

`/embed` renders a compact swap widget without site chrome for partner iframes.
Configure it with query parameters:

- `from_chain`, `to_chain` (`eip155:1`, `ethereum`, `1`, `solana`, name, ...)
- `from_token`, `to_token` (symbol or address)
- `amount`, `recipient`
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
app/             App Router page, /embed, /admin, layout, robots and global styles
components/      SwapWidget, EmbedWidget, BrandMark, AdminConsole, SwapPanel, QuotePanel, ExecuteSwap, TransactionHistory, WalletProvider, WalletConnectModal, selectors, icons
hooks/           useChains, useTokens, useQuotes (debounced + abortable), useSwapHistory (polling)
lib/             typed API client, brand/theme helpers, EIP-1193/Solana/WalletConnect wallet helpers and formatting helpers
public/          embed.js partner SDK served at /embed.js; openapi.yaml served at /openapi.yaml
types/           backend API models
```

## Admin console

`/admin` (noindex, disallowed in `robots.txt`) provides a token-gated UI for the
Go API's admin endpoints. Enter `SWAP_ADMIN_TOKEN` to load `GET /v1/admin/api-keys`
and `GET /v1/usage`; the token is held only in component state and sent as
`X-Admin-Token`. The page supports creating managed keys (plaintext shown once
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
transactions client-side) and Jupiter Solana swaps, surfaces wallet rejections
and reverted transactions inline without creating history records, and tracks delivery status in the
Recent swaps history panel. Active swaps poll `/v1/swap/status` and show
explorer links, failures and recovery guides when available. If tracking
registration fails after a confirmed transaction, the UI offers a Retry
tracking action paired with backend idempotency so retries cannot duplicate
history records. Selected quotes
show a live expiry countdown; execution is disabled once a quote expires until
the user refreshes quotes. Build risk flags from the backend are shown before
execution, and Next.js sets security headers
with `X-Powered-By` disabled. EVM and Solana source signing are supported;
Bitcoin signing is planned for a later milestone. Mock quotes are marked
non-executable and never selected as the best route.
