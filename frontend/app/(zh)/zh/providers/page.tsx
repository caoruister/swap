import type { Metadata } from "next";
import ProvidersPage from "@/components/ProvidersPage";
import { t } from "@/lib/i18n";

export const metadata: Metadata = {
  title: t("zh", "pr.metaTitle"),
  description: t("zh", "pr.metaDescription"),
  alternates: {
    canonical: "/zh/providers",
    languages: {
      en: "/providers",
      "zh-Hans": "/zh/providers",
      "x-default": "/providers",
    },
  },
  openGraph: {
    type: "website",
    title: t("zh", "pr.metaTitle"),
    description: t("zh", "pr.ogDescription"),
    url: "/zh/providers",
    locale: "zh_CN",
  },
};

export default function ZhProvidersIndexPage() {
  return <ProvidersPage locale="zh" />;
}
