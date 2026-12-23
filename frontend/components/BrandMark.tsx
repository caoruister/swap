"use client";

import { useState } from "react";

interface BrandMarkProps {
  logo?: string;
  name?: string;
  size?: "sm" | "md";
}

export default function BrandMark({
  logo,
  name = "Swap",
  size = "md",
}: BrandMarkProps) {
  const [failedLogo, setFailedLogo] = useState<string | null>(null);
  const usableLogo = logo && failedLogo !== logo ? logo : undefined;
  const initial = (name.trim().charAt(0) || "S").toUpperCase();
  const sizeClass =
    size === "sm"
      ? "h-8 w-8 rounded-xl text-xs"
      : "h-10 w-10 rounded-2xl text-base";

  if (usableLogo) {
    return (
      // eslint-disable-next-line @next/next/no-img-element -- partner logos come from configurable URLs
      <img
        src={usableLogo}
        alt=""
        width={size === "sm" ? 32 : 40}
        height={size === "sm" ? 32 : 40}
        referrerPolicy="no-referrer"
        onError={() => setFailedLogo(logo ?? null)}
        className={`${sizeClass} shrink-0 object-cover ring-1 ring-white/20 shadow-[0_8px_24px_-10px_var(--brand-accent-glow)]`}
      />
    );
  }

  return (
    <span
      aria-hidden="true"
      className={`flex shrink-0 items-center justify-center brand-gradient font-black text-white ring-1 ring-white/20 shadow-[0_8px_24px_-10px_var(--brand-accent-glow)] ${sizeClass}`}
    >
      {initial}
    </span>
  );
}
