#!/usr/bin/env bash
set -euo pipefail

BASE_URL="${BASE_URL:-${1:-}}"
if [[ -z "$BASE_URL" ]]; then
  cat >&2 <<'USAGE'
Usage: BASE_URL=https://swap.example.com [options] ./scripts/preflight.sh

Options (environment variables):
  ADMIN_TOKEN                    Also verify /api/v1/usage and /api/v1/admin/api-keys.
  EXPECTED_SITE_URL              Require robots.txt and sitemap.xml to contain this URL.
  EXPECT_EMBED_FRAME_ANCESTORS   Require the /embed CSP to contain "frame-ancestors <value>".
  EXPECT_HSTS=0                  Skip the Strict-Transport-Security check (local runs).
USAGE
  exit 2
fi
BASE_URL="${BASE_URL%/}"

for cmd in curl awk tr grep mktemp; do
  if ! command -v "$cmd" >/dev/null 2>&1; then
    echo "preflight: missing required command: $cmd" >&2
    exit 2
  fi
done

TMP_DIR="$(mktemp -d "${TMPDIR:-/tmp}/swap-preflight.XXXXXX")"
trap 'rm -rf "$TMP_DIR"' EXIT

BODY_FILE="$TMP_DIR/body"
HEADER_FILE="$TMP_DIR/headers"
STATUS=""
CHECKS=0
FAILURES=0

pass() {
  CHECKS=$((CHECKS + 1))
  printf '  ok   %s\n' "$1"
}

fail() {
  CHECKS=$((CHECKS + 1))
  FAILURES=$((FAILURES + 1))
  printf '  FAIL %s\n' "$1" >&2
}

skip() {
  printf '  skip %s\n' "$1"
}

fetch() {
  local path="$1"
  shift
  STATUS="$(curl -sS --max-time 20 -D "$HEADER_FILE" -o "$BODY_FILE" -w '%{http_code}' "$@" "$BASE_URL$path" || true)"
  if [[ -z "$STATUS" ]]; then
    STATUS="000"
  fi
}

expect_status() {
  local label="$1"
  local expected="$2"
  if [[ "$STATUS" == "$expected" ]]; then
    pass "$label ($STATUS)"
  else
    fail "$label: expected HTTP $expected, got $STATUS"
  fi
}

expect_body() {
  local label="$1"
  local needle="$2"
  if grep -Fq -- "$needle" "$BODY_FILE"; then
    pass "$label"
  else
    fail "$label: response body missing \"$needle\""
  fi
}

header_value() {
  local wanted
  wanted="$(printf '%s' "$1" | tr '[:upper:]' '[:lower:]')"
  tr -d '\r' < "$HEADER_FILE" | awk -v wanted="$wanted" '
    {
      pos = index($0, ":")
      if (pos > 0) {
        key = tolower(substr($0, 1, pos - 1))
        if (key == wanted) {
          value = substr($0, pos + 1)
          sub(/^[ \t]+/, "", value)
          print value
          exit
        }
      }
    }'
}

expect_header() {
  local label="$1"
  local header="$2"
  local needle="$3"
  local value value_norm needle_norm
  value="$(header_value "$header")"
  value_norm="$(printf '%s' "$value" | tr '[:upper:]' '[:lower:]')"
  needle_norm="$(printf '%s' "$needle" | tr '[:upper:]' '[:lower:]')"
  if [[ -n "$value_norm" && "$value_norm" == *"$needle_norm"* ]]; then
    pass "$label"
  else
    fail "$label: header $header missing \"$needle\" (got \"$value\")"
  fi
}

expect_header_absent() {
  local label="$1"
  local header="$2"
  local value
  value="$(header_value "$header")"
  if [[ -z "$value" ]]; then
    pass "$label"
  else
    fail "$label: unexpected header $header=\"$value\""
  fi
}

echo "Swap preflight: $BASE_URL"

fetch "/api/healthz"
expect_status "API health" 200
expect_body "API health body" "ok"

fetch "/api/v1/config"
expect_status "Public config" 200
expect_body "Public config providers" '"cross_chain_providers"'

fetch "/api/v1/chains"
expect_status "Chains" 200
expect_body "Chains payload" '"chains"'

fetch "/api/v1/providers/health"
expect_status "Provider health" 200
expect_body "Provider health payload" '"providers"'

fetch "/api/v1/providers/score"
expect_status "Provider scores" 200
expect_body "Provider scores payload" '"providers"'

fetch "/api/v1/alerts?ids=missing"
expect_status "Price alerts" 200
expect_body "Price alerts payload" '"alerts"'

fetch "/api/v1/benchmark/summary"
expect_status "Benchmark summary" 200
expect_body "Benchmark summary payload" '"totals"'

fetch "/api/v1/direct/providers"
expect_status "Direct providers" 200
expect_body "Direct providers payload" '"providers"'

fetch "/api/v1/quotes/trend?from_chain_id=bitcoin&to_chain_id=tron&from_token=BTC&to_token=USDT"
expect_status "Quote trend" 200
expect_body "Quote trend payload" '"points"'

fetch "/api/v1/quotes/compare"
expect_status "Quote compare" 200
expect_body "Quote compare payload" '"pairs"'

fetch "/"
expect_status "Home page" 200
expect_body "Home positioning" "Why open SwapMesh instead of your wallet?"
expect_header "Home X-Frame-Options" "x-frame-options" "DENY"
expect_header "Home X-Content-Type-Options" "x-content-type-options" "nosniff"
expect_header "Home Referrer-Policy" "referrer-policy" "strict-origin-when-cross-origin"
expect_header "Home CSP default-src" "content-security-policy" "default-src 'self'"
expect_header "Home CSP frame-ancestors" "content-security-policy" "frame-ancestors 'none'"
expect_header "Home CSP object-src" "content-security-policy" "object-src 'none'"
expect_header_absent "Home X-Powered-By" "x-powered-by"
if [[ "${EXPECT_HSTS:-1}" == "1" ]]; then
  expect_header "Home HSTS" "strict-transport-security" "max-age="
else
  skip "Home HSTS (EXPECT_HSTS=0)"
fi

fetch "/zh"
expect_status "Chinese home page" 200
expect_body "Chinese home lang" 'lang="zh-Hans"'
expect_body "Chinese home positioning" "热门兑换路线"
expect_body "Chinese home hreflang" 'hrefLang="zh-Hans"'

fetch "/zh/direct"
expect_status "Chinese direct swap page" 200
expect_body "Chinese direct swap heading" "无需钱包的直接兑换"
expect_body "Chinese direct swap hreflang" 'hrefLang="zh-Hans"'

fetch "/zh/swap"
expect_status "Chinese swap routes index" 200
expect_body "Chinese swap routes index payload" "币种兑换路线"

fetch "/zh/swap/btc-to-usdt"
expect_status "Chinese swap pair page" 200
expect_body "Chinese swap pair heading" "将 BTC 兑换为 USDT"
expect_body "Chinese swap pair hreflang" 'hrefLang="zh-Hans"'

fetch "/zh/bridge"
expect_status "Chinese bridge routes index" 200
expect_body "Chinese bridge routes index payload" "跨链桥路线"

fetch "/zh/bridge/ethereum-to-solana"
expect_status "Chinese bridge route page" 200
expect_body "Chinese bridge route heading" "Ethereum 到 Solana 跨链桥"
expect_body "Chinese bridge route hreflang" 'hrefLang="zh-Hans"'

fetch "/zh/coins"
expect_status "Chinese coin hub" 200
expect_body "Chinese coin hub payload" "按币种兑换"

fetch "/zh/coins/btc"
expect_status "Chinese coin page" 200
expect_body "Chinese coin page heading" "跨链兑换比特币"

fetch "/zh/benchmark"
expect_status "Chinese benchmark page" 200
expect_body "Chinese benchmark heading" "钱包 vs SwapMesh 比价基准"

fetch "/zh/providers"
expect_status "Chinese provider directory" 200
expect_body "Chinese provider directory payload" "数字货币兑换服务商"

fetch "/zh/providers/lifi"
expect_status "Chinese provider profile" 200
expect_body "Chinese provider profile heading" "LI.FI 服务商档案"

fetch "/zh/rates"
expect_status "Chinese rates page" 200
expect_body "Chinese rates heading" "兑换报价走势"

fetch "/zh/compare"
expect_status "Chinese compare page" 200
expect_body "Chinese compare heading" "比价。选路。兑换。"

fetch "/zh/direct/order/preflight-probe"
expect_status "Chinese direct order tracker" 200
expect_body "Chinese direct order tracker heading" "直转订单跟踪"

fetch "/swap"
expect_status "Swap routes index" 200
expect_body "Swap routes index payload" "Crypto swap routes"

fetch "/swap/btc-to-usdt"
expect_status "Swap pair page" 200
expect_body "Swap pair page heading" "Swap BTC to USDT"

fetch "/swap/btc-to-ltc"
expect_status "Litecoin swap pair page" 200
expect_body "Litecoin swap pair heading" "Swap BTC to LTC"

fetch "/swap/usdt-to-ton"
expect_status "TON swap pair page" 200
expect_body "TON swap pair heading" "Swap USDT to TON"

fetch "/bridge"
expect_status "Bridge routes index" 200
expect_body "Bridge routes index payload" "Crypto bridge routes"

fetch "/bridge/ethereum-to-solana"
expect_status "Bridge route page" 200
expect_body "Bridge route page heading" "Ethereum to Solana bridge"

fetch "/bridge/tron-to-ton"
expect_status "TON bridge route page" 200
expect_body "TON bridge route heading" "Tron to TON bridge"

fetch "/providers"
expect_status "Providers page" 200
expect_body "Providers page heading" "Crypto exchange providers"

fetch "/providers/lifi"
expect_status "LI.FI provider page" 200
expect_body "LI.FI provider page heading" "LI.FI provider profile"

fetch "/providers/changenow"
expect_status "ChangeNOW provider page" 200
expect_body "ChangeNOW provider page heading" "ChangeNOW provider profile"

fetch "/providers/thorchain"
expect_status "THORChain provider page" 200
expect_body "THORChain provider page heading" "THORChain provider profile"

fetch "/rates"
expect_status "Rates page" 200
expect_body "Rates page heading" "Crypto swap rates"

fetch "/compare"
expect_status "Compare page" 200
expect_body "Compare page heading" "Compare. Route. Swap."

fetch "/benchmark"
expect_status "Benchmark page" 200
expect_body "Benchmark page heading" "Wallet vs SwapMesh benchmark"
expect_body "Benchmark comparator" "Compare your wallet quote"

fetch "/developers"
expect_status "Developers page" 200
expect_body "Developers page heading" "Developer API"

fetch "/direct"
expect_status "Direct swap page" 200
expect_body "Direct swap page heading" "Direct swap without a wallet"

fetch "/admin"
expect_status "Admin page" 200
expect_header "Admin X-Frame-Options" "x-frame-options" "DENY"

fetch "/embed"
expect_status "Embed page" 200
expect_header "Embed CSP" "content-security-policy" "frame-ancestors"
expect_header "Embed CSP default-src" "content-security-policy" "default-src 'self'"
expect_header_absent "Embed X-Frame-Options" "x-frame-options"
if [[ -n "${EXPECT_EMBED_FRAME_ANCESTORS:-}" ]]; then
  expect_header "Embed CSP policy" "content-security-policy" "frame-ancestors ${EXPECT_EMBED_FRAME_ANCESTORS}"
fi

fetch "/embed.js"
expect_status "Embed SDK" 200
expect_header "Embed SDK CORP" "cross-origin-resource-policy" "cross-origin"
expect_body "Embed SDK payload" "SwapEmbed"

fetch "/openapi.yaml"
expect_status "OpenAPI document" 200
expect_body "OpenAPI payload" "openapi:"

fetch "/robots.txt"
expect_status "robots.txt" 200
expect_body "robots.txt disallow admin" "/admin"
if [[ -n "${EXPECTED_SITE_URL:-}" ]]; then
  expect_body "robots.txt site URL" "${EXPECTED_SITE_URL%/}"
fi

fetch "/sitemap.xml"
expect_status "sitemap.xml" 200
expect_body "sitemap xml" "<urlset"
expect_body "sitemap swap routes" "/swap/btc-to-usdt"
expect_body "sitemap Litecoin routes" "/swap/btc-to-ltc"
expect_body "sitemap TON routes" "/swap/usdt-to-ton"
expect_body "sitemap bridge routes" "/bridge/ethereum-to-solana"
expect_body "sitemap provider profiles" "/providers/changenow"
expect_body "sitemap coin pages" "/coins/btc"
expect_body "sitemap long-tail swap routes" "/swap/sol-to-btc"
expect_body "sitemap EVM chain bridges" "/bridge/ethereum-to-bsc"
expect_body "sitemap benchmark" "/benchmark"
expect_body "sitemap Chinese pages" "/zh/direct"
expect_body "sitemap Chinese swap routes" "/zh/swap/btc-to-usdt"
expect_body "sitemap Chinese bridge routes" "/zh/bridge/ethereum-to-solana"
expect_body "sitemap Chinese coin pages" "/zh/coins/btc"
expect_body "sitemap Chinese benchmark" "/zh/benchmark"
expect_body "sitemap Chinese provider profiles" "/zh/providers/lifi"
expect_body "sitemap Chinese rates page" "/zh/rates"
expect_body "sitemap Chinese compare page" "/zh/compare"
if [[ -n "${EXPECTED_SITE_URL:-}" ]]; then
  expect_body "sitemap site URL" "${EXPECTED_SITE_URL%/}"
fi

fetch "/metrics"
if [[ "$STATUS" == "404" ]]; then
  pass "metrics hidden externally (404)"
else
  fail "metrics should not be public: expected HTTP 404, got $STATUS"
fi

if [[ -n "${ADMIN_TOKEN:-}" ]]; then
  fetch "/api/v1/usage" -H "X-Admin-Token: $ADMIN_TOKEN"
  expect_status "Admin usage" 200
  expect_body "Admin usage payload" '"keys"'

  fetch "/api/v1/admin/api-keys" -H "X-Admin-Token: $ADMIN_TOKEN"
  expect_status "Admin API keys" 200
  expect_body "Admin API keys payload" '"keys"'
else
  skip "Admin endpoint checks (ADMIN_TOKEN not set)"
fi

echo
if (( FAILURES > 0 )); then
  echo "Preflight failed: $FAILURES of $CHECKS checks failed." >&2
  exit 1
fi
echo "Preflight passed: $CHECKS checks."
