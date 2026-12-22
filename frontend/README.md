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

## Scripts

- `npm run dev` — development server
- `npm run build` — production build
- `npm run start` — production server
- `npm run lint` — ESLint
- `npm run typecheck` — TypeScript check

## Structure

```
app/             App Router page, layout and global styles
components/      SwapWidget, SwapPanel, QuotePanel, ExecuteSwap, TransactionHistory, WalletProvider, selectors, icons
hooks/           useChains, useTokens, useQuotes (debounced + abortable), useSwapHistory (polling)
lib/             typed API client, EIP-1193 wallet helpers and formatting helpers
types/           backend API models
```

## Scope

The UI shows live quotes and route comparison, connects an injected EIP-1193 EVM
wallet, switches to the source network, sends an approval transaction when
required, sends the swap transaction for executable cross-chain quotes (LI.FI and
Rango), and tracks delivery status in the Recent swaps history panel. Active
swaps poll `/v1/swap/status` and show explorer links, failures and recovery
guides when available. Build risk flags from the backend are shown before
execution, and Next.js sets security headers with `X-Powered-By` disabled. EVM
source chains are supported; non-EVM source signing is planned for a later
milestone. Mock quotes are marked non-executable and never selected as the best
route.
