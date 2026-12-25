# Security Policy

## Reporting a Vulnerability

We take the security of our project seriously. If you believe you have found a security vulnerability, please report it to us as described below.

**Please do NOT report security vulnerabilities through public GitHub issues.**

Instead, please report them via email to [hack@swapcli.com]. You should receive a response within 48 hours. If for some reason you do not, please follow up via email to ensure we received your original message.

Please include the following information in your report:

- Type of issue (e.g. buffer overflow, SQL injection, cross-site scripting, etc.)
- Full paths of source file(s) related to the manifestation of the issue
- The location of the affected source code (tag/branch/commit or direct URL)
- Any special configuration required to reproduce the issue
- Step-by-step instructions to reproduce the issue
- Proof-of-concept or exploit code (if possible)
- Impact of the issue, including how an attacker might exploit it

## Response Timeline

- We aim to acknowledge receipt of vulnerability reports within 48 hours
- We will keep you informed of our progress throughout the process
- We aim to release patches for verified vulnerabilities within 90 days

## Security Controls (V0.5)

- **Non-custodial design**: the backend never receives private keys, seed phrases or signatures. Wallet signing happens in the user's browser wallet; transaction payloads are returned unsigned by `/v1/swap/build`.
- **Request hardening**: JSON bodies are capped at 64 KiB; chain, token, address, amount, slippage and fee inputs are validated at the API boundary. `/v1/*` endpoints are rate limited per client IP (`SWAP_RATE_LIMIT_RPM`, default 120/min) and return `429` with `Retry-After` when exceeded.
- **Transaction validation**: provider-built transactions are checked before returning them for signing (EVM chain ID, non-zero target address, valid calldata selector/hex, valid hex quantity fields, approval payload checks). Invalid payloads are rejected with `502`.
- **Risk signals**: quotes and builds carry merged risk flags (high/elevated slippage, price impact, missing minimum output, long ETA, placeholder addresses, mock/non-executable routes).
- **HTTP headers**: API responses set `X-Content-Type-Options`, `X-Frame-Options`, `Referrer-Policy`, `Permissions-Policy`, `Cross-Origin-Resource-Policy` and `Cache-Control: no-store` for `/v1/*`; the Next.js frontend sets security headers, disables `X-Powered-By`, keeps `X-Frame-Options: DENY` on main pages and enforces a `Content-Security-Policy` on every page (`default-src 'self'`, `object-src 'none'`, `base-uri 'self'`, `form-action 'self'`, `frame-src 'none'`, `frame-ancestors 'none'`; `connect-src` is an explicit allowlist of the browser wallet RPC endpoints and WalletConnect relay/services). `script-src`/`style-src` still allow `'unsafe-inline'` because App Router pages are statically prerendered, edge-cached and ship inline RSC scripts plus Tailwind style attributes; no `'unsafe-eval'` is allowed, and `script-src` additionally allows only `https://static.cloudflareinsights.com` for the Web Analytics beacon Cloudflare injects at the edge (disable Cloudflare Web Analytics to remove it). The `/embed` widget page serves the same policy with `frame-ancestors` from `EMBED_FRAME_ANCESTORS` (default `*`; restrict to trusted partner origins in production).
- **Admin console**: `/admin` keeps `SWAP_ADMIN_TOKEN` only in component memory (never localStorage), sends it as `X-Admin-Token`, is `noindex`/disallowed in `robots.txt` and keeps `X-Frame-Options: DENY`. Managed-key plaintext is displayed once and cleared on dismiss/revoke/lock.
- **White-label inputs**: `/embed` brand/theme query parameters are strictly validated — `brand_logo` accepts only `https://` URLs or same-origin `/...` paths, and `accent`/`accent2` accept only 3/6-digit hex colors. Invalid values fall back to safe defaults; values are applied as CSS custom properties and text/attributes, never as raw HTML. The partner SDK (`/embed.js`) targets `postMessage` replies to the host page origin by default and accepts widget messages only from the configured embed origin and its own iframe source.
- **Secrets and proxy trust**: provider keys and fee configuration are read from environment variables and never exposed by `/v1/config`. `SWAP_TRUST_PROXY=1` should only be enabled behind a trusted reverse proxy that overwrites `X-Forwarded-For`.
- **Monitoring**: `/metrics` exposes Prometheus text metrics without secrets and can be disabled with `SWAP_METRICS_ENABLED=0`.
- **Dependency hygiene**: `frontend/package.json` overrides `es-toolkit` to `1.54.0` (WalletConnect transitive advisory) and `jayson` to `5.1.0` (removes vulnerable `uuid`/`stream-json` transitives under `@solana/web3.js`). `npm audit --audit-level=moderate` reports 0 vulnerabilities; re-evaluate these overrides after upgrading WalletConnect or `@solana/web3.js`.
- **History privacy**: tracking records contain public wallet addresses, transaction hashes and route metadata only; no private keys or signatures are stored. Shared deployments should review retention and access controls for `/v1/swap/history`.

## Suggested External Audit Scope

- Go API: `cmd/httpapi`, `internal/transaction`, `internal/risk`, `internal/tracking`, `internal/ratelimit`, and cross-chain provider adapters (`internal/providers/crosschain/*`).
- Frontend wallet flow: `frontend/components/{WalletProvider,ExecuteSwap,SwapWidget,EmbedWidget,TransactionHistory}.tsx`, `frontend/app/embed/page.tsx` and `frontend/lib/wallet.ts`.
- Deployment configuration: `Dockerfile.api`, `frontend/Dockerfile`, `docker-compose.yml`, `.github/workflows/ci.yml`.
- Third-party protocol APIs, wallet extensions and smart contracts are out of scope for this repository audit.
