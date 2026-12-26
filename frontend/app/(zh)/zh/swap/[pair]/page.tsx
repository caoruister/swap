import type { Metadata } from "next";
import { notFound } from "next/navigation";
import SwapPairPage from "@/components/SwapPairPage";
import { t } from "@/lib/i18n";
import { swapPairSummary, swapPairTitle } from "@/lib/swapPairContent";
import { SWAP_PAIRS, getSwapPair } from "@/lib/swapPairs";

export function generateStaticParams() {
  return SWAP_PAIRS.map((pair) => ({ pair: pair.slug }));
}

export async function generateMetadata({
  params,
}: {
  params: Promise<{ pair: string }>;
}): Promise<Metadata> {
  const { pair: slug } = await params;
  const pair = getSwapPair(slug);
  if (!pair) {
    return { title: t("zh", "spa.notFound") };
  }
  const title = swapPairTitle(pair, "zh");
  const description = swapPairSummary(pair, "zh");
  const canonical = `/zh/swap/${pair.slug}`;
  return {
    title,
    description,
    keywords: [
      `${pair.fromLabel} 兑换 ${pair.toLabel}`,
      `${pair.fromLabel} 换 ${pair.toLabel}`,
      `${pair.fromLabel} ${pair.toLabel} 跨链`,
      `${pair.fromChainName} 到 ${pair.toChainName}`,
      "跨链兑换 报价",
      "数字货币 兑换 比价",
    ],
    alternates: {
      canonical,
      languages: {
        en: `/swap/${pair.slug}`,
        "zh-Hans": canonical,
        "x-default": `/swap/${pair.slug}`,
      },
    },
    openGraph: {
      type: "website",
      title,
      description,
      url: canonical,
      locale: "zh_CN",
    },
    twitter: {
      card: "summary",
      title,
      description,
    },
  };
}

export default async function ZhSwapPairPage({
  params,
}: {
  params: Promise<{ pair: string }>;
}) {
  const { pair: slug } = await params;
  const pair = getSwapPair(slug);
  if (!pair) {
    notFound();
  }
  return <SwapPairPage pair={pair} locale="zh" />;
}
