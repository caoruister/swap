#!/usr/bin/env python3
"""Collect wallet quotes from wallet APIs and submit them as benchmark samples.

Two wallet quote APIs are wired in:

* MetaMask publishes the quote engine used by its extension and portfolio as a
  public API (``https://bridge.api.cx.metamask.io/getQuote``); no key is needed.
  It covers same-chain EVM swaps and MetaMask's bridge chains (BTC, EVM, TRON,
  Solana).
* OKX Web3 DEX API (``https://web3.okx.com/api/v6/dex/aggregator/quote``) is the
  quote engine behind OKX Wallet. It requires a Web3 DEX API key created on
  https://web3.okx.com/onchainos/dev-portal (OK-ACCESS-KEY /
  OK-ACCESS-SECRET-KEY / OK-ACCESS-PASSPHRASE) and covers same-chain swaps on
  OKX DEX-supported chains (for the benchmark routes: ETH->USDC and Solana
  pairs).

Each quote is converted into the human-readable destination amount and
optionally submitted to SwapMesh's admin benchmark API with the wallet label
(``metamask`` or ``okx``) and ``method: wallet_api``.

Usage:
  # dry run: print MetaMask quotes for the supported benchmark routes
  ./scripts/wallet-api-benchmark.py

  # dry run: print OKX Wallet quotes (needs a Web3 DEX API key)
  WALLETS=okx OKX_API_KEY=... OKX_SECRET_KEY=... OKX_PASSPHRASE=... \
    ./scripts/wallet-api-benchmark.py

  # store samples (wallet label: metamask, method: wallet_api)
  BASE_URL=https://swapmesh.best/api ADMIN_TOKEN=... SUBMIT=1 \
    ./scripts/wallet-api-benchmark.py

Environment:
  BASE_URL            SwapMesh API base (default http://127.0.0.1:8081)
  ADMIN_TOKEN         required when SUBMIT=1
  SUBMIT              1 stores samples via /v1/admin/benchmark/samples
  WALLETS             comma-separated wallet APIs to query (default: metamask;
                      supported: metamask, okx)
  ROUTES              semicolon-separated route specs
                      from_chain|from_token|to_chain|to_token|amount; defaults
                      to the benchmark routes
  MULTIPLIERS         comma-separated amount multipliers applied to ROUTES
                      (default: 1)
  DELAY_SECONDS       pause between wallet API calls (default 130 when MetaMask
                      is queried because its public endpoint rate-limits
                      aggressive clients, otherwise 2 for the OKX 1 RPS trial
                      tier)
  TIMEOUT_SECONDS     HTTP timeout per request (default 45)
  METAMASK_BASE_URL   override the MetaMask Bridge API base (tests)
  OKX_BASE_URL        override the OKX API base (tests)
  OKX_API_KEY         OKX Web3 DEX API key (OK-ACCESS-KEY)
  OKX_SECRET_KEY      OKX Web3 DEX API secret (OK-ACCESS-SECRET-KEY)
  OKX_PASSPHRASE      OKX Web3 DEX API passphrase (OK-ACCESS-PASSPHRASE)
"""

from __future__ import annotations

import base64
import hashlib
import hmac
import json
import os
import sys
import time
import urllib.error
import urllib.parse
import urllib.request
from datetime import datetime, timezone
from decimal import Decimal, InvalidOperation

METAMASK_BASE_URL = os.environ.get(
    "METAMASK_BASE_URL", "https://bridge.api.cx.metamask.io"
).rstrip("/")

OKX_BASE_URL = os.environ.get("OKX_BASE_URL", "https://web3.okx.com").rstrip("/")

OKX_QUOTE_PATH = "/api/v6/dex/aggregator/quote"

# Native-asset placeholder used by the OKX DEX aggregator on EVM chains.
OKX_NATIVE_ADDRESS = "0xeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeee"

# OKX chainIndex values for the chains reachable from the benchmark route set.
OKX_CHAINS = {
    "ethereum": "1",
    "solana": "501",
}

# (chain, symbol) -> (OKX token address, decimals)
OKX_TOKENS = {
    ("ethereum", "ETH"): (OKX_NATIVE_ADDRESS, 18),
    ("ethereum", "USDC"): ("0xA0b86991c6218b36c1d19D4a2e9Eb0cE3606eB48", 6),
    ("solana", "SOL"): ("11111111111111111111111111111111", 9),
    ("solana", "USDC"): ("EPjFWdd5AufqSSqeM2qN1xzybapC8G4wEGGkZwyTDt1v", 6),
}

# Canonical chain short names accepted by SwapMesh, keyed by the identifiers
# used in benchmark route specs.
CHAIN_ALIASES = {
    "bitcoin": "bitcoin",
    "btc": "bitcoin",
    "tron": "tron",
    "trx": "tron",
    "solana": "solana",
    "sol": "solana",
    "ethereum": "ethereum",
    "eth": "ethereum",
    "eip155:1": "ethereum",
    "1": "ethereum",
}

# MetaMask Bridge API chain ids and placeholder wallet addresses used only for
# quoting (samples never store wallet addresses).
METAMASK_CHAINS = {
    "bitcoin": (20000000000001, "bc1qw508d6qejxtdg4y5r3zarvary0c5xw7kv8f3t4"),
    "tron": (728126428, "T9yD14Nj9j7xAB4dbGeiX9h8unkKHxuWwb"),
    "solana": (1151111081099710, "So11111111111111111111111111111111111111112"),
    "ethereum": (1, "0x1111111111111111111111111111111111111111"),
}

NATIVE_TOKEN_ADDRESS = "0x0000000000000000000000000000000000000000"

# (chain, symbol) -> (MetaMask token address, decimals)
METAMASK_TOKENS = {
    ("bitcoin", "BTC"): (NATIVE_TOKEN_ADDRESS, 8),
    ("ethereum", "ETH"): (NATIVE_TOKEN_ADDRESS, 18),
    ("ethereum", "USDC"): ("0xA0b86991c6218b36c1d19D4a2e9Eb0cE3606eB48", 6),
    ("tron", "USDT"): ("TR7NHqjeKQxGTCi8q8ZY4pL8otSzgjLj6t", 6),
    ("solana", "USDC"): ("EPjFWdd5AufqSSqeM2qN1xzybapC8G4wEGGkZwyTDt1v", 6),
}

DEFAULT_ROUTES = [
    "bitcoin|BTC|tron|USDT|0.1",
    "tron|USDT|bitcoin|BTC|100",
    "eip155:1|ETH|bitcoin|BTC|1",
    "tron|USDT|solana|USDC|100",
    "eip155:1|ETH|eip155:1|USDC|1",
]

USER_AGENT = "swapmesh-wallet-benchmark/1.0"


def normalize_chain(raw: str) -> str:
    key = raw.strip().lower()
    if key in CHAIN_ALIASES:
        return CHAIN_ALIASES[key]
    raise SystemExit(f"wallet-api-benchmark: unsupported chain {raw!r}")


def parse_routes() -> list[tuple[str, str, str, str, str]]:
    raw_routes = os.environ.get("ROUTES", "").strip()
    routes = [
        route.strip()
        for route in (raw_routes.split(";") if raw_routes else DEFAULT_ROUTES)
        if route.strip()
    ]
    multipliers = [
        value.strip()
        for value in os.environ.get("MULTIPLIERS", "1").split(",")
        if value.strip()
    ] or ["1"]
    expanded: list[tuple[str, str, str, str, str]] = []
    seen: set[tuple[str, str, str, str, str]] = set()
    for route in routes:
        parts = [part.strip() for part in route.split("|")]
        if len(parts) != 5:
            raise SystemExit(
                f"wallet-api-benchmark: malformed route {route!r}; expected "
                "from_chain|from_token|to_chain|to_token|amount"
            )
        from_chain, from_token, to_chain, to_token, amount = parts
        try:
            base_amount = Decimal(amount)
        except InvalidOperation:
            raise SystemExit(f"wallet-api-benchmark: invalid route amount {route!r}")
        for multiplier in multipliers:
            try:
                value = base_amount * Decimal(multiplier)
            except InvalidOperation:
                raise SystemExit(
                    f"wallet-api-benchmark: invalid multiplier {multiplier!r}"
                )
            if value <= 0:
                continue
            text = format(value.normalize(), "f")
            if "." in text:
                text = text.rstrip("0").rstrip(".")
            key = (
                normalize_chain(from_chain),
                from_token.upper(),
                normalize_chain(to_chain),
                to_token.upper(),
                text,
            )
            if key in seen:
                continue
            seen.add(key)
            expanded.append(key)
    return expanded


def parse_retry_after(value: str | None) -> float | None:
    if not value:
        return None
    try:
        seconds = float(value.strip())
    except ValueError:
        return None
    return seconds if seconds > 0 else None


def request_json(
    method: str,
    url: str,
    *,
    params: dict[str, str] | None = None,
    payload: dict | None = None,
    headers: dict[str, str] | None = None,
    timeout: float = 45,
    attempts: int = 3,
) -> tuple[int, str, dict[str, str]]:
    if params:
        url = f"{url}?{urllib.parse.urlencode(params)}"
    data = None
    request_headers = {"Accept": "application/json", "User-Agent": USER_AGENT}
    if payload is not None:
        data = json.dumps(payload).encode()
        request_headers["Content-Type"] = "application/json"
    if headers:
        request_headers.update(headers)
    for attempt in range(1, attempts + 1):
        request = urllib.request.Request(url, data=data, headers=request_headers, method=method)
        try:
            with urllib.request.urlopen(request, timeout=timeout) as response:
                body = response.read().decode("utf-8", "replace")
                return response.status, body, dict(response.headers or {})
        except urllib.error.HTTPError as exc:
            body = exc.read().decode("utf-8", "replace")
            response_headers = dict(exc.headers or {})
            if exc.code == 429 and attempt < attempts:
                wait = parse_retry_after(response_headers.get("Retry-After")) or 60
                print(
                    f"  rate limited by {urllib.parse.urlparse(url).netloc}; "
                    f"sleeping {wait:.0f}s (attempt {attempt}/{attempts})",
                    flush=True,
                )
                time.sleep(wait + 2)
                continue
            return exc.code, body, response_headers
        except (urllib.error.URLError, TimeoutError, OSError) as exc:
            if attempt < attempts:
                time.sleep(3)
                continue
            return 0, str(exc), {}
    return 0, "request failed", {}


def to_base_units(amount: str, decimals: int) -> str:
    value = Decimal(amount) * (Decimal(10) ** decimals)
    if value != value.to_integral_value():
        raise SystemExit(
            f"wallet-api-benchmark: amount {amount} has more than {decimals} decimals"
        )
    return str(int(value))


def from_base_units(raw: str, decimals: int) -> str:
    value = Decimal(raw) / (Decimal(10) ** decimals)
    text = format(value.normalize(), "f")
    if "." in text:
        text = text.rstrip("0").rstrip(".")
    if not text or text == "0":
        raise SystemExit(f"wallet-api-benchmark: empty quote amount from {raw!r}")
    return text


def metamask_quote(
    from_chain: str, from_token: str, to_chain: str, to_token: str, amount: str
) -> tuple[str, str, str]:
    """Return (human amount_out, aggregator, quote_id) from MetaMask's API."""
    if from_chain not in METAMASK_CHAINS or to_chain not in METAMASK_CHAINS:
        raise LookupError(
            f"MetaMask bridge API does not support {from_chain}->{to_chain}"
        )
    src_asset = METAMASK_TOKENS.get((from_chain, from_token))
    dest_asset = METAMASK_TOKENS.get((to_chain, to_token))
    if not src_asset or not dest_asset:
        raise LookupError(
            f"MetaMask bridge API does not support {from_token} ({from_chain})"
            f" -> {to_token} ({to_chain})"
        )
    src_chain_id, wallet_address = METAMASK_CHAINS[from_chain]
    dest_chain_id, dest_wallet_address = METAMASK_CHAINS[to_chain]
    params = {
        "walletAddress": wallet_address,
        "destWalletAddress": dest_wallet_address,
        "srcChainId": str(src_chain_id),
        "destChainId": str(dest_chain_id),
        "srcTokenAddress": src_asset[0],
        "destTokenAddress": dest_asset[0],
        "srcTokenAmount": to_base_units(amount, src_asset[1]),
        "slippage": "0.5",
    }
    status, body, _ = request_json(
        "GET",
        f"{METAMASK_BASE_URL}/getQuote",
        params=params,
        timeout=float(os.environ.get("TIMEOUT_SECONDS", "45")),
    )
    if status != 200:
        raise RuntimeError(f"MetaMask getQuote HTTP {status}: {body[:300]}")
    try:
        payload = json.loads(body)
    except json.JSONDecodeError as exc:
        raise RuntimeError(f"MetaMask getQuote returned invalid JSON: {exc}") from exc
    if not isinstance(payload, list) or not payload:
        raise RuntimeError("MetaMask getQuote returned no quotes")
    best: tuple[int, dict] | None = None
    for item in payload:
        quote = item.get("quote") if isinstance(item, dict) else None
        if not isinstance(quote, dict):
            continue
        raw_out = str(quote.get("destTokenAmount") or "").strip()
        if not raw_out.isdigit():
            continue
        value = int(raw_out)
        if best is None or value > best[0]:
            best = (value, quote)
    if best is None:
        raise RuntimeError("MetaMask getQuote returned no usable destTokenAmount")
    _, quote = best
    aggregator = str(quote.get("aggregator") or quote.get("bridgeId") or "metamask")
    quote_id = str(quote.get("requestId") or "")
    amount_out = from_base_units(str(quote.get("destTokenAmount")), dest_asset[1])
    return amount_out, aggregator, quote_id


def okx_timestamp(now: datetime | None = None) -> str:
    now = now or datetime.now(timezone.utc)
    return now.strftime("%Y-%m-%dT%H:%M:%S.") + f"{now.microsecond // 1000:03d}Z"


def okx_signature(
    secret: str,
    timestamp: str,
    method: str,
    request_path: str,
    body: str = "",
) -> str:
    prehash = f"{timestamp}{method.upper()}{request_path}{body}"
    digest = hmac.new(secret.encode(), prehash.encode(), hashlib.sha256).digest()
    return base64.b64encode(digest).decode()


def okx_quote(
    from_chain: str,
    from_token: str,
    to_chain: str,
    to_token: str,
    amount: str,
    credentials: tuple[str, str, str],
) -> tuple[str, str, str]:
    """Return (human amount_out, aggregator, quote_id) from OKX's DEX API.

    The documented Classic Swap API quotes same-chain swaps only, so
    cross-chain benchmark routes are skipped rather than guessed.
    """
    if from_chain != to_chain:
        raise LookupError(
            "OKX Classic Swap API quotes same-chain swaps only "
            f"({from_chain}->{to_chain} is cross-chain)"
        )
    chain_index = OKX_CHAINS.get(from_chain)
    if not chain_index:
        raise LookupError(f"OKX DEX API is not wired for chain {from_chain}")
    src_asset = OKX_TOKENS.get((from_chain, from_token))
    dest_asset = OKX_TOKENS.get((to_chain, to_token))
    if not src_asset or not dest_asset:
        raise LookupError(
            f"OKX DEX API is not wired for {from_token} ({from_chain})"
            f" -> {to_token} ({to_chain})"
        )
    params = {
        "chainIndex": chain_index,
        "amount": to_base_units(amount, src_asset[1]),
        "fromTokenAddress": src_asset[0],
        "toTokenAddress": dest_asset[0],
        "swapMode": "exactIn",
    }
    request_path = f"{OKX_QUOTE_PATH}?{urllib.parse.urlencode(params)}"
    api_key, secret_key, passphrase = credentials
    timestamp = okx_timestamp()
    headers = {
        "OK-ACCESS-KEY": api_key,
        "OK-ACCESS-SIGN": okx_signature(secret_key, timestamp, "GET", request_path),
        "OK-ACCESS-TIMESTAMP": timestamp,
        "OK-ACCESS-PASSPHRASE": passphrase,
        "Content-Type": "application/json",
    }
    # OKX rejects requests whose signature timestamp is stale, so do not reuse
    # a signed request across retries; pacing happens in main().
    status, body, _ = request_json(
        "GET",
        f"{OKX_BASE_URL}{request_path}",
        headers=headers,
        timeout=float(os.environ.get("TIMEOUT_SECONDS", "45")),
        attempts=1,
    )
    if status != 200:
        raise RuntimeError(f"OKX aggregator quote HTTP {status}: {body[:300]}")
    try:
        payload = json.loads(body)
    except json.JSONDecodeError as exc:
        raise RuntimeError(f"OKX aggregator quote returned invalid JSON: {exc}") from exc
    code = str(payload.get("code", ""))
    if code != "0":
        message = payload.get("msg") or payload.get("message") or body[:300]
        raise RuntimeError(f"OKX aggregator quote error {code}: {message}")
    data = payload.get("data")
    quote = data[0] if isinstance(data, list) and data else None
    if not isinstance(quote, dict):
        raise RuntimeError("OKX aggregator quote returned no data")
    raw_out = str(quote.get("toTokenAmount") or "").strip()
    if not raw_out.isdigit():
        raise RuntimeError("OKX aggregator quote returned no usable toTokenAmount")
    amount_out = from_base_units(raw_out, dest_asset[1])
    return amount_out, "okx-dex", ""


def wallet_quote(
    wallet: str,
    route: tuple[str, str, str, str, str],
    okx_credentials: tuple[str, str, str] | None,
) -> tuple[str, str, str]:
    if wallet == "metamask":
        return metamask_quote(*route)
    if wallet == "okx":
        if okx_credentials is None:
            raise RuntimeError("OKX credentials are missing")
        return okx_quote(*route, okx_credentials)
    raise LookupError(f"no quote API is wired for wallet {wallet}")


def submit_sample(
    base_url: str,
    admin_token: str,
    wallet: str,
    route: tuple[str, str, str, str, str],
    amount_out: str,
) -> dict:
    from_chain, from_token, to_chain, to_token, amount = route
    payload = {
        "wallet": wallet,
        "from_chain_id": from_chain,
        "from_token": from_token,
        "to_chain_id": to_chain,
        "to_token": to_token,
        "amount": amount,
        "wallet_amount_out": amount_out,
        "method": "wallet_api",
    }
    status, body, _ = request_json(
        "POST",
        f"{base_url}/v1/admin/benchmark/samples",
        payload=payload,
        headers={"X-Admin-Token": admin_token},
        timeout=float(os.environ.get("TIMEOUT_SECONDS", "45")),
        attempts=1,
    )
    if status != 201:
        raise RuntimeError(f"submit failed HTTP {status}: {body[:300]}")
    return json.loads(body)


def main() -> int:
    base_url = os.environ.get("BASE_URL", "http://127.0.0.1:8081").rstrip("/")
    submit = os.environ.get("SUBMIT", "0") == "1"
    admin_token = os.environ.get("ADMIN_TOKEN", "").strip()
    wallets = [
        wallet.strip().lower()
        for wallet in os.environ.get("WALLETS", "metamask").split(",")
        if wallet.strip()
    ] or ["metamask"]
    default_delay = "130" if "metamask" in wallets else "2"
    delay = max(0.0, float(os.environ.get("DELAY_SECONDS", default_delay)))
    if submit and not admin_token:
        print("wallet-api-benchmark: ADMIN_TOKEN is required when SUBMIT=1", file=sys.stderr)
        return 2
    unsupported = [wallet for wallet in wallets if wallet not in {"metamask", "okx"}]
    if unsupported:
        print(
            "wallet-api-benchmark: no quote API is wired for "
            f"{', '.join(unsupported)}; capture those wallets with the manual "
            "worksheet (scripts/wallet-benchmark.sh).",
            file=sys.stderr,
        )
        return 2
    okx_credentials: tuple[str, str, str] | None = None
    if "okx" in wallets:
        okx_credentials = (
            os.environ.get("OKX_API_KEY", "").strip(),
            os.environ.get("OKX_SECRET_KEY", "").strip(),
            os.environ.get("OKX_PASSPHRASE", "").strip(),
        )
        if not all(okx_credentials):
            print(
                "wallet-api-benchmark: OKX_API_KEY, OKX_SECRET_KEY and "
                "OKX_PASSPHRASE are required for WALLETS=okx. Create a Web3 "
                "DEX API key (connect wallet + verify address with a signature) "
                "at https://web3.okx.com/onchainos/dev-portal.",
                file=sys.stderr,
            )
            return 2

    routes = parse_routes()
    calls = len(routes) * len(wallets)
    estimated = max(0, calls - 1) * delay / 60
    print(
        f"Wallet API benchmark: {len(routes)} route/amount pairs via "
        f"{','.join(wallets)}"
        f" ({estimated:.1f} min of API pacing at {delay:.0f}s; SUBMIT={int(submit)})",
        flush=True,
    )

    succeeded = 0
    failed = 0
    last_call = 0.0
    for route in routes:
        from_chain, from_token, to_chain, to_token, amount = route
        label = f"{from_token} ({from_chain}) -> {to_token} ({to_chain}) amount {amount}"
        for wallet in wallets:
            if last_call and delay > 0:
                remaining = delay - (time.monotonic() - last_call)
                if remaining > 0:
                    time.sleep(remaining)
            try:
                amount_out, aggregator, quote_id = wallet_quote(
                    wallet, route, okx_credentials
                )
            except LookupError as exc:
                print(f"[skip] {label} ({wallet}): {exc}", flush=True)
                continue
            except Exception as exc:  # noqa: BLE001 - report and continue
                failed += 1
                print(f"[fail] {label} ({wallet}): {exc}", file=sys.stderr, flush=True)
                continue
            finally:
                last_call = time.monotonic()
            print(
                f"[quote] {label}: {wallet} -> {amount_out} {to_token} via {aggregator}"
                f"{f' ({quote_id[:16]}…)' if quote_id else ''}",
                flush=True,
            )
            if not submit:
                continue
            try:
                stored = submit_sample(
                    base_url, admin_token, wallet, route, amount_out
                )
            except Exception as exc:  # noqa: BLE001 - report and continue
                failed += 1
                print(f"[fail] {label} ({wallet}): {exc}", file=sys.stderr, flush=True)
                continue
            succeeded += 1
            sample = stored.get("sample") or {}
            print(
                "  stored sample "
                f"{sample.get('id', '?')}: wallet_out={sample.get('wallet_amount_out', '?')} "
                f"swapmesh_best={sample.get('swapmesh_best_amount_out', '—')} "
                f"diff={sample.get('best_diff_percent', '—')}%",
                flush=True,
            )

    if submit:
        print(f"Wallet API benchmark finished: {succeeded} stored, {failed} failed.", flush=True)
    else:
        print("Dry run only; set SUBMIT=1 ADMIN_TOKEN=... to store samples.", flush=True)
    return 1 if failed else 0


if __name__ == "__main__":
    sys.exit(main())
