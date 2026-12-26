import type { Metadata } from "next";
import BridgeRoutesPage from "@/components/BridgeRoutesPage";
import { t } from "@/lib/i18n";

export const metadata: Metadata = {
  title: t("zh", "bri.metaTitle"),
  description: t("zh", "bri.metaDescription"),
  alternates: {
    canonical: "/zh/bridge",
    languages: {
      en: "/bridge",
      "zh-Hans": "/zh/bridge",
      "x-default": "/bridge",
    },
  },
  openGraph: {
    type: "website",
    title: t("zh", "bri.metaTitle"),
    description: t("zh", "bri.ogDescription"),
    url: "/zh/bridge",
    locale: "zh_CN",
  },
};

export default function ZhBridgeIndexPage() {
  return <BridgeRoutesPage locale="zh" />;
}
