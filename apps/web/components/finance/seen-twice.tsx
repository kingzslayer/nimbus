"use client";

import { useState } from "react";
import { AnimatePresence, motion } from "motion/react";
import { CopySimpleIcon } from "@phosphor-icons/react";

import { Inset, Tile } from "@/components/finance/tile";
import { Button } from "@/components/ui/button";
import { toast } from "@/components/ui/toast";
import { markDuplicate } from "@/lib/finance/client";
import { ACCENT } from "@/lib/finance/palette";
import { easeOutExpo } from "@/lib/motion";
import { formatMinor, formatMinorRounded } from "@/lib/finance/money";
import { dayLabel } from "@/lib/finance/range";
import type { Impact, Pagination, Transaction } from "@/lib/finance/schema";

function timeLabel(iso: string): string {
  return new Date(iso).toLocaleTimeString("en-IN", {
    hour: "numeric",
    minute: "2-digit",
    timeZone: "Asia/Kolkata",
  });
}

export function SeenTwice({
  initial,
  pagination,
  impact,
}: {
  initial: Transaction[];
  pagination: Pagination | null;
  impact: Impact | null;
}) {
  const [items, setItems] = useState(initial);
  const [busy, setBusy] = useState<string | null>(null);

  if (initial.length === 0 && (impact?.count ?? 0) === 0) {
    return null;
  }

  const waiting = pagination?.total ?? items.length;

  async function settle(transaction: Transaction, duplicate: boolean) {
    setBusy(transaction.id);

    try {
      await markDuplicate(transaction.id, { duplicate });
      setItems((current) =>
        current.filter((item) => item.id !== transaction.id),
      );
      toast.add({
        type: "success",
        title: duplicate ? "Counted once now" : "Kept both",
        description: duplicate
          ? `${formatMinorRounded(transaction.amount_minor)} is out of your totals.`
          : "Both lines stay in every total.",
      });
    } catch (error) {
      toast.add({
        type: "error",
        title: "That did not settle",
        description:
          error instanceof Error
            ? error.message
            : "Could not save that decision.",
      });
    } finally {
      setBusy(null);
    }
  }

  return (
    <Tile
      icon={CopySimpleIcon}
      tint={ACCENT.warm}
      label="Seen twice"
      headline={
        waiting > 0
          ? `${waiting} may have been counted twice.`
          : "Every echo has been settled."
      }
      body="One payment, two bank alerts. Keep one and it leaves your totals without being deleted."
      footer={
        <>
          <span>Already removed</span>
          <span className="tabular shrink-0">
            {formatMinorRounded(impact?.out_minor ?? 0)} · {impact?.count ?? 0}
          </span>
        </>
      }
    >
      {items.length === 0 ? (
        <p className="py-6 text-center text-sm text-ink-muted">
          Nothing waiting on you.
        </p>
      ) : (
        <ol className="flex flex-col gap-2.5">
          <AnimatePresence initial={false}>
            {items.map((transaction) => (
              <motion.li
                key={transaction.id}
                layout
                exit={{ opacity: 0, height: 0 }}
                transition={{ duration: 0.24, ease: easeOutExpo }}
              >
                <Inset className="flex flex-col gap-3 p-3.5">
                  <div className="flex items-baseline justify-between gap-3">
                    <span className="min-w-0 truncate text-sm">
                      {transaction.counterparty ||
                        transaction.counter_vpa ||
                        "Unnamed"}
                    </span>
                    <span className="tabular shrink-0 text-sm">
                      {formatMinor(transaction.amount_minor)}
                    </span>
                  </div>

                  <div className="flex items-center justify-between gap-2">
                    <span className="text-xs text-ink-muted">
                      {dayLabel(transaction.occurred_at)},{" "}
                      {timeLabel(transaction.occurred_at)}
                    </span>
                    <span className="flex shrink-0 items-center gap-1">
                      <Button
                        size="sm"
                        variant="ghost"
                        disabled={busy === transaction.id}
                        onClick={() => settle(transaction, true)}
                      >
                        Keep one
                      </Button>
                      <Button
                        size="sm"
                        variant="ghost"
                        disabled={busy === transaction.id}
                        onClick={() => settle(transaction, false)}
                      >
                        Keep both
                      </Button>
                    </span>
                  </div>
                </Inset>
              </motion.li>
            ))}
          </AnimatePresence>
        </ol>
      )}
    </Tile>
  );
}
