import { expect, test } from "@playwright/test";
import { STUB_URL } from "./support/constants";

declare global {
  interface Window {
    __sdkEvents: Array<{ type: string; height?: number; provider?: string; id?: string }>;
    __sdkController: { destroy: () => void };
  }
}

test("embed SDK mounts cross-origin iframes, resizes and forwards quote events", async ({
  page,
}) => {
  await page.goto(`${STUB_URL}/host.html`);

  await expect(page.locator("#manual iframe")).toHaveCount(1);
  await expect(page.locator("#auto iframe")).toHaveCount(1);

  const manualSrc = await page.locator("#manual iframe").getAttribute("src");
  expect(manualSrc).toBeTruthy();
  const manualUrl = new URL(manualSrc ?? "");
  expect(manualUrl.origin).toBe("http://127.0.0.1:3100");
  expect(manualUrl.searchParams.get("parent_origin")).toBe(STUB_URL);
  expect(manualUrl.searchParams.get("accent")).toBe("#f97316");
  expect(manualUrl.searchParams.get("title")).toBe("SDK Widget");

  const autoSrc = await page.locator("#auto iframe").getAttribute("src");
  expect(autoSrc).toBeTruthy();
  const autoUrl = new URL(autoSrc ?? "");
  expect(autoUrl.searchParams.get("title")).toBe("Auto Widget");
  expect(autoUrl.searchParams.get("accent")).toBe("#22c55e");
  expect(autoUrl.searchParams.get("disclaimer")).toBe("0");

  const manualFrame = page.frameLocator("#manual iframe");
  await expect(manualFrame.getByRole("heading", { name: "SDK Widget" })).toBeVisible();
  await expect(manualFrame.getByText("Partner", { exact: true })).toBeVisible();
  const manualAccent = await manualFrame
    .locator('div[style*="--brand-accent"]')
    .first()
    .evaluate((element) => getComputedStyle(element).getPropertyValue("--brand-accent").trim());
  expect(manualAccent).toBe("#f97316");

  const autoFrame = page.frameLocator("#auto iframe");
  await expect(autoFrame.getByRole("heading", { name: "Auto Widget" })).toBeVisible();
  const autoAccent = await autoFrame
    .locator('div[style*="--brand-accent"]')
    .first()
    .evaluate((element) => getComputedStyle(element).getPropertyValue("--brand-accent").trim());
  expect(autoAccent).toBe("#22c55e");

  await page.waitForFunction(
    () =>
      Array.isArray(window.__sdkEvents) &&
      window.__sdkEvents.some((event) => event.type === "quote" && event.provider === "E2EStub"),
    undefined,
    { timeout: 20_000 },
  );
  await page.waitForFunction(
    () => {
      const frame = document.querySelector("#manual iframe");
      return (
        frame instanceof HTMLIFrameElement && Number.parseFloat(frame.style.height) > 480
      );
    },
    undefined,
    { timeout: 20_000 },
  );

  const events = await page.evaluate(() => window.__sdkEvents);
  expect(events.some((event) => event.type === "ready")).toBe(true);
  expect(events.some((event) => event.type === "resize" && (event.height ?? 0) > 480)).toBe(
    true,
  );
  expect(events.some((event) => event.type === "quote" && event.provider === "E2EStub")).toBe(
    true,
  );

  await page.waitForFunction(
    () => {
      const frame = document.querySelector("#auto iframe");
      return (
        frame instanceof HTMLIFrameElement && Number.parseFloat(frame.style.height) > 480
      );
    },
    undefined,
    { timeout: 20_000 },
  );
  const autoHeight = await page
    .locator("#auto iframe")
    .evaluate((element) => Number.parseFloat((element as HTMLIFrameElement).style.height));
  expect(autoHeight).toBeGreaterThan(480);

  const remainingIframes = await page.evaluate(() => {
    window.__sdkController.destroy();
    return document.querySelectorAll("iframe").length;
  });
  expect(remainingIframes).toBe(1);
  await expect(page.locator("#auto iframe")).toHaveCount(1);
});
