import { ArrowsClockwiseIcon } from "@phosphor-icons/react/dist/ssr";

import { Tile } from "@/components/finance/tile";
import { ACCENT } from "@/lib/finance/palette";
import { formatCompact, formatMinorRounded } from "@/lib/finance/money";
import { dayLabel } from "@/lib/finance/range";
import type { Recurring } from "@/lib/finance/schema";

export function RecurringTile({ items }: { items: Recurring[] }) {
  if (items.length === 0) {
    return null;
  }

  const monthly = items.reduce((total, item) => total + item.amount_minor, 0);
  const yearly = items.reduce((total, item) => total + item.yearly_minor, 0);

  return (
    <Tile
      icon={ArrowsClockwiseIcon}
      tint={ACCENT.primary}
      label="Every month"
      headline={`${formatMinorRounded(monthly)} leaves on its own.`}
      body={`${items.length} payments repeat like clockwork — ${formatCompact(yearly)} a year.`}
      footer={
        <>
          <span>Next up</span>
          <span className="shrink-0">{dayLabel(items[0].next_at)}</span>
        </>
      }
    >
      <ol className="flex flex-col gap-2.5">
        {items.slice(0, 5).map((item) => (
          <li
            key={item.label}
            className="flex items-baseline justify-between gap-3"
          >
            <span className="min-w-0 truncate text-sm">{item.label}</span>
            <span className="flex shrink-0 items-baseline gap-2">
              <span className="text-xs text-ink-muted">
                {dayLabel(item.next_at)}
              </span>
              <span className="tabular text-sm">
                {formatMinorRounded(item.amount_minor)}
              </span>
            </span>
          </li>
        ))}
      </ol>
    </Tile>
  );
}
