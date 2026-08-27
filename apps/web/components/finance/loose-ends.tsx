"use client";

import { useState } from "react";
import { AnimatePresence, motion } from "motion/react";
import { TagIcon } from "@phosphor-icons/react";

import { CategoryPicker } from "@/components/finance/category-picker";
import { Tile } from "@/components/finance/tile";
import { ACCENT } from "@/lib/finance/palette";
import { easeOutExpo } from "@/lib/motion";
import { formatCount, formatMinorRounded } from "@/lib/finance/money";
import { dayLabel } from "@/lib/finance/range";
import type { Category, Pagination, Transaction } from "@/lib/finance/schema";

export function LooseEnds({
  initial,
  pagination,
  categories,
}: {
  initial: Transaction[];
  pagination: Pagination | null;
  categories: Category[];
}) {
  const [items, setItems] = useState(initial);
  const [filed, setFiled] = useState(0);

  if (initial.length === 0) {
    return null;
  }

  const outstanding = Math.max(
    0,
    (pagination?.total ?? initial.length) - filed,
  );

  return (
    <Tile
      icon={TagIcon}
      tint={ACCENT.primary}
      label="Loose ends"
      headline={`${formatCount(outstanding)} still have no category.`}
      body="Name one and Nimbus files every payment like it from then on."
      footer={
        <>
          <span>One tap each</span>
          {filed > 0 ? (
            <span className="shrink-0" style={{ color: ACCENT.positive }}>
              {filed} filed just now
            </span>
          ) : (
            <span className="tabular shrink-0">
              {formatCount(outstanding)} left
            </span>
          )}
        </>
      }
    >
      {items.length === 0 ? (
        <p className="py-6 text-center text-sm text-ink-muted">
          Every one of them filed. Nothing left loose.
        </p>
      ) : (
        <ol className="flex flex-col gap-1">
          <AnimatePresence initial={false}>
            {items.map((transaction) => (
              <motion.li
                key={transaction.id}
                layout
                exit={{ opacity: 0, height: 0 }}
                transition={{ duration: 0.24, ease: easeOutExpo }}
                className="flex items-center gap-2.5 overflow-hidden py-1.5"
              >
                <span className="flex min-w-0 flex-1 flex-col">
                  <span className="truncate text-sm">
                    {transaction.counterparty ||
                      transaction.counter_vpa ||
                      "Unnamed"}
                  </span>
                  <span className="text-xs text-ink-muted">
                    {dayLabel(transaction.occurred_at)}
                  </span>
                </span>

                <CategoryPicker
                  transaction={transaction}
                  categories={categories}
                  onFiled={() => {
                    setItems((current) =>
                      current.filter((item) => item.id !== transaction.id),
                    );
                    setFiled((count) => count + 1);
                  }}
                />

                <span className="tabular shrink-0 text-sm">
                  {formatMinorRounded(transaction.amount_minor)}
                </span>
              </motion.li>
            ))}
          </AnimatePresence>
        </ol>
      )}
    </Tile>
  );
}
