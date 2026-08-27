"use client";

import { TrendDownIcon, TrendUpIcon } from "@phosphor-icons/react";

import { CountUp } from "@/components/motion/count-up";
import { cn } from "@/lib/utils";

export function StatTile({
  label,
  value,
  prefix,
  suffix,
  decimals = 0,
  delta,
  deltaLabel = "vs last week",
  upIsGood = true,
  className,
}: {
  label: string;
  value: number;
  prefix?: string;
  suffix?: string;
  decimals?: number;
  delta?: number;
  deltaLabel?: string;
  upIsGood?: boolean;
  className?: string;
}) {
  const positive = (delta ?? 0) >= 0;
  const good = positive === upIsGood;

  return (
    <div className={cn("flex flex-col gap-1", className)}>
      <span className="text-xs tracking-wide text-ink-muted uppercase">{label}</span>
      <span className="text-3xl leading-none font-medium tracking-tight">
        <CountUp to={value} prefix={prefix} suffix={suffix} decimals={decimals} />
      </span>
      {delta !== undefined ? (
        <span
          className={cn(
            "inline-flex items-center gap-1 text-xs",
            good ? "text-positive" : "text-danger",
          )}
        >
          {positive ? <TrendUpIcon className="size-3.5" /> : <TrendDownIcon className="size-3.5" />}
          <span className="tabular">
            {positive ? "+" : ""}
            {delta}%
          </span>
          <span className="text-ink-muted">{deltaLabel}</span>
        </span>
      ) : null}
    </div>
  );
}
