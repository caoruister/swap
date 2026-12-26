import type { Metadata } from "next";
import BenchmarkPage from "@/components/BenchmarkPage";
import { t } from "@/lib/i18n";

export const metadata: Metadata = {
  title: t("zh", "bm.metaTitle"),
  description: t("zh", "bm.metaDescription"),
  alternates: {
    canonical: "/zh/benchmark",
    languages: {
      en: "/benchmark",
      "zh-Hans": "/zh/benchmark",
      "x-default": "/benchmark",
    },
  },
  openGraph: {
    type: "website",
    title: t("zh", "bm.metaTitle"),
    description: t("zh", "bm.ogDescription"),
    url: "/zh/benchmark",
    locale: "zh_CN",
  },
  twitter: {
    card: "summary",
    title: t("zh", "bm.metaTitle"),
    description: t("zh", "bm.ogDescription"),
  },
};

export default function ZhBenchmarkPage() {
  return <BenchmarkPage locale="zh" />;
}
