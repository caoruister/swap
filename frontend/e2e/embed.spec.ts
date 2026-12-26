import { expect, test } from "@playwright/test";

test("embed page applies presets, branding, theme and hides the disclaimer", async ({
  page,
}) => {
  const response = await page.goto(
    "/embed?from_chain=ethereum&to_chain=ethereum&from_token=ETH&to_token=USDC&amount=1&title=Partner+Swap&brand_name=Partner&brand_logo=%2Ficon.svg&accent=%23f97316&disclaimer=0",
  );
  expect(response?.status()).toBe(200);
  expect(response?.headers()["content-security-policy"]).toContain("frame-ancestors");
  expect(response?.headers()["x-frame-options"]).toBeUndefined();

  await expect(page.getByRole("heading", { name: "Partner Swap" })).toBeVisible();
  await expect(page.getByText("Partner", { exact: true })).toBeVisible();
  await expect(page.getByLabel("You send amount")).toHaveValue("1");
  await expect(page.getByRole("button", { name: "You send network" })).toContainText(
    "Ethereum",
  );
  await expect(page.getByRole("button", { name: "You receive network" })).toContainText(
    "Ethereum",
  );
  await expect(page.getByRole("button", { name: "You send token" })).toContainText("ETH");
  await expect(page.getByRole("button", { name: "You receive token" })).toContainText("USDC");
  await expect(page.locator('img[src="/icon.svg"]')).toBeVisible();
  await expect(page.getByText("Quotes are indicative and non-custodial")).toHaveCount(0);

  const wrapper = page.locator('div[style*="--brand-accent"]').first();
  const accent = await wrapper.evaluate((element) =>
    getComputedStyle(element).getPropertyValue("--brand-accent").trim(),
  );
  expect(accent).toBe("#f97316");

  await expect(page.getByText("3 routes", { exact: true })).toBeVisible({ timeout: 15_000 });
  await expect(page.getByRole("button", { name: /E2EStub2/ })).toBeVisible();
  await expect(page.getByRole("button", { name: /^LI\.FI DEX/ })).toBeVisible();
});

test("embed page replaces CDN error pages with a friendly outage message", async ({
  page,
}) => {
  await page.route("**/api/v1/quotes", async (route) => {
    await route.fulfill({
      status: 502,
      contentType: "text/plain; charset=UTF-8",
      body: "error code: 502",
    });
  });

  await page.goto(
    "/embed?from_chain=ethereum&to_chain=ethereum&from_token=ETH&to_token=USDC&amount=1",
  );
  await expect(
    page
      .getByText("The swap API is temporarily unavailable. Please try again shortly.")
      .first(),
  ).toBeVisible({ timeout: 15_000 });
  await expect(page.getByText("error code: 502")).toHaveCount(0);
});

test("embed page ignores invalid brand and theme parameters", async ({ page }) => {
  await page.goto(
    "/embed?from_chain=ethereum&to_chain=ethereum&from_token=ETH&to_token=USDC&amount=1&brand_logo=javascript%3Aalert(1)&accent=red&accent2=nothex",
  );

  const wrapper = page.locator('div[style*="--brand-accent"]').first();
  await expect(wrapper).toBeVisible();
  const values = await wrapper.evaluate((element) => {
    const style = getComputedStyle(element);
    return {
      accent: style.getPropertyValue("--brand-accent").trim(),
      accent2: style.getPropertyValue("--brand-accent-2").trim(),
    };
  });
  expect(values).toEqual({ accent: "#38bdf8", accent2: "#6366f1" });
  await expect(page.locator('img[src^="javascript"]')).toHaveCount(0);
  await expect(page.getByText("Quotes are indicative and non-custodial")).toBeVisible();
});
