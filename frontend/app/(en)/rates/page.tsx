import type { Metadata } from "next";
import RatesPage from "@/components/RatesPage";

export const metadata: Metadata = {
  title: "Crypto Swap Rates",
  description:
    "Review recorded crypto swap rates, trend charts, provider spreads and best routes across Bitcoin, Ethereum, Tron, Solana, Base, Litecoin and TON.",
  alternates: {
    canonical: "/rates",
    languages: {
      en: "/rates",
      "zh-Hans": "/zh/rates",
      "x-default": "/rates",
    },
  },
  openGraph: {
    type: "website",
    title: "Crypto Swap Rates",
    description:
      "Recorded crypto swap rates, provider spreads and best routes across major chains.",
    url: "/rates",
  },
};

export default function RatesRoutePage() {
  return <RatesPage locale="en" />;
}
