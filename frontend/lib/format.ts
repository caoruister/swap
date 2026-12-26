import { DEFAULT_LOCALE, t, type Locale, type MessageKey } from "@/lib/i18n";

export function formatAmount(
  value: string | number | null | undefined,
  maxDecimals = 6,
): string {
  if (value === null || value === undefined || value === "") {
    return "—";
  }
  const numeric = typeof value === "number" ? value : Number(value);
  if (!Number.isFinite(numeric)) {
    return String(value);
  }
  if (numeric === 0) {
    return "0";
  }
  if (numeric > 0 && numeric < 0.000001) {
    return "<0.000001";
  }
  return numeric.toLocaleString("en-US", {
    maximumFractionDigits: maxDecimals,
  });
}

export function formatUsd(value: string | number | null | undefined): string {
  if (value === null || value === undefined || value === "") {
    return "—";
  }
  const numeric = typeof value === "number" ? value : Number(value);
  if (!Number.isFinite(numeric)) {
    return "—";
  }
  return numeric.toLocaleString("en-US", {
    style: "currency",
    currency: "USD",
    maximumFractionDigits: numeric >= 100 ? 2 : 4,
  });
}

export function formatCountdown(seconds: number): string {
  if (seconds <= 0) return "0s";
  if (seconds < 60) return `${seconds}s`;
  const minutes = Math.floor(seconds / 60);
  const rest = seconds % 60;
  return rest > 0 ? `${minutes}m ${rest}s` : `${minutes}m`;
}

export function formatEta(
  seconds: number | null | undefined,
  locale: Locale = DEFAULT_LOCALE,
): string {
  if (!seconds || seconds <= 0) {
    return "—";
  }
  const units =
    locale === "zh"
      ? { second: "秒", minute: "分钟", hour: "小时", restMinute: "分" }
      : { second: "s", minute: " min", hour: "h", restMinute: "m" };
  if (seconds < 60) {
    return `${seconds}${units.second}`;
  }
  const minutes = Math.round(seconds / 60);
  if (minutes < 60) {
    return `${minutes}${units.minute}`;
  }
  const hours = Math.floor(minutes / 60);
  const rest = minutes % 60;
  return rest > 0
    ? `${hours}${units.hour} ${rest}${units.restMinute}`
    : `${hours}${units.hour}`;
}

export function shortAddress(address: string | null | undefined): string {
  if (!address) {
    return "—";
  }
  if (address.length <= 12) {
    return address;
  }
  return `${address.slice(0, 6)}…${address.slice(-4)}`;
}

export function providerLabel(provider: string): string {
  const labels: Record<string, string> = {
    lifi: "LI.FI",
    rango: "Rango",
    "0x": "0x",
    "1inch": "1inch",
    paraswap: "ParaSwap",
    openocean: "OpenOcean",
    odos: "Odos",
    jupiter: "Jupiter",
    okx: "OKX DEX",
    bungee: "Bungee",
    relay: "Relay",
    thorchain: "THORChain",
    sideshift: "SideShift",
    changenow: "ChangeNOW",
    MockHTTP: "Mock (demo)",
    mock: "Mock (demo)",
  };
  return labels[provider] ?? provider;
}

const PROVIDER_TYPE_KEYS: Record<string, MessageKey> = {
  crosschain: "ptype.crosschain",
  dex: "ptype.dex",
  mock: "ptype.mock",
};

export function providerTypeLabel(
  providerType: string,
  locale: Locale = DEFAULT_LOCALE,
): string {
  const key = PROVIDER_TYPE_KEYS[providerType];
  return key ? t(locale, key) : providerType;
}

const STEP_TYPE_KEYS: Record<string, MessageKey> = {
  bridge: "step.bridge",
  swap: "step.swap",
  protocol: "step.protocol",
  off_chain: "step.offChain",
  unknown: "step.unknown",
};

export function stepTypeLabel(type: string, locale: Locale = DEFAULT_LOCALE): string {
  if (type === "lifi") return "LI.FI";
  const key = STEP_TYPE_KEYS[type];
  return key ? t(locale, key) : type;
}

const RISK_LEVEL_KEYS: Record<string, MessageKey> = {
  low: "risk.low",
  medium: "risk.medium",
  high: "risk.high",
};

export function riskLabel(level: string, locale: Locale = DEFAULT_LOCALE): string {
  const key = RISK_LEVEL_KEYS[level];
  return key ? t(locale, key) : level;
}

const RISK_FLAG_KEYS: Record<string, MessageKey> = {
  high_price_impact: "riskFlag.high_price_impact",
  elevated_price_impact: "riskFlag.elevated_price_impact",
  high_slippage: "riskFlag.high_slippage",
  elevated_slippage: "riskFlag.elevated_slippage",
  long_eta: "riskFlag.long_eta",
  missing_min_output: "riskFlag.missing_min_output",
  missing_amount_out: "riskFlag.missing_amount_out",
  mock_provider: "riskFlag.mock_provider",
  not_executable: "riskFlag.not_executable",
  unexpected_native_approval: "riskFlag.unexpected_native_approval",
  unsupported_transaction_type: "riskFlag.unsupported_transaction_type",
  unsupported_transaction_kind: "riskFlag.unsupported_transaction_kind",
  invalid_transaction_request: "riskFlag.invalid_transaction_request",
  missing_transaction_request: "riskFlag.missing_transaction_request",
  unsupported_steps: "riskFlag.unsupported_steps",
  provider_flag: "riskFlag.provider_flag",
  third_party_custody: "riskFlag.third_party_custody",
  non_atomic: "riskFlag.non_atomic",
  floating_rate: "riskFlag.floating_rate",
  kyc_required: "riskFlag.kyc_required",
  high_kyc: "riskFlag.high_kyc",
};

export function riskFlagLabel(flag: string, locale: Locale = DEFAULT_LOCALE): string | null {
  if (flag === "placeholder_address") {
    return null;
  }
  const key = RISK_FLAG_KEYS[flag];
  return key ? t(locale, key) : flag.replace(/_/g, " ");
}

export function riskFlagsLabel(
  flags: string[] | undefined,
  locale: Locale = DEFAULT_LOCALE,
): string {
  if (!flags?.length) return "";
  return flags
    .map((flag) => riskFlagLabel(flag, locale))
    .filter((label): label is string => Boolean(label))
    .join(", ");
}
