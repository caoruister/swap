import type { Metadata } from "next";
import CoinsPage from "@/components/CoinsPage";

export const metadata: Metadata = {
  title: "Swap by coin",
  description:
    "Browse swap and bridge routes by coin: Bitcoin, Ethereum, Tether, USD Coin, Solana, Toncoin and Litecoin. Each page lists the pairs, chains and live quote entry point.",
  alternates: {
    canonical: "/coins",
    languages: {
      en: "/coins",
      "zh-Hans": "/zh/coins",
      "x-default": "/coins",
    },
  },
  openGraph: {
    type: "website",
    title: "Swap by coin",
    description:
      "Browse swap and bridge routes by coin: BTC, ETH, USDT, USDC, SOL, TON and LTC.",
    url: "/coins",
  },
};

export default function CoinsIndexPage() {
  return <CoinsPage locale="en" />;
}
