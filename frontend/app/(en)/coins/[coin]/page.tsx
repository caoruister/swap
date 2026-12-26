import type { Metadata } from "next";
import { notFound } from "next/navigation";
import CoinPage from "@/components/CoinPage";
import { coinSummary, coinTitle } from "@/lib/coinContent";
import { COIN_PAGES, coinHref, getCoinPage } from "@/lib/coins";

export function generateStaticParams() {
  return COIN_PAGES.map((coin) => ({ coin: coin.slug }));
}

export async function generateMetadata({
  params,
}: {
  params: Promise<{ coin: string }>;
}): Promise<Metadata> {
  const { coin: slug } = await params;
  const coin = getCoinPage(slug);
  if (!coin) {
    return { title: "Coin not found" };
  }
  const title = coinTitle(coin, "en");
  const description = coinSummary(coin, "en");
  const canonical = coinHref(coin.slug);
  return {
    title,
    description,
    keywords: [
      `swap ${coin.symbol}`,
      `${coin.name} swap`,
      `swap ${coin.name} across chains`,
      `${coin.symbol} bridge`,
      `${coin.symbol} swap routes`,
      "crypto swap rates",
    ],
    alternates: {
      canonical,
      languages: {
        en: canonical,
        "zh-Hans": `/zh${canonical}`,
        "x-default": canonical,
      },
    },
    openGraph: { type: "website", title, description, url: canonical },
    twitter: { card: "summary", title, description },
  };
}

export default async function CoinRoutePage({
  params,
}: {
  params: Promise<{ coin: string }>;
}) {
  const { coin: slug } = await params;
  const coin = getCoinPage(slug);
  if (!coin) {
    notFound();
  }
  return <CoinPage coin={coin} locale="en" />;
}
