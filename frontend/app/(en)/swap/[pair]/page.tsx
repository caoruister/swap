import type { Metadata } from "next";
import { notFound } from "next/navigation";
import SwapPairPage from "@/components/SwapPairPage";
import { swapPairSummary, swapPairTitle } from "@/lib/swapPairContent";
import { SWAP_PAIRS, getSwapPair, swapPairHref } from "@/lib/swapPairs";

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
    return { title: "Swap route not found" };
  }
  const title = swapPairTitle(pair, "en");
  const description = swapPairSummary(pair, "en");
  const canonical = swapPairHref(pair.slug);
  return {
    title,
    description,
    keywords: [
      `swap ${pair.fromLabel} to ${pair.toLabel}`,
      `${pair.fromLabel} to ${pair.toLabel}`,
      `${pair.fromLabel} ${pair.toLabel} bridge`,
      `${pair.fromChainName} to ${pair.toChainName}`,
      "crypto swap rates",
      "cross-chain swap",
    ],
    alternates: {
      canonical,
      languages: {
        en: canonical,
        "zh-Hans": `/zh${canonical}`,
        "x-default": canonical,
      },
    },
    openGraph: {
      type: "website",
      title,
      description,
      url: canonical,
    },
    twitter: {
      card: "summary",
      title,
      description,
    },
  };
}

export default async function SwapPairRoutePage({
  params,
}: {
  params: Promise<{ pair: string }>;
}) {
  const { pair: slug } = await params;
  const pair = getSwapPair(slug);
  if (!pair) {
    notFound();
  }
  return <SwapPairPage pair={pair} locale="en" />;
}
