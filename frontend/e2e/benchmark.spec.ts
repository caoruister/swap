import { expect, test } from "@playwright/test";

test("wallet benchmark captures samples and renders summary", async ({ page, request }) => {
  await page.goto("/benchmark");
  await expect(
    page.getByRole("heading", { name: "Wallet vs SwapMesh benchmark" }),
  ).toBeVisible();
  await expect(page.locator('script[type="application/ld+json"]')).toHaveCount(1);
  await expect(page.getByText("No wallet benchmark samples recorded yet.")).toBeVisible();

  const create = await request.post("/api/v1/admin/benchmark/samples", {
    headers: { "X-Admin-Token": "e2e-admin-token" },
    data: {
      wallet: "okx",
      from_chain_id: "eip155:1",
      to_chain_id: "eip155:1",
      from_token: "ETH",
      to_token: "USDC",
      amount: "1",
      wallet_amount_out: "1950",
      swapmesh_wallet_amount_out: "2000",
      swapmesh_wallet_provider: "lifi",
      swapmesh_direct_amount_out: "1990",
      swapmesh_direct_provider: "e2e-direct",
      method: "script",
    },
  });
  expect(create.status()).toBe(201);

  await page.reload();
  await expect(page.getByText("okx").first()).toBeVisible({ timeout: 15_000 });
  await expect(page.getByText("+2.56%").first()).toBeVisible();
  await expect(page.getByText("e2e-direct").first()).toBeVisible();
});

test("wallet quote comparator compares live quotes and contributes anonymous samples", async ({
  page,
}) => {
  await page.goto("/benchmark");
  const comparator = page.getByRole("region", { name: "Wallet quote comparator" });
  await expect(comparator).toBeVisible();
  await comparator.getByLabel("Route").selectOption("eth-to-usdc");
  await expect(comparator.getByLabel("Amount")).toHaveValue("1");
  await comparator.getByLabel("Wallet label").fill("metamask");
  await comparator.getByLabel("Your wallet's output").fill("1950");
  await comparator.getByRole("button", { name: "Compare with SwapMesh" }).click();

  const result = page.getByRole("region", { name: "Wallet quote comparison result" });
  await expect(result).toBeVisible({ timeout: 20_000 });
  await expect(result.getByText("2,000 USDC").first()).toBeVisible();
  await expect(result.getByText("in favour of SwapMesh")).toBeVisible();

  await result.getByRole("button", { name: "Add anonymous sample" }).click();
  await expect(result.getByText(/Anonymous sample bm-/)).toBeVisible({ timeout: 20_000 });
  await expect(page.getByRole("cell", { name: "community" }).first()).toBeVisible({
    timeout: 20_000,
  });

  await page.goto("/benchmark?route=eth-to-usdc&amount=1&wallet=okx&wallet_amount_out=1950");
  const sharedResult = page.getByRole("region", { name: "Wallet quote comparison result" });
  await expect(sharedResult).toBeVisible({ timeout: 20_000 });
  await expect(sharedResult.getByText("in favour of SwapMesh")).toBeVisible();
});

test("benchmark page shows provider spread evidence from recorded quotes", async ({ page }) => {
  await page.route("**/api/v1/quotes/compare**", async (route) => {
    await route.fulfill({
      status: 200,
      contentType: "application/json",
      body: JSON.stringify({
        pairs: [
          {
            from_chain_id: "eip155:1",
            to_chain_id: "eip155:1",
            from_token: "ETH",
            to_token: "USDC",
            from_chain_name: "Ethereum",
            to_chain_name: "Ethereum",
            summary: {
              samples: 5,
              first_recorded_at: "2026-12-23T17:00:00.000Z",
              last_recorded_at: "2026-12-23T18:00:00.000Z",
              best_amount_out: "2010",
              average_best_amount_out: "2005",
              lowest_best_amount_out: "2000",
              average_spread: "12",
              max_spread: "15",
              average_spread_percent: "0.60",
              best_provider: "lifi",
            },
            providers: [
              {
                provider: "lifi",
                observations: 5,
                quotes: 5,
                wins: 3,
                win_rate: "60",
                best_amount_out: "2010",
                average_amount_out: "2005",
                average_eta_seconds: 30,
                executable_rate: "100",
              },
              {
                provider: "paraswap",
                observations: 5,
                quotes: 5,
                wins: 2,
                win_rate: "40",
                best_amount_out: "2002",
                average_amount_out: "2000",
                average_eta_seconds: 20,
                executable_rate: "100",
              },
            ],
          },
        ],
      }),
    });
  });

  await page.goto("/benchmark");
  const evidence = page.getByRole("region", { name: "Provider spread evidence" });
  await expect(evidence).toBeVisible();
  await expect(evidence.getByText("ETH → USDC")).toBeVisible();
  await expect(evidence.getByText("Ethereum to Ethereum")).toBeVisible();
  await expect(evidence.getByRole("cell", { name: "0.60%" })).toBeVisible();
  await expect(evidence.getByRole("cell", { name: "LI.FI" })).toBeVisible();
});

test("benchmark comparator prefills route and amount from query parameters", async ({ page }) => {
  await page.goto("/benchmark?route=eth-to-usdc&amount=2");
  const comparator = page.getByRole("region", { name: "Wallet quote comparator" });
  await expect(comparator).toBeVisible();
  await expect(comparator.getByLabel("Route")).toHaveValue("eth-to-usdc");
  await expect(comparator.getByLabel("Amount")).toHaveValue("2");
  await expect(
    page.getByRole("region", { name: "Wallet quote comparison result" }),
  ).toHaveCount(0);
});
