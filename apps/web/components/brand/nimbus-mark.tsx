"use client";

import { useId } from "react";

import { cn } from "@/lib/utils";

const PULSE = "M3 17 H8.5 L10.5 20.5 L14 6.5 L17.5 25 L20.5 13.5 L22.5 17 H29";

export function NimbusMark({
  className,
  animated = true,
}: {
  className?: string;
  animated?: boolean;
}) {
  const id = useId();
  const mask = `${id}-mask`;
  const soften = `${id}-soften`;

  return (
    <svg
      viewBox="0 0 32 32"
      className={cn("size-6 shrink-0", className)}
      role="img"
      aria-label="Nimbus"
    >
      <defs>
        <mask id={mask}>
          <path
            d={PULSE}
            fill="none"
            stroke="#fff"
            strokeWidth="2.6"
            strokeLinecap="round"
            strokeLinejoin="round"
          />
        </mask>
        <filter id={soften} x="-50%" y="-50%" width="200%" height="200%">
          <feGaussianBlur stdDeviation="2.2" />
        </filter>
      </defs>

      <path
        d={PULSE}
        fill="none"
        stroke="currentColor"
        strokeWidth="3.4"
        strokeLinecap="round"
        strokeLinejoin="round"
        opacity="0.22"
        filter={`url(#${soften})`}
      />
      <path
        d={PULSE}
        fill="none"
        stroke="currentColor"
        strokeWidth="2.6"
        strokeLinecap="round"
        strokeLinejoin="round"
        opacity="0.9"
      />

      {animated ? (
        <g mask={`url(#${mask})`}>
          <g className="animate-pulse-sheen">
            <ellipse
              cx="0"
              cy="16"
              rx="5"
              ry="18"
              fill="var(--glass-sheen, rgb(255 255 255 / 0.4))"
              filter={`url(#${soften})`}
            />
          </g>
        </g>
      ) : null}
    </svg>
  );
}
