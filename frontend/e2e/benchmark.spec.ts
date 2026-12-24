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
