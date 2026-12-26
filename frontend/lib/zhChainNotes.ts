// Chinese notes for the chains used by swap and bridge route pages.
export const ZH_CHAIN_NOTES: Record<string, string> = {
  bitcoin:
    "Bitcoin 出块较慢，跨链路线通常比同链兑换耗时更长，到账前需要多次确认。",
  ethereum:
    "Ethereum 主网转账需要支付 gas，网络拥堵时费用与确认时间都会上升。",
  tron: "TRON 地址以 T 开头（34 位 Base58Check 字符串），USDT 使用 6 位小数，务必核对收款地址。",
  solana: "Solana 地址为 Base58 字符串，转账时需要少量 SOL 作为网络费。",
  base: "Base 是 L2 网络，手续费低于以太坊主网，到账时间取决于排序器与桥的确认速度。",
  litecoin: "Litecoin 地址常见 L… 或 ltc1… 两种前缀，转账前确认地址类型匹配。",
  ton: "TON 地址常见 UQ… 或 EQ… 前缀，部分路线需要备注/Memo，遗漏可能导致资金丢失。",
  bsc: "BNB Smart Chain 地址以 0x 开头，与以太坊格式相同但网络独立，切勿跨网络转账。",

  arbitrum: "Arbitrum 是 L2 网络，手续费低于以太坊主网，跨链到账取决于桥与排序器的确认速度。",
  avalanche: "Avalanche C 链地址以 0x 开头，转账需要 AVAX 支付 gas，与以太坊网络相互独立。",
  optimism: "Optimism 是 L2 网络，费用低于以太坊主网，桥接时间取决于提现通道与确认数。",
  polygon: "Polygon PoS 地址以 0x 开头，转账需要 POL/MATIC 支付 gas，与以太坊主网相互独立。",
};
