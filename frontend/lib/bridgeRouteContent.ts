import { DEFAULT_BRAND_NAME } from "@/lib/brand";
import type { BridgeRoute } from "@/lib/bridgeRoutes";
import type { Locale } from "@/lib/i18n";
import { ZH_CHAIN_NOTES } from "@/lib/zhChainNotes";

const ZH_BRIDGE_ROUTE_NOTES = [
  "跨链路线通常包含源链兑换、跨链桥转移与目标链步骤，每一步都可能产生费用。",
  "报价来自已配置的跨链服务商（例如 LI.FI、Rango、Bungee、Relay，视部署配置而定），并按可执行到手金额排序。",
];

export function bridgeRouteTitle(route: BridgeRoute, locale: Locale): string {
  if (locale === "zh") {
    return `${route.fromChainName} 到 ${route.toChainName} 跨链桥（${route.fromLabel} → ${route.toLabel}）`;
  }
  return `${route.fromChainName} to ${route.toChainName} Bridge (${route.fromLabel} to ${route.toLabel})`;
}

export function bridgeRouteSummary(route: BridgeRoute, locale: Locale): string {
  if (locale !== "zh") return route.summary;
  return `在 ${route.fromChainName} 与 ${route.toChainName} 之间转移资产前，先对比 ${route.fromLabel} → ${route.toLabel} 在已配置跨链聚合器上的实时报价、费用与耗时。`;
}

export function bridgeRouteNotes(route: BridgeRoute, locale: Locale): string[] {
  if (locale !== "zh") return route.networkNotes;
  const notes = [ZH_CHAIN_NOTES[route.fromChain], ZH_CHAIN_NOTES[route.toChain]].filter(
    (note): note is string => Boolean(note),
  );
  return notes.concat(ZH_BRIDGE_ROUTE_NOTES);
}

export function bridgeRouteFaq(
  route: BridgeRoute,
  locale: Locale,
  brand: string = DEFAULT_BRAND_NAME,
): Array<{ question: string; answer: string }> {
  if (locale === "zh") {
    return [
      {
        question: `如何把 ${route.fromLabel} 从 ${route.fromChainName} 跨链到 ${route.toChainName} 上的 ${route.toLabel}？`,
        answer: `在上方输入金额即可。${brand} 会查询已配置的跨链服务商，按到手金额、费用与耗时对比可执行路线，并在连接钱包前让你先选择路线。`,
      },
      {
        question: "跨链桥报价包含哪些成本？",
        answer:
          "每条路线都会展示标准化到手金额、跨链桥与协议费用、服务商提供的网络 gas、价格影响、最少到账与预计到账时间，并附风险标记，方便你比较真实成本。",
      },
      {
        question: "对比跨链路线需要先连接钱包吗？",
        answer:
          "不需要。比价功能无需连接钱包即可使用，只有执行受支持的路线时才需要钱包；已配置的情况下，EVM 与 Solana 源链路线可通过注入钱包或 WalletConnect 签名。",
      },
      {
        question: "跨链前需要检查哪些风险？",
        answer:
          "请查看路线步骤、跨链桥或求解器服务商、最少到账、预计耗时与风险标记。跨链路线依赖第三方跨链桥、DEX 与求解器基础设施，通常比同链兑换耗时更长。",
      },
    ];
  }
  return [
    {
      question: `How do I bridge ${route.fromLabel} from ${route.fromChainName} to ${route.toLabel} on ${route.toChainName}?`,
      answer: `Enter an amount above. ${brand} queries the configured cross-chain providers, compares executable routes by output, fees and ETA, and lets you choose a route before connecting a wallet.`,
    },
    {
      question: "What costs are included in a cross-chain bridge quote?",
      answer:
        "Routes show normalized output, bridge and protocol fees, network gas when the provider supplies it, price impact, minimum received and estimated arrival time, plus risk flags so you can compare the real cost.",
    },
    {
      question: "Do I need to connect a wallet to compare bridge routes?",
      answer:
        "No. Quote comparison works without a wallet. A wallet is only needed to execute a supported route; EVM and Solana source routes can be signed through injected wallets or WalletConnect when configured.",
    },
    {
      question: "What risks should I check before bridging?",
      answer:
        "Review the route steps, bridge or solver provider, minimum received, ETA and risk flags. Cross-chain routes depend on third-party bridge, DEX and solver infrastructure and usually take longer than same-chain swaps.",
    },
  ];
}
