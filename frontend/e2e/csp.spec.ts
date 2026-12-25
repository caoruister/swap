import { expect, test } from "@playwright/test";

interface CspViolation {
  directive: string;
  blocked: string;
}

test("main pages enforce a CSP without violations during quote comparison", async ({ page }) => {
  await page.addInitScript(() => {
    const violations: CspViolation[] = [];
    (
      window as unknown as { __cspViolations: CspViolation[] }
    ).__cspViolations = violations;
    document.addEventListener("securitypolicyviolation", (event) => {
      violations.push({
        directive: event.violatedDirective,
        blocked: event.blockedURI,
      });
    });
  });

  const response = await page.goto("/");
  expect(response?.status()).toBe(200);
  const csp = response?.headers()["content-security-policy"] ?? "";
  expect(csp).toContain("default-src 'self'");
  expect(csp).toContain("script-src 'self' 'unsafe-inline'");
  expect(csp).toContain("object-src 'none'");
  expect(csp).toContain("base-uri 'self'");
  expect(csp).toContain("form-action 'self'");
  expect(csp).toContain("frame-ancestors 'none'");
  expect(csp).toContain("connect-src 'self'");
  expect(csp).not.toContain("unsafe-eval");

  await page.getByRole("button", { name: "You receive network" }).click();
  await page.getByRole("option", { name: /Ethereum/ }).click();
  await page.getByLabel("You send amount").fill("1");
  await expect(page.getByText("2 routes", { exact: true })).toBeVisible({ timeout: 15_000 });

  await page.goto("/direct");
  await expect(
    page.getByRole("heading", { name: "Direct swap without a wallet" }),
  ).toBeVisible();
  await page.getByLabel("You send amount").fill("0.1");
  await page.getByLabel("Recipient address").fill("T9yD14Nj9j7xAB4dbGeiX9h8unkKHxuWwb");
  await page.getByRole("button", { name: "Get transfer quotes" }).click();
  await expect(page.getByText("1 provider compared")).toBeVisible({ timeout: 15_000 });

  const violations = await page.evaluate(
    () => (window as unknown as { __cspViolations: CspViolation[] }).__cspViolations,
  );
  expect(violations).toEqual([]);
});

test("embed page keeps its frame-ancestors CSP without double policies", async ({ page }) => {
  const response = await page.goto("/embed");
  expect(response?.status()).toBe(200);
  const allHeaders = await response?.headersArray();
  const cspHeaders = (allHeaders ?? []).filter(
    (header) => header.name.toLowerCase() === "content-security-policy",
  );
  expect(cspHeaders).toHaveLength(1);
  const csp = cspHeaders[0]?.value ?? "";
  expect(csp).toContain("frame-ancestors");
  expect(csp).not.toContain("frame-ancestors 'none'");
  expect(csp).toContain("default-src 'self'");
});
