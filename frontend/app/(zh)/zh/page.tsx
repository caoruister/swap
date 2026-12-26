import type { Metadata } from "next";
import HomePage from "@/components/HomePage";

const title = "SwapMesh | 跨链兑换聚合器";
const description =
  "对比 DEX 聚合器、跨链桥与直转服务商的实时兑换报价，无需连接钱包即可查价，支持钱包签名执行或直接转账，并提供费用、耗时与风险对比。";

export const metadata: Metadata = {
  title: { absolute: title },
  description,
  keywords: [
    "跨链兑换",
    "币种兑换 比价",
    "跨链桥 对比",
    "DEX 聚合器",
    "USDT 兑换 BTC",
    "非托管 兑换",
  ],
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
    title,
    description,
    url: "/zh",
    locale: "zh_CN",
  },
  twitter: {
    card: "summary",
    title,
    description,
  },
};

export default function ZhHome() {
  return <HomePage locale="zh" />;
}
