import { Buffer } from "buffer";
import {
  Connection,
  Keypair,
  PublicKey,
  TransactionInstruction,
  TransactionMessage,
  VersionedTransaction,
} from "@solana/web3.js";

export interface SolanaProvider {
  publicKey?: { toString(): string } | null;
  isConnected?: boolean;
  connect: (options?: { onlyIfTrusted?: boolean }) => Promise<{ publicKey: { toString(): string } }>;
  disconnect?: () => Promise<void>;
  signAndSendTransaction: (
    transaction: VersionedTransaction,
  ) => Promise<{ signature?: string } | string>;
  on?: (event: string, handler: (...args: unknown[]) => void) => void;
  removeListener?: (event: string, handler: (...args: unknown[]) => void) => void;
}

declare global {
  interface Window {
    solana?: SolanaProvider;
    phantom?: { solana?: SolanaProvider };
  }
}

export function getSolanaProvider(): SolanaProvider | null {
  if (typeof window === "undefined") return null;
  return window.phantom?.solana ?? window.solana ?? null;
}

export function isSolanaAddress(address: string): boolean {
  return /^[1-9A-HJ-NP-Za-km-z]{32,44}$/.test(address.trim());
}

export function encodeBase64(bytes: Uint8Array): string {
  let binary = "";
  const chunkSize = 0x8000;
  for (let i = 0; i < bytes.length; i += chunkSize) {
    binary += String.fromCharCode(...bytes.subarray(i, i + chunkSize));
  }
  return btoa(binary);
}

export function getSolanaRpcUrl(): string {
  return (
    process.env.NEXT_PUBLIC_SOLANA_RPC_URL ||
    "https://api.mainnet-beta.solana.com"
  ).replace(/\/$/, "");
}

export function decodeBase64(base64: string): Uint8Array {
  const normalized = base64.trim();
  const binary = atob(normalized);
  const bytes = new Uint8Array(binary.length);
  for (let i = 0; i < binary.length; i += 1) {
    bytes[i] = binary.charCodeAt(i);
  }
  return bytes;
}

export function deserializeSolanaTransaction(base64: string): VersionedTransaction {
  const normalized = base64.trim();
  if (!normalized) {
    throw new Error("Provider returned an empty Solana transaction");
  }
  return VersionedTransaction.deserialize(decodeBase64(normalized));
}

export function serializeSolanaTransaction(transaction: VersionedTransaction): string {
  return encodeBase64(transaction.serialize());
}

export interface SolanaInstructionInput {
  program_id: string;
  keys: Array<{
    pubkey: string;
    is_signer?: boolean;
    is_writable?: boolean;
  }>;
  data: string;
}

export interface BuildSolanaInstructionTransactionParams {
  instructions: SolanaInstructionInput[];
  lookupTables?: string[];
  signers?: string[];
  payer: string;
  rpcUrl?: string;
}

export async function buildSolanaTransactionFromInstructions(
  params: BuildSolanaInstructionTransactionParams,
): Promise<{ transaction: VersionedTransaction; lastValidBlockHeight: string }> {
  if (!params.instructions.length) {
    throw new Error("Provider returned an empty Solana instruction list");
  }
  const connection = new Connection(params.rpcUrl || getSolanaRpcUrl(), "confirmed");
  const instructions = params.instructions.map((ix) => {
    if (!ix.data) {
      return new TransactionInstruction({
        programId: new PublicKey(ix.program_id),
        keys: (ix.keys ?? []).map((key) => ({
          pubkey: new PublicKey(key.pubkey),
          isSigner: Boolean(key.is_signer),
          isWritable: Boolean(key.is_writable),
        })),
        data: Buffer.alloc(0),
      });
    }
    return new TransactionInstruction({
      programId: new PublicKey(ix.program_id),
      keys: (ix.keys ?? []).map((key) => ({
        pubkey: new PublicKey(key.pubkey),
        isSigner: Boolean(key.is_signer),
        isWritable: Boolean(key.is_writable),
      })),
      data: Buffer.from(decodeBase64(ix.data)),
    });
  });

  const { blockhash, lastValidBlockHeight } =
    await connection.getLatestBlockhash("confirmed");
  const lookupTables = await Promise.all(
    (params.lookupTables ?? []).map(async (address) => {
      const result = await connection.getAddressLookupTable(new PublicKey(address));
      if (!result.value) {
        throw new Error(`Solana address lookup table not found: ${address}`);
      }
      return result.value;
    }),
  );
  const message = new TransactionMessage({
    payerKey: new PublicKey(params.payer),
    recentBlockhash: blockhash,
    instructions,
  }).compileToV0Message(lookupTables);
  const transaction = new VersionedTransaction(message);
  if ((params.signers ?? []).length > 0) {
    const keypairs = (params.signers ?? []).map((signer) =>
      Keypair.fromSecretKey(decodeBase64(signer)),
    );
    transaction.sign(keypairs);
  }
  return { transaction, lastValidBlockHeight: String(lastValidBlockHeight) };
}

interface RpcSignatureStatus {
  confirmationStatus?: string;
  err?: unknown;
  slot?: number;
}

interface RpcSignatureStatusesResponse {
  value?: Array<RpcSignatureStatus | null>;
  error?: { message?: string };
}

export async function solanaRpcCall<T>(
  rpcUrl: string,
  method: string,
  params: unknown[],
): Promise<T> {
  const response = await fetch(rpcUrl.replace(/\/$/, ""), {
    method: "POST",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify({ jsonrpc: "2.0", id: 1, method, params }),
  });
  if (!response.ok) {
    throw new Error(`Solana RPC request failed with status ${response.status}`);
  }
  const payload = (await response.json()) as { result?: T; error?: { message?: string } };
  if (payload.error) {
    throw new Error(payload.error.message || "Solana RPC request failed");
  }
  if (payload.result === undefined) {
    throw new Error("Solana RPC returned an empty result");
  }
  return payload.result;
}

export interface SolanaConfirmation {
  status: "confirmed" | "failed";
  slot?: number;
  error?: string;
}

export async function waitForSolanaSignature(
  rpcUrl: string,
  signature: string,
  timeoutMs = 120_000,
): Promise<SolanaConfirmation> {
  const deadline = Date.now() + timeoutMs;
  while (Date.now() < deadline) {
    const result = await solanaRpcCall<RpcSignatureStatusesResponse>(
      rpcUrl,
      "getSignatureStatuses",
      [[signature], { searchTransactionHistory: true }],
    );
    const status = result.value?.[0];
    if (status?.err) {
      return {
        status: "failed",
        slot: status.slot,
        error: typeof status.err === "string" ? status.err : JSON.stringify(status.err),
      };
    }
    if (
      status?.confirmationStatus === "confirmed" ||
      status?.confirmationStatus === "finalized"
    ) {
      return { status: "confirmed", slot: status.slot };
    }
    await new Promise((resolve) => setTimeout(resolve, 1500));
  }
  throw new Error("Timed out waiting for Solana transaction confirmation");
}
