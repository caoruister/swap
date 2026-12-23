import os from "node:os";
import path from "node:path";
import { defineConfig } from "@playwright/test";
import { API_URL, FRONTEND_PORT, FRONTEND_URL, STUB_URL } from "./e2e/support/constants";

const baseEnv: Record<string, string> = {};
for (const [key, value] of Object.entries(process.env)) {
  if (value !== undefined) baseEnv[key] = value;
}

const tempFile = (name: string) => path.join(os.tmpdir(), name);
const trackingFile = tempFile("swap-e2e-tracking.json");
const usageFile = tempFile("swap-e2e-usage.json");
const apiKeysFile = tempFile("swap-e2e-api-keys.json");
const directOrdersFile = tempFile("swap-e2e-direct-orders.json");

const apiEnv = {
  SWAP_QUOTE_PROVIDER: "external:e2e",
  SWAP_QUOTE_URL_E2E: STUB_URL,
  SWAP_QUOTE_PATH_E2E: "/quote",
  SWAP_SELF_CHECK: "0",
  SWAP_RATE_LIMIT_RPM: "0",
  SWAP_COINS_SOURCE: "static",
  SWAP_CROSSCHAIN_PROVIDERS: "lifi,bungee,rango,relay",
  SWAP_LIFI_BASE_URL: `${STUB_URL}/lifi`,
  SWAP_BUNGEE_BASE_URL: `${STUB_URL}/bungee`,
  SWAP_RANGO_BASE_URL: `${STUB_URL}/rango`,
  SWAP_RANGO_API_KEY: "e2e-rango-key",
  SWAP_RELAY_BASE_URL: `${STUB_URL}/relay`,
  SWAP_RELAY_API_KEY: "e2e-relay-key",
  SWAP_DEX_PROVIDERS: "jupiter",
  SWAP_JUPITER_BASE_URL: `${STUB_URL}/jupiter`,
  SWAP_JUPITER_RPC_URL: `${STUB_URL}/rpc`,
  SWAP_TRACKING_FILE: trackingFile,
  SWAP_USAGE_FILE: usageFile,
  SWAP_API_KEYS_FILE: apiKeysFile,
  SWAP_API_KEYS: "e2e-legacy-key:e2e-env:60",
  SWAP_ADMIN_TOKEN: "e2e-admin-token",
  SWAP_DIRECT_PROVIDERS: "e2e-direct",
  SWAP_DIRECT_URL_E2E_DIRECT: `${STUB_URL}/direct`,
  SWAP_DIRECT_API_KEY_E2E_DIRECT: "e2e-direct-key",
  SWAP_DIRECT_ORDERS_FILE: directOrdersFile,
};

const apiCommand = `bash -c 'rm -f "${trackingFile}" "${usageFile}" "${apiKeysFile}" "${directOrdersFile}" && exec go run ./cmd/httpapi'`;

export default defineConfig({
  testDir: "./e2e",
  timeout: 60_000,
  expect: { timeout: 10_000 },
  fullyParallel: false,
  workers: 1,
  retries: process.env.CI ? 1 : 0,
  reporter: process.env.CI ? "github" : "list",
  use: {
    baseURL: FRONTEND_URL,
    trace: "retain-on-failure",
    screenshot: "only-on-failure",
    permissions: ["clipboard-read", "clipboard-write"],
  },
  webServer: [
    {
      command: "node e2e/support/quote-stub.mjs",
      url: `${STUB_URL}/health`,
      reuseExistingServer: !process.env.CI,
      timeout: 30_000,
      env: { ...baseEnv, E2E_FRONTEND_URL: FRONTEND_URL, E2E_STUB_PORT: String(new URL(STUB_URL).port) },
    },
    {
      command: apiCommand,
      cwd: "..",
      url: `${API_URL}/healthz`,
      reuseExistingServer: !process.env.CI,
      timeout: 120_000,
      env: { ...baseEnv, ...apiEnv },
    },
    {
      command: `npm run start -- -p ${FRONTEND_PORT}`,
      url: FRONTEND_URL,
      reuseExistingServer: !process.env.CI,
      timeout: 120_000,
      env: { ...baseEnv, API_PROXY_TARGET: API_URL },
    },
  ],
});
