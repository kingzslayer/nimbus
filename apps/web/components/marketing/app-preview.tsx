"use client";

import { RingMeter } from "@/components/data/ring-meter";
import { Sparkline } from "@/components/data/sparkline";
import { StatTile } from "@/components/data/stat-tile";
import { TimelineStrip, type TimelineBlock } from "@/components/data/timeline-strip";
import { Glass } from "@/components/surfaces/glass";
import { useSky } from "@/components/sky/sky-provider";

const SPEND_SERIES = [820, 1140, 640, 1580, 980, 1320, 760, 1460, 1180, 1620, 940, 1240];

const BLOCKS: TimelineBlock[] = [
  { label: "Morning run", start: 6.5, end: 7.5, tone: "exercise" },
  { label: "Standup", start: 9.5, end: 10, tone: "meeting" },
  { label: "Deep work", start: 10.5, end: 13, tone: "focus" },
  { label: "Lunch · ₹340", start: 13, end: 14, tone: "personal" },
  { label: "Design review", start: 15, end: 16, tone: "meeting" },
];

const GREETING: Record<string, string> = {
  night: "Late one",
  dawn: "Early start",
  sunrise: "Good morning",
  morning: "Good morning",
  day: "Good afternoon",
  golden: "Good afternoon",
  sunset: "Good evening",
  dusk: "Good evening",
};

export function AppPreview() {
  const { state } = useSky();

  return (
    <Glass variant="panel" elevation="floating" className="p-5 sm:p-7">
      <div className="flex flex-col gap-5">
        <div className="flex items-baseline justify-between gap-4">
          <div>
            <p className="text-xl font-medium tracking-tight sm:text-2xl">
              {GREETING[state.phase] ?? "Hello"}, Praveen
            </p>
            <p className="mt-1 text-sm text-ink-muted">
              Three things moved today. Nothing needs you right now.
            </p>
          </div>
          <span className="tabular hidden rounded-full bg-white/12 px-3 py-1 text-xs text-ink-muted sm:block">
            {state.place.name}
          </span>
        </div>

        <div className="grid gap-4 sm:grid-cols-3">
          <Glass variant="inset" sheen={false} className="p-4">
            <StatTile label="Spent today" value={2140} prefix="₹" delta={-12} />
            <div className="mt-3 text-sky-300">
              <Sparkline values={SPEND_SERIES} height={48} />
            </div>
          </Glass>

          <Glass variant="inset" sheen={false} className="flex items-center gap-4 p-4">
            <RingMeter
              size={92}
              rings={[
                { label: "Move", value: 0.82, color: "rgb(52 211 153)" },
                { label: "Exercise", value: 0.64, color: "rgb(56 189 248)" },
                { label: "Stand", value: 0.91, color: "rgb(196 181 253)" },
              ]}
            />
            <div className="flex flex-col gap-1.5 text-sm">
              <span className="text-xs tracking-wide text-ink-muted uppercase">Today</span>
              <span className="tabular text-lg leading-none font-medium">8.2 km</span>
              <span className="text-xs text-ink-muted">Run · 41 min</span>
            </div>
          </Glass>

          <Glass variant="inset" sheen={false} className="p-4">
            <StatTile label="Scheduled" value={5} suffix=" blocks" />
            <p className="mt-3 text-xs leading-relaxed text-ink-muted">
              Next: Design review at 3:00 PM. You have a 90-minute gap before it.
            </p>
          </Glass>
        </div>

        <Glass variant="inset" sheen={false} className="p-4">
          <div className="mb-3 flex items-center justify-between">
            <span className="text-xs tracking-wide text-ink-muted uppercase">Your day</span>
            <span className="tabular text-xs text-ink-muted">06:00 — 23:00</span>
          </div>
          <TimelineStrip blocks={BLOCKS} />
        </Glass>
      </div>
    </Glass>
  );
}
