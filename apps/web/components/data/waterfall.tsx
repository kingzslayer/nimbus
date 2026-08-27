"use client";

import { motion } from "motion/react";

import { ACCENT, ink } from "@/lib/finance/palette";
import { easeOutExpo, viewportOnce } from "@/lib/motion";
import { formatCompact, formatMinorRounded } from "@/lib/finance/money";
import { cn } from "@/lib/utils";

export function Waterfall({
  inMinor,
  outMinor,
  className,
}: {
  inMinor: number;
  outMinor: number;
  className?: string;
}) {
  const net = inMinor - outMinor;
  const ceiling = Math.max(inMinor, outMinor, Math.abs(net), 1);

  const bars = [
    { label: "Came in", value: inMinor, color: ACCENT.positive, sign: "+" },
    { label: "Went out", value: outMinor, color: ACCENT.warm, sign: "−" },
    {
      label: net < 0 ? "Short" : "Left",
      value: Math.abs(net),
      color: ink(38),
      sign: net < 0 ? "−" : "",
    },
  ];

  return (
    <figure
      className={cn("flex flex-col gap-3", className)}
      role="img"
      aria-label={`${formatMinorRounded(inMinor)} in, ${formatMinorRounded(outMinor)} out, leaving ${formatMinorRounded(net)}.`}
    >
      {bars.map((bar, index) => (
        <div key={bar.label} className="flex flex-col gap-1.5">
          <div className="flex items-baseline justify-between gap-3">
            <span className="text-xs text-ink-muted">{bar.label}</span>
            <span className="tabular text-sm">
              {bar.sign}
              {formatCompact(bar.value)}
            </span>
          </div>
          <div className="h-2 overflow-hidden rounded-full bg-white/8">
            <motion.div
              className="h-full rounded-full"
              style={{ backgroundColor: bar.color }}
              initial={{ width: 0 }}
              whileInView={{
                width: `${Math.max(2, (bar.value / ceiling) * 100)}%`,
              }}
              viewport={viewportOnce}
              transition={{
                duration: 0.75,
                delay: 0.12 + index * 0.1,
                ease: easeOutExpo,
              }}
            />
          </div>
        </div>
      ))}
    </figure>
  );
}
