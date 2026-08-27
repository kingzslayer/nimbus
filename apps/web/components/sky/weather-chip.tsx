"use client";

import { useEffect, useState } from "react";
import {
  CloudFogIcon,
  CloudIcon,
  CloudLightningIcon,
  CloudRainIcon,
  CloudSnowIcon,
  CloudSunIcon,
  DropIcon,
  MoonStarsIcon,
  SunIcon,
} from "@phosphor-icons/react";

import { localTimeIn } from "@/lib/sky/sun";
import type { SkyCondition } from "@/lib/sky/state";
import { cn } from "@/lib/utils";
import { LocationDialog } from "./location-dialog";
import { useSky } from "./sky-provider";

const CONDITION_LABEL: Record<SkyCondition, string> = {
  clear: "Clear",
  partly: "Mostly clear",
  cloudy: "Cloudy",
  overcast: "Overcast",
  fog: "Fog",
  drizzle: "Drizzle",
  rain: "Rain",
  thunder: "Thunderstorm",
  snow: "Snow",
};

const CONDITION_ICON: Record<SkyCondition, React.ComponentType<{ className?: string }>> = {
  clear: SunIcon,
  partly: CloudSunIcon,
  cloudy: CloudIcon,
  overcast: CloudIcon,
  fog: CloudFogIcon,
  drizzle: DropIcon,
  rain: CloudRainIcon,
  thunder: CloudLightningIcon,
  snow: CloudSnowIcon,
};

export function WeatherChip({ className }: { className?: string }) {
  const { state, isPinned } = useSky();
  const [open, setOpen] = useState(false);
  const [time, setTime] = useState<string | null>(null);

  useEffect(() => {
    const tick = () => setTime(localTimeIn(state.place.timezone));
    tick();
    const timer = setInterval(tick, 30000);
    return () => clearInterval(timer);
  }, [state.place.timezone]);

  const Icon = state.phase === "night" && state.condition === "clear" ? MoonStarsIcon : CONDITION_ICON[state.condition];

  return (
    <>
      <button
        type="button"
        onClick={() => setOpen(true)}
        className={cn(
          "glass-surface group inline-flex items-center gap-2.5 rounded-full border py-2 pr-4 pl-3.5 text-ink",
          "text-sm transition-transform duration-300 hover:scale-[1.03] active:scale-100",
          className,
        )}
      >
        <Icon className="size-4 shrink-0 opacity-90" />
        <span className="font-medium">{state.place.name}</span>
        <span aria-hidden className="opacity-40">
          ·
        </span>
        <span className="tabular">{Math.round(state.temperatureC)}°</span>
        <span aria-hidden className="opacity-40">
          ·
        </span>
        <span className="text-ink-muted">{CONDITION_LABEL[state.condition]}</span>
        {time ? (
          <>
            <span aria-hidden className="opacity-40">
              ·
            </span>
            <span className="tabular text-ink-muted">{time}</span>
          </>
        ) : null}
        {!isPinned ? (
          <span className="ml-1 hidden rounded-full bg-white/15 px-2 py-0.5 text-[0.65rem] tracking-wide uppercase opacity-80 sm:inline">
            not you
          </span>
        ) : null}
      </button>

      <LocationDialog open={open} onOpenChange={setOpen} />
    </>
  );
}
