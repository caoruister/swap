import type { Metadata } from "next";
import DirectOrderTrackingPage from "@/components/DirectOrderTrackingPage";
import { t } from "@/lib/i18n";

export async function generateMetadata({
  params,
}: {
  params: Promise<{ id: string }>;
}): Promise<Metadata> {
  const { id } = await params;
  const encoded = encodeURIComponent(id);
  return {
    title: t("zh", "tpg.h1"),
    description: t("zh", "tpg.intro"),
    alternates: {
      canonical: `/zh/direct/order/${encoded}`,
      languages: {
        en: `/direct/order/${encoded}`,
        "zh-Hans": `/zh/direct/order/${encoded}`,
        "x-default": `/direct/order/${encoded}`,
      },
    },
  };
}

export default function ZhDirectOrderTrackingRoutePage() {
  return <DirectOrderTrackingPage />;
}
