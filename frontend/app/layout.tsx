import type { Metadata } from "next";
import "./globals.css";

export const metadata: Metadata = {
  title: "Swap | Cross-Chain Aggregator",
  description:
    "Compare live cross-chain swap quotes across LI.FI, Rango and DEX aggregators.",
};

export default function RootLayout({ children }: LayoutProps<"/">) {
  return (
    <html lang="en" className="dark">
      <body className="antialiased">{children}</body>
    </html>
  );
}
