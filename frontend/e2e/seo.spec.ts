import { expect, test } from "@playwright/test";

test("SEO landing pages render and expose bridge, provider and rate entry points", async ({
  page,
  request,
}) => {
  const bridge = await page.goto("/bridge");
  expect(bridge?.status()).toBe(200);
  await expect(page.getByRole("heading", { name: "Crypto bridge routes" })).toBeVisible();

  const bridgeRoute = await page.goto("/bridge/ethereum-to-solana");
  expect(bridgeRoute?.status()).toBe(200);
  await expect(
    page.getByRole("heading", { name: "Ethereum to Solana bridge", exact: true }),
  ).toBeVisible();
  await expect(page.locator('script[type="application/ld+json"]')).toHaveCount(1);

  await page.goto("/providers");
  await expect(page.getByRole("heading", { name: "Crypto exchange providers" })).toBeVisible();
  await expect(
    page.locator("article").filter({ hasText: "LI.FI" }).first(),
  ).toBeVisible({ timeout: 15_000 });
  await expect(page.getByText("Weights: success 25%")).toBeVisible();
  await expect(page.getByRole("link", { name: "LI.FI" }).first()).toHaveAttribute(
    "href",
    "/providers/lifi",
  );

  const lifiProfile = await page.goto("/providers/lifi");
  expect(lifiProfile?.status()).toBe(200);
  await expect(
    page.getByRole("heading", { name: "LI.FI provider profile" }),
  ).toBeVisible();
  await expect(
    page.getByRole("heading", { name: "Provider score & evidence" }),
  ).toBeVisible();
  await expect(
    page.getByRole("heading", { name: "Historical quote performance" }),
  ).toBeVisible();
  await expect(page.locator('script[type="application/ld+json"]')).toHaveCount(1);

  const changenowProfile = await page.goto("/providers/changenow");
  expect(changenowProfile?.status()).toBe(200);
  await expect(
    page.getByRole("heading", { name: "ChangeNOW provider profile" }),
  ).toBeVisible();
  await expect(page.getByText("Custody, KYC and refund disclosure")).toBeVisible();
  await expect(page.getByText("Direct transfer", { exact: true }).first()).toBeVisible();

  const thorchainProfile = await page.goto("/providers/thorchain");
  expect(thorchainProfile?.status()).toBe(200);
  await expect(
    page.getByRole("heading", { name: "THORChain provider profile" }),
  ).toBeVisible();
  await expect(page.getByText("Quote-only comparison in SwapMesh today")).toBeVisible();

  await page.goto("/providers/not-a-provider");
  await expect(page.getByRole("heading", { name: "404", exact: true })).toBeVisible();

  await page.goto("/rates");
  await expect(page.getByRole("heading", { name: "Crypto swap rates" })).toBeVisible();
  await expect(page.getByRole("heading", { name: "BTC → USDT" }).first()).toBeVisible({
    timeout: 15_000,
  });
  await expect(page.getByRole("link", { name: "Compare live" }).first()).toBeVisible();

  const ltcPage = await page.goto("/swap/btc-to-ltc");
  expect(ltcPage?.status()).toBe(200);
  await expect(
    page.getByRole("heading", { name: "Swap BTC to LTC", level: 1, exact: true }),
  ).toBeVisible();
  await expect(page.getByRole("link", { name: "Open direct swap" })).toBeVisible();

  const tonPage = await page.goto("/swap/usdt-to-ton");
  expect(tonPage?.status()).toBe(200);
  await expect(
    page.getByRole("heading", { name: "Swap USDT to TON", level: 1, exact: true }),
  ).toBeVisible();
  await expect(page.getByText("Direct transfer available")).toBeVisible();
  await expect(page.getByRole("link", { name: "Open direct swap" })).toBeVisible();

  const tonBridge = await page.goto("/bridge/tron-to-ton");
  expect(tonBridge?.status()).toBe(200);
  await expect(
    page.getByRole("heading", { name: "Tron to TON bridge", exact: true }),
  ).toBeVisible();
  await expect(page.getByText("Direct transfer available")).toBeVisible();

  await page.goto("/compare");
  await expect(page.getByRole("heading", { name: "Compare. Route. Swap." })).toBeVisible();
  await expect(page.getByRole("link", { name: "Provider ratings" })).toBeVisible();

  await page.goto("/direct");
  await expect(
    page.getByRole("heading", { name: "Direct swap without a wallet" }),
  ).toBeVisible();
  await expect(page.getByText("What to know before you send")).toBeVisible();

  await page.goto("/developers");
  await expect(page.getByRole("heading", { name: /Developer API/ })).toBeVisible();
  await expect(page.getByRole("link", { name: "OpenAPI 3.1 contract" })).toBeVisible();
  await expect(page.getByText("POST").first()).toBeVisible();
  await expect(page.locator('script[type="application/ld+json"]')).toHaveCount(1);

  const coinsIndex = await page.goto("/coins");
  expect(coinsIndex?.status()).toBe(200);
  await expect(page.getByRole("heading", { name: "Swap by coin" })).toBeVisible();
  await expect(page.getByRole("link", { name: /Bitcoin \(BTC\)/ }).first()).toHaveAttribute(
    "href",
    "/coins/btc",
  );

  const btcCoin = await page.goto("/coins/btc");
  expect(btcCoin?.status()).toBe(200);
  await expect(
    page.getByRole("heading", { name: "Swap Bitcoin (BTC) across chains", level: 1 }),
  ).toBeVisible();
  await expect(page.locator('script[type="application/ld+json"]')).toHaveCount(1);
  await expect(page.getByRole("link", { name: /BTC to USDT/ }).first()).toHaveAttribute(
    "href",
    "/swap/btc-to-usdt",
  );
  await expect(page.getByRole("link", { name: /Bitcoin to Tron/ }).first()).toHaveAttribute(
    "href",
    "/bridge/bitcoin-to-tron",
  );
  await expect(page.getByRole("link", { name: "Ethereum (ETH)" }).first()).toBeVisible();

  await page.goto("/coins/not-a-coin");
  await expect(page.getByRole("heading", { name: "404", exact: true })).toBeVisible();

  const longTailSwap = await page.goto("/swap/usdt-to-eth");
  expect(longTailSwap?.status()).toBe(200);
  await expect(
    page.getByRole("heading", { name: "Swap USDT to ETH", level: 1, exact: true }),
  ).toBeVisible();

  const sameChainSwap = await page.goto("/swap/bnb-to-usdt");
  expect(sameChainSwap?.status()).toBe(200);
  await expect(
    page.getByRole("heading", { name: "Swap BNB to USDT", level: 1, exact: true }),
  ).toBeVisible();
  await expect(page.getByRole("link", { name: /USDT → USDC/ }).first()).toHaveAttribute(
    "href",
    "/swap/usdt-to-usdc",
  );

  const longTailBridge = await page.goto("/bridge/ethereum-to-bsc");
  expect(longTailBridge?.status()).toBe(200);
  await expect(
    page.getByRole("heading", { name: "Ethereum to BNB Smart Chain bridge", exact: true }),
  ).toBeVisible();

  const daiCoin = await page.goto("/coins/dai");
  expect(daiCoin?.status()).toBe(200);
  await expect(
    page.getByRole("heading", { name: "Swap Dai (DAI) across chains", level: 1 }),
  ).toBeVisible();
  await expect(page.getByRole("link", { name: /ETH to DAI/ }).first()).toHaveAttribute(
    "href",
    "/swap/eth-to-dai",
  );

  const bnbCoin = await page.goto("/coins/bnb");
  expect(bnbCoin?.status()).toBe(200);
  await expect(
    page.getByRole("heading", { name: "Swap BNB to USDT on BNB Smart Chain", level: 1 }),
  ).toBeVisible();
  await expect(page.getByRole("link", { name: /BNB to USDT/ }).first()).toHaveAttribute(
    "href",
    "/swap/bnb-to-usdt",
  );

  const sitemap = await request.get("/sitemap.xml");
  expect(sitemap.status()).toBe(200);
  const xml = await sitemap.text();
  expect(xml).toContain("/swap/btc-to-ltc");
  expect(xml).toContain("/swap/usdt-to-ton");
  expect(xml).toContain("/bridge/ethereum-to-solana");
  expect(xml).toContain("/bridge/tron-to-ton");
  expect(xml).toContain("/providers");
  expect(xml).toContain("/providers/changenow");
  expect(xml).toContain("/providers/thorchain");
  expect(xml).toContain("/rates");
  expect(xml).toContain("/developers");
  expect(xml).toContain("/direct");
  expect(xml).toContain("/coins");
  expect(xml).toContain("/coins/btc");
  expect(xml).toContain("/coins/usdt");
  expect(xml).toContain("/coins/dai");
  expect(xml).toContain("/coins/bnb");
  expect(xml).toContain("/swap/usdt-to-eth");
  expect(xml).toContain("/swap/sol-to-btc");
  expect(xml).toContain("/swap/bnb-to-usdt");
  expect(xml).toContain("/bridge/ethereum-to-bsc");
  expect(xml).toContain("/bridge/arbitrum-to-solana");
});

test("TON swap page falls back to direct transfer when wallet routes fail", async ({ page }) => {
  await page.route("**/api/v1/quotes", async (route) => {
    await route.fulfill({
      status: 502,
      contentType: "application/json",
      body: JSON.stringify({
        error: "all cross-chain providers failed: lifi: chain TON (ton:-239) is not supported",
      }),
    });
  });

  await page.goto("/swap/usdt-to-ton");
  await expect(page.getByText("Wallet-signed routes unavailable")).toBeVisible({
    timeout: 15_000,
  });
  await expect(page.getByText("Unable to fetch quotes")).toHaveCount(0);
  const directPanel = page.locator("section").filter({ hasText: "Direct transfer (no wallet)" });
  await expect(directPanel).toBeVisible({ timeout: 15_000 });
  await expect(directPanel.getByText("Recommended for this pair")).toBeVisible();
  await expect(directPanel).toContainText("e2e-direct");
});

test("TON swap page promotes direct transfer when quotes return no route", async ({ page }) => {
  await page.route("**/api/v1/quotes", async (route) => {
    await route.fulfill({
      status: 200,
      contentType: "application/json",
      body: JSON.stringify({
        request_id: "RQ-no-route",
        from_chain_id: "tron:728126428",
        to_chain_id: "ton:-239",
        from_token: { chain_id: "tron:728126428", address: "native", symbol: "USDT", decimals: 6 },
        to_token: { chain_id: "ton:-239", address: "native", symbol: "TON", decimals: 9 },
        side: "exact_in",
        quotes: [],
        warnings: ["lifi unavailable: lifi: chain TON (ton:-239) is not supported"],
        strategy: "best_output",
      }),
    });
  });

  await page.goto("/swap/usdt-to-ton");
  await expect(page.getByText("Wallet-signed routes unavailable")).toBeVisible({
    timeout: 15_000,
  });
  await expect(page.getByText("Unable to fetch quotes")).toHaveCount(0);
  await expect(page.getByText("No routes available for this pair")).toBeVisible();
  await expect(page.getByText(/LI\.FI unavailable/i)).toBeVisible();
  const directPanel = page.locator("section").filter({ hasText: "Direct transfer (no wallet)" });
  await expect(directPanel).toBeVisible({ timeout: 15_000 });
  await expect(directPanel.getByText("Recommended for this pair")).toBeVisible();
});

test("TON fallback price alerts use direct transfer quotes", async ({ page }) => {
  await page.route("**/api/v1/quotes", async (route) => {
    await route.fulfill({
      status: 502,
      contentType: "application/json",
      body: JSON.stringify({
        error: "all cross-chain providers failed: lifi: chain TON (ton:-239) is not supported",
      }),
    });
  });

  await page.goto("/swap/usdt-to-ton");
  await expect(page.getByText("Wallet-signed routes unavailable")).toBeVisible({
    timeout: 15_000,
  });
  await page.locator("summary", { hasText: "More tools" }).click();
  const alertsPanel = page.locator("section").filter({ hasText: "Price alerts" });
  await expect(alertsPanel).toBeVisible({ timeout: 15_000 });
  await expect(
    alertsPanel.getByText("Direct transfer", { exact: true }),
  ).toBeVisible({ timeout: 15_000 });

  await alertsPanel.getByLabel("Minimum amount received").fill("50");
  await alertsPanel.getByRole("button", { name: "Create price alert" }).click();
  await expect(alertsPanel.getByText("Price alert saved")).toBeVisible();

  await alertsPanel.getByRole("button", { name: "Check alerts" }).click();
  await expect(alertsPanel.getByText("Triggered", { exact: true })).toBeVisible({
    timeout: 15_000,
  });
  await expect(alertsPanel).toContainText("Direct route via e2e-direct");
  await expect(alertsPanel).toContainText("fixed rate");
  await expect(alertsPanel).toContainText("KYC low");

  await alertsPanel.getByRole("button", { name: "Remove alert" }).click();
  await expect(alertsPanel.getByText("No price alerts yet")).toBeVisible();
});

test("swap pair page shows recorded provider evidence and benchmark prefill link", async ({
  page,
}) => {
  await page.route("**/api/v1/quotes/compare**", async (route) => {
    await route.fulfill({
      status: 200,
      contentType: "application/json",
      body: JSON.stringify({
        pairs: [
          {
            from_chain_id: "bip122:000000000019d6689c085ae165831e93",
            to_chain_id: "tron:728126428",
            from_token: "BTC",
            to_token: "USDT",
            from_chain_name: "Bitcoin",
            to_chain_name: "Tron",
            summary: {
              samples: 12,
              first_recorded_at: "2026-12-23T16:00:00.000Z",
              last_recorded_at: "2026-12-23T18:00:00.000Z",
              best_amount_out: "9844",
              average_best_amount_out: "9832",
              lowest_best_amount_out: "9830",
              average_spread: "40",
              max_spread: "44",
              average_spread_percent: "0.41",
              best_provider: "lifi",
            },
            providers: [
              {
                provider: "lifi",
                observations: 12,
                quotes: 12,
                wins: 9,
                win_rate: "75",
                best_amount_out: "9844",
                average_amount_out: "9835",
                average_eta_seconds: 600,
                executable_rate: "100",
              },
              {
                provider: "changenow",
                observations: 6,
                quotes: 6,
                wins: 3,
                win_rate: "25",
                best_amount_out: "9820",
                average_amount_out: "9810",
                average_eta_seconds: 720,
                executable_rate: "100",
              },
            ],
          },
        ],
      }),
    });
  });

  await page.goto("/swap/btc-to-usdt");
  const evidence = page.getByRole("region", { name: "Recorded route evidence" });
  await expect(evidence).toBeVisible({ timeout: 15_000 });
  await expect(
    evidence.getByRole("heading", { name: "Recorded provider comparison for BTC → USDT" }),
  ).toBeVisible();
  await expect(evidence.getByText("0.41%")).toBeVisible();
  await expect(evidence.getByText("LI.FI").first()).toBeVisible();
  const benchmarkLink = page
    .getByRole("link", { name: "Compare your wallet quote" })
    .first();
  await expect(benchmarkLink).toHaveAttribute(
    "href",
    "/benchmark?route=btc-to-usdt&amount=0.1",
  );
});

test("provider pages expose live API reliability and insufficient data states", async ({
  page,
}) => {
  await page.route("**/api/v1/providers/health", async (route) => {
    await route.fulfill({
      status: 200,
      contentType: "application/json",
      body: JSON.stringify({
        observed_since: "2026-12-24T10:00:00Z",
        cross_chain_providers: ["lifi", "bungee"],
        same_chain_providers: [],
        direct_providers: [],
        providers: [
          {
            name: "lifi",
            kind: "crosschain",
            configured: true,
            operations: {
              quote: {
                requests: 100,
                errors: 0,
                duration_sum_seconds: 100,
                duration_count: 100,
                duration_p50_seconds: 0.8,
                duration_p95_seconds: 2.4,
              },
              build: {
                requests: 5,
                errors: 1,
                duration_sum_seconds: 2,
                duration_count: 5,
                duration_p50_seconds: 0.3,
                duration_p95_seconds: 0.9,
              },
            },
          },
          { name: "bungee", kind: "crosschain", configured: true },
        ],
      }),
    });
  });

  await page.goto("/providers/lifi");
  const lifiHealth = page.getByRole("region", { name: "Live API reliability" });
  await expect(lifiHealth).toBeVisible();
  await expect(lifiHealth.getByText("Operational")).toBeVisible();
    await expect(lifiHealth.getByText("99.0%")).toBeVisible();
  await expect(lifiHealth.getByText("105 observed API calls · 1 error")).toBeVisible();
  await expect(lifiHealth.getByText("800 ms")).toBeVisible();
  await expect(lifiHealth.getByText("2.4 s")).toBeVisible();
  await expect(lifiHealth).toContainText("Counters observed since 2026-12-24 10:00 UTC");

  await page.goto("/providers/bungee");
  const bungeeHealth = page.getByRole("region", { name: "Live API reliability" });
  await expect(
    bungeeHealth.getByText("No live API samples recorded for this provider yet"),
  ).toBeVisible();

  await page.goto("/providers");
  const lifiCard = page.locator("article").filter({ hasText: "LI.FI" }).first();
  await expect(lifiCard.getByText("Operational · 99.0% · 971 ms")).toBeVisible({
    timeout: 15_000,
  });
  const bungeeCard = page.locator("article").filter({ hasText: "Bungee" }).first();
  await expect(bungeeCard.getByText("No live samples")).toBeVisible();
  await expect(page.getByText("Live API counters since 2026-12-24 10:00 UTC")).toBeVisible();
});
