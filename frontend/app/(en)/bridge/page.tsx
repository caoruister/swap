import type { Metadata } from "next";
import BridgeRoutesPage from "@/components/BridgeRoutesPage";

export const metadata: Metadata = {
  title: "Crypto Bridge Routes",
  description:
    "Compare crypto bridge routes across Ethereum, Solana, Tron, Arbitrum, Base, Bitcoin, TON and Litecoin. See bridge fees, ETA and risk before you bridge.",
  alternates: {
    canonical: "/bridge",
    languages: {
      en: "/bridge",
      "zh-Hans": "/zh/bridge",
      "x-default": "/bridge",
    },
  },
  openGraph: {
    type: "website",
    title: "Crypto Bridge Routes",
    description:
      "Compare crypto bridge routes across Ethereum, Solana, Tron, Arbitrum, Base, Bitcoin, TON and Litecoin.",
    url: "/bridge",
  },
};

export default function BridgeIndexPage() {
  return <BridgeRoutesPage locale="en" />;
}
