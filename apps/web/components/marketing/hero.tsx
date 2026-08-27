"use client";

import Link from "next/link";
import { AnimatePresence, motion } from "motion/react";
import { ArrowRightIcon } from "@phosphor-icons/react";

import { PointerTilt } from "@/components/motion/parallax";
import { Words } from "@/components/motion/words";
import { WeatherChip } from "@/components/sky/weather-chip";
import { useSky } from "@/components/sky/sky-provider";
import { Button } from "@/components/ui/button";
import { pickHeroCopy } from "@/lib/copy/hero";
import { easeOutExpo, spring } from "@/lib/motion";
import { AppPreview } from "./app-preview";

export function Hero({ seed }: { seed: number }) {
  const { state } = useSky();
  const copy = pickHeroCopy(state, seed);

  return (
    <section className="relative flex min-h-[100svh] flex-col items-center justify-center px-6 pt-28 pb-16">
      <div className="flex w-full max-w-3xl flex-col items-center gap-7 text-center">
        <motion.div
          initial={{ opacity: 0, y: -10 }}
          animate={{ opacity: 1, y: 0 }}
          transition={{ duration: 0.7, delay: 0.35, ease: easeOutExpo }}
        >
          <WeatherChip />
        </motion.div>

        <AnimatePresence mode="wait">
          <motion.h1
            key={copy.h1}
            initial={{ opacity: 0 }}
            animate={{ opacity: 1 }}
            exit={{ opacity: 0, y: -8, filter: "blur(6px)" }}
            transition={spring.gentle}
            className="text-[2.6rem] leading-[1.05] font-medium tracking-tight text-balance sm:text-6xl lg:text-7xl"
          >
            <Words text={copy.h1} />
          </motion.h1>
        </AnimatePresence>

        <AnimatePresence mode="wait">
          <motion.p
            key={copy.sub}
            initial={{ opacity: 0, y: 12, filter: "blur(6px)" }}
            animate={{ opacity: 1, y: 0, filter: "blur(0px)" }}
            exit={{ opacity: 0, filter: "blur(6px)" }}
            transition={{ ...spring.gentle, delay: 0.15 }}
            className="max-w-xl text-base leading-relaxed text-balance text-ink-muted sm:text-lg"
          >
            {copy.sub}
          </motion.p>
        </AnimatePresence>

        <motion.div
          initial={{ opacity: 0, y: 16 }}
          animate={{ opacity: 1, y: 0 }}
          transition={{ duration: 0.8, delay: 0.5, ease: easeOutExpo }}
          className="flex items-center justify-center"
        >
          <Button
            render={<Link href="/auth/signin" />}
            nativeButton={false}
            size="lg"
            className="group h-12 rounded-full px-7 text-[0.95rem]"
          >
            {copy.cta}
            <ArrowRightIcon
              data-icon="inline-end"
              className="transition-transform duration-300 group-hover:translate-x-1"
            />
          </Button>
        </motion.div>
      </div>

      <motion.div
        initial={{ opacity: 0, y: 60, scale: 0.96 }}
        animate={{ opacity: 1, y: 0, scale: 1 }}
        transition={{ duration: 1.2, delay: 0.65, ease: easeOutExpo }}
        className="mt-16 w-full max-w-4xl [perspective:1600px] sm:mt-20"
      >
        <PointerTilt strength={6}>
          <AppPreview />
        </PointerTilt>
      </motion.div>
    </section>
  );
}
