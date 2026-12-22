const EVM_STORAGE_KEY = "swap:wc:evm";
const SOLANA_STORAGE_KEY = "swap:wc:solana";

export function getWalletConnectProjectId(): string {
  return process.env.NEXT_PUBLIC_WALLETCONNECT_PROJECT_ID?.trim() ?? "";
}

export function isWalletConnectEnabled(): boolean {
  return getWalletConnectProjectId().length > 0;
}

export function getWalletConnectMetadata() {
  const siteUrl = (
    process.env.NEXT_PUBLIC_SITE_URL?.trim() ||
    (typeof window !== "undefined" ? window.location.origin : "https://swap.example.com")
  ).replace(/\/$/, "");
  return {
    name: "Swap",
    description: "Cross-chain swap aggregator with non-custodial wallet execution",
    url: siteUrl,
    icons: [`${siteUrl}/icon.svg`],
  };
}

function hasStorageFlag(key: string): boolean {
  if (typeof window === "undefined") return false;
  try {
    return window.localStorage.getItem(key) === "1";
  } catch {
    return false;
  }
}

function setStorageFlag(key: string, enabled: boolean): void {
  if (typeof window === "undefined") return;
  try {
    if (enabled) {
      window.localStorage.setItem(key, "1");
    } else {
      window.localStorage.removeItem(key);
    }
  } catch {
    // Storage can be unavailable in private browsing or embedded webviews.
  }
}

export function hasPersistedEvmWalletConnect(): boolean {
  return hasStorageFlag(EVM_STORAGE_KEY);
}

export function setPersistedEvmWalletConnect(enabled: boolean): void {
  setStorageFlag(EVM_STORAGE_KEY, enabled);
}

export function hasPersistedSolanaWalletConnect(): boolean {
  return hasStorageFlag(SOLANA_STORAGE_KEY);
}

export function setPersistedSolanaWalletConnect(enabled: boolean): void {
  setStorageFlag(SOLANA_STORAGE_KEY, enabled);
}
