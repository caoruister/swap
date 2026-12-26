import type { CoinChain, CoinFaqItem } from "@/lib/coins";

// Chinese copy for the coin hub pages. Keyed by coin slug; the English
// source of truth stays in lib/coins.ts.
export interface CoinContent {
  title: string;
  summary: string;
  intro: string;
  chains: CoinChain[];
  highlights: string[];
  faq: CoinFaqItem[];
}

export const ZH_COIN_CONTENT: Record<string, CoinContent> = {
  btc: {
    title: "跨链兑换比特币（BTC）",
    summary:
      "对比 BTC 到 USDT、ETH、SOL、TON 与 LTC 的兑换与跨链路线。展示跨链聚合器与直转服务商的实时到手金额、费用、耗时与可执行路线。",
    intro:
      "Bitcoin 只在 Bitcoin 网络上原生流通，所以每一笔 BTC 兑换都是跨链路线：聚合器把 BTC 跨链或包装到目标链，直转服务商则接受 BTC 充值并在目标链付款。SwapMesh 会把两者并排比较，而且不需要你连接钱包。",
    chains: [
      {
        name: "Bitcoin",
        note: "原生 BTC 为 8 位小数。大约每十分钟出一个块，因此跨链 BTC 路线通常以分钟计而不是秒级到账。",
      },
    ],
    highlights: [
      "所有 BTC 路线都要离开 Bitcoin 网络，因此每条报价都包含一次跨链桥或托管兑换步骤。",
      "直转服务商会在你转账前给出准确的 BTC 充值金额、地址与有效期。",
      "对比固定汇率与浮动汇率报价：固定汇率路线会在你的充值确认期间锁定到手金额。",
    ],
    faq: [
      {
        question: "不连接钱包也能兑换 BTC 吗？",
        answer:
          "可以。ChangeNOW、SideShift 等直转服务商会生成带临时 BTC 地址的充值订单，你可以从硬件钱包或交易所提现直接转账。钱包签名执行则用于跨链桥构建交易后的目标链 EVM 路线。",
      },
      {
        question: "为什么 BTC 路线比其他兑换更慢？",
        answer:
          "Bitcoin 大约每十分钟出块，跨链桥需要等待确认后才释放目标资产。服务商提供预估时，每条路线的耗时里已经包含这段确认时间。",
      },
      {
        question: "SwapMesh 对比了哪些 BTC 路线？",
        answer:
          "已上线的 BTC 页面覆盖 BTC 到 USDT、ETH、SOL、TON、LTC 以及反向路线，每个页面都会展示为该币对返回过可执行报价的服务商。",
      },
    ],
  },
  eth: {
    title: "跨链兑换以太坊（ETH）",
    summary:
      "对比 Ethereum、Arbitrum、Base、Optimism、Solana 与 TON 之间的 ETH 兑换与跨链报价：实时到手金额、gas、服务商费用、耗时与风险，签名前先看清楚。",
    intro:
      "ETH 在 Ethereum 主网与其 L2（Arbitrum、Base、Optimism）上都原生存在，因此它是本次对比中连接性最强的资产。SwapMesh 会把同链 ETH 兑换与跨链桥分开呈现，方便你判断 L2 路线或跨链桥是否真的优于在单一网络内转账。",
    chains: [
      {
        name: "Ethereum",
        note: "原生 ETH 为 18 位小数。对小额兑换来说主网 gas 是最大的变量，因此服务商提供数据时，每条报价都会单独列出 gas。",
      },
      {
        name: "Arbitrum、Base、Optimism",
        note: "各 L2 上的标准 ETH；把 ETH 在这些 L2 之间转移属于跨链路线，请确保钱包中的目标链一致。",
      },
      {
        name: "BNB Chain、Polygon、Avalanche",
        note: "跨链桥发行的 ETH 变体。转账前请核对目标链上的代币合约，桥接 ETH 与原生 ETH 并不完全等同。",
      },
    ],
    highlights: [
      "同链 ETH 兑换 USDC 的报价来自 OKX DEX、ParaSwap 等 DEX 聚合器，跨链路线则来自 LI.FI、Bungee、Rango 与 Relay。",
      "每条路线都会显示预计输出、gas、服务商费用、耗时与风险等级，让你在签名前就看到主网 gas 有多贵。",
      "L2 路线通常需要先做一次授权交易，它会在兑换交易之前列出。",
    ],
    faq: [
      {
        question: "应该在同链兑换 ETH，还是跨链过去？",
        answer:
          "如果你想要的代币在当前链上已经存在，同链兑换可以省去跨链桥：只需一次签名（ERC20 输入还需要授权），几秒内即可完成。跨链路线适用于把价值转移到其他网络，或目标链缺少该代币的本地流动性。",
      },
      {
        question: "gas 如何计入对比？",
        answer:
          "服务商返回数据时，报价会以美元显示 gas，而对比排序依据的是你实际到手的金额。看似汇率略优的路线，如果跨链桥费用或 gas 更高，最终仍可能更差。",
      },
      {
        question: "ETH 执行支持哪些钱包？",
        answer:
          "任何注入式 EVM 钱包都可以，手机钱包可通过 WalletConnect 连接。SwapMesh 不会索取你的助记词，没有你的签名也无法动用资金。",
      },
    ],
  },
  usdt: {
    title: "跨链兑换泰达币（USDT）",
    summary:
      "对比 TRON（TRC20）、Ethereum、Solana、Arbitrum、Base 等链上的 USDT 路线，转账前先看清实时报价、费用、到账时间与链上提示。",
    intro:
      "USDT 分布的链比其他稳定币都多，你选择的链会直接改变成本、速度与风险。SwapMesh 会从你的请求中读取确切的代币与链，因此 TRC20 USDT 路线不会与 ERC20 或 Solana 版本混淆。",
    chains: [
      {
        name: "TRON（TRC20）",
        note: "TRC20 地址以 T 开头并使用 6 位小数。TRON 是最常见的 USDT 转账网络，但网页钱包尚不支持 TRON 源链签名执行 —— 这类路线请使用直接转账流程。",
      },
      {
        name: "Ethereum、Arbitrum、Base、Optimism、Polygon、BNB Chain、Avalanche",
        note: "ERC20 及各链专用 USDT 合约。签名前请在钱包中确认网络，因为在不同链的合约之间错误转账无法找回。",
      },
      {
        name: "Solana",
        note: "SPL USDT 使用 Solana 程序地址；同链兑换通过 Jupiter 与 OKX DEX 完成。",
      },
      {
        name: "TON",
        note: "TON 上的 USDT 属于 jetton。当钱包签名跨链桥不可用时，TON 路线目前由直转服务商覆盖。",
      },
    ],
    highlights: [
      "每条报价都绑定到唯一一条链与一个代币合约，因此桥接或包装版本不会被混为一谈。",
      "USDT 与 USDC 之间的稳定币兑换会在同一个路线列表中对比，包含直转订单。",
      "无法从你当前钱包执行的路线会被标注，而不会被推荐。",
    ],
    faq: [
      {
        question: "为什么我的 USDT 路线显示不可执行？",
        answer:
          "在没有钱包签名路径的链上（例如 TRON 源链），USDT 路线仅用于对比参考。SwapMesh 会把它们标记为仅供参考，绝不会把参考路线推荐为最佳可执行路线。",
      },
      {
        question: "不连接钱包时如何兑换 TRON 上的 USDT？",
        answer:
          "打开直接兑换流程：它会对比托管式服务商，创建带收款地址与准确金额的订单，并把兑换后的资产发送到你填写的收款地址。转账前请先了解 KYC 与退款条款。",
      },
      {
        question: "USDT 兑换的成本是多少？",
        answer:
          "TRON 与 Solana 路线通常最便宜，因为费用低、确认快；Ethereum 路线需要额外支付主网 gas。每条报价都会列出 gas、服务商费用与你实际到手的净额。",
      },
    ],
  },
  usdc: {
    title: "跨链兑换 USD Coin（USDC）",
    summary:
      "对比 Ethereum、Solana、Base、Arbitrum、Optimism、Polygon 与 Avalanche 之间的 USDC 兑换与跨链：可执行到手金额、费用、耗时与服务商风险。",
    intro:
      "USDC 在多数主流链上都是原生发行，所以很多 USDC 转账属于同链兑换，另一些则是真正的跨链桥。SwapMesh 会同时展示两者，并标注 USDC.e 等桥接版本，避免把便宜的路线与标准资产混淆。",
    chains: [
      {
        name: "Ethereum、Arbitrum、Base、Optimism、Polygon、Avalanche",
        note: "原生 USDC 合约，均为 6 位小数。部分链上还存在折价交易的桥接 USDC.e —— 请确认你兑换的是哪一种。",
      },
      {
        name: "Solana",
        note: "SPL USDC；同链兑换走 Jupiter，在单笔 Solana 交易内完成结算。",
      },
      {
        name: "BNB Chain",
        note: "BNB Chain 上的 USDC 使用 18 位小数，与其他链的 6 位不同，因此报价前会先做最小单位换算。",
      },
    ],
    highlights: [
      "同链稳定币兑换与跨链 USDC 桥在同页对比。",
      "桥接代币（USDC.e）会明确标注，方便你在需要时选择标准 USDC。",
      "同时支持 Solana 与 EVM 路线，可在浏览器钱包或 WalletConnect 中完成签名。",
    ],
    faq: [
      {
        question: "桥接 USDC 与原生 USDC 有区别吗？",
        answer:
          "有。在部分链上原生 USDC 出现之前，跨链桥已发行了自己的 USDC.e。它们可以赎回，但不是同一个合约，因此支付 USDC.e 的路线可能更便宜，却不一定是收款方想要的资产。",
      },
      {
        question: "在哪条链上转移 USDC 最便宜？",
        answer:
          "在 L2 或 Solana 上做同链兑换最便宜，因为不涉及跨链桥。确实需要换链时，请比较各跨链路线的费用与预计耗时，而不是只看汇率。",
      },
      {
        question: "SwapMesh 支持 Solana 上的 USDC 吗？",
        answer:
          "支持。Solana 同链兑换通过 Jupiter 构建，跨链路线由已配置的跨链聚合器提供，签名前会先校验目标 Solana 地址。",
      },
    ],
  },
  sol: {
    title: "跨链兑换 Solana（SOL）",
    summary:
      "对比 SOL 的兑换与跨链报价：Solana 同链兑换通过 Jupiter 与 OKX DEX，跨链路线可到达 ETH、USDC、BTC 与 TON。",
    intro:
      "SOL 只存在于一条链上，因此 SOL 路线要么是 Solana 内部的同链兑换，要么是离开 Solana 的跨链桥。SwapMesh 会同时比较两者，让你看清什么时候本地兑换即可秒级完成，什么时候跨链才值得多一步。",
    chains: [
      {
        name: "Solana",
        note: "原生 SOL 为 9 位小数。同链兑换在单笔交易内完成，跨链桥离开 Solana 时会有各自费用与耗时。",
      },
    ],
    highlights: [
      "SOL 与 SPL 代币的同链兑换按哪家返回更优可执行输出，分别通过 Jupiter 或 OKX DEX 执行。",
      "跨链 SOL 路线由 LI.FI 与 Bungee 处理跨链步骤，目标网络由你选择。",
      "Solana 交易在你自己的 Solana 钱包中签名，SwapMesh 不保管私钥或资金。",
    ],
    faq: [
      {
        question: "如何把 SOL 兑换成 USDC？",
        answer:
          "把源链与目标链都选为 Solana，输入代币选 SOL、输出代币选 USDC。Jupiter 与 OKX DEX 会在该同链路线上竞争，你用 Solana 钱包一次签名即可完成。",
      },
      {
        question: "为什么 SOL 跨链路线需要 Solana 地址？",
        answer:
          "跨链桥会构建一笔 Solana 交易交由你在本地签名。后端在报价前就会校验地址格式，因此拼写错误会在资金移动前被拒绝。",
      },
      {
        question: "Solana 的网络费用是多少？",
        answer:
          "相比 Ethereum 主网，Solana 的基础费用极低，因此路线之间的差异通常来自跨链桥或 DEX 费用与你实际收到的数量，而不是 gas。",
      },
    ],
  },
  ton: {
    title: "跨链兑换 Toncoin（TON）",
    summary:
      "对比 TON 与 USDT、BTC、ETH、TRON 之间的路线。当钱包签名跨链桥不可用时，SwapMesh 会回退到直转服务商并明确提示。",
    intro:
      "TON 是比较中出块最快的链之一，但跨链覆盖相对薄弱，因此部分路线只能通过直转服务商完成。SwapMesh 不会隐藏这一点：服务商支持 TON 时列出钱包签名报价，不支持时会标注回退方案。",
    chains: [
      {
        name: "TON",
        note: "原生 TON 为 9 位小数，USDT 在 TON 上为 jetton。部分服务商要求充值备注/评论，需要时订单页面会显示。",
      },
    ],
    highlights: [
      "LI.FI、Bungee、Rango 与 Relay 只在部分路线上覆盖 TON，因此覆盖率按报价展示而不是默认假设。",
      "当没有支持钱包签名的服务商返回路线时，直转面板会被提升为推荐路径。",
      "直转订单会在转账前展示收款地址、金额、有效期与 KYC 要求。",
    ],
    faq: [
      {
        question: "为什么没有钱包签名的 TON 路线？",
        answer:
          "并非所有跨链服务商都支持 TON。当没有任何服务商为该币对返回可执行路线时，SwapMesh 会列出服务商警告，并把页面切换到直转服务商，而不是呈现一个空对比。",
      },
      {
        question: "直转回退是如何运作的？",
        answer:
          "托管式服务商会创建一个带收款地址和准确金额的订单。你从任意钱包或交易所提现地址转账，兑换后的资产会发送到你填写的收款地址。请先确认限额、KYC 与退款规则。",
      },
      {
        question: "可以对比哪些 TON 币对？",
        answer:
          "已上线的页面覆盖 BTC 到 TON、ETH 到 TON、TON 到 USDT、USDT 到 TON 及反向路线，以及 TON 到 TRON、Bitcoin、Ethereum 的跨链桥路线。",
      },
    ],
  },
  ltc: {
    title: "跨链兑换莱特币（LTC）",
    summary:
      "对比 LTC 与 BTC 之间及反向的兑换与跨链路线：来自跨链聚合器与直转服务商的费用、耗时与可执行报价。",
    intro:
      "Litecoin 通常是与 Bitcoin 互相兑换，而不是与稳定币，因此真正值得比较的是路线类型：直接链上路径与交易所式转账。SwapMesh 会同时展示两者，并给出费用、耗时与可执行状态。",
    chains: [
      {
        name: "Litecoin",
        note: "原生 LTC 为 8 位小数。Litecoin 出块比 Bitcoin 更快，因此 LTC 路线的结算通常更短。",
      },
    ],
    highlights: [
      "跟踪 BTC 到 LTC 与 LTC 到 BTC 路线，需要时也可继续换到稳定币。",
      "固定汇率的直转报价会在充值确认期间保持到手金额稳定。",
      "每条报价都会列出费用与你实际收到的数量，而不只是表面汇率。",
    ],
    faq: [
      {
        question: "如何把 LTC 兑换成 BTC？",
        answer:
          "打开 LTC 到 BTC 页面，输入金额并对比路线。钱包签名跨链桥与直转服务商会一起列出，可执行路线按你能收到的 BTC 排序。",
      },
      {
        question: "LTC 兑换 BTC 需要多久？",
        answer:
          "取决于路线。充值式路线需要等待 Litecoin 确认以及服务商兑换，跨链桥路线则等待桥自身的确认阈值。耗时列展示的是服务商给出的预估。",
      },
      {
        question: "Litecoin 需要备注或标签吗？",
        answer:
          "不需要。Litecoin 充值只需要地址与订单页面显示的准确金额；备注与标签用于 TON 这类链。",
      },
    ],
  },
  dai: {
    title: "跨链兑换 Dai（DAI）",
    summary:
      "对比 DAI 与 ETH、USDT、USDC 的兑换：来自同链 DEX 聚合器的实时报价，签名前看清你收到的 DAI、gas 与价格影响。",
    intro:
      "DAI 是在 Ethereum 上发行的超额抵押稳定币，并跨链到主要 L2 与侧链。大多数 DAI 转账是同链兑换，因此 SwapMesh 按扣除费用后你实际收到的 DAI 对比 DEX 聚合器报价，而不是只看表面汇率。",
    chains: [
      {
        name: "Ethereum",
        note: "原生 DAI 为 18 位小数。用 ETH 买 DAI 只需一次签名；用 ERC20 买 DAI 则需要先授权。",
      },
      {
        name: "Arbitrum、Base、Optimism、Polygon、BNB Chain、Avalanche",
        note: "各链上的桥接 DAI。请确认你兑换的是该网络上的 DAI 合约，因为相同符号出现在多条链上。",
      },
    ],
    highlights: [
      "启用时，ETH 到 DAI 与 DAI 到 USDT 的报价来自 OKX DEX、ParaSwap 等同链 DEX 聚合器。",
      "服务商返回数据时，gas 会以美元显示，这对 Ethereum 主网上的小额 DAI 兑换尤其重要。",
      "稳定币币对的成交价应接近扣除费用后的 1:1；偏差过大通常意味着流动性稀薄或价格影响过高。",
    ],
    faq: [
      {
        question: "每条链上的 DAI 是同一个代币吗？",
        answer:
          "符号相同但合约不同：Arbitrum、Base、Optimism、Polygon、BNB Chain 与 Avalanche 上的 DAI 都是 Ethereum DAI 的桥接版本。SwapMesh 会按你选择的链对应的注册合约报价。",
      },
      {
        question: "如何把 ETH 兑换成 DAI？",
        answer:
          "把源链与目标链都设为 Ethereum，输入 ETH、输出 DAI。同链聚合器报价会给出扣费后的 DAI 数量，你一次签名即可执行。",
      },
      {
        question: "为什么 DAI 兑换 USDT 的报价低于 1:1？",
        answer:
          "差额来自资金池费用、价格影响与路线上的 gas。深度充足的池子里小额交易接近平价，大额交易会推动池价格，价格影响字段会在签名前显示这一点。",
      },
    ],
  },
  bnb: {
    title: "在 BNB Smart Chain 上兑换 BNB 为 USDT",
    summary:
      "对比 BNB Smart Chain 上的 BNB 兑换 USDT：来自 DEX 聚合器的实时报价，签名前看清你收到的 USDT、gas 与价格影响。",
    intro:
      "BNB 是 BNB Smart Chain（chain id 56）的原生 gas 代币。与 BEP20 稳定币的兑换都在同一条链内完成，因此整个对比就是 DEX 聚合器的输出：最优可执行数量、gas 与价格影响。",
    chains: [
      {
        name: "BNB Smart Chain",
        note: "原生 BNB 为 18 位小数。BSC 上的 USDT 同样使用 18 位小数，与 Ethereum、Tron、Solana 上的 6 位不同。",
      },
    ],
    highlights: [
      "启用时，BNB 兑换 USDT 的报价来自 OKX DEX、ParaSwap 等同链 DEX 聚合器。",
      "BNB Smart Chain 上的 USDT 使用 18 位小数；签名前请在钱包中确认 BEP20 合约地址。",
      "同链兑换在单笔交易内完成，因此除汇率外只有 gas 与价格影响两项成本。",
    ],
    faq: [
      {
        question: "原生 BNB 可以跨链到其他链吗？",
        answer:
          "原生 BNB 作为转移资产的跨链覆盖取决于已配置的服务商。已上线的页面比较的是同链 BNB 兑换 USDT 路线，由 DEX 聚合器直接报价。",
      },
      {
        question: "为什么 BSC 上的 USDT 是 18 位小数？",
        answer:
          "BNB Smart Chain 的 BEP20 USDT 使用 18 位小数，而 ERC20、TRC20 与 SPL USDT 使用 6 位。报价前会做最小单位换算，因此金额仍然可比，但你钱包里的合约必须是 BSC 上的那一个。",
      },
      {
        question: "BNB 兑换 USDT 的成本是多少？",
        answer:
          "在 BSC 上是一笔兑换交易，gas 通常只有几分之一美分，再加上已计入报价输出的资金池费用与价格影响。服务商提供数据时，gas 会以美元显示。",
      },
    ],
  },
};
