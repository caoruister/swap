# Production Deployment

This runbook covers the V1.0 single-host deployment using Docker Compose and Caddy. Caddy terminates TLS, forwards `/api/*` directly to the Go API, routes everything else to the Next.js frontend and hides `/metrics` from the public internet.

## Prerequisites

- Docker Engine with Compose v2 and outbound HTTPS access to provider APIs. Some public cross-chain endpoints rate-limit shared datacenter IPv4 egress; configure provider API keys in production, or use IPv6 egress / host networking for the API with `SWAP_LISTEN_ADDR` while keeping it bound behind Caddy.
- A host with ports `80` and `443` available (TCP; UDP `443` for HTTP/3).
- DNS A/AAAA record for `SWAP_DOMAIN` pointing at the host.
- Provider credentials: DEX API keys and optional cross-chain keys (LI.FI, Rango, Bungee/Socket, Relay). Cross-chain quotes are cached per provider for `SWAP_QUOTE_CACHE_TTL` (default `8s`, `0` disables, max `60s`) to protect provider rate limits — Relay's default quota is 50 requests/minute per app. Jupiter runs on the public lite API by default; set `SWAP_JUPITER_API_KEY` and `SWAP_JUPITER_RPC_URL` for dedicated limits in production. To collect Solana platform fees, configure `SWAP_JUPITER_FEE_BPS` and an initialized token account in `SWAP_JUPITER_FEE_ACCOUNT`. Optional OKX DEX same-chain EVM quotes/builds require `OKX_API_KEY`, `OKX_SECRET_KEY` and `OKX_PASSPHRASE` from the Onchain OS developer portal (add `okx` to `SWAP_CROSSCHAIN_PROVIDERS` or leave the list empty to auto-enable); keep these credentials in `.env.production` with `0600` permissions and never commit them. Optional ParaSwap (Velora) same-chain EVM quotes/builds need no API key: set `SWAP_PARASWAP_PARTNER=swapmesh` (and add `paraswap` to `SWAP_CROSSCHAIN_PROVIDERS`, or leave the list empty to auto-enable) and optionally `SWAP_PARASWAP_PARTNER_FEE_BPS` + `SWAP_PARASWAP_PARTNER_ADDRESS` for partner fees. Velora's free partner tier allows about 1 RPS / 5,000 requests per day; raise it with a Pro plan if traffic grows.
- Optional WalletConnect: create a Reown/WalletConnect Cloud project for the public site origin and set `NEXT_PUBLIC_WALLETCONNECT_PROJECT_ID` before building. This value is public and baked into the frontend bundle; without it the UI only offers injected browser wallets.
- Optional white-label embed: set `EMBED_FRAME_ANCESTORS` before building to the space-separated partner origins allowed to frame `/embed` (for example `https://partner.example https://app.partner.example`). It defaults to `*`; restrict it before public launch. Main site pages remain `X-Frame-Options: DENY`. Optional brand defaults are baked at build time with `NEXT_PUBLIC_BRAND_NAME`, `NEXT_PUBLIC_BRAND_LOGO` (`https://` or same-origin path), `NEXT_PUBLIC_BRAND_ACCENT` and `NEXT_PUBLIC_BRAND_ACCENT_2` (hex colors).
- Optional API clients: configure `SWAP_API_KEYS` (comma-separated `key[:label[:rpm]]`) for external/white-label clients, and/or manage hashed keys via `SWAP_API_KEYS_FILE` + admin API. Provide each client `X-API-Key` or `Authorization: Bearer <key>`, optionally set `SWAP_API_KEY_REQUIRED=1` for API-only deployments, and set `SWAP_ADMIN_TOKEN` to inspect usage at `GET /v1/usage` and manage keys at `/v1/admin/api-keys` with `X-Admin-Token`. The bundled Web admin console at `/admin` uses the same token (kept only in tab memory); it is `noindex` and listed in `robots.txt` disallows.
- Optional direct transfer swaps: `/v1/direct/*` and `/direct` stay disabled until `SWAP_DIRECT_PROVIDERS` is set. Use `sideshift` with `SWAP_SIDESHIFT_AFFILIATE_ID` and `SWAP_SIDESHIFT_SECRET_KEY` for the built-in SideShift fixed/variable-rate provider, `changenow` with `SWAP_CHANGENOW_API_KEY` for the built-in ChangeNOW fixed/standard-rate provider (or without a key for quote-only public v1 estimates), or list gateway names with matching `SWAP_DIRECT_URL_<NAME>` (and optional `SWAP_DIRECT_API_KEY_<NAME>`) variables. Orders contain recipient/refund addresses; set `SWAP_DIRECT_ORDERS_FILE` (default `/var/lib/swap/direct-orders.json` on the `swap-tracking` volume), `SWAP_DIRECT_ORDERS_MAX`, `SWAP_DIRECT_ORDER_TTL_HOURS` and `SWAP_DIRECT_ORDER_CHECK_INTERVAL_SECONDS` (default 300; 0 disables background reconciliation), and verify each provider's API, authorization and KYC/compliance limits before enabling it.
- Optional: an email address for Let's Encrypt if you add it to the Caddy global options.

## First deploy

```bash
cp .env.production.example .env.production
chmod 600 .env.production
# edit .env.production: SWAP_DOMAIN, NEXT_PUBLIC_SITE_URL, provider keys, fees
docker compose --env-file .env.production -f docker-compose.prod.yml up -d --build
```

What the production stack does:

- `api`: Go API on the internal network only; `SWAP_TRUST_PROXY=1` trusts the `X-Forwarded-For` set by Caddy; swap history, API key usage, admin-created hashed API keys, anonymous alerts, quote history and direct transfer orders are stored on the `swap-tracking` volume (`/var/lib/swap/tracking.json`, `usage.json`, `api-keys.json`, `alerts.json`, `quote-history.jsonl`, `direct-orders.json`, `benchmark.jsonl`); access logs are enabled.
- `frontend`: Next.js standalone server on the internal network only, built with `NEXT_PUBLIC_SITE_URL`, `NEXT_PUBLIC_SOLANA_RPC_URL`, optional `NEXT_PUBLIC_WALLETCONNECT_PROJECT_ID`, `NEXT_PUBLIC_BRAND_NAME`, `NEXT_PUBLIC_BRAND_LOGO`, `NEXT_PUBLIC_BRAND_ACCENT`, `NEXT_PUBLIC_BRAND_ACCENT_2` and `EMBED_FRAME_ANCESTORS`.
- `caddy`: automatic HTTPS for `SWAP_DOMAIN`, HSTS, reverse proxy routing, and a `404` rule for `/metrics`.
- No API or frontend port is published directly; public traffic enters through Caddy.

## Post-deploy verification

Run the preflight script first; it checks API health/config/chains/provider
health, security headers, `/embed` CSP, `/embed.js`, `/openapi.yaml`,
`robots.txt`, `sitemap.xml`, external `/metrics` blocking and, when
`ADMIN_TOKEN` is provided, `/api/v1/usage` and `/api/v1/admin/api-keys`:

```bash
# from the repository root; source .env.production or provide the values inline
BASE_URL=https://$SWAP_DOMAIN \
EXPECTED_SITE_URL=https://$SWAP_DOMAIN \
ADMIN_TOKEN=$SWAP_ADMIN_TOKEN \
./scripts/preflight.sh
```

Set `EXPECT_EMBED_FRAME_ANCESTORS="$EMBED_FRAME_ANCESTORS"` to assert the exact
embed CSP allowlist, or `EXPECT_HSTS=0` only for local/HTTP checks.

Manual spot checks:

```bash
docker compose --env-file .env.production -f docker-compose.prod.yml ps
docker compose --env-file .env.production -f docker-compose.prod.yml logs --tail=100 api
curl -fsS https://$SWAP_DOMAIN/api/v1/config
curl -fsS https://$SWAP_DOMAIN/api/v1/providers/health
# with an API key or X-Admin-Token:
# curl -fsS -H "X-Admin-Token: $SWAP_ADMIN_TOKEN" https://$SWAP_DOMAIN/api/v1/usage
# curl -fsS -H "X-Admin-Token: $SWAP_ADMIN_TOKEN" https://$SWAP_DOMAIN/api/v1/admin/api-keys
curl -fsS https://$SWAP_DOMAIN/api/v1/chains
curl -fsS https://$SWAP_DOMAIN/robots.txt
curl -fsS https://$SWAP_DOMAIN/sitemap.xml
curl -sSI https://$SWAP_DOMAIN/ | grep -Ei 'strict-transport|x-content-type|x-frame-options|referrer-policy|x-powered-by'
curl -sSI https://$SWAP_DOMAIN/admin | grep -Ei 'strict-transport|x-content-type|x-frame-options|referrer-policy'
curl -sSI https://$SWAP_DOMAIN/embed | grep -Ei 'strict-transport|x-content-type|content-security-policy|x-frame-options|referrer-policy'
curl -sSI https://$SWAP_DOMAIN/embed.js | grep -Ei 'content-type|cross-origin-resource-policy'
curl -sSI https://$SWAP_DOMAIN/embed.js | head -n 1   # embed SDK asset served
curl -fsS https://$SWAP_DOMAIN/openapi.yaml | head -n 3   # OpenAPI contract served
curl -sSI https://$SWAP_DOMAIN/metrics | head -n 1   # expect 404
```

Expected:

- `/api/v1/config` shows the intended providers (including `bungee` and `relay` when configured), integrator fee and rate limit.
- `/api/v1/providers/health` lists configured v2 providers and their observed quote/build/status request/error counts and latency summaries.
- `/robots.txt` and `/sitemap.xml` contain `NEXT_PUBLIC_SITE_URL` (not `localhost`).
- Security headers are present and `X-Powered-By` is absent; `/`, `/admin` and other main pages return `X-Frame-Options: DENY` and a `Content-Security-Policy` with `default-src 'self'` and `frame-ancestors 'none'`; `/embed` returns a `Content-Security-Policy` whose `frame-ancestors` matches `EMBED_FRAME_ANCESTORS`; `/embed.js` returns `Cross-Origin-Resource-Policy: cross-origin`. If you change browser RPC endpoints or add a WalletConnect relay host, update `walletRpcOrigins`/`walletConnectOrigins` in `frontend/next.config.ts` or the new origin is blocked by `connect-src`. `script-src` allows `https://static.cloudflareinsights.com` because Cloudflare injects its Web Analytics beacon into HTML at the edge; disable Cloudflare Web Analytics if you prefer a strictly same-origin `script-src`.
- If brand defaults are configured, `/` and `/embed` show the expected name/logo/colors; verify invalid `brand_logo`/`accent` query values are ignored and fall back safely.
- External `/metrics` returns `404`. Scrape metrics from the Docker network, for example:

```bash
docker compose --env-file .env.production -f docker-compose.prod.yml exec caddy \
  wget -qO- http://api:8081/metrics
```

## Mainnet small-amount acceptance

Before announcing the deployment, run a small real-value swap through the UI:

1. Connect a funded EVM wallet on a supported source chain.
2. Request a cross-chain quote; confirm provider route, fees, minimum received and risk flags look correct.
3. Execute a small swap (for example $5–$10 equivalent).
4. Verify wallet prompts show the expected source chain, approval target and swap contract.
5. Confirm the source transaction is shown in Recent swaps and status advances to Completed with source/destination explorer links.
6. Refresh the page and reconnect the wallet; confirm the swap history persists from `/v1/swap/history`.
7. Repeat for a second provider/route if enabled (LI.FI, Rango, Bungee or Relay) and verify Rango/Bungee/Relay records include `provider_request_id`.
8. Connect a funded Solana wallet, run a small Jupiter same-chain swap (for example SOL → USDC) and a small LI.FI Solana-source cross-chain swap (for example SOL → Arbitrum USDC); verify the wallet signs the versioned transaction, the Solana RPC confirms it, and Recent swaps shows source/destination tracking with a Solscan link.
8a. If OKX DEX is enabled, run a small same-chain EVM swap (for example ETH → USDC on Ethereum, and an ERC20-source pair such as USDC → ETH to exercise the approval flow); verify the OKX quote ranks as wallet-executable, `/v1/swap/build` returns the OKX router transaction (plus approval for the ERC20 source), and `/v1/swap/status` progresses to `done` with an explorer link.
8b. If ParaSwap is enabled, request `POST /v1/quotes` for ETH → USDC on Ethereum and verify the ParaSwap quote is `executable: true` with `execution_mode: "wallet"` and no `paraswap: indicative quote only` warning; then build it through `/v1/swap/build` (the transaction targets the Augustus v6.2 router and ERC20 sources include an `approve` for that router). After a real swap, `/v1/swap/status` should report `done` from the on-chain receipt.
9. If WalletConnect is enabled, repeat a small EVM swap and a small Solana same-chain swap from a mobile wallet via WalletConnect; verify the QR/copy-URI modal, session restore after refresh, and Disconnect.
10. If white-label embedding is enabled, test both `/embed` directly from an allowed partner origin and via `/embed.js` (`SwapEmbed.mount` or `data-swap-embed` auto-mount): confirm only that parent can frame it, verify `swap:ready`, `swap:quote`, `swap:resize` messages/callbacks, auto-height resizing, query presets (`from_chain`, `to_chain`, `from_token`, `to_token`, `amount`) and optional brand/theme params (`brand_name`, `brand_logo`, `accent`, `accent2`, `disclaimer=0`).
11. If API keys are enabled, open `/admin`, verify invalid-token rejection, list environment keys, create a managed key (confirm plaintext is shown only once), exercise a request with it, check all-time/`YYYY-MM` usage, revoke it with confirmation, and confirm historical usage remains.
12. Verify rate limiting returns `429` with `Retry-After` after the configured threshold from a test client.
13. Check `/metrics` internally for request counts, 5xx responses, rate-limit count and tracking record count.

Do not announce mainnet launch until the above passes and the external security audit items in `SECURITY.md` are reviewed.

## Operations

### Logs

```bash
docker compose --env-file .env.production -f docker-compose.prod.yml logs -f api frontend caddy
```

With `SWAP_ACCESS_LOG=1`, API logs contain one structured `access` line per request with method, path, status, duration, client IP and request ID.

### Backup and restore swap history

`scripts/backup.sh` archives the tracking/usage/API-key volume, verifies the archive can be extracted, and prunes archives older than the retention window. By default it uses the Compose project directory basename (`/opt/swapmesh` → `swapmesh_swap-tracking`), stores archives in `/var/backups/swapmesh` with mode `600`, and keeps 14 days.

Run a manual backup and restore drill:

```bash
cd /opt/swapmesh
./scripts/backup.sh
```

Install the included systemd units for a daily backup at 03:43 UTC with a randomized delay:

```bash
sudo cp deploy/systemd/swapmesh-backup.service /etc/systemd/system/
sudo cp deploy/systemd/swapmesh-backup.timer /etc/systemd/system/
sudo systemctl daemon-reload
sudo systemctl enable --now swapmesh-backup.timer
sudo systemctl start swapmesh-backup.service
sudo journalctl -u swapmesh-backup.service -n 20 --no-pager
```

The benchmark script also calls `/v1/direct/quotes` (set `DIRECT=0` to skip)
so `/compare?source=direct` and direct-provider scores collect history every 30
minutes too.

Install the quote-history benchmark timer so `/rates` trend charts have
continuous data. It calls the local API every 30 minutes for the tracked `/rates` pairs:

```bash
cd /opt/swapmesh
sudo cp deploy/systemd/swapmesh-benchmark.service /etc/systemd/system/
sudo cp deploy/systemd/swapmesh-benchmark.timer /etc/systemd/system/
sudo systemctl daemon-reload
sudo systemctl enable --now swapmesh-benchmark.timer
sudo systemctl start swapmesh-benchmark.service
sudo journalctl -u swapmesh-benchmark.service -n 30 --no-pager
```

The timer writes to stdout/journal only; snapshots are persisted by the API in
`SWAP_QUOTE_HISTORY_FILE` (`/var/lib/swap/quote-history.jsonl` by default) and
are bounded by `SWAP_QUOTE_HISTORY_MAX` and `SWAP_QUOTE_HISTORY_TTL_HOURS`.

The script accepts `SWAPMESH_PROJECT_DIR`, `SWAPMESH_PROJECT_NAME`, `SWAPMESH_TRACKING_VOLUME`, `SWAPMESH_BACKUP_DIR`, `SWAPMESH_RETENTION_DAYS` and `SWAPMESH_BACKUP_PREFIX` overrides.

### Edge config self-heal (`swapmesh.best`)

> Production migrated to the isolated edge on 2026-12-26: Cloudflare routes
> `swapmesh.best` to `caddy-edge` on port 8443, the `swapmesh.best` block was
> removed from `/etc/crossflow/caddy/Caddyfile` and
> `swapmesh-edge-repair.timer` was disabled and deleted. The self-heal path
> below is kept for rollback or for hosts that still share the crossflow Caddy.

The host Caddy config (`/etc/crossflow/caddy/Caddyfile`) is shared with the
crossflow deployment. A crossflow release can overwrite it with an
`xfswap.best`-only file, which drops the `swapmesh.best` site block and makes
Cloudflare answer `525` (SSL handshake failed) for the whole site. On
2026-12-24 17:02 UTC this happened and the site was unreachable until the block
was restored.

`scripts/edge-config-repair.sh` makes this self-healing: if the `swapmesh.best`
block is missing from the shared Caddyfile, it backs up the file, appends
`deploy/caddy/swapmesh.best.caddy`, validates the candidate, reloads Caddy and
verifies `https://swapmesh.best/api/healthz` locally. When the block is present
it is a no-op. Install the timer (runs every minute):

```bash
cd /opt/swapmesh
sudo cp deploy/systemd/swapmesh-edge-repair.service /etc/systemd/system/
sudo cp deploy/systemd/swapmesh-edge-repair.timer /etc/systemd/system/
sudo systemctl daemon-reload
sudo systemctl enable --now swapmesh-edge-repair.timer
sudo systemctl start swapmesh-edge-repair.service
sudo journalctl -u swapmesh-edge-repair.service -n 20 --no-pager
```

Overrides: `CADDYFILE`, `SITE_BLOCK_FILE`, `CADDY_CONTAINER`, `CADDY_IMAGE`,
`SWAPMESH_DOMAIN`, `LOCAL_HTTPS_URL`, `LOCAL_HTTPS_IP`, `BACKUP_KEEP`. If the
edge config is intentionally managed elsewhere, disable the timer.

### Edge isolation (dedicated SwapMesh edge)

The self-heal timer above is an emergency stopgap, not an isolation boundary:
SwapMesh still shares the `crossflow-caddy` container and its Caddyfile with
CrossFlowSwap, so a CrossFlowSwap release can drop `swapmesh.best` again. Run a
dedicated edge container so SwapMesh owns its config, TLS data and lifecycle.

`caddy-edge` (Compose profile `isolated-edge`) mounts
`deploy/caddy/swapmesh.isolated.caddy` (read-only, owned by this repository),
keeps TLS state in the `caddy-edge-data` volume, terminates TLS with a
Cloudflare Origin certificate and never writes to `/etc/crossflow/caddy`.
Because Cloudflare origin rules pick the origin port per hostname,
`crossflow-caddy` can keep 80/443 while `caddy-edge` owns 8080/8443.

1. Set dedicated host ports in `.env.production` (defaults shown):

   ```bash
   SWAPMESH_HTTP_PORT=8080
   SWAPMESH_HTTPS_PORT=8443
   ```

2. Install a Cloudflare Origin certificate (`swapmesh.best` zone → SSL/TLS →
   Origin Server → Create Certificate; hostnames `swapmesh.best` and
   `*.swapmesh.best`, 15 years):

   ```bash
   sudo install -d -m 700 /opt/swapmesh/deploy/caddy/tls
   sudo tee /opt/swapmesh/deploy/caddy/tls/origin.pem >/dev/null   # paste certificate
   sudo tee /opt/swapmesh/deploy/caddy/tls/origin.key >/dev/null   # paste private key
   sudo chmod 600 /opt/swapmesh/deploy/caddy/tls/origin.pem /opt/swapmesh/deploy/caddy/tls/origin.key
   ```

   `deploy/caddy/tls/` is git-ignored. `caddy-edge` mounts it at `/etc/caddy/tls`
   and the Caddyfile reads `/etc/caddy/tls/origin.pem` and `origin.key`
   (override with `SWAPMESH_TLS_CERT` / `SWAPMESH_TLS_KEY`).

3. Admit the edge port in the host firewall. UFW on this host only allows
   80/443 from Cloudflare ranges, so replicate those ranges for the edge port:

   ```bash
   for net in $(sudo ufw status | awk '/# cloudflare-https/ {print $3}'); do
     sudo ufw allow proto tcp from "$net" to any port 8443 comment 'cloudflare-edge'
   done
   ```

4. Start the isolated edge container:

   ```bash
   docker compose --env-file .env.production -f docker-compose.prod.yml \
     --profile isolated-edge up -d --no-deps caddy-edge
   ```

   It proxies `api:8081` and `frontend:3000` on the Compose network. When `api`
   and `frontend` only listen on the host loopback (for example `api` uses
   `network_mode: host` in `docker-compose.override.yml`), run `caddy-edge` on
   the host network and point it at the loopback ports:

   ```yaml
   services:
     caddy-edge:
       network_mode: host
       ports: !reset []
       environment:
         SWAP_HTTP_PORT: "8080"
         SWAP_HTTPS_PORT: "8443"
         SWAP_API_UPSTREAM: "127.0.0.1:18081"
         SWAP_FRONTEND_UPSTREAM: "127.0.0.1:13000"
   ```

5. Verify the origin before touching Cloudflare (the Cloudflare Origin CA is not
   in the system trust store, hence `-k`):

   ```bash
   curl -fsSk --resolve swapmesh.best:8443:127.0.0.1 https://swapmesh.best:8443/api/healthz
   echo | openssl s_client -connect 127.0.0.1:8443 -servername swapmesh.best 2>/dev/null \
     | openssl x509 -noout -issuer -subject
   docker logs --tail=20 swapmesh-caddy
   ```

6. Switch production traffic in Cloudflare. In the `swapmesh.best` zone, add an
   Origin Rule (Rules → Origin Rules) matching `Hostname equals swapmesh.best`
   **or** `Hostname equals www.swapmesh.best` with `Destination Port` = `8443`
   (`SWAPMESH_HTTPS_PORT`); the isolated edge redirects the `www` host to the
   apex. Keep SSL/TLS encryption mode on **Full (strict)** — the origin presents
   a Cloudflare Origin certificate. Then confirm traffic lands on the new
   container:

   ```bash
   curl -fsS https://swapmesh.best/api/v1/config
   docker logs --tail=20 swapmesh-caddy
   ```

7. Once traffic is stable on the isolated edge, remove the transitional
   dependency on the shared Caddy:

   ```bash
   sudo systemctl disable --now swapmesh-edge-repair.timer
   sudo rm /etc/systemd/system/swapmesh-edge-repair.service /etc/systemd/system/swapmesh-edge-repair.timer
   sudo systemctl daemon-reload
   ```

   Drop the `swapmesh.best` block from `/etc/crossflow/caddy/Caddyfile` and
   reload `crossflow-caddy` so the shared edge keeps no SwapMesh remnants.
   Future SwapMesh releases only rebuild `api`/`frontend`; `caddy-edge` picks up
   the new containers without touching `/etc/crossflow/caddy/Caddyfile`. Keep
   `scripts/edge-config-repair.sh` in the repository only for rollback to the
   shared edge; it is not needed on an isolated host.

If origin rules are unavailable, restrict who writes the Caddyfile instead: run
the edge container as a separate systemd/Docker unit per project behind an
SNI-aware front proxy, or make `/etc/crossflow/caddy/Caddyfile` read-only to the
CrossFlowSwap release process and manage site blocks through
`import /etc/caddy/sites/*.caddy` files owned by each project. Either way,
SwapMesh releases must never write to a path owned by another project.

Restore an archive after stopping the API:

```bash
docker compose --env-file .env.production -f docker-compose.prod.yml stop api
docker run --rm -v swapmesh_swap-tracking:/data -v /var/backups/swapmesh:/backup:ro alpine:3.21 \
  sh -c 'tar xzf "/backup/<archive>.tgz" -C /data'
docker compose --env-file .env.production -f docker-compose.prod.yml start api
```

Confirm the volume name with `docker volume ls`; it may include the Compose project prefix.

### Upgrades

```bash
git pull --ff-only
docker compose --env-file .env.production -f docker-compose.prod.yml up -d --build
```

The tracking volume and Caddy certificates persist across rebuilds.

### Rollback

```bash
git checkout <previous-tag>
docker compose --env-file .env.production -f docker-compose.prod.yml up -d --build
```

The JSON tracking file is additive; back it up before rollbacks that change tracking schema.

### Monitoring and alerts

- Scrape `http://api:8081/metrics` from inside the Docker network (or a private monitoring network).
- Suggested alerts: API 5xx rate, `swap_rate_limited_requests_total` spikes, API container restarts, Caddy TLS certificate errors, disk usage of `swap-tracking`, and a missing `swapmesh.best` site block in the shared `/etc/crossflow/caddy/Caddyfile` (Cloudflare 525).
- `GET /api/v1/healthz/providers` (or `/v1/healthz/providers`) checks legacy quote providers; `GET /api/v1/providers/health` exposes configured cross-chain and same-chain provider operation statistics without external probes. Alert on rising `swap_provider_requests_total{outcome="error"}` and provider latency in `/metrics`.
- `GET /api/v1/admin/funnel?window=7d` (with `X-Admin-Token`) reports quote → route selected/order created → signed/deposit seen → settled conversion plus direct-order outcomes (unpaid, expired unpaid, paid in progress, completed, failed, refunded) so abandoned or unpaid orders are distinguishable from completed swaps. Funnel events are stored in `/var/lib/swap/funnel.jsonl` on the `swap-tracking` volume (`SWAP_FUNNEL_MAX`, `SWAP_FUNNEL_TTL_HOURS`).
- `GET /api/v1/admin/revenue?window=30d` (with `X-Admin-Token`) reports platform fees recorded on tracked wallet swaps (settled and pending), direct-transfer settlement volume, API key usage and the configured fee rates, so monetization can be checked against the enabled `SWAP_LIFI_FEE_PERCENT`, `SWAP_OKX_FEE_PERCENT`, `SWAP_PARASWAP_PARTNER_FEE_BPS`, `SWAP_JUPITER_FEE_BPS` and `SWAP_BUNGEE_FEE_BPS` settings. The admin console shows the same data in its "Platform fee revenue" panel.

#### Uptime health check and alert delivery

`deploy/systemd/swapmesh-healthcheck.service` + `.timer` run
`scripts/healthcheck.sh` every 2 minutes against `https://swapmesh.best` (home
page, `/api/v1/health`, `/api/v1/providers/health`) and the Docker containers.
On failure it alerts, repeats at most every `ALERT_COOLDOWN_MINUTES` (default
15), and sends a recovery message when checks pass again.

Alert channels are optional and independent — configure either or both in
`/etc/swapmesh/healthcheck.env` (mode `0600`, loaded by the unit's
`EnvironmentFile=`):

- `ALERT_WEBHOOK_URL` — Slack/Discord-compatible webhook receiving
  `{"text": "...", "content": "..."}`.
- `TELEGRAM_BOT_TOKEN` + `TELEGRAM_CHAT_ID` — Telegram Bot API `sendMessage`
  (`https://api.telegram.org/bot<token>/sendMessage`). The chat must have started
  the bot first; the numeric chat id is required (a `@username` is not accepted
  for private chats). The SwapMesh deployment reuses the existing
  `MyCrossFlowBot` token and Victor's chat id (`@victorster`).

Verify delivery after editing the env file:

```bash
sudo /opt/swapmesh/scripts/healthcheck.sh --test-alert
```

The script never prints the bot token; only a short warning is logged when
delivery fails.

## Scaling notes

- The rate limiter is in-memory per API process. For multiple API replicas, run a single API instance behind Caddy or enforce global limits at a CDN/WAF/gateway.
- Swap history is a single JSON file on a local volume. Multi-replica deployments should migrate tracking storage to a shared database and add authentication/retention policies for `/v1/swap/history`.
- Provider keys and integrator fees are server-side environment configuration; never expose `.env.production` or commit it.

## Security checklist

- [ ] `.env.production` is mode `600` and not tracked by git.
- [ ] TLS/HSTS active; HTTP redirects to HTTPS.
- [ ] `/metrics` not publicly reachable; scrape only from a trusted network.
- [ ] `SWAP_TRUST_PROXY=1` only behind Caddy/trusted proxy.
- [ ] `SWAP_RATE_LIMIT_RPM` tuned for expected traffic.
- [ ] If `/embed` is used, `EMBED_FRAME_ANCESTORS` restricted to trusted partner origins (not `*`), brand logo uses HTTPS/same-origin, and `/embed` framing/theming verified.
- [ ] If external API clients are enabled: `SWAP_API_KEYS` populated or `SWAP_API_KEYS_FILE` backed up, `SWAP_API_KEY_REQUIRED` set appropriately, `SWAP_USAGE_FILE` backed up, and usage/quotas verified via `/v1/usage?month=YYYY-MM`, `/v1/admin/api-keys` and `/metrics`.
- [ ] Provider API keys and fee settings match the commercial agreement.
- [ ] Tracking volume backed up and restore tested.
- [ ] Mainnet small-amount acceptance completed for each enabled cross-chain provider.
- [ ] External security audit scope in `SECURITY.md` reviewed before scale-up.
