import type { Metadata } from "next";
import { notFound } from "next/navigation";
import BridgeRoutePage from "@/components/BridgeRoutePage";
import { bridgeRouteSummary, bridgeRouteTitle } from "@/lib/bridgeRouteContent";
import { BRIDGE_ROUTES, getBridgeRoute } from "@/lib/bridgeRoutes";
import { t } from "@/lib/i18n";

export function generateStaticParams() {
  return BRIDGE_ROUTES.map((route) => ({ pair: route.slug }));
}

export async function generateMetadata({
  params,
}: {
  params: Promise<{ pair: string }>;
}): Promise<Metadata> {
  const { pair: slug } = await params;
  const route = getBridgeRoute(slug);
  if (!route) {
    return { title: t("zh", "br.notFound") };
  }
  const title = bridgeRouteTitle(route, "zh");
  const description = bridgeRouteSummary(route, "zh");
  const canonical = `/zh/bridge/${route.slug}`;
  return {
    title,
    description,
    keywords: [
      `${route.fromChainName} 到 ${route.toChainName} 跨链桥`,
      `${route.fromChainName} ${route.toChainName} 跨链`,
      `${route.fromLabel} 跨链到 ${route.toLabel}`,
      "跨链桥 费用",
      "跨链桥 对比",
    ],
    alternates: {
      canonical,
      languages: {
        en: `/bridge/${route.slug}`,
        "zh-Hans": canonical,
        "x-default": `/bridge/${route.slug}`,
      },
    },
    openGraph: {
      type: "website",
      title,
      description,
      url: canonical,
      locale: "zh_CN",
    },
    twitter: { card: "summary", title, description },
  };
}

export default async function ZhBridgeRoutePage({
  params,
}: {
  params: Promise<{ pair: string }>;
}) {
  const { pair: slug } = await params;
  const route = getBridgeRoute(slug);
  if (!route) {
    notFound();
  }
  return <BridgeRoutePage route={route} locale="zh" />;
}
