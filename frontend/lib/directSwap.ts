export interface DirectSwapPreset {
  fromChain: string;
  toChain: string;
  fromToken: string;
  toToken: string;
  amount?: string;
  recipient?: string;
  refundTo?: string;
}

const DIRECT_TRANSFER_FIRST_CHAINS = new Set(["ton", "litecoin"]);

export function directTransferFirst(fromChain: string, toChain: string): boolean {
  return (
    DIRECT_TRANSFER_FIRST_CHAINS.has(fromChain.trim().toLowerCase()) ||
    DIRECT_TRANSFER_FIRST_CHAINS.has(toChain.trim().toLowerCase())
  );
}

export function directSwapHref(preset: DirectSwapPreset): string {
  const params = new URLSearchParams({
    from_chain: preset.fromChain,
    to_chain: preset.toChain,
    from_token: preset.fromToken,
    to_token: preset.toToken,
  });
  if (preset.amount) params.set("amount", preset.amount);
  if (preset.recipient) params.set("recipient", preset.recipient);
  if (preset.refundTo) params.set("refund_to", preset.refundTo);
  return `/direct?${params.toString()}`;
}
