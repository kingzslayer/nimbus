"use client";

import { motion } from "motion/react";

import { ACCENT } from "@/lib/finance/palette";
import { easeOutExpo, viewportOnce } from "@/lib/motion";
import { formatCompact } from "@/lib/finance/money";
import { cn } from "@/lib/utils";

export type DeltaRow = { label: string; delta: number };

export function DeltaBars({
  rows,
  className,
}: {
  rows: DeltaRow[];
  className?: string;
}) {
  if (rows.length === 0) {
    return null;
  }

  const max = Math.max(...rows.map((row) => Math.abs(row.delta)), 1);

  return (
    <figure className={cn("flex flex-col gap-4", className)}>
      <ol className="flex flex-col gap-3">
        {rows.map((row, index) => {
          const up = row.delta > 0;

          return (
            <li
              key={row.label}
              className="grid grid-cols-[6.5rem_1fr_4.5rem] items-center gap-3"
            >
              <span className="truncate text-right text-sm capitalize">
                {row.label}
              </span>

              <div className="relative flex h-2.5 items-center">
                <span className="absolute inset-y-0 left-1/2 w-px -translate-x-1/2 bg-white/12" />
                <motion.span
                  className={cn(
                    "absolute h-2.5 rounded-full",
                    up ? "left-1/2" : "right-1/2",
                  )}
                  style={{
                    backgroundColor: up ? ACCENT.warm : ACCENT.positive,
                  }}
                  initial={{ width: 0 }}
                  whileInView={{
                    width: `${Math.max(3, (Math.abs(row.delta) / max) * 50)}%`,
                  }}
                  viewport={viewportOnce}
                  transition={{
                    duration: 0.7,
                    delay: 0.1 + index * 0.07,
                    ease: easeOutExpo,
                  }}
                />
              </div>

              <span
                className="tabular text-xs"
                style={{ color: up ? ACCENT.warm : ACCENT.positive }}
              >
                {up ? "+" : "−"}
                {formatCompact(Math.abs(row.delta))}
              </span>
            </li>
          );
        })}
      </ol>

      <figcaption className="flex flex-wrap gap-4 text-xs text-ink-muted">
        <span className="flex items-center gap-1.5">
          <i
            className="size-2 rounded-full"
            style={{ backgroundColor: ACCENT.warm }}
          />
          Spent more
        </span>
        <span className="flex items-center gap-1.5">
          <i
            className="size-2 rounded-full"
            style={{ backgroundColor: ACCENT.positive }}
          />
          Spent less
        </span>
      </figcaption>
    </figure>
  );
}
