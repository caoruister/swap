"use client";

import { useEffect, useState } from "react";

export default function DepositAddressQr({
  value,
  network,
  memo,
}: {
  value: string;
  network?: string;
  memo?: string;
}) {
  const [qrDataUrl, setQrDataUrl] = useState<string | null>(null);

  useEffect(() => {
    let cancelled = false;
    if (!value) return;
    void import("qrcode")
      .then(({ default: QRCode }) =>
        QRCode.toDataURL(value, {
          width: 200,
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
  }, [value]);

  if (!value) return null;

  return (
    <details className="mt-2 rounded-xl border border-white/10 bg-black/20 px-2.5 py-2 text-[11px] text-slate-400">
      <summary className="cursor-pointer select-none font-medium text-slate-300">
        Show QR code
      </summary>
      <div className="mt-3 flex flex-col items-center gap-3 sm:flex-row sm:items-start">
        {qrDataUrl ? (
          // eslint-disable-next-line @next/next/no-img-element
          <img
            src={qrDataUrl}
            alt={`QR code for deposit address${network ? ` on ${network}` : ""}`}
            width={176}
            height={176}
            className="h-44 w-44 rounded-xl bg-white p-2"
          />
        ) : (
          <div
            aria-hidden="true"
            className="h-44 w-44 animate-pulse rounded-xl bg-white/[0.06]"
          />
        )}
        <p className="leading-relaxed text-slate-500">
          Scan to fill the deposit address. Always verify the asset, network, amount
          {memo ? " and memo" : ""} before sending.
        </p>
      </div>
    </details>
  );
}
