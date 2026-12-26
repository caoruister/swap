import type { Metadata } from "next";
import { notFound } from "next/navigation";
import ProviderProfilePage, { providerProfileTitle } from "@/components/ProviderProfilePage";
import { providerTagline } from "@/lib/providerContent";
import { PROVIDER_PROFILES, getProviderProfile, providerProfileHref } from "@/lib/providers";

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
    return { title: "Provider profile not found" };
  }
  const canonical = providerProfileHref(profile.slug);
  const title = providerProfileTitle(profile, "en");
  const description = providerTagline(profile, "en");
  return {
    title,
    description,
    keywords: [
      `${profile.name} review`,
      `${profile.name} rating`,
      `${profile.name} swap`,
      `${profile.name} fees`,
      `${profile.name} supported chains`,
      "crypto exchange providers",
      "crypto swap comparison",
    ],
    alternates: {
      canonical,
      languages: {
        en: canonical,
        "zh-Hans": `/zh${canonical}`,
        "x-default": canonical,
      },
    },
    openGraph: { type: "website", title, description, url: canonical },
    twitter: { card: "summary", title, description },
  };
}

export default async function ProviderProfileRoutePage({
  params,
}: {
  params: Promise<{ provider: string }>;
}) {
  const { provider: slug } = await params;
  const profile = getProviderProfile(slug);
  if (!profile) {
    notFound();
  }
  return <ProviderProfilePage profile={profile} locale="en" />;
}
