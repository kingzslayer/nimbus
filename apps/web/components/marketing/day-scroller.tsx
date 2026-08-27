"use client";

import { useEffect, useRef, useState } from "react";
import { AnimatePresence, motion, useInView, useMotionValueEvent, useScroll } from "motion/react";

import { Glass } from "@/components/surfaces/glass";
import { useSky } from "@/components/sky/sky-provider";
import { spring } from "@/lib/motion";
import { synthesizeSkyState, type SkyPhase } from "@/lib/sky/state";
import { cn } from "@/lib/utils";

type Step = {
  phase: SkyPhase;
  time: string;
  title: string;
  body: string;
  stat: string;
  statLabel: string;
};

const STEPS: Step[] = [
  {
    phase: "dawn",
    time: "6:40 AM",
    title: "Run logged",
    body: "You didn't open anything. Nimbus picked it up anyway — before the sun cleared the roofline.",
    stat: "8.2 km",
    statLabel: "41 minutes",
  },
  {
    phase: "morning",
    time: "9:30 AM",
    title: "The day fills in",
    body: "Meetings land on the timeline as they happen. What overran, what got cancelled, what you did instead.",
    stat: "5 blocks",
    statLabel: "2 already done",
  },
  {
    phase: "day",
    time: "1:05 PM",
    title: "Lunch, counted",
    body: "Categorised, totalled, and quietly compared against the eleven lunches before it.",
    stat: "₹340",
    statLabel: "12% under usual",
  },
  {
    phase: "golden",
    time: "4:20 PM",
    title: "A gap she noticed",
    body: "Ninety minutes clear before your next block — because she is holding the whole day, not just the next hour.",
    stat: "90 min",
    statLabel: "free until 5:50",
  },
  {
    phase: "dusk",
    time: "7:15 PM",
    title: "The day adds up",
    body: "Down twelve percent on last week. No spreadsheet was opened at any point today.",
    stat: "₹2,140",
    statLabel: "spent today",
  },
  {
    phase: "night",
    time: "11:00 PM",
    title: "Closed out",
    body: "Rings closed, spend settled, tomorrow laid out. Ask her anything about today — she was there for all of it.",
    stat: "Done",
    statLabel: "nothing left for you",
  },
];

export function DayScroller() {
  const sectionRef = useRef<HTMLElement>(null);
  const { state, previewState } = useSky();
  const { scrollYProgress } = useScroll({ target: sectionRef, offset: ["start start", "end end"] });
  const inView = useInView(sectionRef, { amount: 0.15 });
  const [index, setIndex] = useState(0);

  useMotionValueEvent(scrollYProgress, "change", (value) => {
    const next = Math.min(STEPS.length - 1, Math.max(0, Math.floor(value * STEPS.length)));
    setIndex(next);
  });

  useEffect(() => {
    if (!inView) {
      previewState(null);
      return;
    }

    previewState(
      synthesizeSkyState(STEPS[index].phase, state.condition, state.place, state.temperatureC),
    );
  }, [inView, index, state.condition, state.place, state.temperatureC, previewState]);

  useEffect(() => () => previewState(null), [previewState]);

  const step = STEPS[index];

  return (
    <section id="day" ref={sectionRef} className="relative" style={{ height: `${STEPS.length * 90}vh` }}>
      <div className="sticky top-0 flex h-[100svh] items-center px-6">
        <div className="mx-auto grid w-full max-w-5xl gap-10 lg:grid-cols-[1fr_auto] lg:items-center">
          <div className="flex flex-col gap-6">
            <span className="text-xs tracking-[0.2em] text-ink-muted uppercase">One ordinary day</span>

            <AnimatePresence mode="wait">
              <motion.div
                key={step.title}
                initial={{ opacity: 0, y: 22, filter: "blur(8px)" }}
                animate={{ opacity: 1, y: 0, filter: "blur(0px)" }}
                exit={{ opacity: 0, y: -22, filter: "blur(8px)" }}
                transition={spring.gentle}
                className="flex flex-col gap-4"
              >
                <span className="tabular text-sm text-ink-muted">{step.time}</span>
                <h2 className="text-4xl font-medium tracking-tight text-balance sm:text-6xl">
                  {step.title}
                </h2>
                <p className="max-w-lg text-base leading-relaxed text-balance text-ink-muted sm:text-lg">
                  {step.body}
                </p>
              </motion.div>
            </AnimatePresence>

            <div className="mt-2 flex items-center gap-2">
              {STEPS.map((item, itemIndex) => (
                <span
                  key={item.phase}
                  className={cn(
                    "h-1 rounded-full transition-all duration-500",
                    itemIndex === index ? "w-8 bg-current opacity-90" : "w-3 bg-current opacity-30",
                  )}
                />
              ))}
            </div>
          </div>

          <AnimatePresence mode="wait">
            <motion.div
              key={step.stat}
              initial={{ opacity: 0, scale: 0.92, y: 18 }}
              animate={{ opacity: 1, scale: 1, y: 0 }}
              exit={{ opacity: 0, scale: 0.96, y: -12 }}
              transition={spring.gentle}
            >
              <Glass variant="panel" elevation="floating" className="px-10 py-9 text-center">
                <p className="tabular text-5xl leading-none font-medium tracking-tight sm:text-6xl">
                  {step.stat}
                </p>
                <p className="mt-3 text-sm text-ink-muted">{step.statLabel}</p>
              </Glass>
            </motion.div>
          </AnimatePresence>
        </div>
      </div>
    </section>
  );
}
