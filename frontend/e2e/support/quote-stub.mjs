import http from "node:http";

const port = Number(process.env.E2E_STUB_PORT || 18080);
const frontendUrl = process.env.E2E_FRONTEND_URL || "http://127.0.0.1:3100";
const hostOrigin = `http://127.0.0.1:${port}`;

function sendJson(res, status, payload) {
  const body = JSON.stringify(payload);
  res.writeHead(status, {
    "Content-Type": "application/json",
    "Content-Length": Buffer.byteLength(body),
  });
  res.end(body);
}

function sendHtml(res, html) {
  res.writeHead(200, {
    "Content-Type": "text/html; charset=utf-8",
    "Content-Length": Buffer.byteLength(html),
  });
  res.end(html);
}

function hostPage() {
  return `<!doctype html>
<html>
  <head>
    <meta charset="utf-8" />
    <title>Swap SDK E2E Host</title>
  </head>
  <body style="margin: 0; background: #101020; padding: 16px">
    <div id="manual"></div>
    <div
      id="auto"
      data-swap-embed
      data-from-chain="ethereum"
      data-to-chain="ethereum"
      data-from-token="ETH"
      data-to-token="USDC"
      data-amount="0.5"
      data-title="Auto Widget"
      data-accent="#22c55e"
      data-disclaimer="0"
      data-height="480"
    ></div>
    <script src="${frontendUrl}/embed.js"></script>
    <script>
      window.__sdkEvents = [];
      window.__sdkController = SwapEmbed.mount("#manual", {
        fromChain: "ethereum",
        toChain: "ethereum",
        fromToken: "ETH",
        toToken: "USDC",
        amount: "1",
        title: "SDK Widget",
        brandName: "Partner",
        accent: "#f97316",
        disclaimer: false,
        height: 480,
        onReady: () => window.__sdkEvents.push({ type: "ready" }),
        onResize: (height) => window.__sdkEvents.push({ type: "resize", height }),
        onQuote: (quote) =>
          window.__sdkEvents.push({ type: "quote", provider: quote && quote.provider }),
        onTracked: (record) =>
          window.__sdkEvents.push({ type: "tracked", id: record && record.id }),
      });
    </script>
  </body>
</html>`;
}

function quoteResponse(body) {
  const amount = Number.parseFloat(String(body.amount_from || "0"));
  const safeAmount = Number.isFinite(amount) && amount > 0 ? amount : 1;
  const best = (safeAmount * 2000).toFixed(2);
  const second = (safeAmount * 1990).toFixed(2);
  const amountFrom = safeAmount.toFixed(6);
  return {
    ticker_from: body.ticker_from || "ETH",
    ticker_to: body.ticker_to || "USDC",
    quotes: [
      {
        provider: "E2EStub",
        amount_from: amountFrom,
        amount_to: best,
        amount_from_usd: best,
        amount_to_usd: best,
        fixed: "false",
        kyc: "none",
        eta: 1,
        waste: "0.50",
      },
      {
        provider: "E2EStub2",
        amount_from: amountFrom,
        amount_to: second,
        amount_from_usd: second,
        amount_to_usd: second,
        fixed: "false",
        kyc: "none",
        eta: 2,
        waste: "0.40",
      },
    ],
    warnings: [],
  };
}

const server = http.createServer((req, res) => {
  const url = new URL(req.url ?? "/", hostOrigin);
  if (req.method === "GET" && url.pathname === "/health") {
    res.writeHead(200, { "Content-Type": "text/plain" });
    res.end("ok");
    return;
  }
  if (req.method === "GET" && url.pathname === "/host.html") {
    sendHtml(res, hostPage());
    return;
  }
  if (req.method === "POST" && url.pathname === "/quote") {
    const chunks = [];
    req.on("data", (chunk) => chunks.push(chunk));
    req.on("end", () => {
      let body = {};
      try {
        body = JSON.parse(Buffer.concat(chunks).toString("utf8") || "{}");
      } catch {
        sendJson(res, 400, { error: "invalid json" });
        return;
      }
      sendJson(res, 200, quoteResponse(body));
    });
    return;
  }
  sendJson(res, 404, { error: "not found" });
});

server.listen(port, "0.0.0.0", () => {
  console.log(`E2E quote stub listening on ${hostOrigin}`);
});
