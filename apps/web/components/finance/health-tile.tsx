import { EnvelopeSimpleIcon } from "@phosphor-icons/react/dist/ssr";

import { Tile } from "@/components/finance/tile";
import { ACCENT } from "@/lib/finance/palette";
import { formatCount } from "@/lib/finance/money";
import { relativeTime } from "@/lib/finance/range";
import type { Account, Health } from "@/lib/finance/schema";

const QUIET_AFTER_DAYS = 3;

export function HealthTile({
  health,
  account,
}: {
  health: Health;
  account: Account;
}) {
  const pending = health.unmatched + health.failed + health.pending;
  const quiet = health.quiet_days >= QUIET_AFTER_DAYS;
  const read = health.total > 0 ? health.parsed / health.total : 1;

  const headline = quiet
    ? `${health.quiet_days} silent days from your bank.`
    : pending > 0
      ? `${formatCount(pending)} mails she couldn't read.`
      : "Caught up. Nothing pending.";

  const body = quiet
    ? "This month may be short until the alerts start again."
    : pending > 0
      ? "Everything else is counted. Add a rule and replay them."
      : `Last look, ${account.last_synced_at ? relativeTime(account.last_synced_at) : "just now"}.`;

  const tint = quiet || pending > 0 ? ACCENT.warm : ACCENT.positive;

  return (
    <Tile
      icon={EnvelopeSimpleIcon}
      tint={tint}
      label="Mailbox"
      headline={headline}
      body={body}
      footer={
        <>
          <span className="truncate">{account.email}</span>
          <span className="tabular shrink-0">
            {Math.round(read * 100)}% read
          </span>
        </>
      }
    >
      <div className="flex flex-col gap-2">
        <div className="h-1.5 overflow-hidden rounded-full bg-white/12">
          <div
            className="h-full rounded-full transition-[width] duration-700"
            style={{
              width: `${Math.max(2, read * 100)}%`,
              backgroundColor: tint,
            }}
          />
        </div>
        <p className="tabular text-xs text-ink-muted">
          {formatCount(health.parsed)} of {formatCount(health.total)} parsed
        </p>
      </div>
    </Tile>
  );
}
