import { WarningDiamondIcon } from "@phosphor-icons/react/dist/ssr";

import { Tile } from "@/components/finance/tile";
import { ACCENT } from "@/lib/finance/palette";
import { formatMinorRounded } from "@/lib/finance/money";
import { dayLabel } from "@/lib/finance/range";
import type { Outlier } from "@/lib/finance/schema";

export function OutliersTile({ items }: { items: Outlier[] }) {
  if (items.length === 0) {
    return null;
  }

  const biggest = items[0];
  const multiple =
    biggest.typical_minor > 0
      ? Math.round(biggest.amount_minor / biggest.typical_minor)
      : 0;

  return (
    <Tile
      icon={WarningDiamondIcon}
      tint={ACCENT.warm}
      label="Worth a look"
      headline={
        multiple > 1
          ? `${biggest.label} took ${multiple}× its usual.`
          : `${items.length} payments broke their pattern.`
      }
      body="Each one is judged against what that merchant normally takes from you."
      footer={
        <>
          <span>Against each merchant&apos;s own history</span>
          <span className="tabular shrink-0">{items.length}</span>
        </>
      }
    >
      <ol className="flex flex-col gap-2.5">
        {items.map((item) => (
          <li
            key={item.id}
            className="flex items-baseline justify-between gap-3"
          >
            <span className="flex min-w-0 flex-col">
              <span className="truncate text-sm">{item.label}</span>
              <span className="text-xs text-ink-muted">
                {dayLabel(item.occurred_at)} · usually{" "}
                {formatMinorRounded(item.typical_minor)}
              </span>
            </span>
            <span
              className="tabular shrink-0 text-sm"
              style={{ color: ACCENT.warm }}
            >
              {formatMinorRounded(item.amount_minor)}
            </span>
          </li>
        ))}
      </ol>
    </Tile>
  );
}
