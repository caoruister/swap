import type { Metadata } from "next";
import { notFound } from "next/navigation";
import BridgeRoutePage from "@/components/BridgeRoutePage";
import { bridgeRouteSummary, bridgeRouteTitle } from "@/lib/bridgeRouteContent";
import { BRIDGE_ROUTES, bridgeRouteHref, getBridgeRoute } from "@/lib/bridgeRoutes";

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
    return { title: "Bridge route not found" };
  }
  const title = bridgeRouteTitle(route, "en");
  const description = bridgeRouteSummary(route, "en");
  const canonical = bridgeRouteHref(route.slug);
  return {
    title,
    description,
    keywords: [
      `${route.fromChainName} to ${route.toChainName} bridge`,
      `${route.fromLabel} to ${route.toLabel} bridge`,
      `${route.fromChainName} ${route.toChainName} crypto bridge`,
      "cross-chain bridge",
      "crypto bridge fees",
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

export default async function BridgePairRoutePage({
  params,
}: {
  params: Promise<{ pair: string }>;
}) {
  const { pair: slug } = await params;
  const route = getBridgeRoute(slug);
  if (!route) {
    notFound();
  }
  return <BridgeRoutePage route={route} locale="en" />;
}
