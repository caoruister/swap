import { expect, test } from "@playwright/test";
import { API_URL } from "./support/constants";

test("direct swap API exposes providers, quotes and validation", async ({ request }) => {
  const providers = await request.get(`${API_URL}/v1/direct/providers`);
  expect(providers.status()).toBe(200);
  const providerBody = await providers.json();
  expect(providerBody.providers).toHaveLength(1);
  expect(providerBody.providers[0].name).toBe("e2e-direct");
  expect(providerBody.providers[0].status).toBe("active");
  expect(providerBody.providers[0].custodial).toBe(true);
  expect(providerBody.disclosures.length).toBeGreaterThan(0);

  const quotes = await request.post(`${API_URL}/v1/direct/quotes`, {
    data: {
      from_chain_id: "bip122:000000000019d6689c085ae165831e93",
      from_token: "BTC",
      to_chain_id: "tron:728126428",
      to_token: "USDT",
      amount: "0.1",
    },
  });
  expect(quotes.status()).toBe(200);
  const quoteBody = await quotes.json();
  expect(quoteBody.best_provider).toBe("e2e-direct");
  expect(quoteBody.quotes[0].amount_out).toBe("9842.16");
  expect(quoteBody.quotes[0].custodial).toBe(true);
  expect(quoteBody.quotes[0].min_amount).toBe("0.001");

  const badRecipient = await request.post(`${API_URL}/v1/direct/orders`, {
    data: {
      from_chain_id: "bip122:000000000019d6689c085ae165831e93",
      from_token: "BTC",
      to_chain_id: "tron:728126428",
      to_token: "USDT",
      amount: "0.1",
      recipient: "not-a-tron-address",
    },
  });
  expect(badRecipient.status()).toBe(400);
});

test("direct swap compares providers, creates an order and tracks status", async ({ page }) => {
  await page.goto("/direct");
  await expect(
    page.getByRole("heading", { name: "Direct swap without a wallet" }),
  ).toBeVisible();
  await expect(page.locator('script[type="application/ld+json"]')).toHaveCount(1);

  await page.getByLabel("You send amount").fill("0.1");
  await page.getByLabel("Recipient address").fill("T9yD14Nj9j7xAB4dbGeiX9h8unkKHxuWwb");
  await page
    .getByLabel("Refund address (optional)")
    .fill("bc1qw508d6qejxtdg4y5r3zarvary0c5xw7kv8f3t4");
  await page.getByRole("button", { name: "Get transfer quotes" }).click();

  await expect(page.getByText("1 provider compared")).toBeVisible({ timeout: 15_000 });
  await expect(page.getByText("Best output").first()).toBeVisible();
  await expect(page.getByText("9,842.16 USDT")).toBeVisible();
  await expect(page.getByText("Third-party custody").first()).toBeVisible();
  await expect(page.getByText("Direct transfer disclosures")).toBeVisible();

  await page.getByRole("button", { name: "Create transfer order" }).click();
  await expect(page.getByRole("heading", { name: "Transfer order" })).toBeVisible({
    timeout: 15_000,
  });
  await expect(page.getByText("Awaiting deposit")).toBeVisible();
  const orderId = (await page.getByText(/^dso-/).first().textContent())?.trim() ?? "";
  expect(orderId).toMatch(/^dso-/);
  await expect(
    page.getByText("bc1qdirecte2edepositaddress0000000000000000"),
  ).toBeVisible();
  await expect(page.getByText("E2E-123")).toBeVisible();
  await expect(page.getByText("A memo/tag is required for this deposit")).toBeVisible();

  await page.getByText("Show QR code").click();
  const depositQr = page.getByAltText(/QR code for deposit address/);
  await expect(depositQr).toBeVisible();
  await expect(depositQr).toHaveAttribute("src", /^data:image\/png;base64,/);

  await page.getByRole("button", { name: "Copy", exact: true }).first().click();
  await expect(page.getByRole("button", { name: "Copied", exact: true }).first()).toBeVisible();

  await page.getByRole("button", { name: "Refresh status" }).click();
  await expect(page.getByText("Confirming deposit")).toBeVisible({ timeout: 15_000 });
  await page.getByRole("button", { name: "Refresh status" }).click();
  await expect(page.getByText("Completed", { exact: true })).toBeVisible({ timeout: 15_000 });
  await expect(page.getByText("0xdirecte2epayouttx")).toBeVisible();

  await page.getByRole("button", { name: "Start a new order" }).click();
  await expect(page.getByRole("heading", { name: "Transfer order" })).toHaveCount(0);
  await expect(page.getByRole("heading", { name: "Recent direct orders" })).toBeVisible();
  const recentOrder = page.getByRole("link", { name: new RegExp(orderId) });
  await expect(recentOrder).toBeVisible();
  await expect(recentOrder).toContainText("Completed");
  await page.getByRole("button", { name: "Clear" }).click();
  await expect(page.getByRole("heading", { name: "Recent direct orders" })).toHaveCount(0);
});

test("quote-only direct providers are labelled and block order creation", async ({ page }) => {
  await page.route("**/api/v1/direct/quotes", async (route) => {
    const response = await route.fetch();
    const body = await response.json();
    delete body.best_provider;
    body.quotes = (body.quotes ?? []).map((quote: Record<string, unknown>) => ({
      ...quote,
      provider: "changenow",
      executable: false,
      fixed: false,
      warnings: [
        "ChangeNOW quote is informational only: configure SWAP_CHANGENOW_API_KEY to create ChangeNOW orders.",
      ],
    }));
    await route.fulfill({ response, json: body });
  });

  await page.goto("/direct");
  await page.getByLabel("You send amount").fill("0.1");
  await page.getByLabel("Recipient address").fill("T9yD14Nj9j7xAB4dbGeiX9h8unkKHxuWwb");
  await page.getByRole("button", { name: "Get transfer quotes" }).click();

  await expect(page.getByText("1 provider compared")).toBeVisible({ timeout: 15_000 });
  const quoteRow = page.getByRole("radio", { name: /ChangeNOW Quote only/ });
  await expect(quoteRow).toBeVisible();
  await expect(quoteRow).toContainText("Quote only");
  await expect(page.getByRole("button", { name: "Create transfer order" })).toBeDisabled();
  await expect(
    page.getByText("This provider is quote-only right now. Select an executable provider to create an order."),
  ).toBeVisible();
});

test("swap pair page links to prefilled direct swap flow", async ({ page }) => {
  await page.goto("/swap/eth-to-sol");
  const link = page.getByRole("link", { name: "Open direct swap" });
  await expect(link).toBeVisible();
  const href = await link.getAttribute("href");
  expect(href).toContain("/direct?");
  expect(href).toContain("from_chain=ethereum");
  expect(href).toContain("to_chain=solana");
  expect(href).toContain("from_token=ETH");
  expect(href).toContain("to_token=SOL");
  expect(href).toContain("amount=1");

  await link.click();
  await expect(page).toHaveURL(/\/direct\?/);
  const directMain = page.locator("main").filter({
    has: page.getByRole("heading", { name: "Direct swap without a wallet" }),
  });
  await expect(directMain).toBeVisible();
  await expect(directMain.getByLabel("You send amount")).toHaveValue("1");

  await directMain
    .getByLabel("Recipient address")
    .fill("11111111111111111111111111111111");
  const quoteRequest = page.waitForRequest(
    (request) =>
      request.url().includes("/api/v1/direct/quotes") && request.method() === "POST",
  );
  await directMain.getByRole("button", { name: "Get transfer quotes" }).click();
  const payload = (await quoteRequest).postDataJSON();
  expect(payload.from_chain_id).toBe("eip155:1");
  expect(payload.to_chain_id).toBe("solana:5eykt4UsFv8P8NJdTREpY1vzqKqZKvdp");
  expect(payload.from_token).toBe("ETH");
  expect(payload.to_token).toBe("SOL");
  expect(payload.amount).toBe("1");
  await expect(directMain.getByText("1 provider compared")).toBeVisible({ timeout: 15_000 });
});

test("shareable direct order tracking page loads and refreshes status", async ({
  page,
  request,
}) => {
  const created = await request.post(`${API_URL}/v1/direct/orders`, {
    data: {
      from_chain_id: "bip122:000000000019d6689c085ae165831e93",
      from_token: "BTC",
      to_chain_id: "tron:728126428",
      to_token: "USDT",
      amount: "0.1",
      recipient: "T9yD14Nj9j7xAB4dbGeiX9h8unkKHxuWwb",
    },
  });
  expect(created.status()).toBe(201);
  const createdBody = (await created.json()) as {
    order: { id: string };
  };
  const orderId = createdBody.order.id;

  await page.goto(`/direct/order/${orderId}`);
  await expect(
    page.getByRole("heading", { name: "Direct order tracking" }),
  ).toBeVisible();
  await expect(page.locator('meta[name="robots"]')).toHaveAttribute(
    "content",
    "noindex, nofollow",
  );
  await expect(page.getByText(orderId)).toBeVisible();
  await expect(page.getByText("Confirming deposit")).toBeVisible({ timeout: 15_000 });
  await expect(
    page.getByText("bc1qdirecte2edepositaddress0000000000000000"),
  ).toBeVisible();

  await page.getByRole("button", { name: "Refresh status" }).click();
  await expect(page.getByText("Completed", { exact: true })).toBeVisible({
    timeout: 15_000,
  });
  await expect(page.getByText("0xdirecte2epayouttx")).toBeVisible();
  await page.getByRole("button", { name: "Copy tracking link" }).click();
  await expect(
    page.getByRole("button", { name: "Tracking link copied" }),
  ).toBeVisible();

  await page.goto(`/direct?order=${orderId}`);
  await expect(page.getByRole("heading", { name: "Transfer order" })).toBeVisible({
    timeout: 15_000,
  });
  await expect(page.getByText("Completed", { exact: true })).toBeVisible();
});

test("direct order creation reuses an idempotency key when retried", async ({ page }) => {
  const bodies: Array<Record<string, unknown>> = [];
  let attempts = 0;
  await page.route("**/api/v1/direct/orders", async (route) => {
    if (route.request().method() !== "POST") {
      await route.continue();
      return;
    }
    attempts += 1;
    bodies.push((route.request().postDataJSON() ?? {}) as Record<string, unknown>);
    if (attempts === 1) {
      await route.fulfill({
        status: 502,
        contentType: "application/json",
        body: JSON.stringify({ error: "provider temporarily unavailable" }),
      });
      return;
    }
    await route.continue();
  });

  await page.goto("/direct");
  await page.getByLabel("You send amount").fill("0.1");
  await page.getByLabel("Recipient address").fill("T9yD14Nj9j7xAB4dbGeiX9h8unkKHxuWwb");
  await page.getByRole("button", { name: "Get transfer quotes" }).click();
  await expect(page.getByText("1 provider compared")).toBeVisible({ timeout: 15_000 });

  await page.getByRole("button", { name: "Create transfer order" }).click();
  await expect(page.getByText("provider temporarily unavailable")).toBeVisible({
    timeout: 15_000,
  });
  await page.getByRole("button", { name: "Create transfer order" }).click();
  await expect(page.getByRole("heading", { name: "Transfer order" })).toBeVisible({
    timeout: 15_000,
  });

  expect(bodies).toHaveLength(2);
  const [firstKey, secondKey] = bodies.map((body) => String(body.idempotency_key ?? ""));
  expect(firstKey).toMatch(/^[A-Za-z0-9_-]{8,128}$/);
  expect(secondKey).toBe(firstKey);
});
