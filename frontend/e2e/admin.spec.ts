import { expect, test } from "@playwright/test";
import { E2E_ADMIN_TOKEN, E2E_API_KEY, E2E_ENV_LABEL } from "./support/constants";

test("admin console authenticates, manages keys and shows usage", async ({ page, request }) => {
  const quoteResponse = await request.post("/api/v1/quotes", {
    headers: { "X-API-Key": E2E_API_KEY },
    data: {
      from_chain_id: "eip155:1",
      to_chain_id: "eip155:1",
      from_token: "ETH",
      to_token: "USDC",
      amount: "0.1",
    },
  });
  expect(quoteResponse.status()).toBe(200);

  const crossChainQuote = await request.post("/api/v1/quotes", {
    data: {
      from_chain_id: "eip155:1",
      to_chain_id: "eip155:42161",
      from_token: "ETH",
      to_token: "USDC",
      amount: "0.1",
    },
  });
  expect(crossChainQuote.status()).toBe(200);

  const response = await page.goto("/admin");
  expect(response?.status()).toBe(200);
  expect(response?.headers()["x-frame-options"]).toBe("DENY");
  await expect(page.locator('meta[name="robots"]')).toHaveAttribute(
    "content",
    /noindex/i,
  );
  await expect(page.getByRole("heading", { name: "API key administration" })).toBeVisible();

  await page.getByLabel("Admin token").fill("wrong-token");
  await page.getByRole("button", { name: "Unlock admin" }).click();
  await expect(page.getByText("Invalid admin token.")).toBeVisible();

  await page.getByLabel("Admin token").fill(E2E_ADMIN_TOKEN);
  await page.getByRole("button", { name: "Unlock admin" }).click();
  await expect(page.getByText("Admin session unlocked")).toBeVisible();
  await expect(page.getByText(E2E_ENV_LABEL, { exact: true }).first()).toBeVisible();
  await expect(page.getByText("Set via")).toBeVisible();
  await expect(page.getByText("Fingerprint").first()).toBeVisible();

  const providerSection = page.locator("section").filter({ hasText: "Provider health" });
  await expect(providerSection).toBeVisible();
  await expect(providerSection).toContainText("Cross-chain: lifi, bungee, rango, relay");
  await expect(providerSection).toContainText("Same-chain: jupiter");
  const lifiCard = providerSection.locator("article").filter({ hasText: "lifi" });
  await expect(lifiCard).toContainText("Cross-chain");
  await expect(lifiCard).toContainText("Configured");
  const lifiQuoteRow = lifiCard.locator("tr").filter({ hasText: "quote" });
  await expect(lifiQuoteRow).toBeVisible();
  const lifiQuoteCells = await lifiQuoteRow.locator("td").allTextContents();
  expect(Number(lifiQuoteCells[1])).toBeGreaterThanOrEqual(1);
  const jupiterCard = providerSection.locator("article").filter({ hasText: "jupiter" });
  await expect(jupiterCard).toContainText("Same-chain");
  await expect(jupiterCard).toContainText("No observed calls yet.");
  await page.getByRole("button", { name: "Refresh providers" }).click();
  await expect(page.getByRole("button", { name: "Refresh providers" })).toBeEnabled();

  const scoreSection = page.locator("section").filter({ hasText: "Provider scores" });
  await expect(scoreSection).toBeVisible();
  await expect(scoreSection).toContainText("Rated coverage ≥ 60%");
  const lifiScoreCard = scoreSection.locator("article").filter({ hasText: "lifi" });
  await expect(lifiScoreCard).toContainText("Cross-chain");
  await expect(lifiScoreCard).toContainText("Unrated");

  const revenueSection = page.locator("section").filter({ hasText: "Platform fee revenue" });
  await expect(revenueSection).toBeVisible();
  await expect(revenueSection).toContainText("Settled fees $");
  await expect(revenueSection).toContainText("API keys");
  await expect(revenueSection).toContainText("Window 30d");
  await revenueSection.getByRole("button", { name: "7d", exact: true }).click();
  await expect(revenueSection).toContainText("Window 7d");

  const envUsageRow = page.locator("table tbody tr").filter({ hasText: E2E_ENV_LABEL });
  await expect(envUsageRow).toBeVisible();
  const envCells = await envUsageRow.locator("td").allTextContents();
  expect(Number(envCells[1])).toBeGreaterThanOrEqual(1);
  expect(Number(envCells[2])).toBeGreaterThanOrEqual(1);
  await expect(envUsageRow).toContainText("60 req/min");

  const month = new Date().toISOString().slice(0, 7);
  await page.getByLabel("Usage month").fill(month);
  await page.getByRole("button", { name: "Load month" }).click();
  await expect(page.locator("main")).toContainText(`Scope: ${month}`);
  await page.getByRole("button", { name: "All time" }).click();
  await expect(page.locator("main")).toContainText("Scope: All time");

  const label = `e2e-managed-${Date.now().toString(36)}`;
  await page.getByLabel("Key label").fill(label);
  await page.getByLabel("Rate limit RPM").fill("120");
  await page.getByRole("button", { name: "Create key" }).click();
  await expect(page.getByText(`New API key: ${label}`)).toBeVisible();
  const secret = await page.locator('div[role="status"] code').first().textContent();
  expect(secret).toMatch(/^swp_[0-9a-f]{64}$/);
  await expect(page.getByText(label, { exact: true }).first()).toBeVisible();
  await expect(page.getByText("120 req/min").first()).toBeVisible();
  await expect(page.getByText("managed", { exact: true }).first()).toBeVisible();

  await page.getByRole("button", { name: "Copy key" }).click();
  await expect(page.getByRole("button", { name: "Copied" })).toBeVisible();

  await page.getByLabel("Key label").fill(label);
  await page.getByRole("button", { name: "Create key" }).click();
  await expect(page.getByText("API key label already exists")).toBeVisible();

  await page.getByRole("button", { name: `Revoke ${label}` }).click();
  await page.getByRole("button", { name: `Confirm revoke ${label}` }).click();
  await expect(page.getByText(`Revoked API key "${label}"`)).toBeVisible();
  await expect(page.getByText(`New API key: ${label}`)).toHaveCount(0);
  await expect(page.getByRole("button", { name: `Revoke ${label}` })).toHaveCount(0);
  await expect(page.locator("code", { hasText: /^swp_/ })).toHaveCount(0);
  await expect(page.getByText(E2E_ENV_LABEL, { exact: true }).first()).toBeVisible();

  await page.getByRole("button", { name: "Lock" }).click();
  await expect(page.getByRole("button", { name: "Unlock admin" })).toBeVisible();
  await expect(page.getByLabel("Admin token")).toHaveValue("");
});
