import { DEFAULT_LOCALE, t, type Locale } from "@/lib/i18n";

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

const STRATEGY_VALUES: ReadonlyArray<RoutingStrategy> = [
  "best_output",
  "fastest",
  "lowest_risk",
  "fewest_steps",
  "fixed_rate",
];

export function routingStrategies(
  locale: Locale = DEFAULT_LOCALE,
): RoutingStrategyOption[] {
  return STRATEGY_VALUES.map((value) => ({
    value,
    label: t(locale, `strategy.${value}.label`),
    description: t(locale, `strategy.${value}.desc`),
  }));
}

export const ROUTING_STRATEGIES: ReadonlyArray<RoutingStrategyOption> = routingStrategies();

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

export function strategyLabel(
  value?: string | null,
  locale: Locale = DEFAULT_LOCALE,
): string {
  const strategy = normalizeStrategy(value);
  return t(locale, `strategy.value.${strategy}`);
}

export function strategyDescription(
  value?: string | null,
  locale: Locale = DEFAULT_LOCALE,
): string {
  const strategy = normalizeStrategy(value);
  return t(locale, `strategy.${strategy}.desc`);
}
