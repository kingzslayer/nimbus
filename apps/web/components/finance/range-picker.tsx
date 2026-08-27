"use client";

import { useRouter, useSearchParams } from "next/navigation";
import { useTransition } from "react";

import { DEFAULT_RANGE, RANGES, type RangeKey } from "@/lib/finance/range";
import { cn } from "@/lib/utils";

export function RangePicker({ active }: { active: RangeKey }) {
  const router = useRouter();
  const params = useSearchParams();
  const [pending, startTransition] = useTransition();

  function pick(key: RangeKey) {
    const next = new URLSearchParams(params.toString());

    if (key === DEFAULT_RANGE) {
      next.delete("range");
    } else {
      next.set("range", key);
    }

    const query = next.toString();
    startTransition(() =>
      router.push(query ? `/finance?${query}` : "/finance", { scroll: false }),
    );
  }

  return (
    <div
      role="group"
      aria-label="Time range"
      className={cn(
        "flex items-center gap-0.5 rounded-full bg-white/[0.06] p-0.5 transition-opacity",
        pending && "opacity-60",
      )}
    >
      {RANGES.map((range) => (
        <button
          key={range.key}
          type="button"
          onClick={() => pick(range.key)}
          aria-pressed={active === range.key}
          className={cn(
            "rounded-full px-3 py-1 text-xs whitespace-nowrap transition-colors",
            active === range.key
              ? "bg-white/16 text-ink"
              : "text-ink-muted hover:text-ink",
          )}
        >
          {range.label}
        </button>
      ))}
    </div>
  );
}
