import { StorefrontIcon } from "@phosphor-icons/react/dist/ssr";

import { Tile } from "@/components/finance/tile";
import { ACCENT } from "@/lib/finance/palette";
import { formatCount, formatMinorRounded } from "@/lib/finance/money";
import type { Group } from "@/lib/finance/schema";

export function MerchantBreakdown({ groups }: { groups: Group[] }) {
  if (groups.length === 0) {
    return null;
  }

  const max = Math.max(...groups.map((group) => group.total_minor), 1);
  const total = groups.reduce((sum, group) => sum + group.total_minor, 0);

  return (
    <Tile
      icon={StorefrontIcon}
      tint={ACCENT.primary}
      label="Where it went"
      headline={`${groups[0].label} took the most.`}
      body={`Your top ${groups.length} account for ${formatMinorRounded(total)} this month.`}
    >
      <ol className="flex flex-col gap-3">
        {groups.slice(0, 6).map((group) => (
          <li key={group.label} className="flex flex-col gap-1.5">
            <div className="flex items-baseline justify-between gap-3">
              <span className="min-w-0 truncate text-sm">{group.label}</span>
              <span className="tabular shrink-0 text-sm">
                {formatMinorRounded(group.total_minor)}
              </span>
            </div>
            <div className="flex items-center gap-2.5">
              <div className="h-1.5 flex-1 overflow-hidden rounded-full bg-white/10">
                <div
                  className="h-full rounded-full"
                  style={{
                    width: `${Math.max(3, (group.total_minor / max) * 100)}%`,
                    backgroundColor: ACCENT.primary,
                    opacity: 0.75,
                  }}
                />
              </div>
              <span className="tabular shrink-0 text-xs text-ink-muted">
                {formatCount(group.count)}×
              </span>
            </div>
          </li>
        ))}
      </ol>
    </Tile>
  );
}
