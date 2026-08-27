"use client";

import Link from "next/link";
import { ArrowRightIcon } from "@phosphor-icons/react";

import { Reveal } from "@/components/motion/reveal";
import { Words } from "@/components/motion/words";
import { Glass } from "@/components/surfaces/glass";
import { Button } from "@/components/ui/button";
import { useSky } from "@/components/sky/sky-provider";

export function Cta() {
  const { state } = useSky();

  return (
    <section className="px-6 py-28 sm:py-36">
      <Reveal className="mx-auto w-full max-w-3xl">
        <Glass variant="panel" elevation="floating" className="px-8 py-14 text-center sm:px-14 sm:py-20">
          <h2 className="text-3xl font-medium tracking-tight text-balance sm:text-5xl">
            <Words text="Tomorrow is already forming." />
          </h2>
          <p className="mx-auto mt-5 max-w-md text-base leading-relaxed text-balance text-ink-muted">
            Start today and Nimbus has something to show you by tonight. It is currently{" "}
            {Math.round(state.temperatureC)}° in {state.place.name}, for whatever that is worth.
          </p>
          <div className="mt-9 flex justify-center">
            <Button
              render={<Link href="/auth/signin" />}
              nativeButton={false}
              size="lg"
              className="group h-12 rounded-full px-8 text-[0.95rem]"
            >
              Get started
              <ArrowRightIcon
                data-icon="inline-end"
                className="transition-transform duration-300 group-hover:translate-x-1"
              />
            </Button>
          </div>
        </Glass>
      </Reveal>
    </section>
  );
}
