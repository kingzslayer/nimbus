"use client";

import { CountUp } from "@/components/motion/count-up";
import { Inset } from "@/components/finance/tile";
import { Glass } from "@/components/surfaces/glass";
import { ACCENT } from "@/lib/finance/palette";
import {
  basisToPercent,
  formatCompact,
  formatMinorRounded,
  toMajor,
} from "@/lib/finance/money";
import type { Summary } from "@/lib/finance/schema";

export function FinanceHero({
  summary,
  label,
}: {
  summary: Summary;
  label: string;
}) {
  const over = summary.projected_out_minor - summary.prev_out_minor;
  const delta = basisToPercent(summary.out_delta_basis);

  return (
    <Glass variant="card" className="h-full">
      <div className="flex h-full flex-col justify-between gap-8 p-5 sm:p-6">
        <div className="flex flex-col gap-2">
          <span className="text-[0.7rem] tracking-[0.16em] text-ink-muted uppercase">
            {label}
          </span>

          <h2
            className="text-[2.75rem] leading-none font-medium tracking-tight sm:text-[3.25rem] [&_.tabular]:font-sans [&_.tabular]:[font-variant-numeric:normal]"
            aria-label={`${toMajor(summary.out_minor)} rupees out`}
          >
            <CountUp to={toMajor(summary.out_minor)} prefix="₹" />
          </h2>

          <p className="text-sm text-ink-muted">
            out, against{" "}
            <span className="tabular text-ink">
              {formatMinorRounded(summary.in_minor)}
            </span>{" "}
            back in
          </p>
        </div>

        <div className="grid gap-2.5 sm:grid-cols-2">
          <Inset>
            <span className="text-[0.7rem] tracking-[0.14em] text-ink-muted uppercase">
              On track for
            </span>
            <span className="tabular text-xl leading-none font-medium">
              {formatCompact(summary.projected_out_minor)}
            </span>
            {summary.prev_out_minor > 0 ? (
              <span
                className="text-xs"
                style={{ color: over >= 0 ? ACCENT.warm : ACCENT.positive }}
              >
                {formatCompact(Math.abs(over))} {over >= 0 ? "over" : "under"}
              </span>
            ) : (
              <span className="text-xs text-ink-muted">
                by the end of this window
              </span>
            )}
          </Inset>

          <Inset>
            <span className="text-[0.7rem] tracking-[0.14em] text-ink-muted uppercase">
              Versus before
            </span>
            <span
              className="tabular text-xl leading-none font-medium"
              style={{ color: delta >= 0 ? ACCENT.warm : ACCENT.positive }}
            >
              {delta >= 0 ? "+" : ""}
              {delta}%
            </span>
            <span className="tabular text-xs text-ink-muted">
              {formatCompact(summary.prev_out_minor)} then
            </span>
          </Inset>
        </div>
      </div>
    </Glass>
  );
}
