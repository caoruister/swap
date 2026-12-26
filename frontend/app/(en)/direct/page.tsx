import type { Metadata } from "next";
import DirectPage from "@/components/DirectPage";

export const metadata: Metadata = {
  title: "Direct Crypto Swap Without a Wallet",
  description:
    "Compare direct transfer crypto swap providers, create a deposit order and track settlement without connecting a wallet. Built for hardware wallets and exchange withdrawals.",
  alternates: {
    canonical: "/direct",
    languages: {
      en: "/direct",
      "zh-Hans": "/zh/direct",
      "x-default": "/direct",
    },
  },
  openGraph: {
    type: "website",
    title: "Direct Crypto Swap Without a Wallet",
    description:
      "Compare direct transfer providers and swap from a hardware wallet or exchange withdrawal without connecting a wallet.",
    url: "/direct",
  },
};

export default function DirectRoutePage() {
  return <DirectPage locale="en" />;
}
