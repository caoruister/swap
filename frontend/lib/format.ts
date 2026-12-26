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

export function formatEta(seconds: number | null | undefined): string {
  if (!seconds || seconds <= 0) {
    return "—";
  }
  if (seconds < 60) {
    return `${seconds}s`;
  }
  const minutes = Math.round(seconds / 60);
  if (minutes < 60) {
    return `${minutes} min`;
  }
  const hours = Math.floor(minutes / 60);
  const rest = minutes % 60;
  return rest > 0 ? `${hours}h ${rest}m` : `${hours}h`;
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

export function providerTypeLabel(providerType: string): string {
  const labels: Record<string, string> = {
    crosschain: "Cross-chain",
    dex: "DEX",
    mock: "Demo",
  };
  return labels[providerType] ?? providerType;
}

export function stepTypeLabel(type: string): string {
  const labels: Record<string, string> = {
    bridge: "Bridge",
    swap: "Swap",
    protocol: "Fee",
    lifi: "LI.FI",
    off_chain: "Off-chain",
    unknown: "Step",
  };
  return labels[type] ?? type;
}

export function riskLabel(level: string): string {
  const labels: Record<string, string> = {
    low: "Low risk",
    medium: "Medium risk",
    high: "High risk",
  };
  return labels[level] ?? level;
}

const RISK_FLAG_LABELS: Record<string, string> = {
  high_price_impact: "High price impact",
  elevated_price_impact: "Elevated price impact",
  high_slippage: "High slippage",
  elevated_slippage: "Elevated slippage",
  long_eta: "Long ETA",
  missing_min_output: "No minimum output",
  missing_amount_out: "Missing output amount",
  mock_provider: "Demo quote",
  not_executable: "Not executable",
  unexpected_native_approval: "Unexpected approval",
  unsupported_transaction_type: "Unsupported transaction type",
  unsupported_transaction_kind: "Unsupported transaction type",
  invalid_transaction_request: "Invalid transaction request",
  missing_transaction_request: "Missing transaction request",
  unsupported_steps: "Unsupported route steps",
  provider_flag: "Provider warning",
  third_party_custody: "Third-party custody",
  non_atomic: "Non-atomic",
  floating_rate: "Floating rate",
  kyc_required: "KYC required",
  high_kyc: "High KYC",
};

export function riskFlagLabel(flag: string): string | null {
  if (flag === "placeholder_address") {
    return null;
  }
  return RISK_FLAG_LABELS[flag] ?? flag.replace(/_/g, " ");
}

export function riskFlagsLabel(flags: string[] | undefined): string {
  if (!flags?.length) return "";
  return flags
    .map(riskFlagLabel)
    .filter((label): label is string => Boolean(label))
    .join(", ");
}
