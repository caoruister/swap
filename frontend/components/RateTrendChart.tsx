"use client";

import { useMemo } from "react";
import { useT } from "@/components/LocaleProvider";
import { formatAmount, providerLabel } from "@/lib/format";
import type { QuoteTrendPoint } from "@/types/api";

interface RateTrendChartProps {
  points: QuoteTrendPoint[];
  symbol: string;
}

const WIDTH = 320;
const HEIGHT = 132;
const PAD_X = 6;
const PAD_TOP = 12;
const PAD_BOTTOM = 18;

function parseAmount(value?: string): number | null {
  if (value === undefined || value === null || value === "") return null;
  const numeric = Number(value);
  return Number.isFinite(numeric) ? numeric : null;
}

function formatTime(timestamp: number): string {
  return new Date(timestamp).toISOString().slice(5, 16).replace("T", " ") + " UTC";
}

export default function RateTrendChart({ points, symbol }: RateTrendChartProps) {
  const tr = useT();
  const chart = useMemo(() => {
    const rows = points
      .map((point) => {
        const time = Date.parse(point.bucket_start);
        if (!Number.isFinite(time)) return null;
        const highest = parseAmount(point.highest_amount_out);
        const average = parseAmount(point.average_amount_out);
        const lowest = parseAmount(point.lowest_amount_out);
        if (highest === null && average === null && lowest === null) return null;
        return {
          point,
          time,
          highest,
          average,
          lowest,
        };
      })
      .filter((row): row is NonNullable<typeof row> => row !== null)
      .sort((a, b) => a.time - b.time);

    if (rows.length === 0) return null;

    const times = rows.map((row) => row.time);
    const minTime = Math.min(...times);
    const maxTime = Math.max(...times);
    const values = rows
      .flatMap((row) => [row.highest, row.average, row.lowest])
      .filter((value): value is number => value !== null);
    const minValue = Math.min(...values);
    const maxValue = Math.max(...values);
    const valueSpan = maxValue - minValue || Math.max(Math.abs(maxValue), 1);
    const yMin = minValue - valueSpan * 0.1;
    const yMax = maxValue + valueSpan * 0.1;
    const plotWidth = WIDTH - PAD_X * 2;
    const plotHeight = HEIGHT - PAD_TOP - PAD_BOTTOM;

    const x = (time: number) =>
      maxTime === minTime
        ? PAD_X + plotWidth / 2
        : PAD_X + ((time - minTime) / (maxTime - minTime)) * plotWidth;
    const y = (value: number) =>
      PAD_TOP + (1 - (value - yMin) / (yMax - yMin)) * plotHeight;

    const linePath = (key: "highest" | "average" | "lowest") => {
      const parts = rows
        .filter((row) => row[key] !== null)
        .map(
          (row, index) =>
            `${index === 0 ? "M" : "L"}${x(row.time).toFixed(1)},${y(row[key] as number).toFixed(1)}`,
        );
      return parts.join(" ");
    };

    const hasRange = rows.every((row) => row.highest !== null && row.lowest !== null);
    const areaPoints = hasRange
      ? [
          ...rows.map((row) => `${x(row.time).toFixed(1)},${y(row.highest as number).toFixed(1)}`),
          ...rows
            .slice()
            .reverse()
            .map((row) => `${x(row.time).toFixed(1)},${y(row.lowest as number).toFixed(1)}`),
        ].join(" ")
      : "";

    return {
      rows,
      minTime,
      maxTime,
      minValue,
      maxValue,
      x,
      y,
      highestPath: linePath("highest"),
      averagePath: linePath("average"),
      lowestPath: linePath("lowest"),
      areaPoints,
    };
  }, [points]);

  if (!chart) {
    return (
      <p className="mt-4 rounded-xl border border-dashed border-white/10 bg-white/[0.02] px-4 py-4 text-center text-xs text-slate-500">
        {tr("rc.empty")}
      </p>
    );
  }

  const latest = chart.rows[chart.rows.length - 1];
  const bestProvider = latest.point.best_provider;
  const summary = tr("rc.summary", {
    high: `${formatAmount(String(chart.maxValue), 6)} ${symbol}`,
    low: `${formatAmount(String(chart.minValue), 6)} ${symbol}`,
  });

  return (
    <div className="mt-4 rounded-xl border border-white/[0.06] bg-white/[0.02] p-3">
      <div className="flex flex-wrap items-center justify-between gap-2 text-[10px] text-slate-500">
        <div className="flex items-center gap-3">
          <span className="inline-flex items-center gap-1.5">
            <span aria-hidden="true" className="h-1.5 w-3 rounded bg-emerald-400" />
            {tr("rc.highest")}
          </span>
          <span className="inline-flex items-center gap-1.5">
            <span aria-hidden="true" className="h-1.5 w-3 rounded bg-sky-400" />
            {tr("rc.average")}
          </span>
          <span className="inline-flex items-center gap-1.5">
            <span aria-hidden="true" className="h-1.5 w-3 rounded bg-amber-400" />
            {tr("rc.lowest")}
          </span>
        </div>
        {bestProvider ? (
          <span className="text-slate-400">
            {tr("rc.best", { provider: providerLabel(bestProvider) })}
          </span>
        ) : null}
      </div>

      {chart.rows.length < 2 ? (
        <p className="mt-3 text-xs text-slate-500">
          {tr("rc.collecting")}
        </p>
      ) : (
        <svg
          role="img"
          aria-label={tr("rc.aria", { symbol })}
          viewBox={`0 0 ${WIDTH} ${HEIGHT}`}
          className="mt-2 h-36 w-full"
          preserveAspectRatio="none"
        >
          <title>{tr("rc.title", { symbol, summary })}</title>
          {chart.areaPoints ? (
            <polygon points={chart.areaPoints} className="fill-emerald-400/10" />
          ) : null}
          <path
            d={chart.lowestPath}
            className="fill-none stroke-amber-400/80"
            strokeWidth={1.5}
            strokeLinejoin="round"
            strokeLinecap="round"
            vectorEffect="non-scaling-stroke"
          />
          <path
            d={chart.averagePath}
            className="fill-none stroke-sky-400/80"
            strokeWidth={1.5}
            strokeLinejoin="round"
            strokeLinecap="round"
            vectorEffect="non-scaling-stroke"
          />
          <path
            d={chart.highestPath}
            className="fill-none stroke-emerald-400"
            strokeWidth={1.75}
            strokeLinejoin="round"
            strokeLinecap="round"
            vectorEffect="non-scaling-stroke"
          />
          {chart.rows.map((row) =>
            row.highest === null ? null : (
              <circle
                key={`${row.time}-${row.point.bucket_start}`}
                cx={chart.x(row.time)}
                cy={chart.y(row.highest)}
                r={2.2}
                className="fill-emerald-300"
              >
                <title>
                  {tr("rc.point", {
                    time: formatTime(row.time),
                    amount: `${formatAmount(row.point.highest_amount_out, 6)} ${symbol}`,
                  })}
                </title>
              </circle>
            ),
          )}
          <text x={WIDTH - PAD_X} y={PAD_TOP - 2} textAnchor="end" fontSize={8} fill="#64748b">
            {formatAmount(String(chart.maxValue), 4)}
          </text>
          <text
            x={WIDTH - PAD_X}
            y={HEIGHT - PAD_BOTTOM + 2}
            textAnchor="end"
            fontSize={8}
            fill="#64748b"
          >
            {formatAmount(String(chart.minValue), 4)}
          </text>
          <text x={PAD_X} y={HEIGHT - 4} fontSize={8} fill="#64748b">
            {formatTime(chart.minTime)}
          </text>
          <text x={WIDTH - PAD_X} y={HEIGHT - 4} textAnchor="end" fontSize={8} fill="#64748b">
            {formatTime(chart.maxTime)}
          </text>
        </svg>
      )}
      <p className="mt-2 text-[10px] text-slate-600">
        {tr("rc.footer", {
          buckets: tr(chart.rows.length === 1 ? "rc.buckets.one" : "rc.buckets.other", {
            count: chart.rows.length,
          }),
          snapshots: chart.rows.reduce((sum, row) => sum + row.point.samples, 0),
        })}
      </p>
    </div>
  );
}
