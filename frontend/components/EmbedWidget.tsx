"use client";

import { useCallback, useEffect, useMemo, useRef } from "react";
import SwapWidget from "@/components/SwapWidget";
import { buildBrandStyle } from "@/lib/brand";
import type { Quote, SwapRecord } from "@/types/api";

export interface EmbedWidgetProps {
  fromChain?: string;
  toChain?: string;
  fromToken?: string;
  toToken?: string;
  amount?: string;
  recipient?: string;
  strategy?: string;
  history?: boolean;
  transparent?: boolean;
  title?: string;
  brandName?: string;
  brandLogo?: string;
  accent?: string;
  accent2?: string;
  showDisclaimer?: boolean;
  parentOrigin?: string;
}

function resolveTargetOrigin(value?: string): string {
  if (!value) return "*";
  try {
    return new URL(value).origin;
  } catch {
    return "*";
  }
}

export default function EmbedWidget({
  fromChain,
  toChain,
  fromToken,
  toToken,
  amount,
  recipient,
  strategy,
  history = false,
  transparent = false,
  title = "Swap",
  brandName,
  brandLogo,
  accent,
  accent2,
  showDisclaimer = true,
  parentOrigin,
}: EmbedWidgetProps) {
  const wrapperRef = useRef<HTMLDivElement>(null);
  const readyRef = useRef(false);
  const lastHeightRef = useRef(0);
  const targetOrigin = useMemo(() => resolveTargetOrigin(parentOrigin), [parentOrigin]);
  const themeStyle = useMemo(
    () => buildBrandStyle({ accent, accent2 }),
    [accent, accent2],
  );

  const postToParent = useCallback(
    (message: Record<string, unknown>) => {
      if (typeof window === "undefined" || window.parent === window) return;
      window.parent.postMessage(message, targetOrigin);
    },
    [targetOrigin],
  );

  useEffect(() => {
    readyRef.current = true;
    postToParent({ type: "swap:ready" });

    const node = wrapperRef.current;
    if (!node) return;

    const sendResize = () => {
      const height = Math.ceil(node.getBoundingClientRect().height);
      if (height === lastHeightRef.current) return;
      lastHeightRef.current = height;
      postToParent({ type: "swap:resize", height });
    };
    sendResize();

    const observer = new ResizeObserver(sendResize);
    observer.observe(node);
    window.addEventListener("resize", sendResize);
    return () => {
      observer.disconnect();
      window.removeEventListener("resize", sendResize);
    };
  }, [postToParent]);

  useEffect(() => {
    if (!transparent) return;
    const body = document.body;
    const previous = body.getAttribute("style");
    body.style.background = "transparent";
    body.style.backgroundColor = "transparent";
    return () => {
      if (previous === null) {
        body.removeAttribute("style");
      } else {
        body.setAttribute("style", previous);
      }
    };
  }, [transparent]);

  const handleQuoteChange = useCallback(
    (quote: Quote | null) => {
      if (!readyRef.current && quote === null) return;
      postToParent({
        type: "swap:quote",
        quote: quote
          ? {
              id: quote.id,
              provider: quote.provider,
              provider_type: quote.provider_type,
              executable: quote.executable,
              from_chain_id: quote.from_chain_id,
              to_chain_id: quote.to_chain_id,
              from_token: quote.from_token,
              to_token: quote.to_token,
              amount_in: quote.amount_in,
              amount_out: quote.amount_out,
              amount_out_min: quote.amount_out_min,
              amount_in_usd: quote.amount_in_usd,
              amount_out_usd: quote.amount_out_usd,
              net_amount_out_usd: quote.net_amount_out_usd,
              fees: quote.fees,
              eta_seconds: quote.eta_seconds,
              risk: quote.risk,
              warnings: quote.warnings,
              expires_at: quote.expires_at,
            }
          : null,
      });
    },
    [postToParent],
  );

  const handleTracked = useCallback(
    (record: SwapRecord) => {
      postToParent({
        type: "swap:tracked",
        record: {
          id: record.id,
          provider: record.provider,
          tx_hash: record.tx_hash,
          bridge: record.bridge,
          status: record.status,
          substatus: record.substatus,
          from_chain_id: record.from_chain_id,
          to_chain_id: record.to_chain_id,
          from_token: record.from_token?.symbol,
          to_token: record.to_token?.symbol,
          amount_in: record.amount_in,
          amount_out: record.amount_out,
          sender: record.sender,
          recipient: record.recipient,
          explorer_urls: record.explorer_urls,
          updated_at: record.updated_at,
        },
      });
    },
    [postToParent],
  );

  return (
    <div
      ref={wrapperRef}
      style={themeStyle}
      className={`w-full p-2 sm:p-3 ${transparent ? "" : "brand-canvas"}`}
    >
      <SwapWidget
        initialFromChain={fromChain}
        initialToChain={toChain}
        initialFromToken={fromToken}
        initialToToken={toToken}
        initialAmount={amount}
        initialRecipient={recipient}
        initialStrategy={strategy}
        title={title}
        brandName={brandName}
        brandLogo={brandLogo}
        compact
        showHistory={history}
        showAlerts={false}
        showSplitPlanner={false}
        showMultiHopPlanner={false}
        showDisclaimer={showDisclaimer}
        onQuoteChange={handleQuoteChange}
        onTracked={handleTracked}
      />
    </div>
  );
}
