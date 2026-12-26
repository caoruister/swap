import type { Metadata } from "next";
import type { ReactNode } from "react";
import "../globals.css";
import { LocaleProvider } from "@/components/LocaleProvider";
import { WalletProvider } from "@/components/WalletProvider";
import { DEFAULT_BRAND_NAME, DEFAULT_BRAND_STYLE } from "@/lib/brand";

const siteUrl = (
  process.env.NEXT_PUBLIC_SITE_URL?.trim() || "http://localhost:3000"
).replace(/\/$/, "");

const title = `${DEFAULT_BRAND_NAME} | 跨链兑换聚合器`;
const description =
  "对比 LI.FI、Bungee、OKX DEX、Jupiter 等聚合器与直转服务商的实时兑换报价，非托管执行，支持钱包签名、风险提示与到账跟踪。";

export const metadata: Metadata = {
  metadataBase: new URL(siteUrl),
  title: {
    default: title,
    template: `%s | ${DEFAULT_BRAND_NAME}`,
  },
  description,
  applicationName: DEFAULT_BRAND_NAME,
  keywords: [
    "跨链兑换",
    "兑换聚合器",
    "数字货币 跨链桥",
    "DEX 聚合器",
    "非托管",
    "LI.FI",
    "Bungee",
    "OKX DEX",
  ],
  robots: {
    index: true,
    follow: true,
  },
  alternates: {
    canonical: "/zh",
    languages: {
      en: "/",
      "zh-Hans": "/zh",
      "x-default": "/",
    },
  },
  openGraph: {
    type: "website",
    url: `${siteUrl}/zh`,
    siteName: DEFAULT_BRAND_NAME,
    title,
    description,
    locale: "zh_CN",
  },
  twitter: {
    card: "summary",
    title,
    description,
  },
};

export default function ZhRootLayout({ children }: { children: ReactNode }) {
  return (
    <html lang="zh-Hans" className="dark">
      <body className="antialiased" style={DEFAULT_BRAND_STYLE}>
        <LocaleProvider locale="zh">
          <WalletProvider>{children}</WalletProvider>
        </LocaleProvider>
      </body>
    </html>
  );
}
