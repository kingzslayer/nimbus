import type { Metadata } from "next";
import {
  ChartLineUpIcon,
  ScalesIcon,
  SwapIcon,
} from "@phosphor-icons/react/dist/ssr";

import { DeltaBars } from "@/components/data/delta-bars";
import { PaceChart } from "@/components/data/pace-chart";
import { Waterfall } from "@/components/data/waterfall";
import { CallbackNotice } from "@/components/finance/callback-notice";
import { ConnectCard } from "@/components/finance/connect-card";
import { FinanceHero } from "@/components/finance/finance-hero";
import { HealthTile } from "@/components/finance/health-tile";
import { LooseEnds } from "@/components/finance/loose-ends";
import { MailboxDrawer } from "@/components/finance/mailbox-drawer";
import { RangePicker } from "@/components/finance/range-picker";
import { MerchantBreakdown } from "@/components/finance/merchant-breakdown";
import { OutliersTile } from "@/components/finance/outliers-tile";
import { RecurringTile } from "@/components/finance/recurring-tile";
import { SeenTwice } from "@/components/finance/seen-twice";
import { Tile } from "@/components/finance/tile";
import { TransactionList } from "@/components/finance/transaction-list";
import { Reveal } from "@/components/motion/reveal";
import { Glass } from "@/components/surfaces/glass";
import { formatMinorRounded } from "@/lib/finance/money";
import { ACCENT } from "@/lib/finance/palette";
import {
  DEFAULT_RANGE,
  isRangeKey,
  isoDate,
  precedingWindow,
  rangeLabel,
  resolveRange,
} from "@/lib/finance/range";
import {
  accountSchema,
  categorySchema,
  deltaSchema,
  groupSchema,
  healthSchema,
  impactSchema,
  messageSchema,
  outlierSchema,
  parsersSchema,
  recurringSchema,
  senderSchema,
  seriesPointSchema,
  summarySchema,
  transactionSchema,
} from "@/lib/finance/schema";
import { financeGet, financeList } from "@/lib/finance/server";

export const metadata: Metadata = { title: "Finance" };
export const dynamic = "force-dynamic";

function first(value: string | string[] | undefined): string | undefined {
  return Array.isArray(value) ? value[0] : value;
}

function windowDays(range: { from: string; to: string }): number {
  const from = new Date(`${range.from}T00:00:00`).getTime();
  const to = new Date(`${range.to}T00:00:00`).getTime();
  return Math.max(1, Math.round((to - from) / 86_400_000) + 1);
}

function dailyOut(
  points: { bucket: string; out_minor: number }[],
  from: string,
  days: number,
): number[] {
  const byDay = new Map(
    points.map((point) => [point.bucket.slice(0, 10), point.out_minor]),
  );
  const start = new Date(`${from}T00:00:00`);

  return Array.from({ length: Math.max(1, days) }, (_, index) => {
    const day = new Date(start);
    day.setDate(start.getDate() + index);
    return byDay.get(isoDate(day)) ?? 0;
  });
}

export default async function FinancePage({
  searchParams,
}: PageProps<"/finance">) {
  const params = await searchParams;
  const connected = first(params.connected);
  const failed = first(params.error);

  const account = await financeGet("/finance/account", accountSchema);

  if (!account.ok && account.status >= 500) {
    return (
      <main className="relative flex flex-1 items-center justify-center p-6">
        <Glass
          variant="card"
          className="animate-rise w-full max-w-xl p-8 sm:p-10"
        >
          <h1 className="text-3xl font-medium tracking-tight text-balance">
            She can&apos;t reach the ledger.
          </h1>
          <p className="mt-3 text-sm text-ink-muted">
            The finance service isn&apos;t answering. Nothing is lost — try
            again in a moment.
          </p>
        </Glass>
      </main>
    );
  }

  if (!account.ok || account.data.status !== "connected") {
    return (
      <main className="relative flex flex-1 items-center justify-center p-6">
        <CallbackNotice connected={connected} error={failed} />
        <ConnectCard account={account.ok ? account.data : null} />
      </main>
    );
  }

  const rangeKey = isRangeKey(first(params.range))
    ? (first(params.range) as typeof DEFAULT_RANGE)
    : DEFAULT_RANGE;
  const range = resolveRange(rangeKey);
  const previous = precedingWindow(range);
  const label = rangeLabel(rangeKey, range);
  const span = `${range.from}&to=${range.to}`;
  const priorSpan = `${previous.from}&to=${previous.to}`;

  const [
    summary,
    series,
    priorSeries,
    deltas,
    merchants,
    recurring,
    outliers,
    health,
    impact,
    duplicates,
    unfiled,
    categories,
    transactions,
    senders,
    parsers,
    unmatched,
  ] = await Promise.all([
    financeGet(`/finance/analytics/summary?from=${span}`, summarySchema),
    financeList(
      `/finance/analytics/series?from=${span}&bucket=day`,
      seriesPointSchema,
    ),
    financeList(
      `/finance/analytics/series?from=${priorSpan}&bucket=day`,
      seriesPointSchema,
    ),
    financeList(`/finance/analytics/deltas?from=${span}`, deltaSchema),
    financeList(
      `/finance/analytics/merchants?from=${span}&limit=8`,
      groupSchema,
    ),
    financeList("/finance/analytics/recurring", recurringSchema),
    financeList(
      `/finance/analytics/outliers?from=${span}&limit=4`,
      outlierSchema,
    ),
    financeGet("/finance/analytics/health", healthSchema),
    financeGet(`/finance/duplicates/impact?from=${span}`, impactSchema),
    financeList("/finance/duplicates?page=1&page_size=4", transactionSchema),
    financeList(
      `/finance/transactions?from=${span}&uncategorised=true&page=1&page_size=5`,
      transactionSchema,
    ),
    financeList("/finance/categories", categorySchema),
    financeList(
      `/finance/transactions?from=${span}&page=1&page_size=20`,
      transactionSchema,
    ),
    financeList("/finance/senders", senderSchema),
    financeGet("/finance/parsers", parsersSchema),
    financeList(
      "/finance/messages/unmatched?page=1&page_size=1",
      messageSchema,
    ),
  ]);

  const header = (
    <div className="flex flex-wrap items-center justify-between gap-3">
      <div className="flex flex-wrap items-center gap-4">
        <h1 className="text-lg font-medium tracking-tight">Finance</h1>
        <RangePicker active={rangeKey} />
      </div>
      <MailboxDrawer
        account={account.data}
        senders={senders.ok ? senders.data.items : []}
        parsers={parsers.ok ? parsers.data.keys : []}
        unmatched={unmatched.ok ? (unmatched.data.pagination?.total ?? 0) : 0}
      />
    </div>
  );

  if (!summary.ok || summary.data.count === 0) {
    return (
      <main className="relative flex flex-1 flex-col p-4 pb-24 sm:p-6">
        <CallbackNotice connected={connected} error={failed} />
        <div className="mx-auto flex w-full max-w-[1500px] flex-col gap-6">
          {header}
          <Glass variant="card" className="animate-rise p-8 sm:p-10">
            <h2 className="text-3xl font-medium tracking-tight text-balance">
              Quiet month, or quiet mailbox?
            </h2>
            <p className="mt-3 text-sm text-ink-muted">
              No alerts in this window. Try a wider range, or run a backfill.
            </p>
          </Glass>
        </div>
      </main>
    );
  }

  const categoryList = categories.ok ? categories.data.items : [];

  const movers = (deltas.ok ? deltas.data.items : [])
    .filter(
      (delta) => delta.delta_minor !== 0 && delta.label !== "uncategorised",
    )
    .sort((a, b) => Math.abs(b.delta_minor) - Math.abs(a.delta_minor))
    .slice(0, 6)
    .map((delta) => ({ label: delta.label, delta: delta.delta_minor }));

  return (
    <main className="relative flex flex-1 flex-col p-4 pb-24 sm:p-6">
      <CallbackNotice connected={connected} error={failed} />

      <div className="mx-auto flex w-full max-w-[1500px] flex-col gap-6">
        {header}

        <div className="grid grid-cols-1 gap-4 lg:grid-cols-12">
          <div className="lg:col-span-5">
            <FinanceHero summary={summary.data} label={label} />
          </div>

          <Reveal delay={0.05} className="lg:col-span-7">
            <Tile
              icon={ChartLineUpIcon}
              tint={ACCENT.primary}
              label="Pace"
              headline="Where this month is heading."
              body="Every rupee out, added up day by day, against the window before this one."
            >
              <PaceChart
                current={dailyOut(
                  series.ok ? series.data.items : [],
                  range.from,
                  windowDays(range),
                )}
                previous={dailyOut(
                  priorSeries.ok ? priorSeries.data.items : [],
                  previous.from,
                  windowDays(previous),
                )}
                projected={summary.data.projected_out_minor}
                currentLabel="Now"
                previousLabel="Before"
              />
            </Tile>
          </Reveal>

          {movers.length > 0 ? (
            <Reveal delay={0.1} className="lg:col-span-5">
              <Tile
                icon={SwapIcon}
                tint={ACCENT.primary}
                label="What changed"
                headline="What moved, and which way."
                body="Filed categories only — anything still loose sits in its own tile."
              >
                <DeltaBars rows={movers} />
              </Tile>
            </Reveal>
          ) : null}

          <Reveal delay={0.15} className="lg:col-span-4">
            <Tile
              icon={ScalesIcon}
              tint={ACCENT.positive}
              label="In, out, left"
              headline={`${formatMinorRounded(Math.abs(summary.data.net_minor))} ${summary.data.net_minor < 0 ? "short" : "spare"}.`}
              body="What came in, what left, and what the month is left holding."
            >
              <Waterfall
                inMinor={summary.data.in_minor}
                outMinor={summary.data.out_minor}
              />
            </Tile>
          </Reveal>

          {health.ok ? (
            <Reveal delay={0.2} className="lg:col-span-3">
              <HealthTile health={health.data} account={account.data} />
            </Reveal>
          ) : null}

          {unfiled.ok && unfiled.data.items.length > 0 ? (
            <Reveal delay={0.25} className="lg:col-span-4">
              <LooseEnds
                initial={unfiled.data.items}
                pagination={unfiled.data.pagination}
                categories={categoryList}
              />
            </Reveal>
          ) : null}

          {merchants.ok && merchants.data.items.length > 0 ? (
            <Reveal delay={0.3} className="lg:col-span-4">
              <MerchantBreakdown groups={merchants.data.items} />
            </Reveal>
          ) : null}

          {recurring.ok && recurring.data.items.length > 0 ? (
            <Reveal delay={0.35} className="lg:col-span-4">
              <RecurringTile items={recurring.data.items} />
            </Reveal>
          ) : null}

          {outliers.ok && outliers.data.items.length > 0 ? (
            <Reveal delay={0.4} className="lg:col-span-4">
              <OutliersTile items={outliers.data.items} />
            </Reveal>
          ) : null}

          <Reveal delay={0.45} className="lg:col-span-8">
            <TransactionList
              range={range}
              initial={transactions.ok ? transactions.data.items : []}
              initialPagination={
                transactions.ok ? transactions.data.pagination : null
              }
              categories={categoryList}
            />
          </Reveal>

          <Reveal delay={0.5} className="lg:col-span-4">
            <SeenTwice
              initial={duplicates.ok ? duplicates.data.items : []}
              pagination={duplicates.ok ? duplicates.data.pagination : null}
              impact={impact.ok ? impact.data : null}
            />
          </Reveal>
        </div>
      </div>
    </main>
  );
}
