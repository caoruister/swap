import type { Locale } from "@/lib/i18n";

// The backend returns provider score evidence text in English. These patterns
// mirror internal/providerscore/score.go so Chinese pages can render the same
// sentences without changing the API contract.

const EXACT: Array<[RegExp, string]> = [
  [
    /^provider is blocklisted due to a security risk and is excluded from quoting and scoring$/,
    "服务商因安全问题被列入黑名单，已排除在报价与评分之外",
  ],
  [/^insufficient observed data for a rating yet$/, "观察数据不足，暂未给出评级"],
  [/^insufficient tracked swap outcomes yet$/, "已跟踪的兑换结果不足"],
  [/^insufficient executable quote risk samples yet$/, "可执行报价的风险样本不足"],
  [/^insufficient completed swaps with received amounts yet$/, "已完成且记录实收金额的兑换不足"],
  [/^no failed swaps observed$/, "尚未观察到失败兑换"],
  [/^insufficient failed swap samples yet$/, "失败兑换样本不足"],
  [/^insufficient completed swap timing samples yet$/, "已完成兑换的耗时样本不足"],
  [/^insufficient provider API call samples yet$/, "服务商 API 调用样本不足"],
];

const PATTERN: Array<[RegExp, (...groups: string[]) => string]> = [
  [
    /^(\d+)\/(\d+) tracked swaps completed$/,
    (done, total) => `${total} 笔已跟踪兑换中有 ${done} 笔完成`,
  ],
  [
    /^(\d+)\/(\d+) executable quotes carried medium\/high risk flags$/,
    (risky, total) => `${total} 条可执行报价中有 ${risky} 条带有中/高风险标记`,
  ],
  [
    /^(\d+)\/(\d+) executable direct quotes had provider-specific risk signals; custody\/non-atomic disclosures cover (\d+)\/(\d+) quotes \(safety capped at (.+)\)$/,
    (risky, total, inherent, inherentTotal, cap) =>
      `${total} 条可执行直转报价中有 ${risky} 条带有服务商特有风险信号；托管/非原子披露覆盖 ${inherentTotal} 条中的 ${inherent} 条（安全维度上限 ${cap}）`,
  ],
  [
    /^(\d+)\/(\d+) executable direct quotes had provider-specific risk signals$/,
    (risky, total) =>
      `${total} 条可执行直转报价中有 ${risky} 条带有服务商特有风险信号`,
  ],
  [
    /^(\d+)\/(\d+) failed swaps recovered via refund$/,
    (recovered, failed) => `${failed} 笔失败兑换中有 ${recovered} 笔通过退款找回`,
  ],
  [
    /^(\d+)\/(\d+) provider API calls failed$/,
    (errors, requests) => `${requests} 次服务商 API 调用中有 ${errors} 次失败`,
  ],
  [/^average quoted-vs-received deviation (.+)%$/, (value) => `平均报价与实收偏差 ${value}%`],
  [/^average actual arrival (.+) min$/, (value) => `平均实际到账 ${value} 分钟`],
];

export function providerScoreText(text: string | undefined, locale: Locale): string {
  if (!text) return "";
  if (locale !== "zh") return text;
  for (const [pattern, template] of EXACT) {
    if (pattern.test(text)) return template;
  }
  for (const [pattern, build] of PATTERN) {
    const match = text.match(pattern);
    if (match) return build(...match.slice(1));
  }
  return text;
}
