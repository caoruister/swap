import type { Metadata } from "next";
import ComparePage from "@/components/ComparePage";

export const metadata: Metadata = {
  title: "Crypto Swap Comparison",
  description:
    "Compare crypto swap and bridge routes by real output amount, provider win rates, spreads, fees, ETA and risk before you sign.",
  alternates: {
    canonical: "/compare",
    languages: {
      en: "/compare",
      "zh-Hans": "/zh/compare",
      "x-default": "/compare",
    },
  },
  openGraph: {
    type: "website",
    title: "Crypto Swap Comparison",
    description:
      "Compare crypto swap and bridge routes by output, fees, ETA and provider reliability.",
    url: "/compare",
  },
};

export default function CompareRoutePage() {
  return <ComparePage locale="en" />;
}
