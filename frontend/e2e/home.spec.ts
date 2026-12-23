import { expect, test } from "@playwright/test";

test("home page compares routes and switches the selected quote", async ({ page }) => {
  const response = await page.goto("/");
  expect(response?.status()).toBe(200);
  expect(response?.headers()["x-frame-options"]).toBe("DENY");
  await expect(page).toHaveTitle(/Cross-Chain Aggregator/);

  await page.getByRole("button", { name: "You receive network" }).click();
  await page.getByRole("option", { name: /Ethereum/ }).click();
  await expect(page.getByRole("button", { name: "You receive network" })).toContainText(
    "Ethereum",
  );
  await expect(page.getByRole("button", { name: "You send token" })).toContainText("ETH");
  await expect(page.getByRole("button", { name: "You receive token" })).toContainText("USDC");

  await page.getByLabel("You send amount").fill("1");
  await expect(page.getByText("2 routes", { exact: true })).toBeVisible({ timeout: 15_000 });

  const bestRoute = page.getByRole("button", { name: /^E2EStub DEX/ });
  const secondRoute = page.getByRole("button", { name: /^E2EStub2 DEX/ });
  await expect(bestRoute).toContainText("2,000");
  await expect(secondRoute).toContainText("1,990");
  await expect(bestRoute).toHaveAttribute("aria-pressed", "true");

  await secondRoute.click();
  await expect(secondRoute).toHaveAttribute("aria-pressed", "true");
  await expect(bestRoute).toHaveAttribute("aria-pressed", "false");
  await expect(page.getByText("Selected route")).toBeVisible();
  await expect(page.getByText("E2EStub2").first()).toBeVisible();
});

test("source token defaults to native asset and wallet panel closes on outside click", async ({
  page,
}) => {
  await page.goto("/");

  await page.getByRole("button", { name: "You send network" }).click();
  await page.getByRole("option", { name: /^Solana/ }).click();
  await expect(page.getByRole("button", { name: "You send token" })).toContainText("SOL");

  await page.getByRole("button", { name: "Connect Wallet", exact: true }).click();
  await expect(page.getByRole("button", { name: /Connect EVM wallet/ })).toBeVisible();

  await page.getByRole("button", { name: "You send network" }).click();
  await expect(page.getByRole("button", { name: /Connect EVM wallet/ })).toBeHidden();
});

test("provider notices hide placeholder chatter and sanitize rate limits", async ({
  page,
}) => {
  await page.route("**/api/v1/quotes", async (route) => {
    const response = await route.fetch();
    const body = await response.json();
    body.warnings = [
      "lifi: sender not provided; using a placeholder source address for quoting",
      'bungee unavailable: bungee: rate limited (status 429): {"title":"Error 1015: You are being rate limited","status":429}',
    ];
    await route.fulfill({ response, json: body });
  });
  await page.goto("/");

  await expect(page.getByText("Provider notices")).toBeVisible();
  await expect(
    page.getByText("Bungee unavailable: temporarily rate-limited; try again shortly"),
  ).toBeVisible();
  await expect(page.getByText("sender not provided")).toHaveCount(0);
  await expect(page.getByText("Error 1015")).toHaveCount(0);
});
