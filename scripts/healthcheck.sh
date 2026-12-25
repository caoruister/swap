#!/usr/bin/env bash
set -uo pipefail

BASE_URL="${BASE_URL:-https://swapmesh.best}"
BASE_URL="${BASE_URL%/}"
TIMEOUT="${CHECK_TIMEOUT_SECONDS:-15}"
CHECK_DOCKER="${CHECK_DOCKER:-0}"
HOST_CONTAINERS="${HOST_CONTAINERS:-}"
ALERT_WEBHOOK_URL="${ALERT_WEBHOOK_URL:-}"
TELEGRAM_BOT_TOKEN="${TELEGRAM_BOT_TOKEN:-}"
TELEGRAM_CHAT_ID="${TELEGRAM_CHAT_ID:-}"
TELEGRAM_API_BASE="${TELEGRAM_API_BASE:-https://api.telegram.org}"
ALERT_COOLDOWN_MINUTES="${ALERT_COOLDOWN_MINUTES:-15}"
STATE_DIR="${HEALTHCHECK_STATE_DIR:-/var/lib/swapmesh-healthcheck}"
STATE_FILE="${STATE_DIR}/state"

mkdir -p "$STATE_DIR"
chmod 700 "$STATE_DIR" 2>/dev/null || true

LAST_ALERT_EPOCH=0
WAS_FAILING=0
if [ -r "$STATE_FILE" ]; then
  # shellcheck disable=SC1090
  . "$STATE_FILE"
fi

TMP_DIR="$(mktemp -d)"
cleanup() {
  rm -rf "$TMP_DIR"
}
trap cleanup EXIT

failures=()

check_url() {
  local name="$1" path="$2" expect="$3"
  local body="${TMP_DIR}/${name}.body"
  local code
  code="$(curl -sS --max-time "$TIMEOUT" -o "$body" -w '%{http_code}' "${BASE_URL}${path}" 2>/dev/null || true)"
  if [ "$code" != "200" ]; then
    failures+=("${name} returned HTTP ${code:-000}")
    return 0
  fi
  if [ -n "$expect" ] && ! grep -q -- "$expect" "$body"; then
    failures+=("${name} missing expected content: ${expect}")
  fi
}

json_escape() {
  printf '%s' "$1" \
    | sed -e 's/\\/\\\\/g' -e 's/"/\\"/g' \
    | tr '\n' ' '
}

send_alert() {
  local subject="$1" message="$2"
  local escaped_subject escaped_message payload
  escaped_subject="$(json_escape "$subject")"
  escaped_message="$(json_escape "$message")"
  if [ -n "$ALERT_WEBHOOK_URL" ]; then
    payload="$(printf '{"text":"[SwapMesh] %s: %s","content":"[SwapMesh] %s: %s","service":"swapmesh","base_url":"%s","time":"%s"}' \
      "$escaped_subject" "$escaped_message" \
      "$escaped_subject" "$escaped_message" \
      "$(json_escape "$BASE_URL")" \
      "$(date -u +%FT%TZ)")"
    if ! curl -fsS --max-time 15 -X POST -H 'Content-Type: application/json' \
      --data "$payload" "$ALERT_WEBHOOK_URL" >/dev/null 2>&1; then
      echo "warning: failed to deliver alert webhook" >&2
    fi
  fi
  if [ -n "$TELEGRAM_BOT_TOKEN" ] && [ -n "$TELEGRAM_CHAT_ID" ]; then
    payload="$(printf '{"chat_id":"%s","text":"[SwapMesh] %s: %s","disable_web_page_preview":true}' \
      "$(json_escape "$TELEGRAM_CHAT_ID")" \
      "$escaped_subject" "$escaped_message")"
    if ! curl -fsS --max-time 15 -X POST -H 'Content-Type: application/json' \
      --data "$payload" "${TELEGRAM_API_BASE%/}/bot${TELEGRAM_BOT_TOKEN}/sendMessage" >/dev/null 2>&1; then
      echo "warning: failed to deliver Telegram alert" >&2
    fi
  fi
}

save_state() {
  local tmp="${STATE_FILE}.tmp"
  printf 'LAST_ALERT_EPOCH=%s\nWAS_FAILING=%s\n' "$LAST_ALERT_EPOCH" "$WAS_FAILING" > "$tmp"
  mv "$tmp" "$STATE_FILE"
}

if [[ "${1:-}" == "--test-alert" ]]; then
  send_alert "test" "Health check alerts are wired up (test message)."
  echo "test alert sent"
  exit 0
fi

check_url "home" "/" "<title>"
check_url "api_health" "/api/v1/health" "ok"
check_url "provider_health" "/api/v1/providers/health" '"providers"'

if [ "$CHECK_DOCKER" = "1" ]; then
  for container in $HOST_CONTAINERS; do
    status="$(docker inspect --format '{{if .State.Health}}{{.State.Health.Status}}{{else}}{{.State.Status}}{{end}}' "$container" 2>/dev/null || true)"
    if [ "$status" != "healthy" ] && [ "$status" != "running" ]; then
      failures+=("container ${container} is ${status:-missing}")
    fi
  done
fi

if [ "${#failures[@]}" -eq 0 ]; then
  if [ "$WAS_FAILING" = "1" ]; then
    echo "SwapMesh health check recovered at $(date -u +%FT%TZ)"
    send_alert "recovered" "All checks are passing again."
  fi
  LAST_ALERT_EPOCH=0
  WAS_FAILING=0
  save_state
  echo "SwapMesh health check OK at $(date -u +%FT%TZ)"
  exit 0
fi

joined=""
for failure in "${failures[@]}"; do
  joined="${joined:+${joined}; }${failure}"
done
echo "SwapMesh health check FAILED at $(date -u +%FT%TZ): ${joined}" >&2

now="$(date -u +%s)"
cooldown_seconds=$(( ALERT_COOLDOWN_MINUTES * 60 ))
has_alert_channel=0
if [ -n "$ALERT_WEBHOOK_URL" ] || { [ -n "$TELEGRAM_BOT_TOKEN" ] && [ -n "$TELEGRAM_CHAT_ID" ]; }; then
  has_alert_channel=1
fi
if [ "$has_alert_channel" = "1" ] && {
  [ "$WAS_FAILING" != "1" ] || [ $(( now - LAST_ALERT_EPOCH )) -ge "$cooldown_seconds" ];
}; then
  send_alert "health check failed" "$joined"
  LAST_ALERT_EPOCH="$now"
fi
WAS_FAILING=1
save_state
exit 1
