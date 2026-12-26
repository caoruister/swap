import type { Metadata } from "next";
import type { ReactNode } from "react";
import "../globals.css";
import { LocaleProvider } from "@/components/LocaleProvider";
import { WalletProvider } from "@/components/WalletProvider";
import { DEFAULT_BRAND_NAME, DEFAULT_BRAND_STYLE } from "@/lib/brand";

const siteUrl = (
  process.env.NEXT_PUBLIC_SITE_URL?.trim() || "http://localhost:3000"
).replace(/\/$/, "");

const title = `${DEFAULT_BRAND_NAME} | Cross-Chain Aggregator`;
const description =
  "Compare live cross-chain swap quotes across LI.FI, Bungee and leading DEX aggregators. Non-custodial execution with wallet signing, risk checks and live transfer tracking.";

export const metadata: Metadata = {
  metadataBase: new URL(siteUrl),
  title: {
    default: title,
    template: `%s | ${DEFAULT_BRAND_NAME}`,
  },
  description,
  applicationName: DEFAULT_BRAND_NAME,
  keywords: [
    "cross-chain swap",
    "swap aggregator",
    "crypto bridge",
    "DEX aggregator",
    "LI.FI",
    "Bungee",
    "Jupiter",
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
    siteName: DEFAULT_BRAND_NAME,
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

export default function RootLayout({ children }: { children: ReactNode }) {
  return (
    <html lang="en" className="dark">
      <body className="antialiased" style={DEFAULT_BRAND_STYLE}>
        <LocaleProvider locale="en">
          <WalletProvider>{children}</WalletProvider>
        </LocaleProvider>
      </body>
    </html>
  );
}
