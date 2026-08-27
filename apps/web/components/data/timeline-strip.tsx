"use client";

import { motion } from "motion/react";

import { spring, staggerParent, viewportOnce } from "@/lib/motion";
import { cn } from "@/lib/utils";

export type TimelineBlock = {
  label: string;
  start: number;
  end: number;
  tone: "meeting" | "exercise" | "focus" | "personal";
};

const TONE_CLASS: Record<TimelineBlock["tone"], string> = {
  meeting: "bg-sky-400/70",
  exercise: "bg-emerald-400/70",
  focus: "bg-violet-400/70",
  personal: "bg-amber-400/70",
};

export function TimelineStrip({
  blocks,
  dayStart = 6,
  dayEnd = 23,
  className,
}: {
  blocks: TimelineBlock[];
  dayStart?: number;
  dayEnd?: number;
  className?: string;
}) {
  const span = dayEnd - dayStart;

  return (
    <motion.div
      initial="hidden"
      whileInView="visible"
      viewport={viewportOnce}
      variants={staggerParent(0.08, 0.2)}
      className={cn("flex flex-col gap-2", className)}
    >
      {blocks.map((block) => {
        const left = ((block.start - dayStart) / span) * 100;
        const width = ((block.end - block.start) / span) * 100;

        return (
          <div key={block.label} className="flex items-center gap-3">
            <span className="tabular w-11 shrink-0 text-[0.7rem] text-ink-muted">
              {String(Math.floor(block.start)).padStart(2, "0")}:
              {String(Math.round((block.start % 1) * 60)).padStart(2, "0")}
            </span>
            <div className="relative h-6 flex-1 overflow-hidden rounded-full bg-white/10">
              <motion.div
                variants={{
                  hidden: { scaleX: 0, opacity: 0 },
                  visible: { scaleX: 1, opacity: 1 },
                }}
                transition={spring.gentle}
                style={{ left: `${left}%`, width: `${width}%`, transformOrigin: "left" }}
                className={cn(
                  "absolute inset-y-0 flex items-center rounded-full px-2.5 text-[0.7rem] font-medium text-white/95",
                  TONE_CLASS[block.tone],
                )}
              >
                <span className="truncate">{block.label}</span>
              </motion.div>
            </div>
          </div>
        );
      })}
    </motion.div>
  );
}
