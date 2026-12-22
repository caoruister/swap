import type UniversalProvider from "@walletconnect/universal-provider";
import { PublicKey, type VersionedTransaction } from "@solana/web3.js";
import bs58 from "bs58";
import {
  deserializeSolanaTransaction,
  serializeSolanaTransaction,
  solanaRpcCall,
} from "@/lib/solana";
import {
  getWalletConnectMetadata,
  getWalletConnectProjectId,
  hasPersistedSolanaWalletConnect,
  isWalletConnectEnabled,
  setPersistedSolanaWalletConnect,
} from "@/lib/walletconnect";

export type SolanaWalletKind = "injected" | "walletconnect";

type UniversalProviderInstance = Awaited<ReturnType<typeof UniversalProvider.init>>;

interface SolanaNamespace {
  accounts?: string[];
  methods?: string[];
}

export interface SolanaWalletConnectHandlers {
  onUri?: (uri: string | null) => void;
  onDisconnect?: () => void;
}

const SOLANA_CHAIN_ID = "solana:5eykt4UsFv8P8NJdTREpY1vzqKqZKvdp";
const SOLANA_METHODS = [
  "solana_signTransaction",
  "solana_signMessage",
  "solana_signAndSendTransaction",
];

const handlers = new Set<SolanaWalletConnectHandlers>();
let solanaProviderPromise: Promise<UniversalProviderInstance> | null = null;
let solanaProviderInstance: UniversalProviderInstance | null = null;
let cancelActiveConnect: (() => void) | null = null;
let activeConnectPromise: Promise<string> | null = null;

export function subscribeSolanaWalletConnect(
  handler: SolanaWalletConnectHandlers,
): () => void {
  handlers.add(handler);
  return () => {
    handlers.delete(handler);
  };
}

function emitUri(uri: string | null): void {
  for (const handler of handlers) {
    handler.onUri?.(uri);
  }
}

function emitDisconnect(): void {
  for (const handler of handlers) {
    handler.onDisconnect?.();
  }
}

function getSolanaNamespace(
  provider: UniversalProviderInstance,
): SolanaNamespace | undefined {
  return provider.session?.namespaces?.solana as SolanaNamespace | undefined;
}

function getSessionAddress(provider: UniversalProviderInstance): string | null {
  const account = getSolanaNamespace(provider)?.accounts?.[0];
  if (!account) return null;
  const address = account.split(":").pop()?.trim();
  return address || null;
}

function sessionSupports(
  provider: UniversalProviderInstance,
  method: string,
): boolean {
  return Boolean(getSolanaNamespace(provider)?.methods?.includes(method));
}

async function getSolanaProvider(): Promise<UniversalProviderInstance> {
  if (!isWalletConnectEnabled()) {
    throw new Error("WalletConnect is not configured");
  }
  if (!solanaProviderPromise) {
    const projectId = getWalletConnectProjectId();
    solanaProviderPromise = import("@walletconnect/universal-provider")
      .then(({ UniversalProvider: Provider }) =>
        Provider.init({
          projectId,
          metadata: getWalletConnectMetadata(),
          logger: "error",
        }),
      )
      .then((provider) => {
        solanaProviderInstance = provider;
        provider.on("display_uri", (uri: unknown) => {
          emitUri(typeof uri === "string" ? uri : null);
        });
        provider.on("session_delete", () => {
          setPersistedSolanaWalletConnect(false);
          emitUri(null);
          emitDisconnect();
        });
        return provider;
      })
      .catch((err) => {
        solanaProviderPromise = null;
        throw err;
      });
  }
  return solanaProviderPromise;
}

export async function restoreSolanaWalletConnect(): Promise<string | null> {
  if (!isWalletConnectEnabled() || !hasPersistedSolanaWalletConnect()) {
    return null;
  }
  const provider = await getSolanaProvider();
  const address = getSessionAddress(provider);
  if (!address) {
    setPersistedSolanaWalletConnect(false);
    return null;
  }
  return address;
}

async function doConnectSolanaWalletConnect(): Promise<string> {
  const provider = await getSolanaProvider();
  const existing = getSessionAddress(provider);
  if (existing) {
    setPersistedSolanaWalletConnect(true);
    return existing;
  }

  let cancel: () => void = () => undefined;
  const cancelled = new Promise<never>((_, reject) => {
    cancel = () => reject(new Error("WalletConnect request cancelled"));
  });
  cancelActiveConnect = () => {
    provider.abortPairingAttempt();
    cancel();
  };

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
          solana: {
            chains: [SOLANA_CHAIN_ID],
            methods: SOLANA_METHODS,
            events: [],
          },
        },
      }),
      cancelled,
      timedOut,
    ]);
    const address = getSessionAddress(provider);
    if (!address) {
      throw new Error("No Solana account available in WalletConnect session");
    }
    setPersistedSolanaWalletConnect(true);
    emitUri(null);
    return address;
  } catch (err) {
    try {
      provider.abortPairingAttempt();
    } catch {
      // Ignore cleanup errors when pairing never started.
    }
    emitUri(null);
    throw err;
  } finally {
    if (timeoutId) clearTimeout(timeoutId);
    cancelActiveConnect = null;
  }
}

export function connectSolanaWalletConnectSession(): Promise<string> {
  if (!activeConnectPromise) {
    activeConnectPromise = doConnectSolanaWalletConnect().finally(() => {
      activeConnectPromise = null;
    });
  }
  return activeConnectPromise;
}

export function cancelSolanaWalletConnectSession(): void {
  emitUri(null);
  cancelActiveConnect?.();
}

export async function disconnectSolanaWalletConnectSession(): Promise<void> {
  setPersistedSolanaWalletConnect(false);
  emitUri(null);
  const provider = solanaProviderInstance;
  if (!provider?.session) return;
  try {
    await provider.disconnect();
  } catch {
    // Ignore disconnect errors when the remote session already expired.
  }
}

export async function signAndSendSolanaWalletConnectTransaction(
  transaction: VersionedTransaction,
): Promise<string> {
  const provider = solanaProviderInstance;
  const address = provider ? getSessionAddress(provider) : null;
  if (!provider?.session || !address) {
    throw new Error("Connect a Solana WalletConnect wallet before sending transactions");
  }

  const serialized = serializeSolanaTransaction(transaction);
  if (sessionSupports(provider, "solana_signAndSendTransaction")) {
    const result = await provider.client.request<{ signature?: string }>({
      chainId: SOLANA_CHAIN_ID,
      topic: provider.session.topic,
      request: {
        method: "solana_signAndSendTransaction",
        params: { transaction: serialized },
      },
    });
    if (!result?.signature) {
      throw new Error("WalletConnect wallet did not return a transaction signature");
    }
    return result.signature;
  }

  const signed = await provider.client.request<{
    signature?: string;
    transaction?: string;
  }>({
    chainId: SOLANA_CHAIN_ID,
    topic: provider.session.topic,
    request: {
      method: "solana_signTransaction",
      params: { transaction: serialized },
    },
  });

  let signedBase64 = signed?.transaction;
  if (!signedBase64 && signed?.signature) {
    const signedTransaction = deserializeSolanaTransaction(serialized);
    signedTransaction.addSignature(
      new PublicKey(address),
      bs58.decode(signed.signature),
    );
    signedBase64 = serializeSolanaTransaction(signedTransaction);
  }
  if (!signedBase64) {
    throw new Error("WalletConnect wallet did not return a signed transaction");
  }

  const rpcUrl = (
    process.env.NEXT_PUBLIC_SOLANA_RPC_URL ||
    "https://api.mainnet-beta.solana.com"
  ).replace(/\/$/, "");
  const signature = await solanaRpcCall<string>(
    rpcUrl,
    "sendTransaction",
    [signedBase64, { encoding: "base64" }],
  );
  if (!signature) {
    throw new Error("Solana RPC did not return a transaction signature");
  }
  return signature;
}
