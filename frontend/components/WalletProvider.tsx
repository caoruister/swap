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
}

const WalletContext = createContext<WalletContextValue | null>(null);

export function WalletProvider({ children }: { children: ReactNode }) {
  const [address, setAddress] = useState<string | null>(null);
  const [chainId, setChainId] = useState<string | null>(null);
  const [connecting, setConnecting] = useState(false);
  const [error, setError] = useState<string | null>(null);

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

  const clearError = useCallback(() => setError(null), []);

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
