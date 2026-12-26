import { expect, test, type Page } from "@playwright/test";
import { E2E_ADMIN_TOKEN } from "./support/constants";

async function openMoreTools(page: Page) {
  await page.locator("summary", { hasText: "More tools" }).click();
}

async function openWalletComparison(page: Page) {
  await page.locator("summary", { hasText: "Compare SwapMesh with a typical wallet swap" }).click();
}

test("home page compares routes and switches the selected quote", async ({ page }) => {
  const response = await page.goto("/");
  expect(response?.status()).toBe(200);
  expect(response?.headers()["x-frame-options"]).toBe("DENY");
  await expect(page).toHaveTitle(/Cross-Chain Aggregator/);

  await page.getByRole("button", { name: "You receive network" }).click();
  await page.getByRole("option", { name: /Optimism/ }).click();
  await expect(page.getByRole("button", { name: "You receive network" })).toContainText(
    "Optimism",
  );
  await page.getByRole("button", { name: "You send token" }).click();
  await page.getByRole("option", { name: /^USDC\b/ }).click();
  await expect(page.getByRole("button", { name: "You send token" })).toContainText("USDC");
  await expect(page.getByRole("button", { name: "You receive token" })).toContainText("USDC");

  await page.getByLabel("You send amount").fill("100");
  await expect(page.getByText("2 routes", { exact: true })).toBeVisible({ timeout: 15_000 });

  const bestRoute = page.getByRole("button", { name: /^Relay/ });
  const secondRoute = page.getByRole("button", { name: /^LI\.FI/ });
  await expect(bestRoute).toContainText("101.5");
  await expect(secondRoute).toContainText("100");
  await expect(bestRoute.getByText("Best", { exact: true })).toBeVisible();
  await expect(bestRoute.getByText("Fastest", { exact: true })).toBeVisible();
  await expect(
    secondRoute.getByText("−1.5 USDC (−1.48%) vs highest output"),
  ).toBeVisible();
  await expect(bestRoute).toHaveAttribute("aria-pressed", "true");

  await secondRoute.click();
  await expect(secondRoute).toHaveAttribute("aria-pressed", "true");
  await expect(bestRoute).toHaveAttribute("aria-pressed", "false");
  await expect(page.getByText("Selected route")).toBeVisible();
  await expect(page.getByText("LI.FI").first()).toBeVisible();
});

test("home page compares direct transfer providers alongside wallet routes", async ({ page }) => {
  await page.goto("/");
  await page.getByRole("button", { name: "You receive network" }).click();
  await page.getByRole("option", { name: /Ethereum/ }).click();
  await page.getByLabel("You send amount").fill("1");
  await expect(page.getByText("3 routes", { exact: true })).toBeVisible({ timeout: 15_000 });

  const directPanel = page.locator("section").filter({ hasText: "Direct transfer (no wallet)" });
  await expect(directPanel).toBeVisible({ timeout: 15_000 });
  await expect(directPanel.getByText("e2e-direct", { exact: true })).toBeVisible();
  await expect(directPanel.getByText("Fixed rate")).toBeVisible();
  await expect(directPanel.getByText("Best output")).toBeVisible();
  await expect(directPanel.getByText("KYC low")).toBeVisible();

  const link = directPanel.getByRole("link", { name: "Open direct transfer" });
  const href = await link.getAttribute("href");
  expect(href).toContain("/direct?");
  const params = new URL(href ?? "", "http://localhost").searchParams;
  expect(params.get("from_chain")).toBe("eip155:1");
  expect(params.get("to_chain")).toBe("eip155:1");
  expect(params.get("from_token")).toBe("ETH");
  expect(params.get("to_token")).toBe("USDC");
  expect(params.get("amount")).toBe("1");

  const executeDirect = page.getByRole("link", { name: "Swap by direct transfer" });
  await expect(executeDirect).toBeVisible();
  const executeDirectHref = await executeDirect.getAttribute("href");
  expect(executeDirectHref).toContain("/direct?");
  const executeDirectParams = new URL(executeDirectHref ?? "", "http://localhost").searchParams;
  expect(executeDirectParams.get("from_token")).toBe("ETH");
  expect(executeDirectParams.get("to_token")).toBe("USDC");
  expect(executeDirectParams.get("amount")).toBe("1");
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

test("routing strategy selector re-ranks quotes and shows the strategy reason", async ({
  page,
}) => {
  await page.goto("/");
  await page.getByRole("button", { name: "You receive network" }).click();
  await page.getByRole("option", { name: /Ethereum/ }).click();
  await page.getByLabel("You send amount").fill("1");
  await expect(page.getByText("3 routes", { exact: true })).toBeVisible({ timeout: 15_000 });

  const fastest = page.getByRole("radio", { name: "Fastest" });
  await expect(fastest).toHaveAttribute("aria-checked", "false");
  await fastest.click();
  await expect(fastest).toHaveAttribute("aria-checked", "true");
  await expect(page.getByText("Fastest arrival")).toBeVisible({ timeout: 15_000 });
  await expect(
    page.getByText("Prioritizes the shortest estimated arrival time."),
  ).toBeVisible();

  await page.getByRole("radio", { name: "Lowest risk" }).click();
  await expect(
    page.getByText("Prioritizes low-risk routes and providers with better reliability scores."),
  ).toBeVisible({ timeout: 15_000 });
});

test("price alerts can be created, triggered, re-armed and removed", async ({ page }) => {
  await page.goto("/");
  await page.getByRole("button", { name: "You receive network" }).click();
  await page.getByRole("option", { name: /Ethereum/ }).click();
  await page.getByLabel("You send amount").fill("1");
  await expect(page.getByText("3 routes", { exact: true })).toBeVisible({ timeout: 15_000 });
  await openMoreTools(page);

  const alertsPanel = page.locator("section").filter({ hasText: "Price alerts" });
  await expect(alertsPanel).toBeVisible();
  await alertsPanel.getByLabel("Minimum amount received").fill("1500");
  await alertsPanel.getByRole("button", { name: "Create price alert" }).click();
  await expect(alertsPanel.getByText("Price alert saved")).toBeVisible();

  await alertsPanel.getByRole("button", { name: "Check alerts" }).click();
  await expect(alertsPanel.getByText("Triggered", { exact: true })).toBeVisible({
    timeout: 15_000,
  });
  await expect(alertsPanel).toContainText("Best route via lifi");

  await alertsPanel.getByRole("button", { name: "Re-arm" }).click();
  await expect(alertsPanel.getByText("Active", { exact: true })).toBeVisible({
    timeout: 15_000,
  });
  await alertsPanel.getByRole("button", { name: "Remove alert" }).click();
  await expect(alertsPanel.getByText("No price alerts yet")).toBeVisible();
});

test("split route planner compares split legs with the direct quote", async ({ page }) => {
  await page.route("**/api/v1/quotes/split", async (route) => {
    const body = JSON.parse(route.request().postData() || "{}");
    await route.fulfill({
      status: 200,
      contentType: "application/json",
      body: JSON.stringify({
        request_id: "RQ-split-test",
        from_chain_id: "eip155:1",
        to_chain_id: "eip155:1",
        from_token: { chain_id: "eip155:1", address: "native", symbol: "ETH", decimals: 18 },
        to_token: {
          chain_id: "eip155:1",
          address: "0xA0b86991c6218b36c1d19D4a2e9Eb0cE3606eB48",
          symbol: "USDC",
          decimals: 6,
        },
        side: "exact_in",
        plan: {
          amount_in: "1",
          strategy: "best_output",
          legs_requested: body.legs ?? 2,
          legs_feasible: 2,
          feasible: true,
          atomic: false,
          recommended: "split",
          direct: {
            quote_id: "split-x-direct",
            provider: "lifi",
            amount_in: "1",
            amount_out: "2000",
            eta_seconds: 60,
          },
          legs: [
            {
              index: 0,
              quote_id: "split-x-leg1",
              provider: "lifi",
              amount_in: "0.5",
              amount_out: "1050",
              eta_seconds: 30,
            },
            {
              index: 1,
              quote_id: "split-x-leg2",
              provider: "rango",
              amount_in: "0.5",
              amount_out: "1040",
              eta_seconds: 40,
            },
          ],
          split_amount_out: "2090",
          total_eta_seconds: 70,
          improvement_amount_out: "90",
          improvement_percent: "4.5",
        },
      }),
    });
  });

  await page.goto("/");
  await page.getByRole("button", { name: "You receive network" }).click();
  await page.getByRole("option", { name: /Ethereum/ }).click();
  await page.getByLabel("You send amount").fill("1");
  await expect(page.getByText("3 routes", { exact: true })).toBeVisible({ timeout: 15_000 });
  await openMoreTools(page);

  const planner = page.locator("section").filter({ hasText: "Split route planner" });
  await expect(planner).toBeVisible();
  await planner.getByRole("button", { name: "Plan split route" }).click();
  await expect(planner.getByText("Split recommended")).toBeVisible();
  await expect(planner).toContainText("2,090 USDC");
  await expect(planner).toContainText("Leg 1");
  await expect(planner).toContainText("+90 (4.5%) over direct");
});

test("multi-hop route planner compares paths and shows hop details", async ({ page }) => {
  const ethToken = { chain_id: "eip155:1", address: "native", symbol: "ETH", name: "Ether", decimals: 18 };
  const usdcToken = {
    chain_id: "eip155:1",
    address: "0xA0b86991c6218b36c1d19D4a2e9Eb0cE3606eB48",
    symbol: "USDC",
    name: "USD Coin",
    decimals: 6,
  };
  const usdtToken = {
    chain_id: "eip155:1",
    address: "0xdAC17F958D2ee523a2206206994597C13D831ec7",
    symbol: "USDT",
    name: "Tether",
    decimals: 6,
  };
  const uniToken = {
    chain_id: "eip155:1",
    address: "0x1f9840a85d5aF5bf1D1762F925BDADdC4201F984",
    symbol: "UNI",
    name: "Uniswap",
    decimals: 18,
  };

  await page.route("**/api/v1/quotes/multihop", async (route) => {
    await route.fulfill({
      status: 200,
      contentType: "application/json",
      body: JSON.stringify({
        request_id: "RQ-multihop-test",
        from_chain_id: "eip155:1",
        to_chain_id: "eip155:1",
        from_token: ethToken,
        to_token: uniToken,
        side: "exact_in",
        plan: {
          amount_in: "1",
          strategy: "best_output",
          max_hops: 2,
          atomic: false,
          recommended: "multihop",
          reason:
            "Multi-hop via USDC (Ethereum) returns 20 UNI more (+20%) than the best direct route.",
          direct: {
            quote_id: "mh-x-direct",
            provider: "lifi",
            amount_in: "1",
            amount_out: "100",
            eta_seconds: 60,
          },
          paths: [
            {
              index: 0,
              intermediate_tokens: [usdcToken],
              feasible: true,
              amount_out: "120",
              total_eta_seconds: 70,
              improvement_amount_out: "20",
              improvement_percent: "20",
              hops: [
                {
                  index: 0,
                  from_token: ethToken,
                  to_token: usdcToken,
                  quote_id: "mh-x-p0-h1",
                  provider: "lifi",
                  amount_in: "1",
                  amount_out: "1000",
                  eta_seconds: 30,
                },
                {
                  index: 1,
                  from_token: usdcToken,
                  to_token: uniToken,
                  quote_id: "mh-x-p0-h2",
                  provider: "rango",
                  amount_in: "1000",
                  amount_out: "120",
                  eta_seconds: 40,
                },
              ],
            },
            {
              index: 1,
              intermediate_tokens: [usdtToken],
              feasible: false,
              hops: [
                {
                  index: 0,
                  from_token: ethToken,
                  to_token: usdtToken,
                  error: "no executable quote available",
                },
              ],
              error: "hop 1 has no executable quote",
            },
          ],
          best_path_index: 0,
          improvement_amount_out: "20",
          improvement_percent: "20",
          warnings: [
            "Multi-hop routes are non-atomic: each hop is a separate swap that must be signed or sent individually.",
          ],
        },
      }),
    });
  });

  await page.goto("/");
  await page.getByRole("button", { name: "You receive network" }).click();
  await page.getByRole("option", { name: /Ethereum/ }).click();
  await page.getByLabel("You send amount").fill("1");
  await expect(page.getByText("3 routes", { exact: true })).toBeVisible({ timeout: 15_000 });
  await openMoreTools(page);

  const planner = page.locator("section").filter({ hasText: "Multi-hop route planner" });
  await expect(planner).toBeVisible();
  await planner.getByRole("button", { name: "Find multi-hop routes" }).click();
  await expect(planner.getByText("Multi-hop recommended")).toBeVisible();
  await expect(planner).toContainText("via USDC (Ethereum)");
  await expect(planner).toContainText("Best path");
  await expect(planner).toContainText("Hop 1 · ETH → USDC");
  await expect(planner).toContainText("Hop 2 · USDC → UNI");
  await expect(planner).toContainText("+20 (20%) over direct");
  await expect(planner).toContainText("Multi-hop routes are non-atomic");
});

test("home page explains why SwapMesh differs from wallet swaps", async ({ page }) => {
  await page.goto("/");
  const why = page.getByRole("region", { name: "Why SwapMesh" });
  await expect(why).toBeVisible();
  await expect(
    why.getByRole("heading", {
      name: "Your wallet holds assets. SwapMesh helps you choose where to swap.",
    }),
  ).toBeVisible();
  await openWalletComparison(page);
  await expect(why.getByRole("columnheader", { name: "Capability" })).toBeVisible();
  await expect(
    why.getByRole("cell", { name: "Quote without connecting a wallet" }),
  ).toBeVisible();
  await expect(why.getByRole("link", { name: /Wallet vs SwapMesh benchmark/ })).toHaveAttribute(
    "href",
    "/benchmark",
  );
  await expect(
    why.getByRole("link", { name: /Recorded provider comparison/ }),
  ).toHaveAttribute("href", "/compare");
  await expect(
    why.getByRole("link", { name: /Provider scores and disclosures/ }),
  ).toHaveAttribute("href", "/providers");
});

test.describe("phone viewport", () => {
  test.use({ viewport: { width: 390, height: 844 }, isMobile: true, hasTouch: true });

  test("home page leads with quote, comparison and execution and collapses secondary tools", async ({
    page,
  }) => {
    await page.goto("/");

    const mobileNav = page.getByRole("navigation", { name: "Sections" });
    await expect(mobileNav).toBeVisible();
    await expect(mobileNav.getByRole("link", { name: "Swap routes" })).toBeVisible();

    await expect(page.getByRole("heading", { name: "Compare. Route. Swap." })).toBeVisible();
    await expect(page.getByRole("heading", { name: "Price alerts" })).toBeHidden();
    await expect(page.getByRole("heading", { name: "Split route planner" })).toBeHidden();
    await expect(page.getByRole("heading", { name: "Recent swaps" })).toBeHidden();

    await page.getByRole("button", { name: "You receive network" }).click();
    await page.getByRole("option", { name: /Ethereum/ }).click();
    await page.getByLabel("You send amount").fill("1");
    await expect(page.getByText("3 routes", { exact: true })).toBeVisible({ timeout: 15_000 });
    await expect(page.getByRole("button", { name: "Connect Wallet to Execute" })).toBeVisible();

    const overflow = await page.evaluate(
      () => document.documentElement.scrollWidth - window.innerWidth,
    );
    expect(overflow).toBeLessThanOrEqual(0);

    await openMoreTools(page);
    await expect(page.getByRole("heading", { name: "Price alerts" })).toBeVisible();
  });
});

test("client intent events reach the funnel endpoint", async ({ page, request }) => {
  const posted: string[] = [];
  page.on("request", (req) => {
    if (req.url().includes("/api/v1/events") && req.method() === "POST") {
      posted.push(req.url());
    }
  });

  await page.goto("/direct");
  await expect.poll(() => posted.length).toBeGreaterThan(0);

  const response = await request.post("/api/v1/events", { data: { event: "wallet_connect" } });
  expect(response.status()).toBe(204);

  const invalid = await request.post("/api/v1/events", { data: { event: "not-an-event" } });
  expect(invalid.status()).toBe(400);

  await expect
    .poll(async () => {
      const funnel = await request.get("/api/v1/admin/funnel?window=24h", {
        headers: { "X-Admin-Token": E2E_ADMIN_TOKEN },
      });
      if (funnel.status() !== 200) return false;
      const body = (await funnel.json()) as {
        stages?: Array<{ stage: string; wallet: number; direct: number }>;
      };
      const intent = body.stages?.find((stage) => stage.stage === "intent");
      return Boolean(intent && intent.direct >= 1 && intent.wallet >= 1);
    })
    .toBe(true);
});
