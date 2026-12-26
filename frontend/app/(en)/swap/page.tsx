import type { Metadata } from "next";
import SwapRoutesPage from "@/components/SwapRoutesPage";

export const metadata: Metadata = {
  title: "Crypto Swap Routes",
  description:
    "Compare crypto swap routes across Bitcoin, Ethereum, Tron, Solana, Base, Litecoin and TON. See live quotes, fees, ETA and risk before you swap.",
  alternates: {
    canonical: "/swap",
    languages: {
      en: "/swap",
      "zh-Hans": "/zh/swap",
      "x-default": "/swap",
    },
  },
  openGraph: {
    type: "website",
    title: "Crypto Swap Routes",
    description:
      "Compare crypto swap routes across Bitcoin, Ethereum, Tron, Solana, Base, Litecoin and TON.",
    url: "/swap",
  },
};

export default function SwapIndexPage() {
  return <SwapRoutesPage locale="en" />;
}
