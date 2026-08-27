"use client";

import { useId, useState } from "react";
import { motion } from "motion/react";

import { ACCENT, ink, roundTicks } from "@/lib/finance/palette";
import { easeOutExpo, viewportOnce } from "@/lib/motion";
import { formatCompact, formatMinorRounded } from "@/lib/finance/money";
import { cn } from "@/lib/utils";

const W = 640;
const H = 180;
const LEFT = 52;
const RIGHT = 14;
const TOP = 16;
const BOTTOM = 28;

function cumulative(values: number[]): number[] {
  let running = 0;
  return values.map((value) => (running += value));
}

export function PaceChart({
  current,
  previous,
  projected,
  currentLabel,
  previousLabel,
  className,
}: {
  current: number[];
  previous: number[];
  projected: number;
  currentLabel: string;
  previousLabel: string;
  className?: string;
}) {
  const id = useId();
  const [active, setActive] = useState<number | null>(null);

  const now = cumulative(current);
  const then = cumulative(previous);
  const span = Math.max(now.length, then.length, 2);

  const ticks = roundTicks(Math.max(...now, ...then, projected, 1));
  const ceiling = ticks[ticks.length - 1] || 1;

  const x = (index: number) => LEFT + (index / (span - 1)) * (W - LEFT - RIGHT);
  const y = (value: number) =>
    H - BOTTOM - (value / ceiling) * (H - TOP - BOTTOM);

  const path = (values: number[]) =>
    values
      .map(
        (value, index) => `${index === 0 ? "M" : "L"}${x(index)} ${y(value)}`,
      )
      .join(" ");

  const last = now.length - 1;
  const nowPath = path(now);

  return (
    <figure className={cn("flex flex-col gap-3", className)}>
      <div className="relative">
        <svg
          viewBox={`0 0 ${W} ${H}`}
          className="w-full overflow-visible"
          role="img"
          aria-label={`${currentLabel} has reached ${formatMinorRounded(now[last] ?? 0)}; ${previousLabel} finished at ${formatMinorRounded(then[then.length - 1] ?? 0)}.`}
          onPointerLeave={() => setActive(null)}
        >
          <defs>
            <linearGradient id={`${id}-fill`} x1="0" y1="0" x2="0" y2="1">
              <stop offset="0%" stopColor={ACCENT.primary} stopOpacity={0.3} />
              <stop offset="100%" stopColor={ACCENT.primary} stopOpacity={0} />
            </linearGradient>
          </defs>

          {ticks.map((tick) => (
            <g key={tick}>
              <line
                x1={LEFT}
                x2={W - RIGHT}
                y1={y(tick)}
                y2={y(tick)}
                stroke={ink(7)}
                strokeWidth={1}
              />
              <text
                x={LEFT - 12}
                y={y(tick) + 3.5}
                textAnchor="end"
                fill="var(--sky-ink-muted)"
                className="text-[10px]"
                style={{ fontVariantNumeric: "tabular-nums" }}
              >
                {formatCompact(tick)}
              </text>
            </g>
          ))}

          <motion.path
            d={path(then)}
            fill="none"
            stroke={ink(26)}
            strokeWidth={2}
            strokeDasharray="4 5"
            strokeLinecap="round"
            initial={{ pathLength: 0 }}
            whileInView={{ pathLength: 1 }}
            viewport={viewportOnce}
            transition={{ duration: 1.1, ease: easeOutExpo }}
          />

          <motion.path
            d={`${nowPath} L${x(last)} ${y(0)} L${x(0)} ${y(0)} Z`}
            fill={`url(#${id}-fill)`}
            initial={{ opacity: 0 }}
            whileInView={{ opacity: 1 }}
            viewport={viewportOnce}
            transition={{ duration: 0.9, delay: 0.45, ease: easeOutExpo }}
          />

          <motion.path
            d={`M${x(last)} ${y(now[last] ?? 0)} L${x(span - 1)} ${y(projected)}`}
            fill="none"
            stroke={ACCENT.primary}
            strokeOpacity={0.4}
            strokeWidth={2}
            strokeDasharray="2 5"
            strokeLinecap="round"
            initial={{ pathLength: 0 }}
            whileInView={{ pathLength: 1 }}
            viewport={viewportOnce}
            transition={{ duration: 0.7, delay: 1, ease: easeOutExpo }}
          />

          <motion.path
            d={nowPath}
            fill="none"
            stroke={ACCENT.primary}
            strokeWidth={2.5}
            strokeLinecap="round"
            strokeLinejoin="round"
            initial={{ pathLength: 0 }}
            whileInView={{ pathLength: 1 }}
            viewport={viewportOnce}
            transition={{ duration: 1.4, delay: 0.15, ease: easeOutExpo }}
          />

          {active !== null ? (
            <line
              x1={x(active)}
              x2={x(active)}
              y1={TOP}
              y2={H - BOTTOM}
              stroke={ink(22)}
              strokeWidth={1}
            />
          ) : null}

          <circle
            cx={x(last)}
            cy={y(now[last] ?? 0)}
            r={4.5}
            fill={ACCENT.primary}
          />
          <circle
            cx={x(span - 1)}
            cy={y(projected)}
            r={3.5}
            fill="none"
            stroke={ACCENT.primary}
            strokeOpacity={0.55}
            strokeWidth={2}
          />

          {Array.from({ length: span }, (_, index) => (
            <rect
              key={index}
              x={x(index) - (W - LEFT - RIGHT) / span / 2}
              y={TOP}
              width={(W - LEFT - RIGHT) / span}
              height={H - TOP - BOTTOM}
              fill="transparent"
              onPointerEnter={() => setActive(index)}
            />
          ))}
        </svg>

        <div className="pointer-events-none absolute inset-x-0 -top-6 flex justify-center">
          <span
            className={cn(
              "rounded-full bg-white/12 px-3 py-1 text-xs transition-opacity duration-150",
              active === null ? "opacity-0" : "opacity-100",
            )}
          >
            <span className="tabular">
              {formatMinorRounded(now[active ?? 0] ?? 0)}
            </span>
            <span className="text-ink-muted">
              {" · "}
              {previousLabel}{" "}
              <span className="tabular">
                {formatMinorRounded(then[active ?? 0] ?? 0)}
              </span>
            </span>
          </span>
        </div>
      </div>

      <figcaption className="flex flex-wrap gap-4 text-xs text-ink-muted">
        <span className="flex items-center gap-1.5">
          <i
            className="h-[3px] w-4 rounded-full"
            style={{ backgroundColor: ACCENT.primary }}
          />
          {currentLabel}
        </span>
        <span className="flex items-center gap-1.5">
          <i
            className="h-[3px] w-4 rounded-full"
            style={{ backgroundColor: ink(26) }}
          />
          {previousLabel}
        </span>
      </figcaption>
    </figure>
  );
}
