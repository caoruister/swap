import type { Metadata } from "next";
import DirectOrderTrackingPage from "@/components/DirectOrderTrackingPage";

export async function generateMetadata({
  params,
}: {
  params: Promise<{ id: string }>;
}): Promise<Metadata> {
  const { id } = await params;
  const canonical = `/direct/order/${encodeURIComponent(id)}`;
  return {
    title: "Direct order tracking",
    description:
      "Follow a direct transfer order: deposit instructions, provider status, payout or refund details and disclosures loaded from the order id.",
    alternates: {
      canonical,
      languages: {
        en: canonical,
        "zh-Hans": `/zh${canonical}`,
        "x-default": canonical,
      },
    },
  };
}

export default function DirectOrderTrackingRoutePage() {
  return <DirectOrderTrackingPage />;
}
