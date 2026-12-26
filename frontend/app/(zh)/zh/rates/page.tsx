import type { Metadata } from "next";
import RatesPage from "@/components/RatesPage";
import { t } from "@/lib/i18n";

export const metadata: Metadata = {
  title: t("zh", "rt.metaTitle"),
  description: t("zh", "rt.metaDescription"),
  alternates: {
    canonical: "/zh/rates",
    languages: {
      en: "/rates",
      "zh-Hans": "/zh/rates",
      "x-default": "/rates",
    },
  },
  openGraph: {
    type: "website",
    title: t("zh", "rt.metaTitle"),
    description: t("zh", "rt.ogDescription"),
    url: "/zh/rates",
    locale: "zh_CN",
  },
};

export default function ZhRatesPage() {
  return <RatesPage locale="zh" />;
}
