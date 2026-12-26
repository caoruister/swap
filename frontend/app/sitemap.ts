import type { MetadataRoute } from "next";
import { BRIDGE_ROUTES, bridgeRouteHref } from "@/lib/bridgeRoutes";
import { COIN_PAGES, coinHref } from "@/lib/coins";
import { PROVIDER_PROFILES, providerProfileHref } from "@/lib/providers";
import { SWAP_PAIRS, swapPairHref } from "@/lib/swapPairs";

const siteUrl = (
  process.env.NEXT_PUBLIC_SITE_URL?.trim() || "http://localhost:3000"
).replace(/\/$/, "");

export default function sitemap(): MetadataRoute.Sitemap {
  const lastModified = new Date();
  return [
    {
      url: `${siteUrl}/`,
      lastModified,
      changeFrequency: "hourly",
      priority: 1,
      alternates: {
        languages: {
          en: `${siteUrl}/`,
          "zh-Hans": `${siteUrl}/zh`,
        },
      },
    },
    {
      url: `${siteUrl}/zh`,
      lastModified,
      changeFrequency: "hourly",
      priority: 0.9,
      alternates: {
        languages: {
          en: `${siteUrl}/`,
          "zh-Hans": `${siteUrl}/zh`,
        },
      },
    },
    {
      url: `${siteUrl}/swap`,
      lastModified,
      changeFrequency: "daily",
      priority: 0.8,
      alternates: {
        languages: {
          en: `${siteUrl}/swap`,
          "zh-Hans": `${siteUrl}/zh/swap`,
        },
      },
    },
    {
      url: `${siteUrl}/zh/swap`,
      lastModified,
      changeFrequency: "daily",
      priority: 0.7,
      alternates: {
        languages: {
          en: `${siteUrl}/swap`,
          "zh-Hans": `${siteUrl}/zh/swap`,
        },
      },
    },
    {
      url: `${siteUrl}/direct`,
      lastModified,
      changeFrequency: "daily",
      priority: 0.8,
      alternates: {
        languages: {
          en: `${siteUrl}/direct`,
          "zh-Hans": `${siteUrl}/zh/direct`,
        },
      },
    },
    {
      url: `${siteUrl}/zh/direct`,
      lastModified,
      changeFrequency: "daily",
      priority: 0.7,
      alternates: {
        languages: {
          en: `${siteUrl}/direct`,
          "zh-Hans": `${siteUrl}/zh/direct`,
        },
      },
    },
    ...SWAP_PAIRS.flatMap((pair) => {
      const en = swapPairHref(pair.slug);
      const zh = `/zh${en}`;
      const languages = { en: `${siteUrl}${en}`, "zh-Hans": `${siteUrl}${zh}` };
      return [
        {
          url: `${siteUrl}${en}`,
          lastModified,
          changeFrequency: "hourly" as const,
          priority: 0.8,
          alternates: { languages },
        },
        {
          url: `${siteUrl}${zh}`,
          lastModified,
          changeFrequency: "hourly" as const,
          priority: 0.7,
          alternates: { languages },
        },
      ];
    }),
    {
      url: `${siteUrl}/bridge`,
      lastModified,
      changeFrequency: "daily",
      priority: 0.8,
      alternates: {
        languages: {
          en: `${siteUrl}/bridge`,
          "zh-Hans": `${siteUrl}/zh/bridge`,
        },
      },
    },
    {
      url: `${siteUrl}/zh/bridge`,
      lastModified,
      changeFrequency: "daily",
      priority: 0.7,
      alternates: {
        languages: {
          en: `${siteUrl}/bridge`,
          "zh-Hans": `${siteUrl}/zh/bridge`,
        },
      },
    },
    ...BRIDGE_ROUTES.flatMap((route) => {
      const en = bridgeRouteHref(route.slug);
      const zh = `/zh${en}`;
      const languages = { en: `${siteUrl}${en}`, "zh-Hans": `${siteUrl}${zh}` };
      return [
        {
          url: `${siteUrl}${en}`,
          lastModified,
          changeFrequency: "hourly" as const,
          priority: 0.8,
          alternates: { languages },
        },
        {
          url: `${siteUrl}${zh}`,
          lastModified,
          changeFrequency: "hourly" as const,
          priority: 0.7,
          alternates: { languages },
        },
      ];
    }),
    {
      url: `${siteUrl}/coins`,
      lastModified,
      changeFrequency: "weekly",
      priority: 0.75,
      alternates: {
        languages: {
          en: `${siteUrl}/coins`,
          "zh-Hans": `${siteUrl}/zh/coins`,
        },
      },
    },
    {
      url: `${siteUrl}/zh/coins`,
      lastModified,
      changeFrequency: "weekly",
      priority: 0.65,
      alternates: {
        languages: {
          en: `${siteUrl}/coins`,
          "zh-Hans": `${siteUrl}/zh/coins`,
        },
      },
    },
    ...COIN_PAGES.flatMap((coin) => {
      const en = coinHref(coin.slug);
      const zh = `/zh${en}`;
      const languages = { en: `${siteUrl}${en}`, "zh-Hans": `${siteUrl}${zh}` };
      return [
        {
          url: `${siteUrl}${en}`,
          lastModified,
          changeFrequency: "weekly" as const,
          priority: 0.75,
          alternates: { languages },
        },
        {
          url: `${siteUrl}${zh}`,
          lastModified,
          changeFrequency: "weekly" as const,
          priority: 0.65,
          alternates: { languages },
        },
      ];
    }),
    {
      url: `${siteUrl}/compare`,
      lastModified,
      changeFrequency: "weekly",
      priority: 0.7,
      alternates: {
        languages: {
          en: `${siteUrl}/compare`,
          "zh-Hans": `${siteUrl}/zh/compare`,
        },
      },
    },
    {
      url: `${siteUrl}/zh/compare`,
      lastModified,
      changeFrequency: "weekly",
      priority: 0.6,
      alternates: {
        languages: {
          en: `${siteUrl}/compare`,
          "zh-Hans": `${siteUrl}/zh/compare`,
        },
      },
    },
    {
      url: `${siteUrl}/benchmark`,
      lastModified,
      changeFrequency: "daily",
      priority: 0.7,
      alternates: {
        languages: {
          en: `${siteUrl}/benchmark`,
          "zh-Hans": `${siteUrl}/zh/benchmark`,
        },
      },
    },
    {
      url: `${siteUrl}/zh/benchmark`,
      lastModified,
      changeFrequency: "weekly",
      priority: 0.7,
      alternates: {
        languages: {
          en: `${siteUrl}/benchmark`,
          "zh-Hans": `${siteUrl}/zh/benchmark`,
        },
      },
    },
    {
      url: `${siteUrl}/providers`,
      lastModified,
      changeFrequency: "daily",
      priority: 0.7,
      alternates: {
        languages: {
          en: `${siteUrl}/providers`,
          "zh-Hans": `${siteUrl}/zh/providers`,
        },
      },
    },
    {
      url: `${siteUrl}/zh/providers`,
      lastModified,
      changeFrequency: "daily",
      priority: 0.6,
      alternates: {
        languages: {
          en: `${siteUrl}/providers`,
          "zh-Hans": `${siteUrl}/zh/providers`,
        },
      },
    },
    ...PROVIDER_PROFILES.flatMap((profile) => {
      const en = providerProfileHref(profile.slug);
      const zh = `/zh${en}`;
      const languages = { en: `${siteUrl}${en}`, "zh-Hans": `${siteUrl}${zh}` };
      return [
        {
          url: `${siteUrl}${en}`,
          lastModified,
          changeFrequency: "daily" as const,
          priority: 0.65,
          alternates: { languages },
        },
        {
          url: `${siteUrl}${zh}`,
          lastModified,
          changeFrequency: "daily" as const,
          priority: 0.55,
          alternates: { languages },
        },
      ];
    }),
    {
      url: `${siteUrl}/rates`,
      lastModified,
      changeFrequency: "hourly",
      priority: 0.7,
      alternates: {
        languages: {
          en: `${siteUrl}/rates`,
          "zh-Hans": `${siteUrl}/zh/rates`,
        },
      },
    },
    {
      url: `${siteUrl}/zh/rates`,
      lastModified,
      changeFrequency: "hourly",
      priority: 0.6,
      alternates: {
        languages: {
          en: `${siteUrl}/rates`,
          "zh-Hans": `${siteUrl}/zh/rates`,
        },
      },
    },
    {
      url: `${siteUrl}/developers`,
      lastModified,
      changeFrequency: "weekly",
      priority: 0.6,
    },
  ];
}
