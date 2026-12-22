import type UniversalProvider from "@walletconnect/universal-provider";
import {
  getWalletConnectMetadata,
  getWalletConnectProjectId,
  hasPersistedEvmWalletConnect,
  isWalletConnectEnabled,
  setPersistedEvmWalletConnect,
} from "@/lib/walletconnect";
import {
  EVM_CHAINS,
  decimalToHex,
  hexToDecimal,
  type Eip1193Provider,
} from "@/lib/wallet";

export type EvmWalletKind = "injected" | "walletconnect";

type UniversalProviderInstance = Awaited<ReturnType<typeof UniversalProvider.init>>;

interface Eip155Namespace {
  accounts?: string[];
  methods?: string[];
}

export interface EvmWalletConnectHandlers {
  onUri?: (uri: string | null) => void;
  onDisconnect?: () => void;
  onAccountsChanged?: (accounts: string[]) => void;
  onChainChanged?: (chainId: string) => void;
}

const EVM_CHAIN_IDS = [1, 42161, 8453, 56, 137, 10, 43114];
const EVM_CHAIN_CAIP = EVM_CHAIN_IDS.map((id) => `eip155:${id}`);
const EVM_METHODS = [
  "eth_sendTransaction",
  "personal_sign",
  "eth_signTypedData_v4",
  "wallet_switchEthereumChain",
  "wallet_addEthereumChain",
];
const EVM_EVENTS = ["accountsChanged", "chainChanged"];

const handlers = new Set<EvmWalletConnectHandlers>();
let evmProviderPromise: Promise<UniversalProviderInstance> | null = null;
let evmProviderInstance: UniversalProviderInstance | null = null;
let currentEvmChainId: string | null = null;
let cancelActiveConnect: (() => void) | null = null;
let activeConnectPromise: Promise<{ address: string; chainId: string }> | null = null;

export function subscribeEvmWalletConnect(
  handler: EvmWalletConnectHandlers,
): () => void {
  handlers.add(handler);
  return () => {
    handlers.delete(handler);
  };
}

function emitUri(uri: string | null): void {
  for (const handler of handlers) handler.onUri?.(uri);
}

function emitDisconnect(): void {
  for (const handler of handlers) handler.onDisconnect?.();
}

function emitAccountsChanged(accounts: string[]): void {
  for (const handler of handlers) handler.onAccountsChanged?.(accounts);
}

function emitChainChanged(chainId: string): void {
  for (const handler of handlers) handler.onChainChanged?.(chainId);
}

function getEip155Namespace(
  provider: UniversalProviderInstance,
): Eip155Namespace | undefined {
  return provider.session?.namespaces?.eip155 as Eip155Namespace | undefined;
}

function parseSessionAccounts(provider: UniversalProviderInstance): Array<{
  chainId: string;
  address: string;
}> {
  const accounts = getEip155Namespace(provider)?.accounts ?? [];
  return accounts
    .map((account) => {
      const parts = account.split(":");
      if (parts.length < 3) return null;
      return { chainId: parts[1], address: parts[2] };
    })
    .filter((account): account is { chainId: string; address: string } => Boolean(account));
}

function pickInitialChain(provider: UniversalProviderInstance): string {
  const accounts = parseSessionAccounts(provider);
  const available = new Set(accounts.map((account) => account.chainId));
  for (const id of EVM_CHAIN_IDS) {
    if (available.has(String(id))) return String(id);
  }
  return accounts[0]?.chainId ?? "1";
}

function getAddressForChain(
  provider: UniversalProviderInstance,
  chainId: string,
): string | null {
  const accounts = parseSessionAccounts(provider);
  const matching = accounts.find((account) => account.chainId === chainId);
  return matching?.address ?? accounts[0]?.address ?? null;
}

function getAddressesForChain(
  provider: UniversalProviderInstance,
  chainId: string,
): string[] {
  const accounts = parseSessionAccounts(provider).filter(
    (account) => account.chainId === chainId,
  );
  if (accounts.length > 0) {
    return [...new Set(accounts.map((account) => account.address))];
  }
  return [...new Set(parseSessionAccounts(provider).map((account) => account.address))];
}

function resolveChainId(provider: UniversalProviderInstance): string {
  const accounts = parseSessionAccounts(provider);
  const available = new Set(accounts.map((account) => account.chainId));
  if (currentEvmChainId && available.has(currentEvmChainId)) {
    return currentEvmChainId;
  }
  const next = pickInitialChain(provider);
  currentEvmChainId = next;
  return next;
}

function setActiveChain(provider: UniversalProviderInstance, chainId: string): void {
  currentEvmChainId = chainId;
  try {
    provider.setDefaultChain(`eip155:${chainId}`);
  } catch {
    // The provider may not have a namespace yet during early restore.
  }
}

function chainIdFromParams(params: unknown): string | null {
  if (!Array.isArray(params) || !params[0] || typeof params[0] !== "object") {
    return null;
  }
  const raw = (params[0] as { chainId?: unknown }).chainId;
  if (typeof raw !== "string" && typeof raw !== "number") return null;
  const parsed = hexToDecimal(String(raw));
  return parsed || null;
}

function attachProviderListeners(provider: UniversalProviderInstance): void {
  provider.on("display_uri", (uri: unknown) => {
    emitUri(typeof uri === "string" ? uri : null);
  });
  provider.on("accountsChanged", (accounts: unknown) => {
    const list = Array.isArray(accounts) ? accounts.map((item) => String(item)) : [];
    emitAccountsChanged(list);
  });
  provider.on("chainChanged", (chainId: unknown) => {
    const next = String(chainId ?? "").trim();
    if (!next) return;
    currentEvmChainId = next;
    emitChainChanged(next);
  });
  const handleDisconnect = () => {
    setPersistedEvmWalletConnect(false);
    currentEvmChainId = null;
    emitUri(null);
    emitDisconnect();
  };
  provider.on("disconnect", handleDisconnect);
  provider.on("session_delete", handleDisconnect);
}

async function getEvmProvider(): Promise<UniversalProviderInstance> {
  if (!isWalletConnectEnabled()) {
    throw new Error("WalletConnect is not configured");
  }
  if (!evmProviderPromise) {
    const projectId = getWalletConnectProjectId();
    evmProviderPromise = import("@walletconnect/universal-provider")
      .then(({ UniversalProvider: Provider }) =>
        Provider.init({
          projectId,
          metadata: getWalletConnectMetadata(),
          logger: "error",
        }),
      )
      .then((provider) => {
        evmProviderInstance = provider;
        attachProviderListeners(provider);
        if (provider.session) {
          setActiveChain(provider, pickInitialChain(provider));
        }
        return provider;
      })
      .catch((err) => {
        evmProviderPromise = null;
        throw err;
      });
  }
  return evmProviderPromise;
}

export async function restoreWalletConnectEvm(): Promise<{
  address: string;
  chainId: string;
} | null> {
  if (!isWalletConnectEnabled() || !hasPersistedEvmWalletConnect()) {
    return null;
  }
  const provider = await getEvmProvider();
  if (!provider.session) {
    setPersistedEvmWalletConnect(false);
    return null;
  }
  const chainId = pickInitialChain(provider);
  setActiveChain(provider, chainId);
  const address = getAddressForChain(provider, chainId);
  if (!address) return null;
  return { address, chainId };
}

async function doConnectEvmWalletConnect(): Promise<{
  address: string;
  chainId: string;
}> {
  const provider = await getEvmProvider();
  if (!provider.session) {
    let cancel: () => void = () => undefined;
    const cancelled = new Promise<never>((_, reject) => {
      cancel = () => reject(new Error("WalletConnect request cancelled"));
    });
    cancelActiveConnect = () => cancel();

    let timeoutId: ReturnType<typeof setTimeout> | undefined;
    const timedOut = new Promise<never>((_, reject) => {
      timeoutId = setTimeout(
        () => reject(new Error("WalletConnect connection timed out")),
        5 * 60 * 1000,
      );
    });

    try {
      await Promise.race([
        provider.connect({
          optionalNamespaces: {
            eip155: {
              chains: EVM_CHAIN_CAIP,
              methods: EVM_METHODS,
              events: EVM_EVENTS,
              rpcMap: Object.fromEntries(
                EVM_CHAIN_IDS.map((id) => [
                  `eip155:${id}`,
                  EVM_CHAINS[String(id)]?.rpcUrl ?? "",
                ]),
              ),
            },
          },
        }),
        cancelled,
        timedOut,
      ]);
    } catch (err) {
      emitUri(null);
      throw err;
    } finally {
      if (timeoutId) clearTimeout(timeoutId);
      cancelActiveConnect = null;
    }
  }

  const chainId = pickInitialChain(provider);
  setActiveChain(provider, chainId);
  const address = getAddressForChain(provider, chainId);
  if (!address) {
    throw new Error("No EVM account available in WalletConnect session");
  }
  setPersistedEvmWalletConnect(true);
  emitUri(null);
  return { address, chainId };
}

export function connectWalletConnectEvmSession(): Promise<{
  address: string;
  chainId: string;
}> {
  if (!activeConnectPromise) {
    activeConnectPromise = doConnectEvmWalletConnect().finally(() => {
      activeConnectPromise = null;
    });
  }
  return activeConnectPromise;
}

export function cancelEvmWalletConnectSession(): void {
  emitUri(null);
  cancelActiveConnect?.();
}

export async function disconnectWalletConnectEvmSession(): Promise<void> {
  setPersistedEvmWalletConnect(false);
  emitUri(null);
  currentEvmChainId = null;
  const provider = evmProviderInstance;
  if (!provider?.session) return;
  try {
    await provider.disconnect();
  } catch {
    // Ignore disconnect errors when the remote session already expired.
  }
}

const eip1193Provider: Eip1193Provider = {
  request: async ({ method, params }) => {
    const provider = evmProviderInstance;
    if (!provider?.session) {
      throw new Error("Connect an EVM WalletConnect wallet before sending requests");
    }
    const chainId = resolveChainId(provider);
    const chain = `eip155:${chainId}`;

    if (method === "eth_chainId") {
      return decimalToHex(chainId);
    }
    if (method === "eth_accounts" || method === "eth_requestAccounts") {
      return getAddressesForChain(provider, chainId);
    }
    if (method === "wallet_switchEthereumChain") {
      const target = chainIdFromParams(params);
      if (!target) {
        throw new Error("wallet_switchEthereumChain requires a chainId parameter");
      }
      await provider.request({ method, params }, chain);
      setActiveChain(provider, target);
      return null;
    }
    if (method === "wallet_addEthereumChain") {
      const target = chainIdFromParams(params);
      const result = await provider.request({ method, params }, chain);
      if (target) setActiveChain(provider, target);
      return result;
    }
    return provider.request({ method, params }, chain);
  },
};

export function walletConnectEvmAsEip1193(): Eip1193Provider | null {
  if (!evmProviderInstance?.session) return null;
  return eip1193Provider;
}
