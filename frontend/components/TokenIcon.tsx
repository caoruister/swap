const PALETTES: ReadonlyArray<readonly [string, string]> = [
  ["#38bdf8", "#2563eb"],
  ["#a78bfa", "#7c3aed"],
  ["#34d399", "#059669"],
  ["#fbbf24", "#d97706"],
  ["#fb7185", "#e11d48"],
  ["#22d3ee", "#0891b2"],
  ["#fb923c", "#ea580c"],
  ["#c084fc", "#9333ea"],
];

function hashString(value: string): number {
  let hash = 0;
  for (let index = 0; index < value.length; index += 1) {
    hash = (hash * 31 + value.charCodeAt(index)) | 0;
  }
  return Math.abs(hash);
}

const SIZE_CLASSES = {
  sm: "h-6 w-6 text-[8px]",
  md: "h-8 w-8 text-[10px]",
  lg: "h-9 w-9 text-[11px]",
} as const;

interface TokenIconProps {
  symbol: string;
  size?: keyof typeof SIZE_CLASSES;
}

export default function TokenIcon({ symbol, size = "md" }: TokenIconProps) {
  const [from, to] = PALETTES[hashString(symbol.toUpperCase()) % PALETTES.length];
  const label = symbol.replace(/[^A-Za-z0-9]/g, "").slice(0, 3).toUpperCase() || "?";
  return (
    <span
      aria-hidden="true"
      className={`inline-flex shrink-0 items-center justify-center rounded-full font-bold tracking-tight text-white shadow-inner ring-1 ring-white/20 ${SIZE_CLASSES[size]}`}
      style={{ backgroundImage: `linear-gradient(135deg, ${from}, ${to})` }}
    >
      {label}
    </span>
  );
}
