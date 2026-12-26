import type { Metadata } from "next";
import ProvidersPage from "@/components/ProvidersPage";

export const metadata: Metadata = {
  title: "Crypto Exchange Providers",
  description:
    "Compare crypto swap and bridge providers by historical success, safety, quote accuracy, refund handling, arrival speed and API stability.",
  alternates: {
    canonical: "/providers",
    languages: {
      en: "/providers",
      "zh-Hans": "/zh/providers",
      "x-default": "/providers",
    },
  },
  openGraph: {
    type: "website",
    title: "Crypto Exchange Providers",
    description:
      "Evidence-based provider credit ratings for crypto swap and cross-chain bridge providers.",
    url: "/providers",
  },
};

export default function ProvidersIndexPage() {
  return <ProvidersPage locale="en" />;
}
