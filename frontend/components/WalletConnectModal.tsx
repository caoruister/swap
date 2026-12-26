"use client";

import { useEffect, useState } from "react";
import { useT } from "@/components/LocaleProvider";

interface WalletConnectModalProps {
  uri: string | null;
  title: string;
  description: string;
  onCancel: () => void;
}

export default function WalletConnectModal({
  uri,
  title,
  description,
  onCancel,
}: WalletConnectModalProps) {
  const tr = useT();
  const [qrDataUrl, setQrDataUrl] = useState<string | null>(null);
  const [copyState, setCopyState] = useState<"idle" | "copied" | "error">("idle");

  useEffect(() => {
    let cancelled = false;
    if (!uri) return;
    void import("qrcode")
      .then(({ default: QRCode }) =>
        QRCode.toDataURL(uri, {
          width: 220,
          margin: 1,
          errorCorrectionLevel: "M",
          color: { dark: "#0f172a", light: "#ffffff" },
        }),
      )
      .then((dataUrl) => {
        if (!cancelled) setQrDataUrl(dataUrl);
      })
      .catch(() => {
        if (!cancelled) setQrDataUrl(null);
      });
    return () => {
      cancelled = true;
    };
  }, [uri]);

  useEffect(() => {
    if (!uri) return;
    const handleKeyDown = (event: KeyboardEvent) => {
      if (event.key === "Escape") onCancel();
    };
    window.addEventListener("keydown", handleKeyDown);
    return () => window.removeEventListener("keydown", handleKeyDown);
  }, [uri, onCancel]);

  if (!uri) return null;

  const copyUri = async () => {
    try {
      await navigator.clipboard.writeText(uri);
      setCopyState("copied");
    } catch {
      setCopyState("error");
    }
  };

  return (
    <div
      role="dialog"
      aria-modal="true"
      aria-label={title}
      className="fixed inset-0 z-[100] flex items-center justify-center bg-slate-950/80 p-4 backdrop-blur-sm"
    >
      <div className="w-full max-w-sm rounded-3xl border border-white/10 bg-[#0b1324] p-5 text-slate-200 shadow-2xl shadow-black/70">
        <div className="flex items-start justify-between gap-3">
          <div>
            <p className="text-sm font-semibold text-white">{title}</p>
            <p className="mt-1 text-xs text-slate-400">{description}</p>
          </div>
          <button
            type="button"
            onClick={onCancel}
            aria-label={tr("wc.close")}
            className="rounded-lg border border-white/10 px-2 py-1 text-xs text-slate-400 transition hover:bg-white/[0.06] hover:text-white"
          >
            ✕
          </button>
        </div>

        <div className="mt-4 flex justify-center rounded-2xl border border-white/10 bg-white p-3">
          {qrDataUrl ? (
            // eslint-disable-next-line @next/next/no-img-element
            <img
              src={qrDataUrl}
              alt={tr("wc.qrAlt")}
              className="h-[220px] w-[220px]"
            />
          ) : (
            <div className="flex h-[220px] w-[220px] items-center justify-center">
              <span
                aria-hidden="true"
                className="h-8 w-8 animate-spin rounded-full border-2 border-slate-300 border-t-slate-700"
              />
            </div>
          )}
        </div>

        <p className="mt-3 break-all rounded-xl border border-white/[0.07] bg-white/[0.03] p-2 font-mono text-[10px] leading-relaxed text-slate-500">
          {uri}
        </p>

        <div className="mt-4 flex gap-2">
          <button
            type="button"
            onClick={() => void copyUri()}
            className="flex-1 rounded-xl border border-white/15 px-3 py-2 text-xs font-medium text-white transition hover:bg-white/[0.06]"
          >
            {copyState === "copied"
              ? tr("wc.copied")
              : copyState === "error"
                ? tr("wc.copyError")
                : tr("wc.copy")}
          </button>
          <button
            type="button"
            onClick={onCancel}
            className="flex-1 rounded-xl border border-white/15 px-3 py-2 text-xs font-medium text-slate-300 transition hover:bg-white/[0.06]"
          >
            {tr("wc.cancel")}
          </button>
        </div>
      </div>
    </div>
  );
}
