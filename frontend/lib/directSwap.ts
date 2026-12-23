export interface DirectSwapPreset {
  fromChain: string;
  toChain: string;
  fromToken: string;
  toToken: string;
  amount?: string;
  recipient?: string;
  refundTo?: string;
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
