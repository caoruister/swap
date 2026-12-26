import type { Metadata } from "next";
import { notFound } from "next/navigation";
import ProviderProfilePage, { providerProfileTitle } from "@/components/ProviderProfilePage";
import { t } from "@/lib/i18n";
import { providerTagline } from "@/lib/providerContent";
import { PROVIDER_PROFILES, getProviderProfile } from "@/lib/providers";

export function generateStaticParams() {
  return PROVIDER_PROFILES.map((profile) => ({ provider: profile.slug }));
}

export async function generateMetadata({
  params,
}: {
  params: Promise<{ provider: string }>;
}): Promise<Metadata> {
  const { provider: slug } = await params;
  const profile = getProviderProfile(slug);
  if (!profile) {
    return { title: t("zh", "pv.notFound") };
  }
  const title = providerProfileTitle(profile, "zh");
  const description = providerTagline(profile, "zh");
  const canonical = `/zh/providers/${profile.slug}`;
  return {
    title,
    description,
    keywords: [
      `${profile.name} 评级`,
      `${profile.name} 评测`,
      `${profile.name} 兑换`,
      `${profile.name} 费用`,
      `${profile.name} 支持链`,
      "数字货币 兑换 服务商",
      "兑换 比价",
    ],
    alternates: {
      canonical,
      languages: {
        en: `/providers/${profile.slug}`,
        "zh-Hans": canonical,
        "x-default": `/providers/${profile.slug}`,
      },
    },
    openGraph: { type: "website", title, description, url: canonical, locale: "zh_CN" },
    twitter: { card: "summary", title, description },
  };
}

export default async function ZhProviderProfileRoutePage({
  params,
}: {
  params: Promise<{ provider: string }>;
}) {
  const { provider: slug } = await params;
  const profile = getProviderProfile(slug);
  if (!profile) {
    notFound();
  }
  return <ProviderProfilePage profile={profile} locale="zh" />;
}
