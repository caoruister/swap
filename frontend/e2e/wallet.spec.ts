import { randomBytes } from "node:crypto";
import { expect, test, type Page } from "@playwright/test";
import type { Eip1193Provider } from "../lib/wallet";

interface MockSentTx extends Record<string, string> {
  hash: string;
}

declare global {
  interface Window {
    __mockWallet: {
      sentTxs: MockSentTx[];
      switchCalls: string[];
      getChainId: () => string;
    };
  }
}

function randomEvmAddress(): string {
  return `0x${randomBytes(20).toString("hex")}`;
}

function installMockWallet(address: string) {
  let chainId = "0x2105";
  let nonce = 0;
  const listeners = new Map<string, Set<(...args: unknown[]) => void>>();

  const emit = (event: string, ...args: unknown[]) => {
    for (const handler of listeners.get(event) ?? []) {
      handler(...args);
    }
  };

  window.__mockWallet = {
    sentTxs: [],
    switchCalls: [],
    getChainId: () => chainId,
  };

  const provider: Eip1193Provider = {
    request: async ({ method, params }) => {
      if (method === "eth_requestAccounts" || method === "eth_accounts") {
        return [address];
      }
      if (method === "eth_chainId") {
        return chainId;
      }
      if (method === "wallet_switchEthereumChain") {
        const first = Array.isArray(params) ? params[0] : undefined;
        const requested =
          typeof first === "object" && first !== null && "chainId" in first
            ? String((first as { chainId?: unknown }).chainId ?? "")
            : "";
        window.__mockWallet.switchCalls.push(requested);
        chainId = requested;
        emit("chainChanged", requested);
        return null;
      }
      if (method === "eth_sendTransaction") {
        const first = Array.isArray(params) ? params[0] : undefined;
        const tx =
          typeof first === "object" && first !== null
            ? (first as Record<string, string>)
            : {};
        nonce += 1;
        const hash = `0x${nonce.toString(16).padStart(64, "0")}`;
        window.__mockWallet.sentTxs.push({ hash, ...tx });
        return hash;
      }
      if (method === "eth_getTransactionReceipt") {
        const hash = Array.isArray(params) ? String(params[0] ?? "") : "";
        return {
          status: "0x1",
          transactionHash: hash,
          blockNumber: "0x1",
        };
      }
      throw new Error(`Unsupported mock wallet method: ${method}`);
    },
    on: (event, handler) => {
      const handlers = listeners.get(event) ?? new Set<(...args: unknown[]) => void>();
      handlers.add(handler);
      listeners.set(event, handlers);
    },
    removeListener: (event, handler) => {
      listeners.get(event)?.delete(handler);
    },
  };

  window.ethereum = provider;
}

async function selectLifiCrossChainRoute(page: Page) {
  await page.getByRole("button", { name: "You receive network" }).click();
  await page.getByRole("option", { name: /Arbitrum/ }).click();
  await expect(page.getByRole("button", { name: "You receive network" })).toContainText(
    "Arbitrum",
  );

  await page.getByRole("button", { name: "You send token" }).click();
  await page.getByRole("option", { name: /^USDC\b/ }).click();
  await expect(page.getByRole("button", { name: "You send token" })).toContainText("USDC");
  await expect(page.getByRole("button", { name: "You receive token" })).toContainText("USDC");

  await page.getByLabel("You send amount").fill("100");
  await expect(page.getByText("1 route", { exact: true })).toBeVisible({ timeout: 15_000 });

  const routeButton = page.getByRole("button", { name: /LI\.FI/ });
  await expect(routeButton).toBeVisible();
  return routeButton;
}

test("wallet execution approves, switches network, submits and tracks history", async ({
  page,
  request,
}) => {
  const address = randomEvmAddress();
  await page.addInitScript(installMockWallet, address);
  const response = await page.goto("/");
  expect(response?.status()).toBe(200);

  const routeButton = await selectLifiCrossChainRoute(page);
  await expect(routeButton).toContainText("100");

  await page.getByRole("button", { name: "Connect Wallet to Execute" }).click();
  await expect(page.getByText("Wallet connected")).toBeVisible();
  const executeButton = page.getByRole("button", { name: "Execute Swap" });
  await expect(executeButton).toBeEnabled();
  await executeButton.click();

  await expect(page.getByText(/Source transaction confirmed/)).toBeVisible({
    timeout: 30_000,
  });
  await expect(page.getByText("Completed", { exact: true }).first()).toBeVisible({
    timeout: 10_000,
  });

  const wallet = await page.evaluate(() => ({
    sentTxs: window.__mockWallet.sentTxs,
    switchCalls: window.__mockWallet.switchCalls,
    chainId: window.__mockWallet.getChainId(),
  }));
  expect(wallet.chainId).toBe("0x1");
  expect(wallet.switchCalls).toContain("0x1");
  expect(wallet.sentTxs).toHaveLength(2);

  const [approvalTx, swapTx] = wallet.sentTxs;
  expect(approvalTx.to.toLowerCase()).toBe("0xa0b86991c6218b36c1d19d4a2e9eb0ce3606eb48");
  expect(approvalTx.data?.startsWith("0x095ea7b3")).toBe(true);
  expect(swapTx.to.toLowerCase()).toBe("0x3333333333333333333333333333333333333333");
  expect(swapTx.data).toBe("0x12345678");
  expect(swapTx.value).toBe("0x0");

  const historyResponse = await request.get(
    `/api/v1/swap/history?address=${address}&limit=5`,
  );
  expect(historyResponse.status()).toBe(200);
  const history = (await historyResponse.json()) as {
    swaps: Array<{
      tx_hash: string;
      approval_tx_hash?: string;
      status: string;
      provider: string;
    }>;
  };
  const record = history.swaps.find((swap) => swap.tx_hash === swapTx.hash);
  expect(record).toBeTruthy();
  expect(record?.provider).toBe("lifi");
  expect(record?.status).toBe("done");
  expect(record?.approval_tx_hash).toBe(approvalTx.hash);
});

test("expired quote blocks execution until quotes are refreshed", async ({ page }) => {
  let quoteExpired = true;
  await page.route("**/api/v1/quotes", async (route) => {
    const response = await route.fetch();
    const payload = (await response.json()) as {
      quotes?: Array<Record<string, unknown>>;
    };
    if (quoteExpired && payload.quotes) {
      payload.quotes = payload.quotes.map((quote) => ({
        ...quote,
        expires_at: new Date(Date.now() - 5_000).toISOString(),
      }));
    }
    await route.fulfill({ response, json: payload });
  });

  await page.addInitScript(installMockWallet, randomEvmAddress());
  await page.goto("/");
  const routeButton = await selectLifiCrossChainRoute(page);
  await routeButton.click();

  await page.getByRole("button", { name: "Connect Wallet to Execute" }).click();
  await expect(page.getByText("Wallet connected")).toBeVisible();

  const executeButton = page.getByRole("button", { name: "Execute Swap" });
  await expect(executeButton).toBeDisabled();
  await expect(page.getByText(/This quote has expired/)).toBeVisible();
  await expect(page.getByText("Expired", { exact: true })).toBeVisible();

  quoteExpired = false;
  await page.getByRole("button", { name: "Refresh quotes" }).click();
  await expect(executeButton).toBeEnabled({ timeout: 15_000 });
  await expect(page.getByText("Quote expires")).toBeVisible();
  await expect(page.getByText(/This quote has expired/)).toHaveCount(0);

  const sentTxs = await page.evaluate(() => window.__mockWallet.sentTxs);
  expect(sentTxs).toHaveLength(0);
});

test("tracking can be retried after a transient failure without duplicate history", async ({
  page,
  request,
}) => {
  const address = randomEvmAddress();
  let trackAttempts = 0;
  await page.route("**/api/v1/swap/track", async (route) => {
    trackAttempts += 1;
    if (trackAttempts === 1) {
      await route.fetch();
      await route.fulfill({
        status: 502,
        contentType: "application/json",
        body: JSON.stringify({ error: "temporary tracking outage" }),
      });
      return;
    }
    await route.continue();
  });

  await page.addInitScript(installMockWallet, address);
  await page.goto("/");
  const routeButton = await selectLifiCrossChainRoute(page);
  await routeButton.click();

  await page.getByRole("button", { name: "Connect Wallet to Execute" }).click();
  await expect(page.getByText("Wallet connected")).toBeVisible();
  const executeButton = page.getByRole("button", { name: "Execute Swap" });
  await expect(executeButton).toBeEnabled();
  await executeButton.click();

  await expect(page.getByText(/Source transaction confirmed/)).toBeVisible({
    timeout: 30_000,
  });
  await expect(page.getByText(/temporary tracking outage/)).toBeVisible();
  await expect(page.getByText("No swaps yet")).toBeVisible();

  const sentTxs = await page.evaluate(() => window.__mockWallet.sentTxs);
  expect(sentTxs).toHaveLength(2);

  await page.getByRole("button", { name: "Retry tracking" }).click();
  await expect(page.getByText("Completed", { exact: true }).first()).toBeVisible({
    timeout: 15_000,
  });
  await expect(page.getByText(/temporary tracking outage/)).toHaveCount(0);
  await expect(page.getByRole("button", { name: "Retry tracking" })).toHaveCount(0);
  expect(trackAttempts).toBe(2);

  const historyResponse = await request.get(
    `/api/v1/swap/history?address=${address}&limit=5`,
  );
  expect(historyResponse.status()).toBe(200);
  const history = (await historyResponse.json()) as {
    swaps: Array<{ tx_hash: string; status: string; provider: string }>;
  };
  const records = history.swaps.filter((swap) => swap.tx_hash === sentTxs[1].hash);
  expect(records).toHaveLength(1);
  expect(records[0].provider).toBe("lifi");
  expect(records[0].status).toBe("done");
});
