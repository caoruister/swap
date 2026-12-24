#!/usr/bin/env bash
# Runs a same-pair, same-amount, same-time quote benchmark against a SwapMesh
# API and prints the best provider, per-provider outputs and quote spread.
#
# Usage:
#   BASE_URL=http://127.0.0.1:8081 ./scripts/quote-benchmark.sh
#   BASE_URL=https://swapmesh.best/api ./scripts/quote-benchmark.sh
#
# Options (environment variables):
#   ITERATIONS        Number of quote rounds per route (default 1).
#   ROUTES            Semicolon-separated routes, fields separated by "|":
#                     from_chain_id|from_token|to_chain_id|to_token|amount
#   OUTPUT            Append one normalized JSON line per quote to this file.
#   TIMEOUT_SECONDS   curl timeout per request (default 45).
#   SHOW_STATS=1      Also print recorded provider history stats per route
#                     (requires a backend with quote history enabled).
#   DIRECT=1          Also benchmark POST /v1/direct/quotes and record
#                     source=direct quote history (default 1; set 0 to skip).
set -euo pipefail

BASE_URL="${BASE_URL:-${1:-http://127.0.0.1:8081}}"
BASE_URL="${BASE_URL%/}"
ITERATIONS="${ITERATIONS:-1}"
TIMEOUT_SECONDS="${TIMEOUT_SECONDS:-45}"
OUTPUT="${OUTPUT:-}"

for cmd in curl python3 mktemp; do
  if ! command -v "$cmd" >/dev/null 2>&1; then
    echo "quote-benchmark: missing required command: $cmd" >&2
    exit 2
  fi
done

TMP_DIR="$(mktemp -d "${TMPDIR:-/tmp}/swap-benchmark.XXXXXX")"
trap 'rm -rf "$TMP_DIR"' EXIT

DEFAULT_ROUTES=(
  "bitcoin|BTC|eip155:1|USDT|0.1"
  "eip155:1|ETH|bitcoin|BTC|1"
  "tron|USDT|bitcoin|BTC|100"
  "tron|USDT|eip155:1|USDT|100"
  "bitcoin|BTC|tron|USDT|0.1"
  "solana|SOL|eip155:1|USDC|10"
  "eip155:1|USDC|solana|USDC|1000"
  "eip155:1|ETH|eip155:42161|USDC|0.5"
  "eip155:1|USDC|eip155:1|USDT|1000"
  "bitcoin|BTC|ton|TON|0.1"
  "ton|TON|bitcoin|BTC|10"
  "tron|USDT|ton|TON|100"
  "ton|TON|tron|USDT|10"
  "ethereum|ETH|ton|TON|0.5"
  "ton|TON|ethereum|ETH|10"
  "bitcoin|BTC|litecoin|LTC|0.1"
  "litecoin|LTC|bitcoin|BTC|10"
)

if [[ -n "${ROUTES:-}" ]]; then
  IFS=';' read -r -a ROUTES_ARR <<< "$ROUTES"
else
  ROUTES_ARR=("${DEFAULT_ROUTES[@]}")
fi

BODY_FILE="$TMP_DIR/body.json"
RESP_FILE="$TMP_DIR/response.json"

write_body() {
  local from_chain="$1" from_token="$2" to_chain="$3" to_token="$4" amount="$5"
  python3 - "$BODY_FILE" "$from_chain" "$from_token" "$to_chain" "$to_token" "$amount" <<'PY'
import json, sys

path, from_chain, from_token, to_chain, to_token, amount = sys.argv[1:7]
payload = {
    "from_chain_id": from_chain,
    "to_chain_id": to_chain,
    "from_token": from_token,
    "to_token": to_token,
    "amount": amount,
    "side": "exact_in",
    "slippage": 0.5,
}
with open(path, "w", encoding="utf-8") as handle:
    json.dump(payload, handle)
PY
}

write_direct_body() {
  local from_chain="$1" from_token="$2" to_chain="$3" to_token="$4" amount="$5"
  python3 - "$BODY_FILE" "$from_chain" "$from_token" "$to_chain" "$to_token" "$amount" <<'PY'
import json, sys

path, from_chain, from_token, to_chain, to_token, amount = sys.argv[1:7]
payload = {
    "from_chain_id": from_chain,
    "to_chain_id": to_chain,
    "from_token": from_token,
    "to_token": to_token,
    "amount": amount,
}
with open(path, "w", encoding="utf-8") as handle:
    json.dump(payload, handle)
PY
}

render_result() {
  local status="$1" duration="$2" from_chain="$3" from_token="$4" to_chain="$5" to_token="$6" amount="$7" source="${8:-wallet}"
  python3 - "$RESP_FILE" "$status" "$duration" "$from_chain" "$from_token" "$to_chain" "$to_token" "$amount" "$source" "$OUTPUT" <<'PY'
import json, sys
from datetime import datetime, timezone
from decimal import Decimal, InvalidOperation

(
    resp_path,
    status,
    duration,
    from_chain,
    from_token,
    to_chain,
    to_token,
    amount,
    source,
    output_path,
) = sys.argv[1:11]

try:
    duration_ms = round(float(duration) * 1000)
except ValueError:
    duration_ms = 0

try:
    with open(resp_path, encoding="utf-8") as handle:
        payload = json.load(handle)
except Exception:
    payload = None

header = f"[{source}] {from_token} ({from_chain}) -> {to_token} ({to_chain}) amount {amount}"
print(header)

record = {
    "timestamp": datetime.now(timezone.utc).isoformat(),
    "source": source,
    "route": {
        "from_chain_id": from_chain,
        "from_token": from_token,
        "to_chain_id": to_chain,
        "to_token": to_token,
        "amount": amount,
    },
    "http_status": status,
    "duration_ms": duration_ms,
}

if status != "200" or not isinstance(payload, dict):
    error = payload.get("error") if isinstance(payload, dict) else "invalid response"
    print(f"  ERROR HTTP {status}: {error}")
    record["error"] = error
    if output_path:
        with open(output_path, "a", encoding="utf-8") as handle:
            handle.write(json.dumps(record) + "\n")
    sys.exit(0)

quotes = payload.get("quotes") or []
record["request_id"] = payload.get("request_id", "")
record["best_provider"] = payload.get("best_provider", "")
record["quotes"] = [
    {
        "provider": q.get("provider", ""),
        "provider_type": q.get("provider_type", ""),
        "executable": bool(q.get("executable")),
        "fixed": bool(q.get("fixed")),
        "kyc_rating": q.get("kyc_rating", ""),
        "amount_out": q.get("amount_out", ""),
        "amount_out_usd": q.get("amount_out_usd", ""),
        "eta_seconds": q.get("eta_seconds", 0),
        "fees": q.get("fees", {}),
    }
    for q in quotes
]

def as_decimal(value):
    try:
        return Decimal(str(value))
    except (InvalidOperation, ValueError):
        return None

executable = []
for quote in quotes:
    if not quote.get("executable"):
        continue
    parsed = as_decimal(quote.get("amount_out"))
    if parsed is None:
        continue
    executable.append((parsed, quote))

if not executable:
    warnings = payload.get("warnings") or []
    suffix = f" ({'; '.join(warnings)})" if warnings else ""
    print(f"  no executable quotes{suffix}")
    if output_path:
        with open(output_path, "a", encoding="utf-8") as handle:
            handle.write(json.dumps(record) + "\n")
    sys.exit(0)

executable.sort(key=lambda item: item[0], reverse=True)
best_amount, best_quote = executable[0]
worst_amount = executable[-1][0]
spread = best_amount - worst_amount
spread_pct = (spread / best_amount * Decimal(100)) if best_amount > 0 else Decimal(0)

print(
    f"  best: {best_quote.get('provider')} {best_quote.get('amount_out')} {to_token}"
    f" | spread: {spread.normalize()} ({spread_pct:.2f}%)"
    f" | executable: {len(executable)}/{len(quotes)}"
)
for parsed, quote in executable:
    eta = quote.get("eta_seconds", 0)
    print(
        f"    {quote.get('provider', 'unknown'):<14}"
        f" {quote.get('amount_out', ''):>18} {to_token:<6}"
        f" eta={eta:>6}s"
    )
for quote in quotes:
    if quote.get("executable"):
        continue
    print(f"    {quote.get('provider', 'unknown'):<14} (non-executable)")

record["best_provider"] = best_quote.get("provider", "")
record["best_amount_out"] = best_quote.get("amount_out", "")
record["worst_amount_out"] = executable[-1][1].get("amount_out", "")
record["spread"] = str(spread.normalize())
record["spread_percent"] = f"{spread_pct:.2f}"
if output_path:
    with open(output_path, "a", encoding="utf-8") as handle:
        handle.write(json.dumps(record) + "\n")
PY
}

show_stats() {
  local from_chain="$1" from_token="$2" to_chain="$3" to_token="$4" source="${5:-wallet}"
  local stats_file="$TMP_DIR/stats.json"
  local stats_url="$BASE_URL/v1/quotes/stats?from_chain_id=$from_chain&to_chain_id=$to_chain&from_token=$from_token&to_token=$to_token"
  if [[ "$source" == "direct" ]]; then
    stats_url="$stats_url&source=direct"
  else
    stats_url="$stats_url&source=wallet"
  fi
  curl -sS --max-time "$TIMEOUT_SECONDS" -o "$stats_file" "$stats_url" >/dev/null 2>&1 || return 0
  python3 - "$stats_file" "$source" <<'PY'
import json, sys

try:
    with open(sys.argv[1], encoding="utf-8") as handle:
        payload = json.load(handle)
except Exception:
    sys.exit(0)
source = sys.argv[2]
summary = payload.get("summary") or {}
providers = payload.get("providers") or []
if not summary.get("samples"):
    print(f"  {source} history: no recorded snapshots for this route yet")
    sys.exit(0)
print(
    f"  {source} history: samples={summary.get('samples')}"
    f" avg_spread={summary.get('average_spread', '-')}"
    f" avg_spread_pct={summary.get('average_spread_percent', '-')}%"
)
for provider in providers:
    print(
        f"    {provider.get('provider', 'unknown'):<14}"
        f" wins={provider.get('wins', 0):<3}"
        f" win_rate={provider.get('win_rate', '0')}%"
        f" avg_out={provider.get('average_amount_out', '-')}"
        f" eta={provider.get('average_eta_seconds', '-')}s"
    )
PY
}

echo "SwapMesh quote benchmark: $BASE_URL (iterations=$ITERATIONS)"
if [[ -n "$OUTPUT" ]]; then
  echo "Appending normalized results to $OUTPUT"
fi

for ((iteration = 1; iteration <= ITERATIONS; iteration++)); do
  for route in "${ROUTES_ARR[@]}"; do
    IFS='|' read -r FROM_CHAIN FROM_TOKEN TO_CHAIN TO_TOKEN AMOUNT <<< "$route"
    if [[ -z "${AMOUNT:-}" ]]; then
      echo "quote-benchmark: skipping malformed route: $route" >&2
      continue
    fi
    write_body "$FROM_CHAIN" "$FROM_TOKEN" "$TO_CHAIN" "$TO_TOKEN" "$AMOUNT"
    response="$(curl -sS --max-time "$TIMEOUT_SECONDS" -o "$RESP_FILE" -w '%{http_code} %{time_total}' \
      -H 'Content-Type: application/json' -X POST --data-binary @"$BODY_FILE" \
      "$BASE_URL/v1/quotes" || echo "000 0")"
    read -r STATUS DURATION <<< "$response"
    render_result "$STATUS" "$DURATION" "$FROM_CHAIN" "$FROM_TOKEN" "$TO_CHAIN" "$TO_TOKEN" "$AMOUNT" "wallet"
    if [[ "${SHOW_STATS:-0}" == "1" ]]; then
      show_stats "$FROM_CHAIN" "$FROM_TOKEN" "$TO_CHAIN" "$TO_TOKEN" "wallet"
    fi
    if [[ "${DIRECT:-1}" != "0" ]]; then
      write_direct_body "$FROM_CHAIN" "$FROM_TOKEN" "$TO_CHAIN" "$TO_TOKEN" "$AMOUNT"
      response="$(curl -sS --max-time "$TIMEOUT_SECONDS" -o "$RESP_FILE" -w '%{http_code} %{time_total}' \
        -H 'Content-Type: application/json' -X POST --data-binary @"$BODY_FILE" \
        "$BASE_URL/v1/direct/quotes" || echo "000 0")"
      read -r STATUS DURATION <<< "$response"
      render_result "$STATUS" "$DURATION" "$FROM_CHAIN" "$FROM_TOKEN" "$TO_CHAIN" "$TO_TOKEN" "$AMOUNT" "direct"
      if [[ "${SHOW_STATS:-0}" == "1" ]]; then
        show_stats "$FROM_CHAIN" "$FROM_TOKEN" "$TO_CHAIN" "$TO_TOKEN" "direct"
      fi
    fi
  done
done
