import { expect, test } from "@playwright/test";

const recordedAt = "2026-12-23T18:00:00.000Z";

const comparePayload = {
  pairs: [
    {
      from_chain_id: "bip122:000000000019d6689c085ae165831e93",
      to_chain_id: "tron:728126428",
      from_token: "BTC",
      to_token: "USDT",
      from_chain_name: "Bitcoin",
      to_chain_name: "Tron",
      summary: {
        samples: 4,
        first_recorded_at: "2026-12-23T16:00:00.000Z",
        last_recorded_at: recordedAt,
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
          observations: 4,
          quotes: 4,
          wins: 3,
          win_rate: "75",
          best_amount_out: "9844",
          average_amount_out: "9835",
          average_eta_seconds: 600,
          executable_rate: "100",
        },
        {
          provider: "bungee",
          observations: 4,
          quotes: 4,
          wins: 1,
          win_rate: "25",
          best_amount_out: "9804",
          average_amount_out: "9800",
          average_eta_seconds: 45,
          executable_rate: "100",
        },
      ],
    },
    {
      from_chain_id: "eip155:1",
      to_chain_id: "eip155:1",
      from_token: "ETH",
      to_token: "USDC",
      from_chain_name: "Ethereum",
      to_chain_name: "Ethereum",
      summary: {
        samples: 2,
        first_recorded_at: "2026-12-23T17:00:00.000Z",
        last_recorded_at: recordedAt,
        best_amount_out: "2010",
        average_best_amount_out: "2005",
        lowest_best_amount_out: "2000",
        average_spread: "12",
        max_spread: "15",
        average_spread_percent: "0.60",
        best_provider: "0x",
      },
      providers: [
        {
          provider: "0x",
          observations: 2,
          quotes: 2,
          wins: 2,
          win_rate: "100",
          best_amount_out: "2010",
          average_amount_out: "2005",
          average_eta_seconds: 30,
          executable_rate: "100",
        },
      ],
    },
  ],
};

const directComparePayload = {
  source: "direct",
  pairs: [
    {
      from_chain_id: "bip122:000000000019d6689c085ae165831e93",
      to_chain_id: "tron:728126428",
      from_token: "BTC",
      to_token: "USDT",
      from_chain_name: "Bitcoin",
      to_chain_name: "Tron",
      summary: {
        samples: 3,
        first_recorded_at: "2026-12-23T16:00:00.000Z",
        last_recorded_at: recordedAt,
        best_amount_out: "4677.49",
        average_best_amount_out: "4665.20",
        lowest_best_amount_out: "4650.12",
        average_spread: "20.5",
        max_spread: "30",
        average_spread_percent: "0.44",
        best_provider: "changenow",
      },
      providers: [
        {
          provider: "changenow",
          observations: 3,
          quotes: 3,
          wins: 2,
          win_rate: "66.67",
          best_amount_out: "4677.49",
          average_amount_out: "4664.10",
          average_eta_seconds: 720,
          executable_rate: "100",
        },
        {
          provider: "sideshift",
          observations: 3,
          quotes: 3,
          wins: 1,
          win_rate: "33.33",
          best_amount_out: "4654.52",
          average_amount_out: "4648.20",
          average_eta_seconds: 600,
          executable_rate: "100",
        },
      ],
    },
  ],
};

test("quote compare API responds with per-route comparison", async ({ request }) => {
  const response = await request.get("/api/v1/quotes/compare");
  expect(response.status()).toBe(200);
  const body = await response.json();
  expect(Array.isArray(body.pairs)).toBe(true);

  const badSince = await request.get("/api/v1/quotes/compare?since=yesterday");
  expect(badSince.status()).toBe(400);
});

test("compare page renders recorded route comparison with filters", async ({ page }) => {
  const compareRequests: string[] = [];
  await page.route("**/api/v1/quotes/compare**", async (route) => {
    const requestUrl = route.request().url();
    compareRequests.push(requestUrl);
    await route.fulfill({
      status: 200,
      contentType: "application/json",
      body: JSON.stringify(
        requestUrl.includes("source=direct") ? directComparePayload : comparePayload,
      ),
    });
  });

  await page.goto("/compare");
  await expect(page.getByRole("heading", { name: "Compare. Route. Swap." })).toBeVisible();
  await expect(page.getByText("2 recorded routes")).toBeVisible();
  await expect(page.getByRole("radio", { name: "Time range 7d" })).toBeChecked();

  const btcCard = page.locator("article").filter({ hasText: "BTC → USDT" }).first();
  await expect(btcCard).toBeVisible();
  await expect(btcCard.getByText("Bitcoin to Tron")).toBeVisible();
  await expect(btcCard.getByRole("link", { name: "Compare live" })).toHaveAttribute(
    "href",
    "/swap/btc-to-usdt",
  );
  await expect(btcCard.getByText("LI.FI").first()).toBeVisible();
  await expect(btcCard.getByText("Bungee")).toBeVisible();
  await expect(btcCard).toContainText("9,844 USDT");
  await expect(btcCard).toContainText("0.41%");
  await expect(btcCard).toContainText("75%");

  const ethCard = page.locator("article").filter({ hasText: "ETH → USDC" }).first();
  await expect(ethCard.getByRole("link", { name: "Compare live" })).toHaveAttribute(
    "href",
    "/swap/eth-to-usdc",
  );
  await expect(page.getByText("Top provider")).toBeVisible();

  const before = compareRequests.length;
  await page.getByRole("radio", { name: "Time range 24h" }).click();
  await expect(page.getByRole("radio", { name: "Time range 24h" })).toBeChecked();
  await expect(page.getByText("24h window")).toBeVisible();
  await expect.poll(() => compareRequests.length).toBeGreaterThan(before);
  expect(compareRequests.at(-1)).toContain("since=");

  const beforeSource = compareRequests.length;
  await page.getByRole("radio", { name: "Route source Direct transfers" }).click();
  await expect(
    page.getByRole("radio", { name: "Route source Direct transfers" }),
  ).toBeChecked();
  await expect.poll(() => compareRequests.length).toBeGreaterThan(beforeSource);
  expect(compareRequests.at(-1)).toContain("source=direct");
  await expect(page.getByText("1 recorded route")).toBeVisible();
  const directCard = page.locator("article").filter({ hasText: "BTC → USDT" }).first();
  await expect(directCard.getByText("ChangeNOW").first()).toBeVisible();
  await expect(directCard.getByText("SideShift")).toBeVisible();
});
