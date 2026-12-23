import { expect, test, type Page } from "@playwright/test";
import { Keypair } from "@solana/web3.js";
import type { SolanaProvider } from "../lib/solana";

interface MockSignedTransaction {
  signature: string;
  serializedLength: number;
}

declare global {
  interface Window {
    __mockPhantom: {
      signed: MockSignedTransaction[];
    };
  }
}

const SOLANA_SIGNATURE = "4".repeat(88);
const SOLANA_CROSSCHAIN_SIGNATURE = "5".repeat(88);

function installMockPhantom({
  address,
  signature,
  rejectSign = false,
}: {
  address: string;
  signature: string;
  rejectSign?: boolean;
}) {
  const state = { signed: [] as MockSignedTransaction[] };
  let connected = false;
  let publicKey: { toString: () => string; toBase58: () => string } | null = null;
  const listeners = new Map<string, Set<(...args: unknown[]) => void>>();

  const emit = (event: string, ...args: unknown[]) => {
    for (const handler of listeners.get(event) ?? []) {
      handler(...args);
    }
  };

  Object.defineProperty(window, "__mockPhantom", {
    value: state,
    configurable: true,
    writable: false,
  });

  const provider: SolanaProvider = {
    get publicKey() {
      return publicKey;
    },
    get isConnected() {
      return connected;
    },
    connect: async () => {
      connected = true;
      publicKey = {
        toString: () => address,
        toBase58: () => address,
      };
      emit("connect", publicKey);
      return { publicKey };
    },
    disconnect: async () => {
      connected = false;
      publicKey = null;
      emit("disconnect");
    },
    signAndSendTransaction: async (transaction) => {
      if (rejectSign) {
        const rejection = new Error("User rejected the request.");
        (rejection as Error & { code?: number }).code = 4001;
        throw rejection;
      }
      state.signed.push({
        signature,
        serializedLength: transaction.serialize().length,
      });
      return { signature };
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

  window.phantom = { solana: provider };
  window.solana = provider;
}

async function selectJupiterRoute(page: Page) {
  await page.getByRole("button", { name: "You send network" }).click();
  await page.getByRole("option", { name: /Solana/ }).click();
  await expect(page.getByRole("button", { name: "You send network" })).toContainText(
    "Solana",
  );
  await expect(page.getByRole("button", { name: "You receive network" })).toContainText(
    "Solana",
  );

  await page.getByRole("button", { name: "You send token" }).click();
  await page.getByRole("option", { name: /^SOL\b/ }).click();
  await expect(page.getByRole("button", { name: "You send token" })).toContainText("SOL");
  await expect(page.getByRole("button", { name: "You receive token" })).toContainText("USDC");

  await page.getByLabel("You send amount").fill("0.5");
  await expect(page.getByText("1 route", { exact: true })).toBeVisible({ timeout: 15_000 });
  const routeButton = page.getByRole("button", { name: /Jupiter/ });
  await expect(routeButton).toBeVisible();
  await expect(routeButton).toContainText("75");
  return routeButton;
}

test("Solana wallet execution signs a Jupiter swap and tracks history", async ({
  page,
  request,
}) => {
  const address = Keypair.generate().publicKey.toBase58();
  await page.addInitScript(installMockPhantom, {
    address,
    signature: SOLANA_SIGNATURE,
  });
  const response = await page.goto("/");
  expect(response?.status()).toBe(200);

  await selectJupiterRoute(page);

  await page.getByRole("button", { name: "Connect Solana Wallet to Execute" }).click();
  await expect(page.getByText("Solana wallet connected")).toBeVisible();
  const executeButton = page.getByRole("button", { name: "Execute Swap" });
  await expect(executeButton).toBeEnabled();
  await executeButton.click();

  await expect(page.getByText(/Solana swap confirmed/)).toBeVisible({ timeout: 30_000 });
  await expect(page.getByText("Completed", { exact: true }).first()).toBeVisible({
    timeout: 15_000,
  });

  const phantom = await page.evaluate(() => window.__mockPhantom);
  expect(phantom.signed).toHaveLength(1);
  expect(phantom.signed[0].signature).toBe(SOLANA_SIGNATURE);
  expect(phantom.signed[0].serializedLength).toBeGreaterThanOrEqual(100);

  const historyResponse = await request.get(
    `/api/v1/swap/history?address=${address}&limit=5`,
  );
  expect(historyResponse.status()).toBe(200);
  const history = (await historyResponse.json()) as {
    swaps: Array<{ tx_hash: string; status: string; provider: string }>;
  };
  const record = history.swaps.find((swap) => swap.tx_hash === SOLANA_SIGNATURE);
  expect(record).toBeTruthy();
  expect(record?.provider).toBe("jupiter");
  expect(record?.status).toBe("done");
});

test("Solana wallet execution signs a LI.FI cross-chain swap and tracks history", async ({
  page,
  request,
}) => {
  const address = Keypair.generate().publicKey.toBase58();
  await page.addInitScript(installMockPhantom, {
    address,
    signature: SOLANA_CROSSCHAIN_SIGNATURE,
  });
  const response = await page.goto("/");
  expect(response?.status()).toBe(200);

  await page.getByRole("button", { name: "You send network" }).click();
  await page.getByRole("option", { name: /Solana/ }).click();
  await expect(page.getByRole("button", { name: "You send network" })).toContainText(
    "Solana",
  );
  await page.getByRole("button", { name: "You receive network" }).click();
  await page.getByRole("option", { name: /Arbitrum/ }).click();
  await expect(page.getByRole("button", { name: "You receive network" })).toContainText(
    "Arbitrum",
  );

  await page.getByRole("button", { name: "You send token" }).click();
  await page.getByRole("option", { name: /^SOL\b/ }).click();
  await expect(page.getByRole("button", { name: "You send token" })).toContainText("SOL");
  await expect(page.getByRole("button", { name: "You receive token" })).toContainText("USDC");

  await page.locator("#recipient-address").fill("0x1111111111111111111111111111111111111111");
  await page.getByLabel("You send amount").fill("0.5");
  await expect(page.getByText("2 routes", { exact: true })).toBeVisible({ timeout: 15_000 });
  const routeButton = page.getByRole("button", { name: /LI\.FI/ });
  await expect(routeButton).toBeVisible();
  await expect(routeButton).toContainText("75");
  await routeButton.click();
  await expect(routeButton).toHaveAttribute("aria-pressed", "true");

  await page.getByRole("button", { name: "Connect Solana Wallet to Execute" }).click();
  await expect(page.getByText("Solana wallet connected")).toBeVisible();
  const executeButton = page.getByRole("button", { name: "Execute Swap" });
  await expect(executeButton).toBeEnabled();
  await executeButton.click();

  await expect(page.getByText(/Source transaction confirmed/)).toBeVisible({
    timeout: 30_000,
  });
  await expect(page.getByText("Completed", { exact: true }).first()).toBeVisible({
    timeout: 15_000,
  });

  const phantom = await page.evaluate(() => window.__mockPhantom);
  expect(phantom.signed).toHaveLength(1);
  expect(phantom.signed[0].signature).toBe(SOLANA_CROSSCHAIN_SIGNATURE);
  expect(phantom.signed[0].serializedLength).toBeGreaterThanOrEqual(100);

  const historyResponse = await request.get(
    `/api/v1/swap/history?address=${address}&limit=5`,
  );
  expect(historyResponse.status()).toBe(200);
  const history = (await historyResponse.json()) as {
    swaps: Array<{ tx_hash: string; status: string; provider: string }>;
  };
  const record = history.swaps.find(
    (swap) => swap.tx_hash === SOLANA_CROSSCHAIN_SIGNATURE,
  );
  expect(record).toBeTruthy();
  expect(record?.provider).toBe("lifi");
  expect(record?.status).toBe("done");
});

test("Solana wallet execution compiles Bungee Solana instructions and tracks history", async ({
  page,
  request,
}) => {
  const address = Keypair.generate().publicKey.toBase58();
  const signature = "6".repeat(88);
  await page.addInitScript(installMockPhantom, { address, signature });
  const response = await page.goto("/");
  expect(response?.status()).toBe(200);

  await page.getByRole("button", { name: "You send network" }).click();
  await page.getByRole("option", { name: /Solana/ }).click();
  await expect(page.getByRole("button", { name: "You send network" })).toContainText(
    "Solana",
  );
  await page.getByRole("button", { name: "You receive network" }).click();
  await page.getByRole("option", { name: /Base/ }).click();
  await expect(page.getByRole("button", { name: "You receive network" })).toContainText(
    "Base",
  );

  await page.getByRole("button", { name: "You send token" }).click();
  await page.getByRole("option", { name: /^SOL\b/ }).click();
  await expect(page.getByRole("button", { name: "You send token" })).toContainText("SOL");
  await expect(page.getByRole("button", { name: "You receive token" })).toContainText("USDC");

  await page.locator("#recipient-address").fill("0x1111111111111111111111111111111111111111");
  await page.getByLabel("You send amount").fill("0.5");
  await expect(page.getByText("2 routes", { exact: true })).toBeVisible({ timeout: 15_000 });
  const bungeeRoute = page.getByRole("button", { name: /Bungee/ });
  await expect(bungeeRoute).toBeVisible();
  await expect(bungeeRoute).toContainText("76");
  await bungeeRoute.click();
  await expect(bungeeRoute).toHaveAttribute("aria-pressed", "true");

  await page.getByRole("button", { name: "Connect Solana Wallet to Execute" }).click();
  await expect(page.getByText("Solana wallet connected")).toBeVisible();
  const executeButton = page.getByRole("button", { name: "Execute Swap" });
  await expect(executeButton).toBeEnabled();
  await executeButton.click();

  await expect(page.getByText(/Source transaction confirmed/)).toBeVisible({
    timeout: 30_000,
  });
  await expect(page.getByText("Completed", { exact: true }).first()).toBeVisible({
    timeout: 15_000,
  });

  const phantom = await page.evaluate(() => window.__mockPhantom);
  expect(phantom.signed).toHaveLength(1);
  expect(phantom.signed[0].signature).toBe(signature);
  expect(phantom.signed[0].serializedLength).toBeGreaterThanOrEqual(100);

  const historyResponse = await request.get(
    `/api/v1/swap/history?address=${address}&limit=5`,
  );
  expect(historyResponse.status()).toBe(200);
  const history = (await historyResponse.json()) as {
    swaps: Array<{ tx_hash: string; status: string; provider: string }>;
  };
  const record = history.swaps.find((swap) => swap.tx_hash === signature);
  expect(record).toBeTruthy();
  expect(record?.provider).toBe("bungee");
  expect(record?.status).toBe("done");
});

test("Solana wallet rejection stops execution without history", async ({
  page,
  request,
}) => {
  const address = Keypair.generate().publicKey.toBase58();
  await page.addInitScript(installMockPhantom, {
    address,
    signature: "8".repeat(88),
    rejectSign: true,
  });
  await page.goto("/");
  await selectJupiterRoute(page);

  await page.getByRole("button", { name: "Connect Solana Wallet to Execute" }).click();
  await expect(page.getByText("Solana wallet connected")).toBeVisible();
  const executeButton = page.getByRole("button", { name: "Execute Swap" });
  await expect(executeButton).toBeEnabled();
  await executeButton.click();

  await expect(
    page.getByRole("alert").filter({ hasText: "Request rejected in wallet" }),
  ).toBeVisible();
  await expect(executeButton).toBeEnabled();
  await expect(page.getByText(/Solana swap confirmed/)).toHaveCount(0);

  const phantom = await page.evaluate(() => window.__mockPhantom);
  expect(phantom.signed).toHaveLength(0);

  const historyResponse = await request.get(
    `/api/v1/swap/history?address=${address}&limit=5`,
  );
  expect(historyResponse.status()).toBe(200);
  const history = (await historyResponse.json()) as { swaps: unknown[] };
  expect(history.swaps).toHaveLength(0);
});

test("Solana RPC confirmation failure surfaces failure without tracking", async ({
  page,
  request,
}) => {
  const address = Keypair.generate().publicKey.toBase58();
  const signature = "7".repeat(88);
  await page.addInitScript(installMockPhantom, { address, signature });
  await page.goto("/");
  await selectJupiterRoute(page);

  await page.getByRole("button", { name: "Connect Solana Wallet to Execute" }).click();
  await expect(page.getByText("Solana wallet connected")).toBeVisible();
  const executeButton = page.getByRole("button", { name: "Execute Swap" });
  await expect(executeButton).toBeEnabled();
  await executeButton.click();

  await expect(
    page.getByRole("alert").filter({ hasText: "Solana transaction failed" }),
  ).toBeVisible({ timeout: 30_000 });
  await expect(executeButton).toBeEnabled();
  await expect(page.getByText(/Solana swap confirmed/)).toHaveCount(0);
  await expect(page.getByRole("link", { name: signature })).toBeVisible();

  const phantom = await page.evaluate(() => window.__mockPhantom);
  expect(phantom.signed).toHaveLength(1);
  expect(phantom.signed[0].signature).toBe(signature);

  const historyResponse = await request.get(
    `/api/v1/swap/history?address=${address}&limit=5`,
  );
  expect(historyResponse.status()).toBe(200);
  const history = (await historyResponse.json()) as { swaps: unknown[] };
  expect(history.swaps).toHaveLength(0);
});
