import type { CSSProperties } from "react";

const HEX_PATTERN = /^#?([0-9a-f]{3}|[0-9a-f]{6})$/i;
const TEMPLATE_ACCENT = "#38bdf8";
const TEMPLATE_ACCENT_2 = "#6366f1";

export type BrandStyle = CSSProperties & Record<`--${string}`, string>;

export function normalizeHexColor(value?: string | null): string | null {
  const trimmed = value?.trim();
  if (!trimmed) return null;
  const match = HEX_PATTERN.exec(trimmed);
  if (!match) return null;
  const raw = match[1].toLowerCase();
  const expanded =
    raw.length === 3
      ? `${raw[0]}${raw[0]}${raw[1]}${raw[1]}${raw[2]}${raw[2]}`
      : raw;
  return `#${expanded}`;
}

export function sanitizeBrandLogo(value?: string | null): string | undefined {
  const trimmed = value?.trim();
  if (!trimmed || trimmed.length > 512) return undefined;
  if (/[\u0000-\u001f\u007f\s]/.test(trimmed)) return undefined;
  if (trimmed.startsWith("/")) {
    return trimmed.startsWith("//") ? undefined : trimmed;
  }
  try {
    const url = new URL(trimmed);
    return url.protocol === "https:" ? url.toString() : undefined;
  } catch {
    return undefined;
  }
}

function hexToRgb(hex: string): [number, number, number] {
  const normalized = normalizeHexColor(hex) ?? TEMPLATE_ACCENT;
  const value = Number.parseInt(normalized.slice(1), 16);
  return [(value >> 16) & 255, (value >> 8) & 255, value & 255];
}

function rgbToHex(red: number, green: number, blue: number): string {
  const channel = (value: number) =>
    Math.max(0, Math.min(255, Math.round(value)))
      .toString(16)
      .padStart(2, "0");
  return `#${channel(red)}${channel(green)}${channel(blue)}`;
}

function rgbToHsl(red: number, green: number, blue: number): [number, number, number] {
  const r = red / 255;
  const g = green / 255;
  const b = blue / 255;
  const max = Math.max(r, g, b);
  const min = Math.min(r, g, b);
  const lightness = (max + min) / 2;
  if (max === min) return [0, 0, lightness];
  const delta = max - min;
  const saturation =
    lightness > 0.5 ? delta / (2 - max - min) : delta / (max + min);
  let hue: number;
  if (max === r) {
    hue = (g - b) / delta + (g < b ? 6 : 0);
  } else if (max === g) {
    hue = (b - r) / delta + 2;
  } else {
    hue = (r - g) / delta + 4;
  }
  return [hue / 6, saturation, lightness];
}

function hslToRgb(hue: number, saturation: number, lightness: number): [number, number, number] {
  if (saturation === 0) {
    const value = lightness * 255;
    return [value, value, value];
  }
  const q =
    lightness < 0.5
      ? lightness * (1 + saturation)
      : lightness + saturation - lightness * saturation;
  const p = 2 * lightness - q;
  const channel = (offset: number) => {
    let t = offset;
    if (t < 0) t += 1;
    if (t > 1) t -= 1;
    if (t < 1 / 6) return (p + (q - p) * 6 * t) * 255;
    if (t < 1 / 2) return q * 255;
    if (t < 2 / 3) return (p + (q - p) * (2 / 3 - t) * 6) * 255;
    return p * 255;
  };
  return [
    channel(hue + 1 / 3),
    channel(hue),
    channel(hue - 1 / 3),
  ];
}

function deriveAccent2(hex: string): string {
  const [red, green, blue] = hexToRgb(hex);
  const [hue, saturation, lightness] = rgbToHsl(red, green, blue);
  const shifted = (((hue * 360 + 28) % 360) + 360) % 360;
  const [nextRed, nextGreen, nextBlue] = hslToRgb(
    shifted / 360,
    saturation * 0.9,
    Math.max(0.2, Math.min(0.8, lightness - 0.04)),
  );
  return rgbToHex(nextRed, nextGreen, nextBlue);
}

function rgba(hex: string, alpha: number): string {
  const [red, green, blue] = hexToRgb(hex);
  return `rgba(${red}, ${green}, ${blue}, ${alpha})`;
}

const configuredAccent = normalizeHexColor(process.env.NEXT_PUBLIC_BRAND_ACCENT);
const configuredAccent2 = normalizeHexColor(process.env.NEXT_PUBLIC_BRAND_ACCENT_2);

export const DEFAULT_BRAND_NAME =
  process.env.NEXT_PUBLIC_BRAND_NAME?.trim().slice(0, 40) || "Swap";
export const DEFAULT_BRAND_LOGO = sanitizeBrandLogo(
  process.env.NEXT_PUBLIC_BRAND_LOGO,
);
export const DEFAULT_BRAND_ACCENT = configuredAccent ?? TEMPLATE_ACCENT;
export const DEFAULT_BRAND_ACCENT_2 =
  configuredAccent2 ??
  (configuredAccent ? deriveAccent2(configuredAccent) : TEMPLATE_ACCENT_2);

export function buildBrandStyle({
  accent,
  accent2,
}: {
  accent?: string | null;
  accent2?: string | null;
} = {}): BrandStyle {
  const requestedAccent = normalizeHexColor(accent);
  const requestedAccent2 = normalizeHexColor(accent2);
  const primary = requestedAccent ?? DEFAULT_BRAND_ACCENT;
  const secondary =
    requestedAccent2 ??
    (requestedAccent ? deriveAccent2(requestedAccent) : DEFAULT_BRAND_ACCENT_2);
  const [red, green, blue] = hexToRgb(primary);
  const luminance = (0.299 * red + 0.587 * green + 0.114 * blue) / 255;
  const contrast = luminance > 0.5 ? "#04131f" : "#ffffff";
  const contrastSoft =
    contrast === "#04131f"
      ? "rgba(4, 19, 31, 0.3)"
      : "rgba(255, 255, 255, 0.3)";

  return {
    "--brand-accent": primary,
    "--brand-accent-2": secondary,
    "--brand-accent-contrast": contrast,
    "--brand-contrast-soft": contrastSoft,
    "--brand-accent-soft": rgba(primary, 0.1),
    "--brand-accent-soft-strong": rgba(primary, 0.2),
    "--brand-accent-border": rgba(primary, 0.35),
    "--brand-accent-border-strong": rgba(primary, 0.6),
    "--brand-accent-glow": rgba(primary, 0.45),
    "--brand-glow-1": rgba(primary, 0.16),
    "--brand-glow-2": rgba(secondary, 0.14),
    "--brand-glow-3": rgba(primary, 0.08),
  };
}

export const DEFAULT_BRAND_STYLE = buildBrandStyle();
