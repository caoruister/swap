"use client";

import {
  createContext,
  useCallback,
  useContext,
  useEffect,
  useMemo,
  useState,
  type ReactNode,
} from "react";
import {
  EVM_CHAINS,
  decimalToHex,
  getEthereumProvider,
  hexToDecimal,
  walletErrorMessage,
  type WalletReceipt,
  type WalletTxRequest,
} from "@/lib/wallet";
import {
  deserializeSolanaTransaction,
  getSolanaProvider,
  waitForSolanaSignature,
} from "@/lib/solana";

interface WalletContextValue {
  address: string | null;
  chainId: string | null;
  connecting: boolean;
  error: string | null;
  connect: () => Promise<void>;
  disconnect: () => void;
  clearError: () => void;
  switchChain: (chainId: string) => Promise<void>;
  sendTransaction: (tx: WalletTxRequest) => Promise<string>;
  waitForReceipt: (hash: string) => Promise<WalletReceipt>;
  solanaAddress: string | null;
  solanaConnecting: boolean;
  solanaError: string | null;
  connectSolana: () => Promise<void>;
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
  const [solanaAddress, setSolanaAddress] = useState<string | null>(null);
  const [solanaConnecting, setSolanaConnecting] = useState(false);
  const [solanaError, setSolanaError] = useState<string | null>(null);

  useEffect(() => {
    const provider = getEthereumProvider();
    if (!provider) return;

    const handleAccountsChanged = (...args: unknown[]) => {
      const accounts = Array.isArray(args[0]) ? (args[0] as string[]) : [];
      const next = accounts[0] ?? null;
      setAddress(next);
      if (!next) setChainId(null);
    };
    const handleChainChanged = (...args: unknown[]) => {
      const hex = typeof args[0] === "string" ? args[0] : "";
      if (hex) setChainId(hexToDecimal(hex));
    };
    const handleDisconnect = () => {
      setAddress(null);
      setChainId(null);
    };

    provider.on?.("accountsChanged", handleAccountsChanged);
    provider.on?.("chainChanged", handleChainChanged);
    provider.on?.("disconnect", handleDisconnect);
    return () => {
      provider.removeListener?.("accountsChanged", handleAccountsChanged);
      provider.removeListener?.("chainChanged", handleChainChanged);
      provider.removeListener?.("disconnect", handleDisconnect);
    };
  }, []);

  useEffect(() => {
    const provider = getSolanaProvider();
    if (!provider) return;

    const handleConnect = (...args: unknown[]) => {
      const next =
        toPublicKeyString(provider.publicKey) ??
        toPublicKeyString(args[0]) ??
        toPublicKeyString((args[0] as { publicKey?: unknown } | undefined)?.publicKey);
      if (next) setSolanaAddress(next);
    };
    const handleDisconnect = () => {
      setSolanaAddress(null);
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
  }, []);

  const connect = useCallback(async () => {
    const provider = getEthereumProvider();
    if (!provider) {
      setError("No EVM wallet detected. Install MetaMask or another injected wallet.");
      return;
    }
    setConnecting(true);
    setError(null);
    try {
      const accountsRaw = await provider.request({ method: "eth_requestAccounts" });
      const accounts = Array.isArray(accountsRaw) ? (accountsRaw as string[]) : [];
      if (!accounts[0]) {
        throw new Error("No wallet account available");
      }
      const chainRaw = await provider.request({ method: "eth_chainId" });
      setAddress(accounts[0]);
      setChainId(typeof chainRaw === "string" ? hexToDecimal(chainRaw) : null);
    } catch (err) {
      setError(walletErrorMessage(err));
    } finally {
      setConnecting(false);
    }
  }, []);

  const disconnect = useCallback(() => {
    setAddress(null);
    setChainId(null);
    setError(null);
  }, []);

  const clearError = useCallback(() => {
    setError(null);
    setSolanaError(null);
  }, []);

  const connectSolana = useCallback(async () => {
    const provider = getSolanaProvider();
    if (!provider) {
      setSolanaError(
        "No Solana wallet detected. Install Phantom or another injected Solana wallet.",
      );
      return;
    }
    setSolanaConnecting(true);
    setSolanaError(null);
    try {
      const result = await provider.connect();
      const next =
        toPublicKeyString(result?.publicKey) ?? toPublicKeyString(provider.publicKey);
      if (!next) {
        throw new Error("No Solana wallet account available");
      }
      setSolanaAddress(next);
    } catch (err) {
      setSolanaError(walletErrorMessage(err));
    } finally {
      setSolanaConnecting(false);
    }
  }, []);

  const disconnectSolana = useCallback(() => {
    const provider = getSolanaProvider();
    if (provider?.disconnect) {
      try {
        void Promise.resolve(provider.disconnect()).catch(() => undefined);
      } catch {
        // Some injected wallets throw synchronously when already disconnected.
      }
    }
    setSolanaAddress(null);
    setSolanaError(null);
  }, []);

  const switchChain = useCallback(async (targetChainId: string) => {
    const provider = getEthereumProvider();
    if (!provider) {
      throw new Error("No EVM wallet detected");
    }
    const targetHex = decimalToHex(targetChainId);
    const currentRaw = await provider.request({ method: "eth_chainId" });
    if (typeof currentRaw === "string" && hexToDecimal(currentRaw) === targetChainId) {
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
  }, []);

  const sendTransaction = useCallback(
    async (tx: WalletTxRequest) => {
      const provider = getEthereumProvider();
      if (!provider) {
        throw new Error("No EVM wallet detected");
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
    [address],
  );

  const sendSolanaTransaction = useCallback(
    async (base64: string) => {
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
    [solanaAddress],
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

  const waitForReceipt = useCallback(async (hash: string) => {
    const provider = getEthereumProvider();
    if (!provider) {
      throw new Error("No EVM wallet detected");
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
  }, []);

  const value = useMemo<WalletContextValue>(
    () => ({
      address,
      chainId,
      connecting,
      error,
      connect,
      disconnect,
      clearError,
      switchChain,
      sendTransaction,
      waitForReceipt,
      solanaAddress,
      solanaConnecting,
      solanaError,
      connectSolana,
      disconnectSolana,
      sendSolanaTransaction,
      waitForSolanaConfirmation,
    }),
    [
      address,
      chainId,
      connecting,
      error,
      connect,
      disconnect,
      clearError,
      switchChain,
      sendTransaction,
      waitForReceipt,
      solanaAddress,
      solanaConnecting,
      solanaError,
      connectSolana,
      disconnectSolana,
      sendSolanaTransaction,
      waitForSolanaConfirmation,
    ],
  );

  return <WalletContext.Provider value={value}>{children}</WalletContext.Provider>;
}

export function useWallet(): WalletContextValue {
  const context = useContext(WalletContext);
  if (!context) {
    throw new Error("useWallet must be used within WalletProvider");
  }
  return context;
}
