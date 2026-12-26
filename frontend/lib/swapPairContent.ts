import { DEFAULT_BRAND_NAME } from "@/lib/brand";
import type { Locale } from "@/lib/i18n";
import type { SwapPair } from "@/lib/swapPairs";

// Chain-level notes in Chinese. English pairs carry hand-written notes per
// pair; the Chinese pages compose them from the two chains involved.
const ZH_CHAIN_NOTES: Record<string, string> = {
  bitcoin:
    "Bitcoin 出块较慢，跨链路线通常比同链兑换耗时更长，到账前需要多次确认。",
  ethereum:
    "Ethereum 主网转账需要支付 gas，网络拥堵时费用与确认时间都会上升。",
  tron: "TRON 地址以 T 开头（34 位 Base58Check 字符串），USDT 使用 6 位小数，务必核对收款地址。",
  solana: "Solana 地址为 Base58 字符串，转账时需要少量 SOL 作为网络费。",
  base: "Base 是 L2 网络，手续费低于以太坊主网，到账时间取决于排序器与桥的确认速度。",
  litecoin: "Litecoin 地址常见 L… 或 ltc1… 两种前缀，转账前确认地址类型匹配。",
  ton: "TON 地址常见 UQ… 或 EQ… 前缀，部分路线需要备注/Memo，遗漏可能导致资金丢失。",
  bsc: "BNB Smart Chain 地址以 0x 开头，与以太坊格式相同但网络独立，切勿跨网络转账。",
};

const ZH_ROUTE_NOTES = [
  "报价来自已配置的跨链与同链聚合器（例如 LI.FI、Rango、Bungee、Relay、OKX DEX、Jupiter、ParaSwap，视部署配置而定），按可执行到手金额排序。",
  "同页还会对比已配置的直转服务商（如 ChangeNOW、SideShift），适合不连接钱包的场景；直转订单由第三方托管且非原子执行。",
];

export function swapPairTitle(pair: SwapPair, locale: Locale): string {
  if (locale === "zh") {
    return `${pair.fromLabel} 兑换 ${pair.toLabel}（${pair.fromChainName} → ${pair.toChainName}）`;
  }
  return `Swap ${pair.fromLabel} to ${pair.toLabel} (${pair.fromChainName} to ${pair.toChainName})`;
}

export function swapPairSummary(pair: SwapPair, locale: Locale): string {
  if (locale !== "zh") return pair.summary;
  return `在把资金从 ${pair.fromChainName} 转到 ${pair.toChainName} 之前，先对比 ${pair.fromLabel} → ${pair.toLabel} 在跨链聚合器与直转服务商上的实时报价。`;
}

export function swapPairNetworkNotes(pair: SwapPair, locale: Locale): string[] {
  if (locale !== "zh") return pair.networkNotes;
  const notes = [ZH_CHAIN_NOTES[pair.fromChain], ZH_CHAIN_NOTES[pair.toChain]].filter(
    (note): note is string => Boolean(note),
  );
  return notes.length > 0 ? notes : ZH_ROUTE_NOTES.slice(0, 1);
}

export function swapPairRouteNotes(pair: SwapPair, locale: Locale): string[] {
  if (locale !== "zh") return pair.routeNotes;
  return ZH_ROUTE_NOTES;
}

export function swapPairFaq(
  pair: SwapPair,
  locale: Locale,
  brand: string = DEFAULT_BRAND_NAME,
): Array<{ question: string; answer: string }> {
  if (locale === "zh") {
    return [
      {
        question: `如何对比 ${pair.fromLabel} 兑换 ${pair.toLabel} 的报价？`,
        answer: `在上方输入金额即可。${brand} 会在不连接钱包的情况下向已配置的服务商获取报价，并按实际到手金额排序可执行路线。`,
      },
      {
        question: "查询报价需要先连接钱包吗？",
        answer:
          "不需要。比价功能无需连接钱包即可使用，只有在你执行需要钱包签名的路线时才需要连接。",
      },
      {
        question: "兑换前会显示哪些成本？",
        answer:
          "每条路线都会显示标准化到手金额、服务商提供的 gas 与协议费用、预计耗时、价格影响与风险评估，方便你比较真实成本。",
      },
      {
        question: "对比了哪些服务商？",
        answer:
          "部署中查询所有已配置的跨链与同链服务商（例如 LI.FI、Rango、Bungee、Relay、Jupiter、OKX DEX、ParaSwap 等），以及 ChangeNOW、SideShift 等直转服务商，并展示每条可执行报价与对应的警告和风险标记。",
      },
      {
        question: `不连接钱包也能兑换 ${pair.fromLabel} 到 ${pair.toLabel} 吗？`,
        answer:
          "可以。本页的直接转账选项会对比托管式服务商，创建收款订单后你可以从硬件钱包或交易所提现地址转账，无需连接钱包。直转订单非原子执行且进行中由第三方托管，请先确认限额、KYC 要求与退款规则。",
      },
    ];
  }
  return [
    {
      question: `How do I compare ${pair.fromLabel} to ${pair.toLabel} rates?`,
      answer: `Enter an amount in the widget above. ${brand} fetches quotes from the configured providers without connecting a wallet and ranks executable routes by the amount you receive.`,
    },
    {
      question: "Do I need to connect a wallet to get a quote?",
      answer:
        "No. Quote comparison works without connecting a wallet. A wallet is only needed when you execute a route that supports wallet signing.",
    },
    {
      question: "What costs are shown before I swap?",
      answer:
        "Each route shows the normalized output amount, gas and protocol fees when provided by the provider, estimated time, price impact and a risk assessment so you can compare the real cost.",
    },
    {
      question: "Which providers are compared?",
      answer:
        "The deployment queries every configured cross-chain and same-chain provider (for example LI.FI, Rango, Bungee, Relay, Jupiter, OKX DEX and ParaSwap where enabled) plus configured direct transfer providers such as ChangeNOW and SideShift, and displays each executable quote alongside warnings and risk flags.",
    },
    {
      question: `Can I swap ${pair.fromLabel} to ${pair.toLabel} without connecting a wallet?`,
      answer:
        "Yes. The direct transfer option on this page compares custodial providers, creates a deposit order and lets you send funds from a hardware wallet or exchange withdrawal without connecting a wallet. Direct transfer orders are non-atomic and custodial while in progress, so review limits, KYC requirements and refund rules first.",
    },
  ];
}
