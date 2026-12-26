import type { Metadata } from "next";
import BenchmarkPage from "@/components/BenchmarkPage";

export const metadata: Metadata = {
  title: "Wallet vs SwapMesh benchmark",
  description:
    "Compare same-pair, same-amount, same-time crypto swap quotes from OKX, MetaMask, Trust Wallet and Phantom against SwapMesh's best wallet and direct-transfer routes.",
  alternates: {
    canonical: "/benchmark",
    languages: {
      en: "/benchmark",
      "zh-Hans": "/zh/benchmark",
      "x-default": "/benchmark",
    },
  },
  openGraph: {
    type: "website",
    title: "Wallet vs SwapMesh benchmark",
    description:
      "Observed wallet quotes compared with SwapMesh's best cross-chain and direct-transfer quotes. Anonymous samples, transparent methodology.",
    url: "/benchmark",
  },
  twitter: {
    card: "summary",
    title: "Wallet vs SwapMesh benchmark",
    description:
      "Observed wallet quotes compared with SwapMesh's best cross-chain and direct-transfer quotes.",
  },
};

export default function BenchmarkRoutePage() {
  return <BenchmarkPage locale="en" />;
}
