import type { Metadata } from "next";
import CoinsPage from "@/components/CoinsPage";
import { t } from "@/lib/i18n";

export const metadata: Metadata = {
  title: t("zh", "ci.metaTitle"),
  description: t("zh", "ci.metaDescription"),
  alternates: {
    canonical: "/zh/coins",
    languages: {
      en: "/coins",
      "zh-Hans": "/zh/coins",
      "x-default": "/coins",
    },
  },
  openGraph: {
    type: "website",
    title: t("zh", "ci.metaTitle"),
    description: t("zh", "ci.ogDescription"),
    url: "/zh/coins",
    locale: "zh_CN",
  },
};

export default function ZhCoinsIndexPage() {
  return <CoinsPage locale="zh" />;
}
