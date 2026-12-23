import http from "node:http";
import {
  PublicKey,
  SystemProgram,
  TransactionMessage,
  VersionedTransaction,
} from "@solana/web3.js";

const port = Number(process.env.E2E_STUB_PORT || 18080);
const frontendUrl = process.env.E2E_FRONTEND_URL || "http://127.0.0.1:3100";
const hostOrigin = `http://127.0.0.1:${port}`;

function sendJson(res, status, payload) {
  const body = JSON.stringify(payload);
  res.writeHead(status, {
    "Content-Type": "application/json",
    "Content-Length": Buffer.byteLength(body),
    "Access-Control-Allow-Origin": "*",
    "Access-Control-Allow-Headers": "content-type, solana-client",
    "Access-Control-Allow-Methods": "GET, POST, OPTIONS",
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


const ETH_USDC = "0xA0b86991c6218b36c1d19D4a2e9Eb0cE3606eB48";
const ARB_USDC = "0xaf88d065e77c8cC2239327C5EDb3A432268e5831";
const NATIVE_EVM = "0x0000000000000000000000000000000000000000";
const MOCK_SWAP_TO = "0x3333333333333333333333333333333333333333";
const MOCK_APPROVAL_SPENDER = "0x2222222222222222222222222222222222222222";


function buildSolanaSwapTransaction(payerAddress) {
  const payer = new PublicKey(payerAddress);
  const instruction = SystemProgram.transfer({
    fromPubkey: payer,
    toPubkey: payer,
    lamports: 1,
  });
  const message = new TransactionMessage({
    payerKey: payer,
    recentBlockhash: "11111111111111111111111111111111",
    instructions: [instruction],
  }).compileToV0Message();
  const transaction = new VersionedTransaction(message);
  return Buffer.from(transaction.serialize()).toString("base64");
}

function jupiterQuote(url) {
  const inputMint = url.searchParams.get("inputMint") || "";
  const outputMint = url.searchParams.get("outputMint") || "";
  const amount = BigInt(url.searchParams.get("amount") || "0");
  const outAmount = ((amount * 3n) / 20n).toString();
  const threshold = ((BigInt(outAmount) * 995n) / 1000n).toString();
  const numericOut = Number(outAmount);
  const usd = Number.isFinite(numericOut) ? (numericOut / 1e6).toFixed(2) : "0.00";
  return {
    inputMint,
    inAmount: amount.toString(),
    outputMint,
    outAmount,
    otherAmountThreshold: threshold,
    swapMode: "ExactIn",
    slippageBps: Number(url.searchParams.get("slippageBps") || "50"),
    priceImpactPct: "0.0001",
    routePlan: [
      {
        percent: 100,
        swapInfo: {
          ammKey: "e2e-pool",
          label: "E2E Pool",
          inputMint,
          outputMint,
          inAmount: amount.toString(),
          outAmount,
          feeAmount: "0",
          feeMint: outputMint,
        },
      },
    ],
    swapUsdValue: usd,
    timeTaken: 0.01,
  };
}

function jupiterSwap(body) {
  const payer = String(body.userPublicKey || "7xKXtg2CW87d97TXJSDpbD5jBkheTqA83TZRuJosgAsU");
  return {
    swapTransaction: buildSolanaSwapTransaction(payer),
    lastValidBlockHeight: "123456789",
    simulationError: null,
    transactionVersion: "v0",
  };
}

function bungeeQuote(url) {
  const originChainId = Number(url.searchParams.get("originChainId") || "89999");
  const destinationChainId = Number(url.searchParams.get("destinationChainId") || "8453");
  const inputToken = url.searchParams.get("inputToken") || "";
  const outputToken = url.searchParams.get("outputToken") || "";
  const inputAmount = url.searchParams.get("inputAmount") || "500000000";
  const userAddress =
    url.searchParams.get("userAddress") || "9WzDXwBbmkg8ZTbNMqUxvQRAyrZzDsGYdLVL9zYtAWWM";
  if (originChainId !== 89999) {
    return { success: false, statusCode: 404, message: "E2E Bungee stub only supports Solana origin" };
  }
  const amount = BigInt(inputAmount);
  const outAmount = ((amount * 152n) / 1000n).toString();
  const minAmountOut = ((BigInt(outAmount) * 995n) / 1000n).toString();
  const quoteId = `e2e-bungee-quote-${destinationChainId}-${inputAmount}`;
  return {
    success: true,
    statusCode: 200,
    result: {
      originChainId,
      destinationChainId,
      quoteType: "exactInput",
      input: {
        token: {
          chainId: originChainId,
          address: inputToken,
          name: "Solana",
          symbol: "SOL",
          decimals: 9,
        },
        amount: inputAmount,
        priceInUsd: 150,
        valueInUsd: 75,
      },
      routes: [
        {
          quoteId,
          expiresAt: Math.floor(Date.now() / 1000) + 300,
          output: {
            token: {
              chainId: destinationChainId,
              address: outputToken,
              name: "USD Coin",
              symbol: "USDC",
              decimals: 6,
            },
            amount: outAmount,
            minAmountOut,
            priceInUsd: 1,
            valueInUsd: 76,
          },
          estimatedTime: 30,
          slippage: 0.5,
          routeDetails: {
            bridgeDetails: {
              protocol: { name: "E2E Bridge", displayName: "E2E Bridge" },
            },
          },
          txData: {
            kind: "svm_instructions",
            object: {
              chainId: String(originChainId),
              transactionVersion: "v0",
              instructions: [
                {
                  programId: "11111111111111111111111111111111",
                  keys: [{ pubkey: userAddress, isSigner: true, isWritable: false }],
                  data: Buffer.from("bungee-e2e").toString("base64"),
                },
              ],
              lookupTables: [],
              signers: [],
            },
          },
          gasFee: { gasLimit: "", gasPrice: "", estimatedFee: "", feeInUsd: 0.05 },
        },
      ],
    },
  };
}

function bungeeStatus(url) {
  const quoteId = url.searchParams.get("quoteId") || "e2e-bungee-quote";
  return {
    success: true,
    statusCode: 200,
    result: {
      quoteId,
      status: "COMPLETED",
      origin: {
        chainId: 89999,
        status: "COMPLETED",
        txHash: null,
        timestamp: 1700000000,
        userAddress: "7xKXtg2CW87d97TXJSDpbD5jBkheTqA83TZRuJosgAsU",
        input: [],
      },
      destination: {
        chainId: 8453,
        status: "COMPLETED",
        txHash: `0x${"3".repeat(64)}`,
        timestamp: 1700000030,
        receiverAddress: "0x1111111111111111111111111111111111111111",
        output: [
          {
            token: {
              chainId: 8453,
              address: "0x833589fCD6eDb6E08f4c7C32D4f71b54bdA02913",
              name: "USD Coin",
              symbol: "USDC",
              decimals: 6,
            },
            amount: "76000000",
            minAmountOut: "75620000",
            priceInUsd: 1,
            valueInUsd: 76,
          },
        ],
      },
      routeDetails: { name: "E2E Bridge" },
    },
  };
}

function lifiToken(address, symbol, decimals, chainId, name) {
  return { address, symbol, decimals, chainId, name, coinKey: symbol };
}

function lifiQuote(url) {
  const fromChain = Number(url.searchParams.get("fromChain") || "1");
  const toChain = Number(url.searchParams.get("toChain") || "42161");
  const fromToken = url.searchParams.get("fromToken") || NATIVE_EVM;
  const toToken = url.searchParams.get("toToken") || ARB_USDC;
  const fromAmount = url.searchParams.get("fromAmount") || "100000000";
  const fromAddress = url.searchParams.get("fromAddress") || "0x1111111111111111111111111111111111111111";
  const toAddress = url.searchParams.get("toAddress") || fromAddress;
  const native = fromToken.toLowerCase() === NATIVE_EVM;
  const solanaSource = fromChain === 1151111081099710;
  const toAmount = solanaSource
    ? ((BigInt(fromAmount) * 150n) / 1000n).toString()
    : fromAmount;
  const toAmountMin = ((BigInt(toAmount) * 995n) / 1000n).toString();
  const numericOutput = Number(toAmount);
  const usd = Number.isFinite(numericOutput) ? (numericOutput / 1e6).toFixed(2) : "0.00";
  const quoteId = `e2e-quote-${fromChain}-${toChain}-${fromAmount}`;
  return {
    id: quoteId,
    type: "lifi",
    tool: "e2e-bridge",
    toolDetails: { key: "e2e-bridge", name: "E2E Bridge", logoURI: "" },
    action: {
      fromChainId: fromChain,
      toChainId: toChain,
      fromToken: lifiToken(fromToken, "USDC", 6, fromChain, "USD Coin"),
      toToken: lifiToken(toToken, "USDC", 6, toChain, "USD Coin"),
      fromAmount,
      fromAddress,
      toAddress,
      slippage: 0.005,
    },
    estimate: {
      tool: "e2e-bridge",
      fromAmount,
      fromAmountUSD: usd,
      toAmount,
      toAmountMin,
      toAmountUSD: usd,
      approvalAddress: native || solanaSource ? "" : MOCK_APPROVAL_SPENDER,
      executionDuration: 30,
      feeCosts: [
        {
          name: "Bridge fee",
          amount: "0",
          amountUSD: "0.10",
          included: true,
          token: lifiToken(toToken, "USDC", 6, toChain, "USD Coin"),
        },
      ],
      gasCosts: [
        {
          type: "SEND",
          estimate: "21000",
          amount: "0",
          amountUSD: "0.05",
          token: lifiToken(NATIVE_EVM, "ETH", 18, fromChain, "Ether"),
        },
      ],
    },
    includedSteps: [],
    transactionRequest: solanaSource
      ? { data: buildSolanaSwapTransaction(fromAddress) }
      : {
          from: fromAddress,
          to: MOCK_SWAP_TO,
          data: "0x12345678",
          value: native ? `0x${BigInt(fromAmount).toString(16)}` : "0x0",
          chainId: fromChain,
          gasLimit: "0x5208",
          gasPrice: "0x3b9aca00",
          maxFeePerGas: "0x77359400",
          maxPriorityFeePerGas: "0x3b9aca00",
        },
    transactionId: quoteId,
  };
}

function lifiStatus(url) {
  const txHash = url.searchParams.get("txHash") || `0x${"1".repeat(64)}`;
  const toChain = url.searchParams.get("toChain") || "42161";
  const receivingHash = `0x${"2".repeat(64)}`;
  if (toChain === "8453") {
    return {
      status: "FAILED",
      substatus: "BRIDGE_FAILED",
      substatusMessage: "E2E bridge transfer failed",
      tool: "e2e-bridge",
      transactionId: "e2e-tx-1",
      fromAddress: "0x1111111111111111111111111111111111111111",
      toAddress: "0x1111111111111111111111111111111111111111",
      lifiExplorerLink: `https://scan.li.fi/tx/${txHash}`,
      sending: {
        txHash,
        txLink: `https://etherscan.io/tx/${txHash}`,
        amount: "100000000",
        token: lifiToken(ETH_USDC, "USDC", 6, 1, "USD Coin"),
        chainId: 1,
        timestamp: 1700000000,
      },
    };
  }
  return {
    status: "DONE",
    substatus: "COMPLETED",
    substatusMessage: "E2E bridge transfer completed",
    tool: "e2e-bridge",
    transactionId: "e2e-tx-1",
    fromAddress: "0x1111111111111111111111111111111111111111",
    toAddress: "0x1111111111111111111111111111111111111111",
    lifiExplorerLink: `https://scan.li.fi/tx/${txHash}`,
    sending: {
      txHash,
      txLink: `https://etherscan.io/tx/${txHash}`,
      amount: "100000000",
      token: lifiToken(ETH_USDC, "USDC", 6, 1, "USD Coin"),
      chainId: 1,
      timestamp: 1700000000,
    },
    receiving: {
      txHash: receivingHash,
      txLink: `https://arbiscan.io/tx/${receivingHash}`,
      amount: "99500000",
      token: lifiToken(ARB_USDC, "USDC", 6, 42161, "USD Coin"),
      chainId: 42161,
      timestamp: 1700000030,
    },
  };
}

const server = http.createServer((req, res) => {
  const url = new URL(req.url ?? "/", hostOrigin);
  if (req.method === "OPTIONS") {
    res.writeHead(204, {
      "Access-Control-Allow-Origin": "*",
      "Access-Control-Allow-Headers": "content-type, solana-client",
      "Access-Control-Allow-Methods": "GET, POST, OPTIONS",
    });
    res.end();
    return;
  }
  if (req.method === "GET" && url.pathname === "/health") {
    res.writeHead(200, { "Content-Type": "text/plain" });
    res.end("ok");
    return;
  }
  if (req.method === "GET" && url.pathname === "/host.html") {
    sendHtml(res, hostPage());
    return;
  }
  if (req.method === "GET" && url.pathname === "/bungee/v3/swap/quote") {
    sendJson(res, 200, bungeeQuote(url));
    return;
  }
  if (req.method === "GET" && url.pathname === "/bungee/v3/swap/status") {
    sendJson(res, 200, bungeeStatus(url));
    return;
  }
  if (req.method === "GET" && url.pathname === "/lifi/v1/quote") {
    sendJson(res, 200, lifiQuote(url));
    return;
  }
  if (req.method === "GET" && url.pathname === "/lifi/v1/status") {
    sendJson(res, 200, lifiStatus(url));
    return;
  }
  if (req.method === "GET" && url.pathname === "/jupiter/swap/v1/quote") {
    sendJson(res, 200, jupiterQuote(url));
    return;
  }
  if (req.method === "POST" && url.pathname === "/jupiter/swap/v1/swap") {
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
      sendJson(res, 200, jupiterSwap(body));
    });
    return;
  }
  if (req.method === "POST" && url.pathname === "/rpc") {
    const chunks = [];
    req.on("data", (chunk) => chunks.push(chunk));
    req.on("end", () => {
      let payload = {};
      try {
        payload = JSON.parse(Buffer.concat(chunks).toString("utf8") || "{}");
      } catch {
        sendJson(res, 400, { error: "invalid json" });
        return;
      }
      const id = payload.id ?? 1;
      if (payload.method === "getSignatureStatuses") {
        const signature =
          Array.isArray(payload.params) && Array.isArray(payload.params[0])
            ? String(payload.params[0][0] ?? "")
            : "";
        const failed = signature.startsWith("7");
        sendJson(res, 200, {
          jsonrpc: "2.0",
          id,
          result: {
            value: [
              failed
                ? {
                    slot: 123,
                    confirmations: null,
                    err: { InstructionError: [0, { Custom: 1 }] },
                    confirmationStatus: "confirmed",
                  }
                : {
                    slot: 123,
                    confirmations: 1,
                    err: null,
                    confirmationStatus: "confirmed",
                  },
            ],
          },
        });
        return;
      }
      if (payload.method === "getLatestBlockhash") {
        sendJson(res, 200, {
          jsonrpc: "2.0",
          id,
          result: {
            context: { slot: 123 },
            value: {
              blockhash: "11111111111111111111111111111111",
              lastValidBlockHeight: 123456789,
            },
          },
        });
        return;
      }
      sendJson(res, 200, {
        jsonrpc: "2.0",
        id,
        error: { code: -32601, message: `unsupported RPC method ${payload.method}` },
      });
    });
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
