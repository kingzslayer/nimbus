"use client";

import { motion } from "motion/react";

import { easeOutExpo, viewportOnce } from "@/lib/motion";
import { cn } from "@/lib/utils";

type Ring = {
  label: string;
  value: number;
  color: string;
};

export function RingMeter({
  rings,
  size = 132,
  className,
}: {
  rings: Ring[];
  size?: number;
  className?: string;
}) {
  const stroke = 11;
  const gap = 5;
  const center = size / 2;

  return (
    <div className={cn("relative shrink-0", className)} style={{ width: size, height: size }}>
      <svg viewBox={`0 0 ${size} ${size}`} className="size-full -rotate-90" aria-hidden>
        {rings.map((ring, index) => {
          const radius = center - stroke / 2 - index * (stroke + gap);
          const circumference = 2 * Math.PI * radius;

          return (
            <g key={ring.label}>
              <circle
                cx={center}
                cy={center}
                r={radius}
                fill="none"
                stroke="currentColor"
                strokeWidth={stroke}
                strokeOpacity={0.14}
              />
              <motion.circle
                cx={center}
                cy={center}
                r={radius}
                fill="none"
                stroke={ring.color}
                strokeWidth={stroke}
                strokeLinecap="round"
                strokeDasharray={circumference}
                initial={{ strokeDashoffset: circumference }}
                whileInView={{ strokeDashoffset: circumference * (1 - Math.min(1, ring.value)) }}
                viewport={viewportOnce}
                transition={{ duration: 1.5, delay: index * 0.14, ease: easeOutExpo }}
              />
            </g>
          );
        })}
      </svg>
    </div>
  );
}
