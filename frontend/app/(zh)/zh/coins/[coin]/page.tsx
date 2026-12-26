import type { Metadata } from "next";
import { notFound } from "next/navigation";
import CoinPage from "@/components/CoinPage";
import { coinSummary, coinTitle } from "@/lib/coinContent";
import { COIN_PAGES, getCoinPage } from "@/lib/coins";
import { t } from "@/lib/i18n";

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
    return { title: t("zh", "cp.notFound") };
  }
  const title = coinTitle(coin, "zh");
  const description = coinSummary(coin, "zh");
  const canonical = `/zh/coins/${coin.slug}`;
  return {
    title,
    description,
    keywords: [
      `${coin.symbol} 兑换`,
      `${coin.name} 兑换`,
      `${coin.name} 跨链`,
      `${coin.symbol} 跨链桥`,
      `${coin.symbol} 兑换路线`,
      "数字货币 兑换 比价",
    ],
    alternates: {
      canonical,
      languages: {
        en: `/coins/${coin.slug}`,
        "zh-Hans": canonical,
        "x-default": `/coins/${coin.slug}`,
      },
    },
    openGraph: { type: "website", title, description, url: canonical, locale: "zh_CN" },
    twitter: { card: "summary", title, description },
  };
}

export default async function ZhCoinRoutePage({
  params,
}: {
  params: Promise<{ coin: string }>;
}) {
  const { coin: slug } = await params;
  const coin = getCoinPage(slug);
  if (!coin) {
    notFound();
  }
  return <CoinPage coin={coin} locale="zh" />;
}
