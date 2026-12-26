import { expect, test } from "@playwright/test";

test("Chinese home page renders translated swap experience with hreflang links", async ({
  page,
  request,
}) => {
  const response = await page.goto("/zh");
  expect(response?.status()).toBe(200);
  await expect(page.locator("html")).toHaveAttribute("lang", "zh-Hans");
  await expect(page).toHaveTitle("SwapMesh | 跨链兑换聚合器");
  await expect(page.getByRole("heading", { name: /比价。选路。/ })).toBeVisible();
  await expect(page.getByRole("heading", { name: "热门兑换路线" })).toBeVisible();
  await expect(
    page.getByRole("heading", { name: "钱包负责保管资产，SwapMesh 帮你决定在哪兑换。" }),
  ).toBeVisible();

  const alternates = await page.locator('link[rel="alternate"][hreflang]').evaluateAll((links) =>
    links.map((link) => ({
      hreflang: link.getAttribute("hreflang"),
      href: link.getAttribute("href"),
    })),
  );
  const zhAlternate = alternates.find((item) => item.hreflang === "zh-Hans");
  const enAlternate = alternates.find((item) => item.hreflang === "en");
  expect(zhAlternate?.href ?? "").toMatch(/\/zh$/);
  expect(enAlternate?.href ?? "").toMatch(/^https?:\/\/[^/]+\/?$/);

  const switcher = page.getByRole("link", { name: "Switch to English" }).first();
  await expect(switcher).toHaveAttribute("href", "/");

  const sitemap = await request.get("/sitemap.xml");
  expect(sitemap.status()).toBe(200);
  expect(await sitemap.text()).toContain("/zh");
});

test("Chinese home widget compares routes and offers wallet and direct execution", async ({
  page,
}) => {
  await page.goto("/zh");
  await page.getByRole("button", { name: "你接收 网络" }).click();
  await page.getByRole("option", { name: /Ethereum/ }).click();
  await page.getByLabel("你发送 数量").fill("1");
  await expect(page.getByText("已对比 3 条路线", { exact: true })).toBeVisible({
    timeout: 15_000,
  });
  await expect(page.getByRole("button", { name: "连接钱包以执行" })).toBeVisible();
  await expect(page.getByRole("heading", { name: "路线对比" })).toBeVisible();
  await expect(page.getByText("最优", { exact: true }).first()).toBeVisible();
  await expect(
    page.getByRole("link", { name: "直接转账兑换" }).first(),
  ).toBeVisible();

  const directPanel = page.locator("section").filter({ hasText: "直接转账（无需钱包）" });
  await expect(directPanel).toBeVisible({ timeout: 15_000 });
  await expect(directPanel.getByRole("link", { name: "打开直接转账" })).toBeVisible();
});

test("English pages keep the English locale and point to the Chinese home", async ({
  page,
}) => {
  await page.goto("/");
  await expect(page.locator("html")).toHaveAttribute("lang", "en");
  await expect(page.getByRole("heading", { name: "Compare. Route. Swap." })).toBeVisible();
  await expect(page.getByRole("link", { name: "Switch to Chinese" }).first()).toHaveAttribute(
    "href",
    "/zh",
  );
  const alternates = await page.locator('link[rel="alternate"][hreflang]').evaluateAll((links) =>
    links.map((link) => link.getAttribute("hreflang")),
  );
  expect(alternates).toEqual(expect.arrayContaining(["en", "zh-Hans"]));
});

test("Chinese direct swap page renders in Chinese and maps the locale switch", async ({
  page,
  request,
}) => {
  const response = await page.goto("/zh/direct");
  expect(response?.status()).toBe(200);
  await expect(page.locator("html")).toHaveAttribute("lang", "zh-Hans");
  await expect(page).toHaveTitle(/^无需连接钱包的直接兑换 \| /);
  await expect(page.getByRole("heading", { name: "无需钱包的直接兑换" })).toBeVisible();
  await expect(page.getByRole("heading", { name: "直接兑换常见问题" })).toBeVisible();
  await expect(
    page.getByRole("heading", { name: "直接兑换", exact: true }).first(),
  ).toBeVisible();
  await expect(
    page.getByRole("link", { name: "Switch to English" }).first(),
  ).toHaveAttribute("href", "/direct");

  const alternates = await page.locator('link[rel="alternate"][hreflang]').evaluateAll((links) =>
    links.map((link) => ({
      hreflang: link.getAttribute("hreflang"),
      href: link.getAttribute("href"),
    })),
  );
  expect(alternates.find((item) => item.hreflang === "zh-Hans")?.href ?? "").toMatch(
    /\/zh\/direct$/,
  );
  expect(alternates.find((item) => item.hreflang === "en")?.href ?? "").toMatch(/\/direct$/);

  const sitemap = await request.get("/sitemap.xml");
  expect(await sitemap.text()).toContain("/zh/direct");
});

test("English direct swap page links to the Chinese direct swap page", async ({ page }) => {
  await page.goto("/direct");
  await expect(page.locator("html")).toHaveAttribute("lang", "en");
  await expect(
    page.getByRole("link", { name: "Switch to Chinese" }).first(),
  ).toHaveAttribute("href", "/zh/direct");
  await expect(page.getByRole("heading", { name: "Direct swap FAQ" })).toBeVisible();
});

test("Chinese swap routes index and pair pages are localized with hreflang pairs", async ({
  page,
  request,
}) => {
  const indexResponse = await page.goto("/zh/swap");
  expect(indexResponse?.status()).toBe(200);
  await expect(page.locator("html")).toHaveAttribute("lang", "zh-Hans");
  await expect(page.getByRole("heading", { name: "币种兑换路线", exact: true }).first()).toBeVisible();
  const pairLink = page.getByRole("link", { name: /BTC 兑换 USDT/ }).first();
  await expect(pairLink).toHaveAttribute("href", "/zh/swap/btc-to-usdt");

  const pairResponse = await page.goto("/zh/swap/btc-to-usdt");
  expect(pairResponse?.status()).toBe(200);
  await expect(page.getByRole("heading", { name: "将 BTC 兑换为 USDT" })).toBeVisible();
  await expect(page.getByRole("heading", { name: "BTC 兑换 USDT 常见问题" })).toBeVisible();
  await expect(
    page.getByRole("link", { name: "Switch to English" }).first(),
  ).toHaveAttribute("href", "/swap/btc-to-usdt");
  const alternates = await page.locator('link[rel="alternate"][hreflang]').evaluateAll((links) =>
    links.map((link) => ({
      hreflang: link.getAttribute("hreflang"),
      href: link.getAttribute("href"),
    })),
  );
  expect(alternates.find((item) => item.hreflang === "zh-Hans")?.href ?? "").toMatch(
    /\/zh\/swap\/btc-to-usdt$/,
  );
  expect(alternates.find((item) => item.hreflang === "en")?.href ?? "").toMatch(
    /\/swap\/btc-to-usdt$/,
  );

  const sitemap = await request.get("/sitemap.xml");
  expect(await sitemap.text()).toContain("/zh/swap/btc-to-usdt");
});

test("English swap pair pages keep English copy and link to the Chinese page", async ({
  page,
}) => {
  await page.goto("/swap/btc-to-usdt");
  await expect(page.locator("html")).toHaveAttribute("lang", "en");
  await expect(
    page.getByRole("heading", { name: "Swap BTC to USDT", exact: true }),
  ).toBeVisible();
  await expect(page.getByRole("heading", { name: "BTC to USDT FAQ" })).toBeVisible();
  await expect(
    page.getByRole("link", { name: "Switch to Chinese" }).first(),
  ).toHaveAttribute("href", "/zh/swap/btc-to-usdt");
});

test("Chinese bridge routes are localized and mirror the English pages", async ({
  page,
  request,
}) => {
  const indexResponse = await page.goto("/zh/bridge");
  expect(indexResponse?.status()).toBe(200);
  await expect(page.locator("html")).toHaveAttribute("lang", "zh-Hans");
  await expect(page.getByRole("heading", { name: "跨链桥路线", exact: true })).toBeVisible();
  await expect(page.getByRole("link", { name: /Ethereum → Solana/ }).first()).toHaveAttribute(
    "href",
    "/zh/bridge/ethereum-to-solana",
  );

  const routeResponse = await page.goto("/zh/bridge/ethereum-to-solana");
  expect(routeResponse?.status()).toBe(200);
  await expect(
    page.getByRole("heading", { name: "Ethereum 到 Solana 跨链桥", exact: true }),
  ).toBeVisible();
  await expect(
    page.getByRole("heading", { name: "Ethereum 到 Solana 跨链桥常见问题" }),
  ).toBeVisible();
  await expect(
    page.getByRole("link", { name: "Switch to English" }).first(),
  ).toHaveAttribute("href", "/bridge/ethereum-to-solana");

  const sitemap = await request.get("/sitemap.xml");
  expect(await sitemap.text()).toContain("/zh/bridge/ethereum-to-solana");
});

test("English bridge pages keep English copy", async ({ page }) => {
  await page.goto("/bridge/ethereum-to-solana");
  await expect(page.locator("html")).toHaveAttribute("lang", "en");
  await expect(
    page.getByRole("heading", { name: "Ethereum to Solana bridge", exact: true }),
  ).toBeVisible();
  await expect(page.getByRole("heading", { name: "Before you bridge" })).toBeVisible();
});

test("Chinese coin hub and coin pages are localized", async ({ page, request }) => {
  const indexResponse = await page.goto("/zh/coins");
  expect(indexResponse?.status()).toBe(200);
  await expect(page.locator("html")).toHaveAttribute("lang", "zh-Hans");
  await expect(page.getByRole("heading", { name: "按币种兑换", exact: true })).toBeVisible();
  await expect(page.getByRole("link", { name: /Bitcoin \(BTC\)/ }).first()).toHaveAttribute(
    "href",
    "/zh/coins/btc",
  );

  const coinResponse = await page.goto("/zh/coins/btc");
  expect(coinResponse?.status()).toBe(200);
  await expect(page.getByRole("heading", { name: "跨链兑换比特币（BTC）" })).toBeVisible();
  await expect(page.getByRole("heading", { name: "BTC 兑换路线" })).toBeVisible();
  await expect(page.getByRole("heading", { name: "Bitcoin 常见问题" })).toBeVisible();
  await expect(
    page.getByRole("link", { name: "Switch to English" }).first(),
  ).toHaveAttribute("href", "/coins/btc");
  await expect(page.getByRole("link", { name: /BTC 兑换 USDT/ }).first()).toHaveAttribute(
    "href",
    "/zh/swap/btc-to-usdt",
  );

  const sitemap = await request.get("/sitemap.xml");
  expect(await sitemap.text()).toContain("/zh/coins/btc");
});

test("English coin pages keep English copy", async ({ page }) => {
  await page.goto("/coins/btc");
  await expect(page.locator("html")).toHaveAttribute("lang", "en");
  await expect(
    page.getByRole("heading", { name: "Swap Bitcoin (BTC) across chains" }),
  ).toBeVisible();
  await expect(page.getByRole("heading", { name: "Bitcoin FAQ" })).toBeVisible();
});

test("Chinese benchmark page and comparator are localized", async ({ page, request }) => {
  const response = await page.goto("/zh/benchmark");
  expect(response?.status()).toBe(200);
  await expect(page.locator("html")).toHaveAttribute("lang", "zh-Hans");
  await expect(
    page.getByRole("heading", { name: "钱包 vs SwapMesh 比价基准" }),
  ).toBeVisible();
  await expect(page.getByRole("heading", { name: "对比你的钱包报价" })).toBeVisible();
  await expect(page.getByRole("heading", { name: "基准常见问题" })).toBeVisible();
  await expect(page.getByLabel("路线")).toBeVisible();
  await expect(page.getByRole("button", { name: "与 SwapMesh 对比" })).toBeVisible();
  await expect(
    page.getByRole("link", { name: "Switch to English" }).first(),
  ).toHaveAttribute("href", "/benchmark");

  const alternates = await page.locator('link[rel="alternate"][hreflang]').evaluateAll((links) =>
    links.map((link) => ({
      hreflang: link.getAttribute("hreflang"),
      href: link.getAttribute("href"),
    })),
  );
  expect(alternates.find((item) => item.hreflang === "zh-Hans")?.href ?? "").toMatch(
    /\/zh\/benchmark$/,
  );

  const sitemap = await request.get("/sitemap.xml");
  expect(await sitemap.text()).toContain("/zh/benchmark");
});

test("English benchmark page keeps English copy", async ({ page }) => {
  await page.goto("/benchmark");
  await expect(page.locator("html")).toHaveAttribute("lang", "en");
  await expect(
    page.getByRole("heading", { name: "Wallet vs SwapMesh benchmark", level: 1 }),
  ).toBeVisible();
  await expect(page.getByRole("heading", { name: "Benchmark FAQ" })).toBeVisible();
  await expect(page.getByRole("button", { name: "Compare with SwapMesh" })).toBeVisible();
});

test("Chinese provider directory and profile pages are localized", async ({ page, request }) => {
  const indexResponse = await page.goto("/zh/providers");
  expect(indexResponse?.status()).toBe(200);
  await expect(page.locator("html")).toHaveAttribute("lang", "zh-Hans");
  await expect(
    page.getByRole("heading", { name: "数字货币兑换服务商", exact: true }),
  ).toBeVisible();
  await expect(page.getByRole("heading", { name: "服务商评级常见问题" })).toBeVisible();
  await expect(page.getByRole("link", { name: "LI.FI" }).first()).toHaveAttribute(
    "href",
    "/zh/providers/lifi",
  );

  const profileResponse = await page.goto("/zh/providers/lifi");
  expect(profileResponse?.status()).toBe(200);
  await expect(page.getByRole("heading", { name: "LI.FI 服务商档案" })).toBeVisible();
  await expect(page.getByRole("heading", { name: "LI.FI 常见问题" })).toBeVisible();
  await expect(page.getByRole("heading", { name: "速览" })).toBeVisible();
  await expect(page.getByRole("heading", { name: "实时 API 可靠性" })).toBeVisible();
  await expect(
    page.getByRole("link", { name: "Switch to English" }).first(),
  ).toHaveAttribute("href", "/providers/lifi");

  const sitemap = await request.get("/sitemap.xml");
  expect(await sitemap.text()).toContain("/zh/providers/lifi");
});

test("English provider pages keep English copy", async ({ page }) => {
  await page.goto("/providers/lifi");
  await expect(page.locator("html")).toHaveAttribute("lang", "en");
  await expect(page.getByRole("heading", { name: "LI.FI provider profile" })).toBeVisible();
  await expect(page.getByRole("heading", { name: "At a glance" })).toBeVisible();
  await expect(page.getByRole("heading", { name: "LI.FI FAQ" })).toBeVisible();
});

test("Chinese rates page localizes the rates board and trend chart", async ({ page, request }) => {
  const response = await page.goto("/zh/rates");
  expect(response?.status()).toBe(200);
  await expect(page.locator("html")).toHaveAttribute("lang", "zh-Hans");
  await expect(page.getByRole("heading", { name: "兑换报价走势" })).toBeVisible();
  await expect(page.getByRole("heading", { name: "已记录的报价如何统计" })).toBeVisible();
  await expect(page.getByRole("radio", { name: "时间范围 全部" })).toBeVisible();
  await expect(
    page.getByRole("link", { name: "Switch to English" }).first(),
  ).toHaveAttribute("href", "/rates");

  const sitemap = await request.get("/sitemap.xml");
  expect(await sitemap.text()).toContain("/zh/rates");
});

test("English rates page keeps English copy", async ({ page }) => {
  await page.goto("/rates");
  await expect(page.locator("html")).toHaveAttribute("lang", "en");
  await expect(page.getByRole("heading", { name: "Crypto swap rates" })).toBeVisible();
  await expect(page.getByRole("radio", { name: "Time range All" })).toBeVisible();
});

test("Chinese compare page and comparison board are localized", async ({ page, request }) => {
  const response = await page.goto("/zh/compare");
  expect(response?.status()).toBe(200);
  await expect(page.locator("html")).toHaveAttribute("lang", "zh-Hans");
  await expect(page.getByRole("heading", { name: "比价。选路。兑换。" })).toBeVisible();
  await expect(page.getByRole("heading", { name: "已记录的路线对比" })).toBeVisible();
  await expect(page.getByRole("heading", { name: "热门兑换对比" })).toBeVisible();
  await expect(page.getByRole("radio", { name: "路线来源 全部路线" })).toBeVisible();
  await expect(page.getByRole("radio", { name: "时间范围 全部" })).toBeVisible();
  await expect(
    page.getByRole("link", { name: "Switch to English" }).first(),
  ).toHaveAttribute("href", "/compare");

  const sitemap = await request.get("/sitemap.xml");
  expect(await sitemap.text()).toContain("/zh/compare");
});

test("English compare page keeps English copy", async ({ page }) => {
  await page.goto("/compare");
  await expect(page.locator("html")).toHaveAttribute("lang", "en");
  await expect(page.getByRole("heading", { name: "Compare. Route. Swap." })).toBeVisible();
  await expect(page.getByRole("radio", { name: "Route source All routes" })).toBeVisible();
});

test("Chinese swap tools and order tracker render in Chinese", async ({ page }) => {
  await page.goto("/zh");
  await page.getByRole("button", { name: "你接收 网络" }).click();
  await page.getByRole("option", { name: /Ethereum/ }).click();
  await page.getByLabel("你发送 数量").fill("1");
  await expect(page.getByText("已对比 3 条路线", { exact: true })).toBeVisible({
    timeout: 15_000,
  });

  await page.locator("summary").filter({ hasText: "更多工具" }).click();
  await expect(page.getByRole("heading", { name: "拆单规划" })).toBeVisible();
  await expect(page.getByRole("button", { name: "规划拆单" })).toBeVisible();
  await expect(page.getByRole("heading", { name: "多跳路线规划" })).toBeVisible();
  await expect(page.getByRole("button", { name: "查找多跳路线" })).toBeVisible();
  await expect(page.getByRole("heading", { name: "价格提醒" }).first()).toBeVisible();
  await expect(page.getByRole("button", { name: "创建价格提醒" })).toBeVisible();

  const tracker = await page.goto("/zh/direct/order/order-does-not-exist");
  expect(tracker?.status()).toBe(200);
  await expect(page.locator("html")).toHaveAttribute("lang", "zh-Hans");
  await expect(page.getByRole("heading", { name: "直转订单跟踪" })).toBeVisible();
});

test("English swap tools stay English", async ({ page }) => {
  await page.goto("/");
  await page.getByRole("button", { name: "You receive network" }).click();
  await page.getByRole("option", { name: /Ethereum/ }).click();
  await expect(page.getByText("3 routes compared", { exact: true })).toBeVisible({
    timeout: 15_000,
  });
  await page.locator("summary").filter({ hasText: "More tools" }).click();
  await expect(
    page.getByRole("heading", { name: "Split route planner" }),
  ).toBeVisible();
});

test("untranslated English pages fall back to the Chinese home in the switcher", async ({
  page,
}) => {
  await page.goto("/developers");
  await expect(page.locator("html")).toHaveAttribute("lang", "en");
  await expect(
    page.getByRole("link", { name: "Switch to Chinese" }).first(),
  ).toHaveAttribute("href", "/zh");
});

test.describe("Chinese home on phone viewport", () => {
  test.use({ viewport: { width: 390, height: 844 }, isMobile: true, hasTouch: true });

  test("renders without horizontal overflow or console errors", async ({ page }) => {
    const errors: string[] = [];
    page.on("console", (msg) => {
      if (msg.type() === "error") errors.push(msg.text().slice(0, 120));
    });
    page.on("pageerror", (err) => errors.push("pageerror: " + err.message.slice(0, 120)));

    await page.goto("/zh");
    await expect(page.getByRole("navigation", { name: "Sections" })).toBeVisible();
    await expect(page.getByRole("link", { name: "兑换路线" }).first()).toBeVisible();
    await expect(page.getByRole("button", { name: "连接钱包" })).toBeVisible();

    const overflow = await page.evaluate(
      () => document.documentElement.scrollWidth - window.innerWidth,
    );
    expect(overflow).toBeLessThanOrEqual(0);
    expect(errors).toEqual([]);
  });
});
