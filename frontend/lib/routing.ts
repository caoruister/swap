export type RoutingStrategy =
  | "best_output"
  | "fastest"
  | "lowest_risk"
  | "fewest_steps"
  | "fixed_rate";

export interface RoutingStrategyOption {
  value: RoutingStrategy;
  label: string;
  description: string;
}

export const ROUTING_STRATEGIES: ReadonlyArray<RoutingStrategyOption> = [
  {
    value: "best_output",
    label: "Best output",
    description: "Highest executable output amount after fees.",
  },
  {
    value: "fastest",
    label: "Fastest",
    description: "Shortest estimated arrival time.",
  },
  {
    value: "lowest_risk",
    label: "Lowest risk",
    description: "Low-risk routes and more reliable providers first.",
  },
  {
    value: "fewest_steps",
    label: "Fewest steps",
    description: "Fewer intermediate assets, bridges and steps.",
  },
  {
    value: "fixed_rate",
    label: "Fixed rate",
    description: "Fixed-rate quotes first; falls back to best output.",
  },
];

const STRATEGY_ALIASES: Record<string, RoutingStrategy> = {
  "": "best_output",
  best_output: "best_output",
  best: "best_output",
  output: "best_output",
  cheapest: "best_output",
  fastest: "fastest",
  fast: "fastest",
  speed: "fastest",
  lowest_risk: "lowest_risk",
  "lowest-risk": "lowest_risk",
  risk: "lowest_risk",
  safest: "lowest_risk",
  fewest_steps: "fewest_steps",
  "fewest-steps": "fewest_steps",
  steps: "fewest_steps",
  fixed_rate: "fixed_rate",
  "fixed-rate": "fixed_rate",
  fixed: "fixed_rate",
};

export function normalizeStrategy(value?: string | null): RoutingStrategy {
  const key = (value ?? "").trim().toLowerCase();
  return STRATEGY_ALIASES[key] ?? "best_output";
}

export function strategyLabel(value?: string | null): string {
  const strategy = normalizeStrategy(value);
  switch (strategy) {
    case "fastest":
      return "Fastest arrival";
    case "lowest_risk":
      return "Lowest risk";
    case "fewest_steps":
      return "Fewest steps";
    case "fixed_rate":
      return "Fixed rate";
    default:
      return "Best output";
  }
}

export function strategyDescription(value?: string | null): string {
  const strategy = normalizeStrategy(value);
  return (
    ROUTING_STRATEGIES.find((option) => option.value === strategy)?.description ??
    "Prioritizes the highest executable output amount after fees."
  );
}
