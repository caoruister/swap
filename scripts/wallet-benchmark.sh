#!/usr/bin/env bash
# Captures wallet-vs-SwapMesh quote benchmarks for the same pair, amount and
# time. Samples contain no wallet addresses or user identifiers.
#
# Discovery mode (default): prints SwapMesh best wallet/direct outputs for the
# P0 route matrix.
#   BASE_URL=https://swapmesh.best/api ./scripts/wallet-benchmark.sh
#
# Capture mode: records one or more wallet quotes for one route, fetches the
# current SwapMesh best wallet/direct quotes, and optionally submits each
# sample to the admin benchmark API.
#   BASE_URL=https://swapmesh.best/api \
#   WALLET_ROUTE='bitcoin|BTC|tron|USDT|0.1' \
#   WALLET_QUOTES='okx=9842.5,metamask=9800' \
#   ADMIN_TOKEN=... SUBMIT=1 ./scripts/wallet-benchmark.sh
#
# Options (environment variables):
#   ROUTES          Semicolon-separated routes for discovery mode:
#                   from_chain_id|from_token|to_chain_id|to_token|amount
#   WALLET_ROUTE    Single route for capture mode (same format as ROUTES entries).
#   WALLET_QUOTES   Comma-separated wallet=amount_out quotes for WALLET_ROUTE.
#   WALLET          Optional alternative with WALLET_AMOUNT_OUT for one sample.
#   ADMIN_TOKEN     Admin token used when SUBMIT=1.
#   SUBMIT          1 posts capture-mode samples to /v1/admin/benchmark/samples.
#   OUTPUT          Append capture-mode sample JSON lines to this file.
#   TIMEOUT_SECONDS curl timeout per request (default 45).
set -euo pipefail

BASE_URL="${BASE_URL:-${1:-http://127.0.0.1:8081}}"
BASE_URL="${BASE_URL%/}"
TIMEOUT_SECONDS="${TIMEOUT_SECONDS:-45}"
OUTPUT="${OUTPUT:-}"
SUBMIT="${SUBMIT:-0}"
ADMIN_TOKEN="${ADMIN_TOKEN:-}"

for cmd in curl python3 mktemp; do
  if ! command -v "$cmd" >/dev/null 2>&1; then
    echo "wallet-benchmark: missing required command: $cmd" >&2
    exit 2
  fi
done
if [[ "$SUBMIT" == "1" && -z "$ADMIN_TOKEN" ]]; then
  echo "wallet-benchmark: ADMIN_TOKEN is required when SUBMIT=1" >&2
  exit 2
fi

TMP_DIR="$(mktemp -d "${TMPDIR:-/tmp}/swap-wallet-benchmark.XXXXXX")"
trap 'rm -rf "$TMP_DIR"' EXIT

DEFAULT_ROUTES=(
  "bitcoin|BTC|tron|USDT|0.1"
  "tron|USDT|bitcoin|BTC|100"
  "eip155:1|ETH|bitcoin|BTC|1"
  "tron|USDT|solana|USDC|100"
  "bitcoin|BTC|ton|TON|0.1"
  "bitcoin|BTC|litecoin|LTC|0.1"
)

if [[ -n "${ROUTES:-}" ]]; then
  IFS=';' read -r -a ROUTES_ARR <<< "$ROUTES"
else
  ROUTES_ARR=("${DEFAULT_ROUTES[@]}")
fi

write_body() {
  local out="$1" from_chain="$2" from_token="$3" to_chain="$4" to_token="$5" amount="$6" source="$7"
  python3 - "$out" "$from_chain" "$from_token" "$to_chain" "$to_token" "$amount" "$source" <<'PY'
import json, sys

path, from_chain, from_token, to_chain, to_token, amount, source = sys.argv[1:8]
payload = {
    "from_chain_id": from_chain,
    "to_chain_id": to_chain,
    "from_token": from_token,
    "to_token": to_token,
    "amount": amount,
}
if source == "wallet":
    payload["side"] = "exact_in"
    payload["slippage"] = 0.5
with open(path, "w", encoding="utf-8") as handle:
    json.dump(payload, handle)
PY
}

# fetch_best <wallet|direct> <route> <output.json>
# Writes {"amount_out":"...","provider":"..."} for the best executable quote,
# or {} when no executable quote is available.
fetch_best() {
  local kind="$1" route="$2" outfile="$3"
  local from_chain from_token to_chain to_token amount
  IFS='|' read -r from_chain from_token to_chain to_token amount <<< "$route"
  if [[ -z "${amount:-}" ]]; then
    echo "wallet-benchmark: malformed route: $route" >&2
    echo '{}' > "$outfile"
    return 0
  fi
  local body="$TMP_DIR/body.json"
  local resp="$TMP_DIR/response.json"
  write_body "$body" "$from_chain" "$from_token" "$to_chain" "$to_token" "$amount" "$kind"
  local endpoint="/v1/quotes"
  if [[ "$kind" == "direct" ]]; then
    endpoint="/v1/direct/quotes"
  fi
  local status
  status="$(curl -sS --max-time "$TIMEOUT_SECONDS" -o "$resp" -w '%{http_code}' \
    -H 'Content-Type: application/json' -X POST --data-binary @"$body" \
    "$BASE_URL$endpoint" || echo "000")"
  python3 - "$resp" "$status" "$outfile" <<'PY'
import json, sys
from decimal import Decimal, InvalidOperation

resp_path, status, outfile = sys.argv[1:4]
result = {}
if status == "200":
    try:
        with open(resp_path, encoding="utf-8") as handle:
            payload = json.load(handle)
    except Exception:
        payload = None
    if isinstance(payload, dict):
        best = None
        for quote in payload.get("quotes") or []:
            if not quote.get("executable"):
                continue
            try:
                amount = Decimal(str(quote.get("amount_out", "")))
            except (InvalidOperation, ValueError):
                continue
            if best is None or amount > best[0]:
                best = (amount, quote)
        if best is not None:
            result = {
                "amount_out": str(best[1].get("amount_out", "")),
                "provider": str(best[1].get("provider", "")),
            }
with open(outfile, "w", encoding="utf-8") as handle:
    json.dump(result, handle)
PY
}

print_route_result() {
  local route="$1" wallet_file="$2" direct_file="$3"
  python3 - "$route" "$wallet_file" "$direct_file" <<'PY'
import json, sys
from decimal import Decimal, InvalidOperation

route, wallet_path, direct_path = sys.argv[1:4]
parts = route.split("|")
if len(parts) != 5:
    print(f"  malformed route: {route}")
    sys.exit(0)
from_chain, from_token, to_chain, to_token, amount = parts
with open(wallet_path, encoding="utf-8") as handle:
    wallet = json.load(handle)
with open(direct_path, encoding="utf-8") as handle:
    direct = json.load(handle)

def fmt(item):
    if not item.get("amount_out"):
        return "—"
    return f"{item.get('amount_out')} {to_token} via {item.get('provider') or 'unknown'}"

print(f"[{from_token} ({from_chain}) -> {to_token} ({to_chain}) amount {amount}]")
print(f"  SwapMesh wallet best: {fmt(wallet)}")
print(f"  SwapMesh direct best: {fmt(direct)}")
best = None
for item in (wallet, direct):
    if not item.get("amount_out"):
        continue
    try:
        value = Decimal(str(item["amount_out"]))
    except (InvalidOperation, ValueError):
        continue
    if best is None or value > best[0]:
        best = (value, item)
if best is not None:
    print(f"  SwapMesh best overall: {best[1].get('amount_out')} {to_token} via {best[1].get('provider') or 'unknown'}")
PY
}

if [[ -n "${WALLET_QUOTES:-}" || -n "${WALLET:-}" ]]; then
  if [[ -z "${WALLET_QUOTES:-}" ]]; then
    if [[ -z "${WALLET_AMOUNT_OUT:-}" ]]; then
      echo "wallet-benchmark: WALLET requires WALLET_AMOUNT_OUT when WALLET_QUOTES is empty" >&2
      exit 2
    fi
    WALLET_QUOTES="${WALLET}=${WALLET_AMOUNT_OUT}"
  fi
  ROUTE="${WALLET_ROUTE:-}"
  if [[ -z "$ROUTE" ]]; then
    if [[ "${#ROUTES_ARR[@]}" -eq 1 ]]; then
      ROUTE="${ROUTES_ARR[0]}"
    else
      echo "wallet-benchmark: set WALLET_ROUTE for capture mode (or provide exactly one ROUTES entry)" >&2
      exit 2
    fi
  fi
  IFS='|' read -r FROM_CHAIN FROM_TOKEN TO_CHAIN TO_TOKEN AMOUNT <<< "$ROUTE"
  if [[ -z "${AMOUNT:-}" ]]; then
    echo "wallet-benchmark: malformed WALLET_ROUTE: $ROUTE" >&2
    exit 2
  fi
  WALLET_BEST="$TMP_DIR/wallet-best.json"
  DIRECT_BEST="$TMP_DIR/direct-best.json"
  fetch_best wallet "$ROUTE" "$WALLET_BEST"
  fetch_best direct "$ROUTE" "$DIRECT_BEST"
  if [[ "${SHOW_BEST:-1}" != "0" ]]; then
    print_route_result "$ROUTE" "$WALLET_BEST" "$DIRECT_BEST"
  fi

  QUOTES_FILE="$TMP_DIR/wallet-quotes.tsv"
  python3 - "$WALLET_QUOTES" > "$QUOTES_FILE" <<'PY'
import sys
raw = sys.argv[1]
for part in raw.split(","):
    part = part.strip()
    if not part:
        continue
    label, sep, amount = part.partition("=")
    if not sep or not label.strip() or not amount.strip():
        raise SystemExit(f"invalid WALLET_QUOTES entry: {part!r}; expected wallet=amount")
    print(f"{label.strip()}\t{amount.strip()}")
PY
  while IFS=$'\t' read -r WALLET_LABEL WALLET_AMOUNT_OUT; do
    SAMPLE_FILE="$TMP_DIR/sample.json"
    python3 - "$SAMPLE_FILE" "$ROUTE" "$WALLET_LABEL" "$WALLET_AMOUNT_OUT" "$WALLET_BEST" "$DIRECT_BEST" <<'PY'
import json, sys
from decimal import Decimal, InvalidOperation

sample_path, route, wallet, wallet_amount, wallet_best_path, direct_best_path = sys.argv[1:7]
from_chain, from_token, to_chain, to_token, amount = route.split("|")
with open(wallet_best_path, encoding="utf-8") as handle:
    wallet_best = json.load(handle)
with open(direct_best_path, encoding="utf-8") as handle:
    direct_best = json.load(handle)

try:
    if Decimal(str(wallet_amount)) <= 0:
        raise InvalidOperation
except (InvalidOperation, ValueError):
    raise SystemExit(f"invalid wallet amount_out: {wallet_amount}")

payload = {
    "wallet": wallet,
    "from_chain_id": from_chain,
    "from_token": from_token,
    "to_chain_id": to_chain,
    "to_token": to_token,
    "amount": amount,
    "wallet_amount_out": str(wallet_amount),
    "method": "script",
}
if wallet_best.get("amount_out"):
    payload["swapmesh_wallet_amount_out"] = str(wallet_best["amount_out"])
    payload["swapmesh_wallet_provider"] = str(wallet_best.get("provider", ""))
if direct_best.get("amount_out"):
    payload["swapmesh_direct_amount_out"] = str(direct_best["amount_out"])
    payload["swapmesh_direct_provider"] = str(direct_best.get("provider", ""))
with open(sample_path, "w", encoding="utf-8") as handle:
    json.dump(payload, handle)
PY
    if [[ -z "${SAMPLE_FILE:-}" || ! -f "$SAMPLE_FILE" ]]; then
      echo "wallet-benchmark: failed to build sample" >&2
      exit 1
    fi
    if [[ -n "$OUTPUT" ]]; then
      cat "$SAMPLE_FILE" >> "$OUTPUT"
      printf '\n' >> "$OUTPUT"
    fi
    if [[ "$SUBMIT" == "1" ]]; then
      RESP="$TMP_DIR/submit.json"
      STATUS="$(curl -sS --max-time "$TIMEOUT_SECONDS" -o "$RESP" -w '%{http_code}' \
        -H "X-Admin-Token: $ADMIN_TOKEN" -H 'Content-Type: application/json' \
        -X POST --data-binary @"$SAMPLE_FILE" \
        "$BASE_URL/v1/admin/benchmark/samples" || echo "000")"
      if [[ "$STATUS" != "201" ]]; then
        echo "wallet-benchmark: submit failed HTTP $STATUS: $(cat "$RESP")" >&2
        exit 1
      fi
      echo "  stored sample: $(python3 -c 'import json,sys; d=json.load(open(sys.argv[1])); print(d.get("sample",{}).get("id",""))' "$RESP")"
    else
      echo "  captured sample: $(cat "$SAMPLE_FILE")"
    fi
  done < "$QUOTES_FILE"
  if [[ "$SUBMIT" != "1" ]]; then
    echo "Set SUBMIT=1 ADMIN_TOKEN=... to store samples in SwapMesh."
  fi
  exit 0
fi

echo "SwapMesh wallet benchmark matrix: $BASE_URL"
for route in "${ROUTES_ARR[@]}"; do
  WALLET_BEST="$TMP_DIR/wallet-best.json"
  DIRECT_BEST="$TMP_DIR/direct-best.json"
  fetch_best wallet "$route" "$WALLET_BEST"
  fetch_best direct "$route" "$DIRECT_BEST"
  print_route_result "$route" "$WALLET_BEST" "$DIRECT_BEST"
done
echo
echo "Capture a wallet quote with:"
echo "  WALLET_ROUTE='bitcoin|BTC|tron|USDT|0.1' WALLET_QUOTES='okx=9842.5' ADMIN_TOKEN=... SUBMIT=1 $0"
