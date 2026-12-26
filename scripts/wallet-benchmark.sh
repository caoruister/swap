#!/usr/bin/env bash
# Captures wallet-vs-SwapMesh quote benchmarks for the same pair, amount and
# time. Samples contain no wallet addresses or user identifiers.
#
# Discovery mode (default): prints SwapMesh best wallet/direct outputs for the
# benchmark route matrix.
#   BASE_URL=https://swapmesh.best/api ./scripts/wallet-benchmark.sh
#
# Worksheet mode: writes a pipe-delimited capture template (one row per route,
# amount tier and wallet). A tester fills wallet_amount_out with the output
# their wallet displays, then imports the file with BATCH_FILE.
#   WORKSHEET_FILE=wallet-benchmark.tsv ./scripts/wallet-benchmark.sh
#
# Batch import mode: submits every filled worksheet row. Rows with an empty
# wallet_amount_out column are skipped, so partially filled worksheets work.
#   BASE_URL=https://swapmesh.best/api BATCH_FILE=wallet-benchmark.tsv \
#   ADMIN_TOKEN=... SUBMIT=1 ./scripts/wallet-benchmark.sh
#
# Capture mode: records one or more wallet quotes for one route, fetches the
# current SwapMesh best wallet/direct quotes, and optionally submits each
# sample to the admin benchmark API.
#   BASE_URL=https://swapmesh.best/api \
#   WALLET_ROUTE='bitcoin|BTC|tron|USDT|0.1' \
#   WALLET_QUOTES='okx=9842.5,metamask=9800' \
#   ADMIN_TOKEN=... SUBMIT=1 ./scripts/wallet-benchmark.sh
#
# Summary mode: prints stored sample totals and progress toward BENCHMARK_TARGET.
#   BASE_URL=https://swapmesh.best/api SUMMARY=1 ./scripts/wallet-benchmark.sh
#
# Options (environment variables):
#   ROUTES            Semicolon-separated routes for discovery/worksheet modes:
#                     from_chain_id|from_token|to_chain_id|to_token|amount
#   WALLET_ROUTE      Single route for capture mode (same format as ROUTES entries).
#   WALLET_QUOTES     Comma-separated wallet=amount_out quotes for WALLET_ROUTE.
#   WALLET            Optional alternative with WALLET_AMOUNT_OUT for one sample.
#   WORKSHEET_FILE    Write a capture worksheet TSV to this path.
#   WORK_WALLETS      Comma-separated wallet labels for WORKSHEET_FILE (default:
#                     okx,metamask,trust,phantom).
#   WORK_MULTIPLIERS  Comma-separated amount multipliers for WORKSHEET_FILE
#                     (default: 0.25,0.5,1,2).
#   OVERWRITE         1 allows WORKSHEET_FILE to replace an existing file.
#   BATCH_FILE        Import filled worksheet rows from this TSV path.
#   SUMMARY           1 prints stored benchmark totals and progress.
#   BENCHMARK_TARGET  Sample goal used by SUMMARY (default 100).
#   ADMIN_TOKEN       Admin token used when SUBMIT=1.
#   SUBMIT            1 posts captured samples to /v1/admin/benchmark/samples.
#   OUTPUT            Append captured sample JSON lines to this file.
#   TIMEOUT_SECONDS   curl timeout per request (default 45).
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
  "eip155:1|ETH|eip155:1|USDC|1"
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

# capture_sample <wallet> <route> <wallet_amount_out> [method]
# Fetches SwapMesh best quotes for the route, builds one benchmark sample and
# either appends it to OUTPUT and/or posts it to the admin benchmark API.
capture_sample() {
  local wallet_label="$1" route="$2" wallet_amount_out="$3" method="${4:-script}"
  local from_chain from_token to_chain to_token amount
  IFS='|' read -r from_chain from_token to_chain to_token amount <<< "$route"
  if [[ -z "${amount:-}" ]]; then
    echo "wallet-benchmark: malformed route: $route" >&2
    return 1
  fi
  if [[ -z "$wallet_label" || -z "$wallet_amount_out" ]]; then
    echo "wallet-benchmark: wallet and wallet_amount_out are required" >&2
    return 1
  fi
  local work_dir wallet_best direct_best sample_file
  work_dir="$(mktemp -d "$TMP_DIR/capture.XXXXXX")"
  wallet_best="$work_dir/wallet-best.json"
  direct_best="$work_dir/direct-best.json"
  sample_file="$work_dir/sample.json"
  fetch_best wallet "$route" "$wallet_best"
  fetch_best direct "$route" "$direct_best"
  if ! python3 - "$sample_file" "$wallet_label" "$route" "$wallet_amount_out" "$wallet_best" "$direct_best" "$method" <<'PY'
import json, sys
from decimal import Decimal, InvalidOperation

sample_path, wallet, route, wallet_amount, wallet_best_path, direct_best_path, method = sys.argv[1:8]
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
    "method": method or "script",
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
  then
    echo "wallet-benchmark: failed to build sample for $wallet_label $route" >&2
    return 1
  fi
  if [[ -z "$sample_file" || ! -f "$sample_file" ]]; then
    echo "wallet-benchmark: failed to build sample for $wallet_label $route" >&2
    return 1
  fi
  if [[ -n "$OUTPUT" ]]; then
    cat "$sample_file" >> "$OUTPUT"
    printf '\n' >> "$OUTPUT"
  fi
  if [[ "$SUBMIT" == "1" ]]; then
    local resp status stored
    resp="$work_dir/submit.json"
    status="$(curl -sS --max-time "$TIMEOUT_SECONDS" -o "$resp" -w '%{http_code}' \
      -H "X-Admin-Token: $ADMIN_TOKEN" -H 'Content-Type: application/json' \
      -X POST --data-binary @"$sample_file" \
      "$BASE_URL/v1/admin/benchmark/samples" || echo "000")"
    if [[ "$status" != "201" ]]; then
      echo "wallet-benchmark: submit failed HTTP $status for $wallet_label $route: $(cat "$resp" 2>/dev/null || true)" >&2
      return 1
    fi
    stored="$(python3 - "$resp" <<'PY'
import json, sys
try:
    data = json.load(open(sys.argv[1], encoding="utf-8"))
except Exception:
    data = {}
sample = data.get("sample") or {}
print(sample.get("id", ""))
PY
)"
    echo "  stored sample ${stored:-?}: $wallet_label $route wallet_out=$wallet_amount_out"
  else
    echo "  captured sample: $(cat "$sample_file")"
  fi
  return 0
}

if [[ "${SUMMARY:-0}" == "1" ]]; then
  RESP="$TMP_DIR/summary.json"
  STATUS="$(curl -sS --max-time "$TIMEOUT_SECONDS" -o "$RESP" -w '%{http_code}' \
    "$BASE_URL/v1/benchmark/summary?limit=1" || echo "000")"
  if [[ "$STATUS" != "200" ]]; then
    echo "wallet-benchmark: summary failed HTTP $STATUS: $(cat "$RESP" 2>/dev/null || true)" >&2
    exit 1
  fi
  python3 - "$RESP" "${BENCHMARK_TARGET:-100}" <<'PY'
import json, sys

data = json.load(open(sys.argv[1], encoding="utf-8"))
target = max(1, int(sys.argv[2]))
totals = data.get("totals") or {}
samples = int(totals.get("samples") or 0)
percent = min(100.0, samples / target * 100)
print(f"Benchmark samples: {samples} / {target} target ({percent:.1f}%, {max(0, target - samples)} to go)")
print(
    f"Wallets: {totals.get('wallets', 0)} · pairs: {totals.get('pairs', 0)} · "
    f"SwapMesh better: {totals.get('swapmesh_better', 0)} ({totals.get('swapmesh_better_percent', '—')}%) · "
    f"avg best diff: {totals.get('average_best_diff_percent', '—')}%"
)
wallets = data.get("wallets") or []
if wallets:
    print("By wallet:")
    for item in wallets:
        print(
            f"  {str(item.get('wallet', '?')):<10} samples={item.get('samples', 0):<4} "
            f"swapmesh_better={item.get('swapmesh_better', 0):<3} ({item.get('swapmesh_better_percent', '—')}%) "
            f"avg_best_diff={item.get('average_best_diff_percent', '—')}%"
        )
pairs = data.get("pairs") or []
print(f"Pairs covered: {len(pairs)}")
if pairs:
    print("By pair / amount:")
    for item in pairs[:40]:
        print(
            f"  {item.get('from_token', '?')}->{item.get('to_token', '?')} amount {item.get('amount', '?'):<8} "
            f"samples={item.get('samples', 0):<4} swapmesh_better={item.get('swapmesh_better', 0)}"
        )
PY
  exit 0
fi

if [[ -n "${WORKSHEET_FILE:-}" ]]; then
  if [[ -e "$WORKSHEET_FILE" && "${OVERWRITE:-0}" != "1" ]]; then
    echo "wallet-benchmark: $WORKSHEET_FILE already exists; set OVERWRITE=1 to replace it" >&2
    exit 2
  fi
  WORK_WALLETS="${WORK_WALLETS:-okx,metamask,trust,phantom}"
  WORK_MULTIPLIERS="${WORK_MULTIPLIERS:-0.25,0.5,1,2}"
  python3 - "$WORKSHEET_FILE" "$WORK_WALLETS" "$WORK_MULTIPLIERS" "${ROUTES_ARR[@]}" <<'PY'
import pathlib, sys
from decimal import Decimal, InvalidOperation

path, wallets_raw, multipliers_raw = sys.argv[1:4]
routes = sys.argv[4:]
wallets = [w.strip() for w in wallets_raw.split(",") if w.strip()]
multipliers = [m.strip() for m in multipliers_raw.split(",") if m.strip()]
if not wallets:
    raise SystemExit("wallet-benchmark: WORK_WALLETS is empty")
if not multipliers:
    raise SystemExit("wallet-benchmark: WORK_MULTIPLIERS is empty")
rows = []
for route in routes:
    parts = route.split("|")
    if len(parts) != 5:
        raise SystemExit(f"wallet-benchmark: malformed route: {route}")
    from_chain, from_token, to_chain, to_token, amount = [part.strip() for part in parts]
    try:
        base = Decimal(amount)
    except InvalidOperation:
        raise SystemExit(f"wallet-benchmark: invalid route amount: {route}")
    seen = set()
    for multiplier in multipliers:
        try:
            value = base * Decimal(multiplier)
        except InvalidOperation:
            raise SystemExit(f"wallet-benchmark: invalid multiplier: {multiplier}")
        if value <= 0:
            continue
        text = format(value.normalize(), "f")
        if "." in text:
            text = text.rstrip("0").rstrip(".")
        if text in seen:
            continue
        seen.add(text)
        for wallet in wallets:
            rows.append(f"{wallet}|{from_chain}|{from_token}|{to_chain}|{to_token}|{text}|")
lines = [
    "# SwapMesh wallet benchmark worksheet",
    "# Fill wallet_amount_out with the output your wallet displays for the same route, amount and time.",
    "# Import with: BASE_URL=https://swapmesh.best/api BATCH_FILE=<this file> ADMIN_TOKEN=... SUBMIT=1 ./scripts/wallet-benchmark.sh",
    "# wallet|from_chain|from_token|to_chain|to_token|amount|wallet_amount_out",
    *rows,
]
out_path = pathlib.Path(path)
out_path.parent.mkdir(parents=True, exist_ok=True)
out_path.write_text("\n".join(lines) + "\n", encoding="utf-8")
print(f"Wrote {len(rows)} worksheet rows to {path}")
print("Fill wallet_amount_out for captured quotes, then import with BATCH_FILE=<file> SUBMIT=1.")
PY
  exit 0
fi

if [[ -n "${BATCH_FILE:-}" ]]; then
  if [[ ! -f "$BATCH_FILE" ]]; then
    echo "wallet-benchmark: BATCH_FILE not found: $BATCH_FILE" >&2
    exit 2
  fi
  CLEAN_ROWS="$TMP_DIR/batch.tsv"
  SKIP_FILE="$TMP_DIR/batch-skip.txt"
  python3 - "$BATCH_FILE" "$CLEAN_ROWS" "$SKIP_FILE" <<'PY'
import sys

source, destination, skip_path = sys.argv[1:4]
rows, skipped = [], 0
with open(source, encoding="utf-8") as handle:
    for raw in handle:
        line = raw.strip()
        if not line or line.startswith("#"):
            continue
        parts = [part.strip() for part in line.split("|")]
        if len(parts) < 7:
            raise SystemExit(f"wallet-benchmark: expected 7 pipe-delimited columns, got: {line}")
        wallet, from_chain, from_token, to_chain, to_token, amount, wallet_amount_out = parts[:7]
        method = parts[7] if len(parts) > 7 and parts[7] else "script"
        if not wallet or not from_chain or not from_token or not to_chain or not to_token or not amount:
            raise SystemExit(f"wallet-benchmark: missing route fields: {line}")
        if not wallet_amount_out:
            skipped += 1
            continue
        route = "|".join([from_chain, from_token, to_chain, to_token, amount])
        rows.append("\t".join([wallet, route, wallet_amount_out, method]))
with open(destination, "w", encoding="utf-8") as handle:
    handle.write("\n".join(rows) + ("\n" if rows else ""))
with open(skip_path, "w", encoding="utf-8") as handle:
    handle.write(str(skipped))
PY
  SKIPPED="$(cat "$SKIP_FILE")"
  TOTAL_ROWS=0
  if [[ -s "$CLEAN_ROWS" ]]; then
    TOTAL_ROWS="$(wc -l < "$CLEAN_ROWS" | tr -d ' ')"
  fi
  echo "Wallet benchmark batch import: $TOTAL_ROWS filled rows ($SKIPPED rows without wallet_amount_out skipped)"
  SUCCEEDED=0
  FAILED=0
  while IFS=$'\t' read -r WALLET_LABEL ROUTE WALLET_AMOUNT_OUT METHOD; do
    if [[ -z "${WALLET_LABEL:-}" ]]; then
      continue
    fi
    if capture_sample "$WALLET_LABEL" "$ROUTE" "$WALLET_AMOUNT_OUT" "${METHOD:-script}"; then
      SUCCEEDED=$((SUCCEEDED + 1))
    else
      FAILED=$((FAILED + 1))
    fi
  done < "$CLEAN_ROWS"
  echo "Batch import finished: $SUCCEEDED succeeded, $FAILED failed."
  if [[ "$SUBMIT" != "1" ]]; then
    echo "Set SUBMIT=1 ADMIN_TOKEN=... to store samples in SwapMesh."
  fi
  if [[ "$FAILED" -gt 0 ]]; then
    exit 1
  fi
  exit 0
fi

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
    if [[ -z "${WALLET_LABEL:-}" ]]; then
      continue
    fi
    if ! capture_sample "$WALLET_LABEL" "$ROUTE" "$WALLET_AMOUNT_OUT" "script"; then
      exit 1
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
