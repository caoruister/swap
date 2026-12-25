#!/usr/bin/env bash
# Ensures the shared Caddy edge config still routes swapmesh.best.
#
# The host's /etc/crossflow/caddy/Caddyfile is owned by the crossflow
# deployment. A crossflow release can overwrite it with an xfswap.best-only
# file, which drops the swapmesh.best site block and makes Cloudflare return
# 525 (SSL handshake failed). This script is idempotent: when the block is
# missing it backs up the file, appends deploy/caddy/swapmesh.best.caddy,
# validates, reloads Caddy and verifies a local HTTPS request.
set -euo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
CADDYFILE="${CADDYFILE:-/etc/crossflow/caddy/Caddyfile}"
SITE_BLOCK_FILE="${SITE_BLOCK_FILE:-${SCRIPT_DIR}/../deploy/caddy/swapmesh.best.caddy}"
CADDY_CONTAINER="${CADDY_CONTAINER:-crossflow-caddy}"
CADDY_IMAGE="${CADDY_IMAGE:-caddy:2-alpine}"
DOMAIN="${SWAPMESH_DOMAIN:-swapmesh.best}"
LOCAL_HTTPS_URL="${LOCAL_HTTPS_URL:-https://${DOMAIN}/api/healthz}"
LOCAL_HTTPS_IP="${LOCAL_HTTPS_IP:-127.0.0.1}"
BACKUP_KEEP="${BACKUP_KEEP:-5}"

log() {
  printf '%s %s\n' "$(date -u +%FT%TZ)" "$*"
}

if [[ ! -f "$CADDYFILE" ]]; then
  log "caddyfile ${CADDYFILE} not found; nothing to repair"
  exit 0
fi

if [[ ! -f "$SITE_BLOCK_FILE" ]]; then
  echo "site block file ${SITE_BLOCK_FILE} not found" >&2
  exit 1
fi

if grep -qE "^[[:space:]]*${DOMAIN//./\\.}[[:space:]]*\{" "$CADDYFILE"; then
  exit 0
fi

backup="${CADDYFILE}.bak-$(date -u +%Y%m%dT%H%M%SZ)-pre-edge-repair"
cp "$CADDYFILE" "$backup"
log "restoring ${DOMAIN} site block in ${CADDYFILE} (backup ${backup})"

tmp="$(mktemp)"
log_validate="$(mktemp)"
log_reload="$(mktemp)"
trap 'rm -f "$tmp" "$log_validate" "$log_reload"' EXIT
cp "$CADDYFILE" "$tmp"
{
  printf '\n'
  cat "$SITE_BLOCK_FILE"
} >> "$tmp"

if ! docker run --rm -v "${tmp}:/etc/caddy/Caddyfile:ro" "$CADDY_IMAGE" \
  caddy validate --config /etc/caddy/Caddyfile --adapter caddyfile >"$log_validate" 2>&1; then
  echo "candidate caddyfile failed validation; left ${CADDYFILE} unchanged" >&2
  tail -5 "$log_validate" >&2 || true
  exit 1
fi

# Write in place: the Caddyfile is a single-file bind mount, so replacing the
# inode (mv/install) would leave the container reading the old file.
cat "$tmp" > "$CADDYFILE"

if ! docker exec "$CADDY_CONTAINER" caddy reload --config /etc/caddy/Caddyfile --adapter caddyfile >"$log_reload" 2>&1; then
  cp "$backup" "$CADDYFILE"
  echo "caddy reload failed; restored ${backup}" >&2
  tail -5 "$log_reload" >&2 || true
  exit 1
fi

code=""
for _ in 1 2 3 4 5; do
  code="$(curl -sS --max-time 10 -o /dev/null -w '%{http_code}' \
    --resolve "${DOMAIN}:443:${LOCAL_HTTPS_IP}" "$LOCAL_HTTPS_URL" 2>/dev/null || true)"
  if [[ "$code" == "200" ]]; then
    break
  fi
  sleep 2
done

if [[ "$code" != "200" ]]; then
  echo "edge config repaired but local HTTPS check returned HTTP ${code:-000}" >&2
  exit 1
fi
log "edge config repaired: ${LOCAL_HTTPS_URL} returned 200"

# Keep only the most recent repair backups.
ls -1t "${CADDYFILE}.bak-"*"-pre-edge-repair" 2>/dev/null | tail -n +$((BACKUP_KEEP + 1)) | while read -r old; do
  rm -f "$old"
done || true
