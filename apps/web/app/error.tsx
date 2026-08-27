"use client";

import { ArrowClockwiseIcon } from "@phosphor-icons/react";

import { StandaloneSky } from "@/components/sky/standalone-sky";
import { Glass } from "@/components/surfaces/glass";
import { Button } from "@/components/ui/button";

export default function Error({ reset }: { error: Error & { digest?: string }; reset: () => void }) {
  return (
    <StandaloneSky phase="dusk" condition="thunder">
      <Glass variant="panel" elevation="floating" className="animate-rise w-full max-w-md p-10 text-center">
        <p className="text-sm text-ink-muted">Something went wrong</p>
        <h1 className="mt-3 text-3xl font-medium tracking-tight text-balance">
          A bit of weather on our end.
        </h1>
        <p className="mt-4 text-sm leading-relaxed text-ink-muted">
          Nothing you tracked was affected. Give it another go — it usually passes.
        </p>
        <Button onClick={reset} size="lg" className="group mt-8 h-11 rounded-full px-6">
          <ArrowClockwiseIcon
            data-icon="inline-start"
            className="transition-transform duration-500 group-hover:rotate-180"
          />
          Try again
        </Button>
      </Glass>
    </StandaloneSky>
  );
}
