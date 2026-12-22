"use client";

import {
  createContext,
  useCallback,
  useContext,
  useEffect,
  useMemo,
  useRef,
  useState,
  type ReactNode,
} from "react";
import WalletConnectModal from "@/components/WalletConnectModal";
import {
  EVM_CHAINS,
  decimalToHex,
  getEthereumProvider,
  hexToDecimal,
  walletErrorMessage,
  type Eip1193Provider,
  type WalletReceipt,
  type WalletTxRequest,
} from "@/lib/wallet";
import {
  deserializeSolanaTransaction,
  getSolanaProvider,
  waitForSolanaSignature,
} from "@/lib/solana";
import {
  isWalletConnectEnabled,
  setPersistedEvmWalletConnect,
  setPersistedSolanaWalletConnect,
} from "@/lib/walletconnect";
import {
  cancelEvmWalletConnectSession,
  connectWalletConnectEvmSession,
  disconnectWalletConnectEvmSession,
  restoreWalletConnectEvm,
  subscribeEvmWalletConnect,
  walletConnectEvmAsEip1193,
  type EvmWalletKind,
} from "@/lib/walletconnect-evm";
import {
  cancelSolanaWalletConnectSession,
  connectSolanaWalletConnectSession,
  disconnectSolanaWalletConnectSession,
  restoreSolanaWalletConnect,
  signAndSendSolanaWalletConnectTransaction,
  subscribeSolanaWalletConnect,
  type SolanaWalletKind,
} from "@/lib/walletconnect-solana";

interface WalletContextValue {
  address: string | null;
  chainId: string | null;
  connecting: boolean;
  error: string | null;
  evmWalletKind: EvmWalletKind | null;
  evmWalletConnectConnecting: boolean;
  walletConnectEnabled: boolean;
  connect: () => Promise<void>;
  connectWalletConnectEvm: () => Promise<void>;
  cancelEvmWalletConnect: () => void;
  disconnect: () => void;
  clearError: () => void;
  switchChain: (chainId: string) => Promise<void>;
  sendTransaction: (tx: WalletTxRequest) => Promise<string>;
  waitForReceipt: (hash: string) => Promise<WalletReceipt>;
  solanaAddress: string | null;
  solanaConnecting: boolean;
  solanaError: string | null;
  solanaWalletKind: SolanaWalletKind | null;
  connectSolana: () => Promise<void>;
  connectSolanaWalletConnect: () => Promise<void>;
  cancelSolanaWalletConnect: () => void;
  disconnectSolana: () => void;
  sendSolanaTransaction: (base64: string) => Promise<string>;
  waitForSolanaConfirmation: (signature: string) => Promise<void>;
}

function toPublicKeyString(value: unknown): string | null {
  if (!value) return null;
  if (typeof value === "string") return value.trim() || null;
  if (typeof value === "object" && "toString" in value) {
    const rendered = String(value);
    if (rendered && rendered !== "[object Object]") return rendered;
  }
  return null;
}

const WalletContext = createContext<WalletContextValue | null>(null);

export function WalletProvider({ children }: { children: ReactNode }) {
  const [address, setAddress] = useState<string | null>(null);
  const [chainId, setChainId] = useState<string | null>(null);
  const [connecting, setConnecting] = useState(false);
  const [error, setError] = useState<string | null>(null);
  const [evmWalletKind, setEvmWalletKind] = useState<EvmWalletKind | null>(null);
  const [evmWalletConnectConnecting, setEvmWalletConnectConnecting] = useState(false);
  const [evmWalletConnectUri, setEvmWalletConnectUri] = useState<string | null>(null);
  const [solanaAddress, setSolanaAddress] = useState<string | null>(null);
  const [solanaConnecting, setSolanaConnecting] = useState(false);
  const [solanaError, setSolanaError] = useState<string | null>(null);
  const [solanaWalletKind, setSolanaWalletKind] =
    useState<SolanaWalletKind | null>(null);
  const [solanaWalletConnectUri, setSolanaWalletConnectUri] = useState<string | null>(
    null,
  );
  const evmWalletKindRef = useRef<EvmWalletKind | null>(null);
  const solanaWalletKindRef = useRef<SolanaWalletKind | null>(null);

  useEffect(() => {
    evmWalletKindRef.current = evmWalletKind;
  }, [evmWalletKind]);

  useEffect(() => {
    solanaWalletKindRef.current = solanaWalletKind;
  }, [solanaWalletKind]);

  const walletConnectEnabled = isWalletConnectEnabled();

  useEffect(() => {
    const unsubscribe = subscribeEvmWalletConnect({
      onUri: (uri) => setEvmWalletConnectUri(uri),
      onDisconnect: () => {
        if (evmWalletKindRef.current !== "walletconnect") return;
        setPersistedEvmWalletConnect(false);
        setAddress(null);
        setChainId(null);
        setEvmWalletKind(null);
      },
      onAccountsChanged: (accounts) => {
        if (evmWalletKindRef.current !== "walletconnect") return;
        const next = accounts[0] ?? null;
        setAddress(next);
        if (!next) {
          setChainId(null);
          setEvmWalletKind(null);
        }
      },
      onChainChanged: (nextChainId) => {
        if (evmWalletKindRef.current !== "walletconnect") return;
        setChainId(nextChainId);
      },
    });
    if (!walletConnectEnabled) return unsubscribe;
    let cancelled = false;
    void restoreWalletConnectEvm()
      .then((restored) => {
        if (cancelled || !restored) return;
        setAddress(restored.address);
        setChainId(restored.chainId);
        setEvmWalletKind("walletconnect");
      })
      .catch(() => undefined);
    return () => {
      cancelled = true;
      unsubscribe();
    };
  }, [walletConnectEnabled]);

  useEffect(() => {
    if (evmWalletKind === "walletconnect") return;
    const provider = getEthereumProvider();
    if (!provider) return;

    const handleAccountsChanged = (...args: unknown[]) => {
      const accounts = Array.isArray(args[0]) ? (args[0] as string[]) : [];
      const next = accounts[0] ?? null;
      setAddress(next);
      if (!next) {
        setChainId(null);
        setEvmWalletKind(null);
      } else {
        setEvmWalletKind("injected");
      }
    };
    const handleChainChanged = (...args: unknown[]) => {
      const hex = typeof args[0] === "string" ? args[0] : "";
      if (hex) setChainId(hexToDecimal(hex));
    };
    const handleDisconnect = () => {
      setAddress(null);
      setChainId(null);
      setEvmWalletKind(null);
    };

    provider.on?.("accountsChanged", handleAccountsChanged);
    provider.on?.("chainChanged", handleChainChanged);
    provider.on?.("disconnect", handleDisconnect);
    return () => {
      provider.removeListener?.("accountsChanged", handleAccountsChanged);
      provider.removeListener?.("chainChanged", handleChainChanged);
      provider.removeListener?.("disconnect", handleDisconnect);
    };
  }, [evmWalletKind]);

  useEffect(() => {
    const unsubscribe = subscribeSolanaWalletConnect({
      onUri: (uri) => setSolanaWalletConnectUri(uri),
      onDisconnect: () => {
        if (solanaWalletKindRef.current !== "walletconnect") return;
        setSolanaAddress(null);
        setSolanaWalletKind(null);
      },
    });
    if (!walletConnectEnabled) return unsubscribe;
    let cancelled = false;
    void restoreSolanaWalletConnect()
      .then((restored) => {
        if (cancelled || !restored) return;
        setSolanaAddress(restored);
        setSolanaWalletKind("walletconnect");
      })
      .catch(() => undefined);
    return () => {
      cancelled = true;
      unsubscribe();
    };
  }, [walletConnectEnabled]);

  useEffect(() => {
    if (solanaWalletKind === "walletconnect") return;
    const provider = getSolanaProvider();
    if (!provider) return;

    const handleConnect = (...args: unknown[]) => {
      const next =
        toPublicKeyString(provider.publicKey) ??
        toPublicKeyString(args[0]) ??
        toPublicKeyString((args[0] as { publicKey?: unknown } | undefined)?.publicKey);
      if (next) {
        setSolanaAddress(next);
        setSolanaWalletKind("injected");
      }
    };
    const handleDisconnect = () => {
      setSolanaAddress(null);
      setSolanaWalletKind(null);
    };
    const handleAccountChanged = (...args: unknown[]) => {
      setSolanaAddress(toPublicKeyString(args[0]));
    };

    provider.on?.("connect", handleConnect);
    provider.on?.("disconnect", handleDisconnect);
    provider.on?.("accountChanged", handleAccountChanged);
    return () => {
      provider.removeListener?.("connect", handleConnect);
      provider.removeListener?.("disconnect", handleDisconnect);
      provider.removeListener?.("accountChanged", handleAccountChanged);
    };
  }, [solanaWalletKind]);

  const connectWalletConnectEvm = useCallback(async () => {
    if (!isWalletConnectEnabled()) {
      setError("WalletConnect is not configured");
      return;
    }
    if (connecting) return;
    setConnecting(true);
    setEvmWalletConnectConnecting(true);
    setError(null);
    try {
      const result = await connectWalletConnectEvmSession();
      setAddress(result.address);
      setChainId(result.chainId);
      setEvmWalletKind("walletconnect");
    } catch (err) {
      const message = err instanceof Error ? err.message : "";
      if (!/cancel/i.test(message)) {
        setError(walletErrorMessage(err));
      }
    } finally {
      setConnecting(false);
      setEvmWalletConnectConnecting(false);
      setEvmWalletConnectUri(null);
    }
  }, [connecting]);

  const cancelEvmWalletConnect = useCallback(() => {
    cancelEvmWalletConnectSession();
    setEvmWalletConnectUri(null);
  }, []);

  const connect = useCallback(async () => {
    const provider = getEthereumProvider();
    if (!provider) {
      if (isWalletConnectEnabled()) {
        await connectWalletConnectEvm();
        return;
      }
      setError(
        isWalletConnectEnabled()
          ? "No EVM wallet detected. Install MetaMask or connect with WalletConnect."
          : "No EVM wallet detected. Install MetaMask or another injected wallet.",
      );
      return;
    }
    if (connecting) return;
    setConnecting(true);
    setError(null);
    try {
      const accountsRaw = await provider.request({ method: "eth_requestAccounts" });
      const accounts = Array.isArray(accountsRaw) ? (accountsRaw as string[]) : [];
      if (!accounts[0]) {
        throw new Error("No wallet account available");
      }
      const chainRaw = await provider.request({ method: "eth_chainId" });
      setPersistedEvmWalletConnect(false);
      setAddress(accounts[0]);
      setChainId(typeof chainRaw === "string" ? hexToDecimal(chainRaw) : null);
      setEvmWalletKind("injected");
    } catch (err) {
      setError(walletErrorMessage(err));
    } finally {
      setConnecting(false);
    }
  }, [connectWalletConnectEvm, connecting]);

  const disconnect = useCallback(() => {
    if (evmWalletKind === "walletconnect") {
      void disconnectWalletConnectEvmSession();
      setEvmWalletConnectUri(null);
    }
    setAddress(null);
    setChainId(null);
    setError(null);
    setEvmWalletKind(null);
  }, [evmWalletKind]);

  const clearError = useCallback(() => {
    setError(null);
    setSolanaError(null);
  }, []);

  const connectSolanaWalletConnect = useCallback(async () => {
    if (!isWalletConnectEnabled()) {
      setSolanaError("WalletConnect is not configured");
      return;
    }
    if (solanaConnecting) return;
    setSolanaConnecting(true);
    setSolanaError(null);
    try {
      const next = await connectSolanaWalletConnectSession();
      setSolanaAddress(next);
      setSolanaWalletKind("walletconnect");
    } catch (err) {
      const message = err instanceof Error ? err.message : "";
      if (!/cancel/i.test(message)) {
        setSolanaError(walletErrorMessage(err));
      }
    } finally {
      setSolanaConnecting(false);
      setSolanaWalletConnectUri(null);
    }
  }, [solanaConnecting]);

  const cancelSolanaWalletConnect = useCallback(() => {
    cancelSolanaWalletConnectSession();
    setSolanaWalletConnectUri(null);
  }, []);

  const connectSolana = useCallback(async () => {
    const provider = getSolanaProvider();
    if (!provider) {
      if (isWalletConnectEnabled()) {
        await connectSolanaWalletConnect();
        return;
      }
      setSolanaError(
        isWalletConnectEnabled()
          ? "No Solana wallet detected. Install Phantom or connect with WalletConnect."
          : "No Solana wallet detected. Install Phantom or another injected wallet.",
      );
      return;
    }
    if (solanaConnecting) return;
    setSolanaConnecting(true);
    setSolanaError(null);
    try {
      const result = await provider.connect();
      const next =
        toPublicKeyString(result?.publicKey) ?? toPublicKeyString(provider.publicKey);
      if (!next) {
        throw new Error("No Solana wallet account available");
      }
      setPersistedSolanaWalletConnect(false);
      setSolanaAddress(next);
      setSolanaWalletKind("injected");
    } catch (err) {
      setSolanaError(walletErrorMessage(err));
    } finally {
      setSolanaConnecting(false);
    }
  }, [connectSolanaWalletConnect, solanaConnecting]);

  const disconnectSolana = useCallback(() => {
    if (solanaWalletKind === "walletconnect") {
      void disconnectSolanaWalletConnectSession();
      setSolanaWalletConnectUri(null);
    } else {
      const provider = getSolanaProvider();
      if (provider?.disconnect) {
        try {
          void Promise.resolve(provider.disconnect()).catch(() => undefined);
        } catch {
          // Some injected wallets throw synchronously when already disconnected.
        }
      }
    }
    setSolanaAddress(null);
    setSolanaError(null);
    setSolanaWalletKind(null);
  }, [solanaWalletKind]);

  const activeEvmProvider = useCallback((): Eip1193Provider | null => {
    if (evmWalletKind === "walletconnect") {
      return walletConnectEvmAsEip1193();
    }
    return getEthereumProvider();
  }, [evmWalletKind]);

  const switchChain = useCallback(
    async (targetChainId: string) => {
      const provider = activeEvmProvider();
      if (!provider) {
        throw new Error(
          evmWalletKind === "walletconnect"
            ? "WalletConnect provider is not ready"
            : "No EVM wallet detected",
        );
      }
      const targetHex = decimalToHex(targetChainId);
      const currentRaw = await provider.request({ method: "eth_chainId" });
      const currentValue =
        typeof currentRaw === "string"
          ? currentRaw
          : typeof currentRaw === "number"
            ? String(currentRaw)
            : "";
      if (currentValue && hexToDecimal(currentValue) === targetChainId) {
        setChainId(targetChainId);
        return;
      }
      try {
        await provider.request({
          method: "wallet_switchEthereumChain",
          params: [{ chainId: targetHex }],
        });
        setChainId(targetChainId);
      } catch (err) {
        const code =
          typeof err === "object" && err !== null && "code" in err
            ? Number((err as { code?: unknown }).code)
            : undefined;
        if (code === 4902) {
          const cfg = EVM_CHAINS[targetChainId];
          if (!cfg) {
            throw new Error(`Network ${targetChainId} is not supported`);
          }
          await provider.request({
            method: "wallet_addEthereumChain",
            params: [
              {
                chainId: targetHex,
                chainName: cfg.name,
                nativeCurrency: cfg.nativeCurrency,
                rpcUrls: [cfg.rpcUrl],
                blockExplorerUrls: [cfg.explorerUrl],
              },
            ],
          });
          setChainId(targetChainId);
          return;
        }
        throw new Error(walletErrorMessage(err));
      }
    },
    [activeEvmProvider, evmWalletKind],
  );

  const sendTransaction = useCallback(
    async (tx: WalletTxRequest) => {
      const provider = activeEvmProvider();
      if (!provider) {
        throw new Error(
          evmWalletKind === "walletconnect"
            ? "WalletConnect provider is not ready"
            : "No EVM wallet detected",
        );
      }
      const from = tx.from ?? address;
      if (!from) {
        throw new Error("Connect a wallet before sending transactions");
      }
      const params: Record<string, string> = { from, to: tx.to };
      if (tx.data) params.data = tx.data;
      if (tx.value) params.value = tx.value;
      if (tx.gas) params.gas = tx.gas;
      if (tx.gasPrice) params.gasPrice = tx.gasPrice;
      if (tx.maxFeePerGas) params.maxFeePerGas = tx.maxFeePerGas;
      if (tx.maxPriorityFeePerGas) params.maxPriorityFeePerGas = tx.maxPriorityFeePerGas;

      const result = await provider.request({
        method: "eth_sendTransaction",
        params: [params],
      });
      if (typeof result !== "string" || !result) {
        throw new Error("Wallet did not return a transaction hash");
      }
      return result;
    },
    [activeEvmProvider, address, evmWalletKind],
  );

  const sendSolanaTransaction = useCallback(
    async (base64: string) => {
      if (solanaWalletKind === "walletconnect") {
        if (!solanaAddress) {
          throw new Error("Connect a Solana wallet before sending transactions");
        }
        return signAndSendSolanaWalletConnectTransaction(
          deserializeSolanaTransaction(base64),
        );
      }
      const provider = getSolanaProvider();
      if (!provider) {
        throw new Error("No Solana wallet detected");
      }
      if (!solanaAddress) {
        throw new Error("Connect a Solana wallet before sending transactions");
      }
      const transaction = deserializeSolanaTransaction(base64);
      const result = await provider.signAndSendTransaction(transaction);
      const signature =
        typeof result === "string" ? result : result?.signature;
      if (!signature) {
        throw new Error("Solana wallet did not return a transaction signature");
      }
      return signature;
    },
    [solanaAddress, solanaWalletKind],
  );

  const waitForSolanaConfirmation = useCallback(async (signature: string) => {
    const rpcUrl = (
      process.env.NEXT_PUBLIC_SOLANA_RPC_URL ||
      "https://api.mainnet-beta.solana.com"
    ).replace(/\/$/, "");
    const confirmation = await waitForSolanaSignature(rpcUrl, signature);
    if (confirmation.status === "failed") {
      throw new Error(confirmation.error || "Solana transaction failed");
    }
  }, []);

  const waitForReceipt = useCallback(
    async (hash: string) => {
      const provider = activeEvmProvider();
      if (!provider) {
        throw new Error(
          evmWalletKind === "walletconnect"
            ? "WalletConnect provider is not ready"
            : "No EVM wallet detected",
        );
      }
      for (let attempt = 0; attempt < 120; attempt += 1) {
        const raw = await provider.request({
          method: "eth_getTransactionReceipt",
          params: [hash],
        });
        if (raw && typeof raw === "object") {
          const receipt = raw as {
            status?: string;
            transactionHash?: string;
            blockNumber?: string;
          };
          if (receipt.status) {
            return {
              status: receipt.status,
              transactionHash: receipt.transactionHash ?? hash,
              blockNumber: receipt.blockNumber,
            };
          }
        }
        await new Promise((resolve) => setTimeout(resolve, 2000));
      }
      throw new Error("Timed out waiting for transaction confirmation");
    },
    [activeEvmProvider, evmWalletKind],
  );

  const value = useMemo<WalletContextValue>(
    () => ({
      address,
      chainId,
      connecting,
      error,
      evmWalletKind,
      evmWalletConnectConnecting,
      walletConnectEnabled,
      connect,
      connectWalletConnectEvm,
      cancelEvmWalletConnect,
      disconnect,
      clearError,
      switchChain,
      sendTransaction,
      waitForReceipt,
      solanaAddress,
      solanaConnecting,
      solanaError,
      solanaWalletKind,
      connectSolana,
      connectSolanaWalletConnect,
      cancelSolanaWalletConnect,
      disconnectSolana,
      sendSolanaTransaction,
      waitForSolanaConfirmation,
    }),
    [
      address,
      chainId,
      connecting,
      error,
      evmWalletKind,
      evmWalletConnectConnecting,
      walletConnectEnabled,
      connect,
      connectWalletConnectEvm,
      cancelEvmWalletConnect,
      disconnect,
      clearError,
      switchChain,
      sendTransaction,
      waitForReceipt,
      solanaAddress,
      solanaConnecting,
      solanaError,
      solanaWalletKind,
      connectSolana,
      connectSolanaWalletConnect,
      cancelSolanaWalletConnect,
      disconnectSolana,
      sendSolanaTransaction,
      waitForSolanaConfirmation,
    ],
  );

  return (
    <WalletContext.Provider value={value}>
      {children}
      {evmWalletConnectUri ? (
        <WalletConnectModal
          key={evmWalletConnectUri}
          uri={evmWalletConnectUri}
          title="Connect EVM wallet"
          description="Scan the QR code with a WalletConnect-compatible EVM wallet."
          onCancel={cancelEvmWalletConnect}
        />
      ) : solanaWalletConnectUri ? (
        <WalletConnectModal
          key={solanaWalletConnectUri}
          uri={solanaWalletConnectUri}
          title="Connect Solana wallet"
          description="Scan the QR code with a WalletConnect-compatible Solana wallet."
          onCancel={cancelSolanaWalletConnect}
        />
      ) : null}
    </WalletContext.Provider>
  );
}

export function useWallet(): WalletContextValue {
  const context = useContext(WalletContext);
  if (!context) {
    throw new Error("useWallet must be used within WalletProvider");
  }
  return context;
}
