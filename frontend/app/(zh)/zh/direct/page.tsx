import type { Metadata } from "next";
import DirectPage from "@/components/DirectPage";
import { t } from "@/lib/i18n";

export const metadata: Metadata = {
  title: t("zh", "dp.metaTitle"),
  description: t("zh", "dp.metaDescription"),
  alternates: {
    canonical: "/zh/direct",
    languages: {
      en: "/direct",
      "zh-Hans": "/zh/direct",
      "x-default": "/direct",
    },
  },
  openGraph: {
    type: "website",
    title: t("zh", "dp.metaTitle"),
    description: t("zh", "dp.ogDescription"),
    url: "/zh/direct",
    locale: "zh_CN",
  },
  twitter: {
    card: "summary",
    title: t("zh", "dp.metaTitle"),
    description: t("zh", "dp.ogDescription"),
  },
};

export default function ZhDirectPage() {
  return <DirectPage locale="zh" />;
}
