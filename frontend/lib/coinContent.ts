import type { CoinChain, CoinFaqItem, CoinPage } from "@/lib/coins";
import { ZH_COIN_CONTENT } from "@/lib/coinsZh";
import type { Locale } from "@/lib/i18n";

// Chinese coin copy falls back to the English source when a coin has no
// translation yet.

export function coinTitle(coin: CoinPage, locale: Locale): string {
  if (locale !== "zh") return coin.title;
  return ZH_COIN_CONTENT[coin.slug]?.title ?? coin.title;
}

export function coinSummary(coin: CoinPage, locale: Locale): string {
  if (locale !== "zh") return coin.summary;
  return ZH_COIN_CONTENT[coin.slug]?.summary ?? coin.summary;
}

export function coinIntro(coin: CoinPage, locale: Locale): string {
  if (locale !== "zh") return coin.intro;
  return ZH_COIN_CONTENT[coin.slug]?.intro ?? coin.intro;
}

export function coinChains(coin: CoinPage, locale: Locale): CoinChain[] {
  if (locale !== "zh") return coin.chains;
  return ZH_COIN_CONTENT[coin.slug]?.chains ?? coin.chains;
}

export function coinHighlights(coin: CoinPage, locale: Locale): string[] {
  if (locale !== "zh") return coin.highlights;
  return ZH_COIN_CONTENT[coin.slug]?.highlights ?? coin.highlights;
}

export function coinFaq(coin: CoinPage, locale: Locale): CoinFaqItem[] {
  if (locale !== "zh") return coin.faq;
  return ZH_COIN_CONTENT[coin.slug]?.faq ?? coin.faq;
}
