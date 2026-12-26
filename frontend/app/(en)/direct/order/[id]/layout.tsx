import type { Metadata } from "next";
import type { ReactNode } from "react";

export const metadata: Metadata = {
  title: "Direct order tracking",
  description:
    "Track a SwapMesh direct transfer order: deposit instructions, status, payout or refund transaction and disclosures.",
  robots: { index: false, follow: false },
};

export default function DirectOrderTrackingLayout({ children }: { children: ReactNode }) {
  return children;
}
