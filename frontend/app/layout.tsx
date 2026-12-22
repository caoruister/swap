import type { Metadata } from "next";
import "./globals.css";
import { WalletProvider } from "@/components/WalletProvider";

const siteUrl = (
  process.env.NEXT_PUBLIC_SITE_URL?.trim() || "http://localhost:3000"
).replace(/\/$/, "");

const title = "Swap | Cross-Chain Aggregator";
const description =
  "Compare live cross-chain swap quotes across LI.FI, Rango and leading DEX aggregators. Non-custodial execution with wallet signing, risk checks and live transfer tracking.";

export const metadata: Metadata = {
  metadataBase: new URL(siteUrl),
  title: {
    default: title,
    template: "%s | Swap",
  },
  description,
  applicationName: "Swap",
  keywords: [
    "cross-chain swap",
    "swap aggregator",
    "crypto bridge",
    "DEX aggregator",
    "LI.FI",
    "Rango",
    "non-custodial",
  ],
  robots: {
    index: true,
    follow: true,
  },
  alternates: {
    canonical: "/",
  },
  openGraph: {
    type: "website",
    url: siteUrl,
    siteName: "Swap",
    title,
    description,
    locale: "en_US",
  },
  twitter: {
    card: "summary",
    title,
    description,
  },
};

export default function RootLayout({ children }: LayoutProps<"/">) {
  return (
    <html lang="en" className="dark">
      <body className="antialiased">
        <WalletProvider>{children}</WalletProvider>
      </body>
    </html>
  );
}
