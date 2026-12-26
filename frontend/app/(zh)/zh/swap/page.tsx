import type { Metadata } from "next";
import SwapRoutesPage from "@/components/SwapRoutesPage";
import { t } from "@/lib/i18n";

export const metadata: Metadata = {
  title: t("zh", "spi.metaTitle"),
  description: t("zh", "spi.metaDescription"),
  alternates: {
    canonical: "/zh/swap",
    languages: {
      en: "/swap",
      "zh-Hans": "/zh/swap",
      "x-default": "/swap",
    },
  },
  openGraph: {
    type: "website",
    title: t("zh", "spi.metaTitle"),
    description: t("zh", "spi.ogDescription"),
    url: "/zh/swap",
    locale: "zh_CN",
  },
};

export default function ZhSwapIndexPage() {
  return <SwapRoutesPage locale="zh" />;
}
