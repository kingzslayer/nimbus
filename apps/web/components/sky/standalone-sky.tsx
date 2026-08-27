"use client";

import { useMemo } from "react";

import { DEFAULT_CITY } from "@/lib/sky/cities";
import { synthesizeSkyState, type SkyCondition, type SkyPhase } from "@/lib/sky/state";
import { cn } from "@/lib/utils";
import { Sky } from "./sky";
import { SkyProvider } from "./sky-provider";
import { SkyVars } from "./sky-vars";

export function StandaloneSky({
  phase = "dusk",
  condition = "cloudy",
  className,
  children,
}: {
  phase?: SkyPhase;
  condition?: SkyCondition;
  className?: string;
  children: React.ReactNode;
}) {
  const state = useMemo(
    () => synthesizeSkyState(phase, condition, DEFAULT_CITY),
    [phase, condition],
  );

  return (
    <SkyProvider initialState={state}>
      <SkyVars state={state} />
      <main className={cn("relative flex flex-1 items-center justify-center p-6 text-ink", className)}>
        <Sky />
        {children}
      </main>
    </SkyProvider>
  );
}
