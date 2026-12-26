// Chinese copy for the provider profile pages. Keyed by provider slug; the
// English source of truth stays in lib/providers.ts.
export interface ProviderContent {
  category: string;
  tagline: string;
  description: string;
  features: string[];
  settlement: string;
}

export const ZH_PROVIDER_CONTENT: Record<string, ProviderContent> = {
  lifi: {
    category: "跨链聚合器",
    tagline: "为 EVM 各网络与 Solana 的钱包签名兑换提供路由聚合，包含同链 DEX 路线。",
    description:
      "LI.FI 把跨链桥、DEX 与求解器聚合成一条报价。SwapMesh 会标准化 LI.FI 的输出金额、费用、耗时与路线步骤，方便你在自己的钱包签名前与其他服务商对比，并把 LI.FI 的同链 DEX 路线作为可钱包执行的同链选项。",
    features: [
      "钱包签名的跨链路线",
      "路线步骤、费用、耗时与风险标记",
      "在支持的情况下同时覆盖 EVM 与 Solana 源链",
    ],
    settlement:
      "非托管钱包流程：SwapMesh 从不保管资金，由你的钱包签署交易。跨链桥、求解器与授权步骤各自附带风险提示。",
  },
  bungee: {
    category: "跨链聚合器",
    tagline: "基于 Socket 的跨链桥与跨链兑换，支持钱包签名路线。",
    description:
      "Bungee 通过跨链桥流动性路由跨链转账，并在路线支持钱包签名时返回可执行的交易数据。SwapMesh 会把它的标准化输出、耗时与风险信号与同一币对上的其他服务商对比。",
    features: [
      "带跨链桥步骤的跨链报价",
      "在支持的情况下可完成 EVM 与 Solana 执行",
      "服务商费用与返佣参数在服务端配置",
    ],
    settlement:
      "非托管钱包流程：资金经由所选跨链桥或求解器路线流转，并由你的钱包签名。签名前请确认报价中的路线步骤与风险标记。",
  },
  rango: {
    category: "跨链聚合器",
    tagline: "在已配置的情况下提供覆盖 EVM、Solana、Bitcoin 与 Tron 的广泛跨链路由。",
    description:
      "Rango 在多个跨链桥与 DEX 协议之间聚合跨链兑换。在 SwapMesh 上，配置了 Rango API key 后才会启用，其路线会被标准化为输出金额、费用、耗时、步骤与风险信号，用于并排对比。",
    features: [
      "覆盖包括 Bitcoin 与 Tron 在内的广泛链",
      "API key 与 referrer 在服务端配置",
      "构建钱包签名的兑换交易",
    ],
    settlement:
      "非托管钱包流程：SwapMesh 构建路线，由你的钱包签名。广播前请确认风险标记、跨链桥步骤与目标链要求。",
  },
  relay: {
    category: "跨链意图桥",
    tagline: "基于意图的跨链路线，采用钱包签名执行。",
    description:
      "Relay 通过求解器撮合的意图在受支持的链之间转移资产。配置了 Relay API key 后，SwapMesh 会请求其报价，并把标准化输出、费用与耗时与其他跨链服务商对比。",
    features: [
      "基于求解器的跨链意图",
      "钱包签名源链交易",
      "API key 鉴权在服务端配置",
    ],
    settlement:
      "非托管钱包流程：你的源链交易完成后，由求解器完成目标链那一段。签名前请确认有效期、求解器路线细节与风险标记。",
  },
  thorchain: {
    category: "原生跨链协议",
    tagline: "为受支持的 THORChain 资产提供原生资产跨链池定价。",
    description:
      "THORChain 是原生跨链流动性协议。SwapMesh 会为受支持资产请求 THORChain 兑换报价，并在原生入账交易执行能力启用前，仅作为对比参考价格展示。",
    features: [
      "原生协议池定价",
      "目前在 SwapMesh 中仅用于报价对比",
      "无需连接钱包即可对比输出金额",
    ],
    settlement:
      "非托管原生协议：THORChain 通过流动性池与金库完成结算。SwapMesh 目前只展示参考报价，尚未为它构建或提交入账交易。",
  },
  okx: {
    category: "DEX 聚合器",
    tagline: "OKX Wallet 的 DEX 聚合引擎，用于同链 EVM 兑换。",
    description:
      "OKX DEX 聚合 EVM 上的 DEX 流动性，并返回路由 calldata 交由你的钱包签名。SwapMesh 会把 OKX DEX 报价与 LI.FI 同链路线及其他参考型 DEX 聚合器对比，并在受支持的 EVM 链上于服务端构建可选的 ERC20 授权与兑换交易。",
    features: [
      "由你自己的钱包签名完成同链 EVM 兑换",
      "在多个 DEX 协议之间拆分路线",
      "服务端生成 ERC20 授权与兑换 calldata",
    ],
    settlement:
      "非托管钱包流程：SwapMesh 从不保管资金，由你的钱包签署可选的代币授权与 OKX 路由兑换交易。签名前请确认滑点、最少到账与报价有效期。",
  },
  paraswap: {
    category: "DEX 聚合器",
    tagline: "ParaSwap（Velora）Market API 聚合同链 EVM DEX 流动性，供钱包签名兑换。",
    description:
      "ParaSwap（现名 Velora）聚合 EVM DEX 流动性并返回路由 calldata 供你的钱包签名。SwapMesh 会把 ParaSwap 报价与 LI.FI、OKX DEX 及其他同链路线对比，并在受支持的 EVM 链上于服务端构建可选的 ERC20 授权与兑换交易。",
    features: [
      "由你自己的钱包签名完成同链 EVM 兑换",
      "跨多个 DEX 场所的多跳路线",
      "服务端生成 ERC20 授权与兑换 calldata",
    ],
    settlement:
      "非托管钱包流程：SwapMesh 从不保管资金，由你的钱包签署可选的代币授权与 ParaSwap Augustus 路由兑换交易。签名前请确认滑点、最少到账与报价有效期。",
  },
  jupiter: {
    category: "Solana DEX 聚合器",
    tagline: "聚合 Solana 上各 DEX 的流动性，完成同链 Solana 兑换。",
    description:
      "Jupiter 聚合 Solana DEX 流动性并返回可签名的 Solana 交易。SwapMesh 会在 Solana 币对的路由面板中对比它的输出与执行细节，并支持可选平台费配置。",
    features: [
      "同链 Solana 兑换",
      "支持 Phantom 与 WalletConnect 签名流程",
      "执行前留有报价有效期宽限",
    ],
    settlement:
      "非托管钱包流程：兑换交易由你的 Solana 钱包签名。确认前请检查滑点、报价有效期与交易预览。",
  },
  sideshift: {
    category: "直接转账服务商",
    tagline: "无需连接钱包的固定汇率与浮动汇率收款地址兑换。",
    description:
      "SideShift 为不想连接钱包的用户提供托管地址兑换。SwapMesh 会优先对比它的固定汇率报价，并在可用时展示浮动汇率路线，同时在创建订单前给出限额、耗时、KYC 评级与披露信息。",
    features: [
      "可从硬件钱包或交易所提现地址完成的收款地址下单流程",
      "优先展示固定汇率报价，浮动汇率作为回退",
      "订单状态跟踪与后台对账",
    ],
    settlement:
      "进行中由第三方托管：资金发送到 SideShift 的临时收款地址，兑换完成后转出。订单非原子执行；KYC、限额与退款规则因路线而异，转账前请务必确认。",
  },
  changenow: {
    category: "直接转账服务商",
    tagline: "面向 TON、LTC 等跨生态路线的固定汇率与标准汇率收款地址兑换。",
    description:
      "ChangeNOW 提供无需连接钱包的直转报价与收款地址订单。SwapMesh 会优先请求固定汇率估算并在需要时回退到标准汇率，同时提供 TON 原生、TON USDT 与 Litecoin 路线，与其他直转服务商一起展示。",
    features: [
      "在需要时附带备注说明的收款地址订单",
      "固定汇率与标准汇率报价对比",
      "未配置 API key 时仍展示公开的参考报价",
    ],
    settlement:
      "进行中由第三方托管：资金发送到 ChangeNOW 的临时收款地址，服务商完成兑换后转出。订单非原子执行；KYC 要求、限额与退款规则需在转账前确认。",
  },
};
