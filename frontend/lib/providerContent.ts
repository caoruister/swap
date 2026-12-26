import type { Locale, MessageKey } from "@/lib/i18n";
import { t } from "@/lib/i18n";
import { ZH_PROVIDER_CONTENT } from "@/lib/providersZh";
import type { ProviderProfile } from "@/lib/providers";

export function providerKindLabel(kind: string | undefined, locale: Locale): string {
  const map: Record<string, MessageKey> = {
    crosschain: "pv.kind.crosschain",
    same_chain: "pv.kind.sameChain",
    direct: "pv.kind.direct",
  };
  const key = map[kind ?? ""];
  return key ? t(locale, key) : t(locale, "pv.kind.generic");
}

export function providerCategory(profile: ProviderProfile, locale: Locale): string {
  if (locale !== "zh") return profile.category;
  return ZH_PROVIDER_CONTENT[profile.slug]?.category ?? profile.category;
}

export function providerTagline(profile: ProviderProfile, locale: Locale): string {
  if (locale !== "zh") return profile.tagline;
  return ZH_PROVIDER_CONTENT[profile.slug]?.tagline ?? profile.tagline;
}

export function providerDescription(profile: ProviderProfile, locale: Locale): string {
  if (locale !== "zh") return profile.description;
  return ZH_PROVIDER_CONTENT[profile.slug]?.description ?? profile.description;
}

export function providerFeatures(profile: ProviderProfile, locale: Locale): string[] {
  if (locale !== "zh") return profile.features;
  return ZH_PROVIDER_CONTENT[profile.slug]?.features ?? profile.features;
}

export function providerSettlement(profile: ProviderProfile, locale: Locale): string {
  if (locale !== "zh") return profile.settlement;
  return ZH_PROVIDER_CONTENT[profile.slug]?.settlement ?? profile.settlement;
}

export function buildProviderFaq(
  profile: ProviderProfile,
  locale: Locale,
): Array<{ question: string; answer: string }> {
  const tr = (key: MessageKey, vars?: Record<string, string | number>) =>
    t(locale, key, vars);
  const isDirect = profile.kind === "direct";
  const description = providerDescription(profile, locale);
  const chains = profile.chains.join("、");
  if (locale === "zh") {
    return [
      { question: tr("pv.faq.q.what", { name: profile.name }), answer: description },
      {
        question: tr("pv.faq.q.custodial", { name: profile.name }),
        answer: tr(isDirect ? "pv.faq.a.custodialDirect" : "pv.faq.a.custodialWallet"),
      },
      {
        question: tr("pv.faq.q.chains", { name: profile.name }),
        answer: tr("pv.faq.a.chains", { name: profile.name, chains }),
      },
      {
        question: tr("pv.faq.q.rated", { name: profile.name }),
        answer: tr(isDirect ? "pv.faq.a.ratedDirect" : "pv.faq.a.ratedWallet"),
      },
      {
        question: tr("pv.faq.q.where", { name: profile.name }),
        answer: tr("pv.faq.a.where"),
      },
    ];
  }
  return [
    { question: tr("pv.faq.q.what", { name: profile.name }), answer: description },
    {
      question: tr("pv.faq.q.custodial", { name: profile.name }),
      answer: tr(isDirect ? "pv.faq.a.custodialDirect" : "pv.faq.a.custodialWallet"),
    },
    {
      question: tr("pv.faq.q.chains", { name: profile.name }),
      answer: tr("pv.faq.a.chains", { name: profile.name, chains: profile.chains.join(", ") }),
    },
    {
      question: tr("pv.faq.q.rated", { name: profile.name }),
      answer: tr(isDirect ? "pv.faq.a.ratedDirect" : "pv.faq.a.ratedWallet"),
    },
    {
      question: tr("pv.faq.q.where", { name: profile.name }),
      answer: tr("pv.faq.a.where"),
    },
  ];
}
