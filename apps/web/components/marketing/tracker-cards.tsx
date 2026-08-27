"use client";

import { CalendarBlankIcon, HeartbeatIcon, WalletIcon } from "@phosphor-icons/react";

import { RingMeter } from "@/components/data/ring-meter";
import { Sparkline } from "@/components/data/sparkline";
import { TimelineStrip, type TimelineBlock } from "@/components/data/timeline-strip";
import { Reveal } from "@/components/motion/reveal";
import { Words } from "@/components/motion/words";
import { Glass } from "@/components/surfaces/glass";
import { TRACKER_COPY } from "@/lib/copy/hero";

const SPEND = [1200, 860, 1480, 940, 1720, 1080, 1340, 760, 1560, 1120];

const WEEK: TimelineBlock[] = [
  { label: "Gym", start: 7, end: 8, tone: "exercise" },
  { label: "1:1", start: 11, end: 11.5, tone: "meeting" },
  { label: "Focus", start: 14, end: 17, tone: "focus" },
];

const ICONS = [WalletIcon, HeartbeatIcon, CalendarBlankIcon];

export function TrackerCards() {
  return (
    <section id="trackers" className="relative px-6 py-24 sm:py-32">
      <div className="mx-auto flex max-w-6xl flex-col gap-14">
        <Reveal className="flex max-w-2xl flex-col gap-4">
          <span className="text-xs tracking-[0.2em] text-ink-muted uppercase">Three trackers</span>
          <h2 className="text-3xl font-medium tracking-tight text-balance sm:text-5xl">
            <Words text="Money, body, hours. Nothing else to fill in." />
          </h2>
        </Reveal>

        <div className="grid gap-5 lg:grid-cols-3">
          {TRACKER_COPY.map((tracker, index) => {
            const Icon = ICONS[index];

            return (
              <Reveal key={tracker.id} delay={index * 0.09}>
                <Glass variant="card" className="flex h-full flex-col gap-5 p-7">
                  <span className="flex size-11 items-center justify-center rounded-2xl bg-white/14">
                    <Icon className="size-5" />
                  </span>

                  <div className="flex flex-col gap-2">
                    <span className="text-xs tracking-[0.18em] text-ink-muted uppercase">
                      {tracker.label}
                    </span>
                    <h3 className="text-xl font-medium tracking-tight">{tracker.headline}</h3>
                    <p className="text-sm leading-relaxed text-ink-muted">{tracker.body}</p>
                  </div>

                  <div className="mt-auto pt-2">
                    {index === 0 ? (
                      <div className="text-sky-300">
                        <Sparkline values={SPEND} height={64} />
                      </div>
                    ) : null}
                    {index === 1 ? (
                      <div className="flex justify-center">
                        <RingMeter
                          size={112}
                          rings={[
                            { label: "Move", value: 0.78, color: "rgb(52 211 153)" },
                            { label: "Exercise", value: 0.55, color: "rgb(56 189 248)" },
                            { label: "Stand", value: 0.88, color: "rgb(196 181 253)" },
                          ]}
                        />
                      </div>
                    ) : null}
                    {index === 2 ? <TimelineStrip blocks={WEEK} /> : null}
                  </div>
                </Glass>
              </Reveal>
            );
          })}
        </div>
      </div>
    </section>
  );
}
