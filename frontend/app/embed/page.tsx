import type { Metadata } from "next";
import { Suspense } from "react";
import EmbedWidget from "@/components/EmbedWidget";

export const metadata: Metadata = {
  title: "Embedded Swap",
  robots: {
    index: false,
    follow: false,
  },
};

type QueryValue = string | string[] | undefined;

function first(value: QueryValue): string | undefined {
  return Array.isArray(value) ? value[0] : value;
}

function clipped(value: QueryValue, max: number): string | undefined {
  const text = first(value)?.trim();
  return text ? text.slice(0, max) : undefined;
}

function titleValue(value: QueryValue): string {
  const raw = first(value);
  if (raw === undefined) return "Swap";
  return raw.trim().slice(0, 60);
}

function flag(value: QueryValue): boolean {
  const text = first(value)?.trim().toLowerCase();
  return text === "1" || text === "true" || text === "yes";
}

async function EmbedContent({
  searchParams,
}: {
  searchParams: Promise<Record<string, QueryValue>>;
}) {
  const params = await searchParams;

  return (
    <EmbedWidget
      fromChain={clipped(params.from_chain, 64)}
      toChain={clipped(params.to_chain, 64)}
      fromToken={clipped(params.from_token, 96)}
      toToken={clipped(params.to_token, 96)}
      amount={clipped(params.amount, 64)}
      recipient={clipped(params.recipient, 128)}
      title={titleValue(params.title)}
      history={flag(params.history)}
      transparent={flag(params.transparent)}
      parentOrigin={clipped(params.parent_origin, 512)}
    />
  );
}

export default function EmbedPage({
  searchParams,
}: {
  searchParams: Promise<Record<string, QueryValue>>;
}) {
  return (
    <Suspense fallback={<div className="min-h-[560px] p-2 sm:p-3" />}>
      <EmbedContent searchParams={searchParams} />
    </Suspense>
  );
}
