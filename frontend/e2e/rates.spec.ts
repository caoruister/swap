import { expect, test } from "@playwright/test";

const baseTime = Date.parse("2026-12-23T16:00:00.000Z");
const trendPoints = [0, 1, 2].map((index) => ({
  bucket_start: new Date(baseTime + index * 3_600_000).toISOString(),
  samples: 2,
  highest_amount_out: ["9840", "9842.16", "9844"][index],
  average_amount_out: ["9820", "9822", "9824"][index],
  lowest_amount_out: ["9800", "9802", "9804"][index],
  average_best_amount_out: ["9830", "9832", "9834"][index],
  average_spread_percent: "0.41",
  best_provider: "lifi",
}));

const statsPayload = {
  summary: {
    samples: 3,
    first_recorded_at: trendPoints[0].bucket_start,
    last_recorded_at: trendPoints[2].bucket_start,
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
      observations: 3,
      quotes: 3,
      wins: 3,
      win_rate: "100",
      best_amount_out: "9844",
      average_amount_out: "9835",
      average_eta_seconds: 60,
      executable_rate: "100",
    },
    {
      provider: "bungee",
      observations: 3,
      quotes: 3,
      wins: 0,
      win_rate: "0",
      best_amount_out: "9804",
      average_amount_out: "9800",
      average_eta_seconds: 45,
      executable_rate: "100",
    },
  ],
};

test("quote trend API responds with a trend payload", async ({ request }) => {
  const response = await request.get(
    "/api/v1/quotes/trend?from_chain_id=bitcoin&to_chain_id=tron&from_token=BTC&to_token=USDT",
  );
  expect(response.status()).toBe(200);
  const body = await response.json();
  expect(body.bucket_seconds).toBeGreaterThan(0);
  expect(Array.isArray(body.points)).toBe(true);

  const badBucket = await request.get("/api/v1/quotes/trend?bucket=2w");
  expect(badBucket.status()).toBe(400);
});

test("rates page renders provider trend charts from quote history", async ({ page }) => {
  const trendRequests: string[] = [];
  await page.route("**/api/v1/quotes/stats**", async (route) => {
    await route.fulfill({
      status: 200,
      contentType: "application/json",
      body: JSON.stringify(statsPayload),
    });
  });
  await page.route("**/api/v1/quotes/trend**", async (route) => {
    trendRequests.push(route.request().url());
    await route.fulfill({
      status: 200,
      contentType: "application/json",
      body: JSON.stringify({
        from_chain_id: "bip122:000000000019d6689c085ae165831e93",
        to_chain_id: "tron:728126428",
        from_token: "BTC",
        to_token: "USDT",
        bucket_seconds: 3600,
        samples: 6,
        first_recorded_at: trendPoints[0].bucket_start,
        last_recorded_at: trendPoints[2].bucket_start,
        points: trendPoints,
      }),
    });
  });

  await page.goto("/rates");
  await expect(page.getByRole("heading", { name: "Crypto swap rates" })).toBeVisible();
  await expect(page.getByText(/\d+ tracked routes/)).toBeVisible();
  const card = page.locator("article").filter({ hasText: "BTC → USDT" }).first();
  await expect(card).toBeVisible();
  await expect(
    card.getByRole("img", { name: "USDT swap quote output trend chart" }),
  ).toBeVisible();
  await expect(card.getByText("Highest", { exact: true })).toBeVisible();
  await expect(card.getByText("Average", { exact: true })).toBeVisible();
  await expect(card.getByText("Lowest", { exact: true })).toBeVisible();
  await expect(card.getByText("Best: LI.FI")).toBeVisible();
  await expect(card).toContainText("3 buckets");
  await expect(card).toContainText("6 recorded snapshots");
  await expect(card).toContainText("9,844");

  const before = trendRequests.length;
  await page.getByRole("radio", { name: "Time range 7d" }).click();
  await expect(page.getByRole("radio", { name: "Time range 7d" })).toBeChecked();
  await expect(page.getByText("7d window")).toBeVisible();
  await expect.poll(() => trendRequests.length).toBeGreaterThan(before);
  expect(trendRequests.at(-1)).toContain("since=");
  await expect(
    page
      .locator("article")
      .filter({ hasText: "BTC → USDT" })
      .first()
      .getByRole("img", { name: "USDT swap quote output trend chart" }),
  ).toBeVisible();
});
