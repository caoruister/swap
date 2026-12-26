import type { Metadata } from "next";
import ComparePage from "@/components/ComparePage";
import { t } from "@/lib/i18n";

export const metadata: Metadata = {
  title: t("zh", "cmp.metaTitle"),
  description: t("zh", "cmp.metaDescription"),
  alternates: {
    canonical: "/zh/compare",
    languages: {
      en: "/compare",
      "zh-Hans": "/zh/compare",
      "x-default": "/compare",
    },
  },
  openGraph: {
    type: "website",
    title: t("zh", "cmp.metaTitle"),
    description: t("zh", "cmp.ogDescription"),
    url: "/zh/compare",
    locale: "zh_CN",
  },
};

export default function ZhComparePage() {
  return <ComparePage locale="zh" />;
}
