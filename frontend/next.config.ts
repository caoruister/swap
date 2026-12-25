import type { NextConfig } from "next";

const apiProxyTarget = (process.env.API_PROXY_TARGET ?? "http://127.0.0.1:8081").replace(
  /\/$/,
  "",
);

const embedFrameAncestors =
  process.env.EMBED_FRAME_ANCESTORS?.trim() || "*";

const solanaRpcUrl = (process.env.NEXT_PUBLIC_SOLANA_RPC_URL ?? "").trim();

// Browser RPC endpoints used for balance/receipt reads and confirmations
// (mirrors lib/wallet.ts and lib/solana.ts).
const walletRpcOrigins = [
  "https://ethereum-rpc.publicnode.com",
  "https://arb1.arbitrum.io",
  "https://mainnet.base.org",
  "https://bsc-dataseed.binance.org",
  "https://polygon-rpc.com",
  "https://mainnet.optimism.io",
  "https://api.avax.network",
  "https://api.mainnet-beta.solana.com",
];

// Cloudflare proxies the site and may inject its Web Analytics beacon into
// HTML at the edge; keep it allowed so the zone analytics keep working.
const cloudflareAnalyticsScriptOrigin = "https://static.cloudflareinsights.com";
const cloudflareAnalyticsConnectOrigin = "https://cloudflareinsights.com";

// WalletConnect v2 relay and supporting services used by the optional mobile
// wallet flow.
const walletConnectOrigins = [
  "https://relay.walletconnect.org",
  "wss://relay.walletconnect.org",
  "https://echo.walletconnect.com",
  "https://pulse.walletconnect.org",
  "https://rpc.walletconnect.org",
  "https://verify.walletconnect.com",
  "https://verify.walletconnect.org",
];

function originOf(value: string): string | null {
  if (!value) return null;
  try {
    const url = new URL(value);
    if (!["http:", "https:", "ws:", "wss:"].includes(url.protocol)) return null;
    return url.origin;
  } catch {
    return null;
  }
}

function buildContentSecurityPolicy(frameAncestors: string): string {
  const connect = new Set<string>([
    "'self'",
    cloudflareAnalyticsConnectOrigin,
    ...walletRpcOrigins,
    ...walletConnectOrigins,
  ]);
  const solanaOrigin = originOf(solanaRpcUrl);
  if (solanaOrigin) connect.add(solanaOrigin);
  const directives = [
    "default-src 'self'",
    // App Router pages are statically prerendered and cached at the edge, so
    // per-request nonces are not available; inline Next.js scripts and Tailwind
    // style attributes still require 'unsafe-inline'.
    `script-src 'self' 'unsafe-inline' ${cloudflareAnalyticsScriptOrigin}`,
    "style-src 'self' 'unsafe-inline'",
    "img-src 'self' data: blob:",
    "font-src 'self' data:",
    `connect-src ${[...connect].join(" ")}`,
    "worker-src 'self' blob:",
    "manifest-src 'self'",
    "frame-src 'none'",
    `frame-ancestors ${frameAncestors}`,
    "object-src 'none'",
    "base-uri 'self'",
    "form-action 'self'",
  ];
  if (process.env.NODE_ENV === "production") {
    directives.push("upgrade-insecure-requests");
  }
  return directives.join("; ");
}

const mainCsp = buildContentSecurityPolicy("'none'");
const embedCsp = buildContentSecurityPolicy(embedFrameAncestors);

const nextConfig: NextConfig = {
  output: "standalone",
  poweredByHeader: false,
  cacheComponents: true,
  partialPrefetching: true,
  turbopack: {
    rules: {
      "*.css": {
        loaders: ["@tailwindcss/turbopack"],
        as: "*.css",
      },
    },
  },
  async headers() {
    return [
      {
        source: "/(.*)",
        headers: [
          { key: "X-Content-Type-Options", value: "nosniff" },
          { key: "Referrer-Policy", value: "strict-origin-when-cross-origin" },
          {
            key: "Permissions-Policy",
            value: "camera=(), microphone=(), geolocation=()",
          },
        ],
      },
      {
        source: "/((?!embed(?:/|$)|embed\\.js$|openapi\\.yaml$).*)",
        headers: [
          { key: "X-Frame-Options", value: "DENY" },
          { key: "Cross-Origin-Resource-Policy", value: "same-site" },
          { key: "Content-Security-Policy", value: mainCsp },
        ],
      },
      {
        source: "/embed.js",
        headers: [{ key: "Cross-Origin-Resource-Policy", value: "cross-origin" }],
      },
      {
        source: "/openapi.yaml",
        headers: [
          { key: "Cross-Origin-Resource-Policy", value: "cross-origin" },
          { key: "Access-Control-Allow-Origin", value: "*" },
        ],
      },
      {
        source: "/embed",
        headers: [{ key: "Content-Security-Policy", value: embedCsp }],
      },
    ];
  },
  async rewrites() {
    return [
      {
        source: "/api/:path*",
        destination: `${apiProxyTarget}/:path*`,
      },
    ];
  },
};

export default nextConfig;
