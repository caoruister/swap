export interface Eip1193Provider {
  request: (args: {
    method: string;
    params?: unknown[] | Record<string, unknown>;
  }) => Promise<unknown>;
  on?: (event: string, handler: (...args: unknown[]) => void) => void;
  removeListener?: (event: string, handler: (...args: unknown[]) => void) => void;
}

export interface WalletTxRequest {
  from?: string;
  to: string;
  data?: string;
  value?: string;
  gas?: string;
  gasPrice?: string;
  maxFeePerGas?: string;
  maxPriorityFeePerGas?: string;
}

export interface WalletReceipt {
  status: string;
  transactionHash: string;
  blockNumber?: string;
}

export interface EvmChainConfig {
  name: string;
  nativeCurrency: { name: string; symbol: string; decimals: number };
  rpcUrl: string;
  explorerUrl: string;
}

export const EVM_CHAINS: Record<string, EvmChainConfig> = {
  "1": {
    name: "Ethereum",
    nativeCurrency: { name: "Ether", symbol: "ETH", decimals: 18 },
    rpcUrl: "https://ethereum-rpc.publicnode.com",
    explorerUrl: "https://etherscan.io",
  },
  "42161": {
    name: "Arbitrum One",
    nativeCurrency: { name: "Ether", symbol: "ETH", decimals: 18 },
    rpcUrl: "https://arb1.arbitrum.io/rpc",
    explorerUrl: "https://arbiscan.io",
  },
  "8453": {
    name: "Base",
    nativeCurrency: { name: "Ether", symbol: "ETH", decimals: 18 },
    rpcUrl: "https://mainnet.base.org",
    explorerUrl: "https://basescan.org",
  },
  "56": {
    name: "BNB Smart Chain",
    nativeCurrency: { name: "BNB", symbol: "BNB", decimals: 18 },
    rpcUrl: "https://bsc-dataseed.binance.org",
    explorerUrl: "https://bscscan.com",
  },
  "137": {
    name: "Polygon",
    nativeCurrency: { name: "POL", symbol: "POL", decimals: 18 },
    rpcUrl: "https://polygon-rpc.com",
    explorerUrl: "https://polygonscan.com",
  },
  "10": {
    name: "Optimism",
    nativeCurrency: { name: "Ether", symbol: "ETH", decimals: 18 },
    rpcUrl: "https://mainnet.optimism.io",
    explorerUrl: "https://optimistic.etherscan.io",
  },
  "43114": {
    name: "Avalanche C-Chain",
    nativeCurrency: { name: "AVAX", symbol: "AVAX", decimals: 18 },
    rpcUrl: "https://api.avax.network/ext/bc/C/rpc",
    explorerUrl: "https://snowtrace.io",
  },
};

declare global {
  interface Window {
    ethereum?: Eip1193Provider;
  }
}

export function getEthereumProvider(): Eip1193Provider | null {
  if (typeof window === "undefined") return null;
  return window.ethereum ?? null;
}

export function hexToDecimal(hex: string): string {
  const normalized = hex.trim();
  if (!normalized) return "";
  if (!normalized.startsWith("0x") && !normalized.startsWith("0X")) {
    return /^\d+$/.test(normalized) ? normalized : "";
  }
  try {
    return BigInt(normalized).toString(10);
  } catch {
    return "";
  }
}

export function decimalToHex(decimal: string): string {
  try {
    return `0x${BigInt(decimal).toString(16)}`;
  } catch {
    return "0x0";
  }
}

export function chainNameFromId(chainId: string | null): string {
  if (!chainId) return "";
  return EVM_CHAINS[chainId]?.name ?? `Chain ${chainId}`;
}

export function walletErrorMessage(error: unknown): string {
  if (typeof error === "object" && error !== null) {
    const code = "code" in error ? Number((error as { code?: unknown }).code) : undefined;
    const message =
      "message" in error && typeof (error as { message?: unknown }).message === "string"
        ? (error as { message: string }).message
        : "";
    if (code === 4001) return "Request rejected in wallet";
    if (code === -32002) return "A wallet request is already pending. Open your wallet to continue.";
    if (code === 4902) return "Network is not configured in your wallet";
    if (message) return message;
  }
  if (error instanceof Error && error.message) return error.message;
  return "Wallet request failed";
}
