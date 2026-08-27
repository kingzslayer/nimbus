"use client";

import { useEffect, useRef, useState } from "react";
import { AnimatePresence, motion } from "motion/react";

import { toast } from "@/components/ui/toast";
import { categoryColor } from "@/lib/finance/palette";
import { createRule, updateTransaction } from "@/lib/finance/client";
import { easeOutExpo } from "@/lib/motion";
import type { Category, Transaction } from "@/lib/finance/schema";
import { cn } from "@/lib/utils";

const DOTS = [
  "var(--chart-1)",
  "var(--chart-3)",
  "var(--chart-4)",
  "var(--chart-5)",
];

export function CategoryPicker({
  transaction,
  categories,
  onFiled,
}: {
  transaction: Transaction;
  categories: Category[];
  onFiled?: (next: Transaction) => void;
}) {
  const [open, setOpen] = useState(false);
  const [saving, setSaving] = useState(false);
  const [always, setAlways] = useState(true);
  const box = useRef<HTMLDivElement>(null);

  const merchant = transaction.counterparty || transaction.counter_vpa || "";

  useEffect(() => {
    if (!open) return;

    function away(event: PointerEvent) {
      if (!box.current?.contains(event.target as Node)) setOpen(false);
    }
    document.addEventListener("pointerdown", away);
    return () => document.removeEventListener("pointerdown", away);
  }, [open]);

  async function file(name: string) {
    setSaving(true);

    try {
      const next = await updateTransaction(transaction.id, { category: name });

      if (always && merchant) {
        await createRule({
          pattern: merchant.toLowerCase(),
          category: name,
          backfill: true,
        });
        toast.add({
          type: "success",
          title: `${merchant} goes to ${name} from now on`,
          description: "Every past payment there has been refiled too.",
        });
      }

      onFiled?.(next);
      setOpen(false);
    } catch (error) {
      toast.add({
        type: "error",
        title: "That did not stick",
        description:
          error instanceof Error ? error.message : "Could not file this one.",
      });
    } finally {
      setSaving(false);
    }
  }

  return (
    <div ref={box} className="relative shrink-0">
      <button
        type="button"
        onClick={() => setOpen((value) => !value)}
        aria-expanded={open}
        aria-label={
          transaction.category
            ? `Category: ${transaction.category}`
            : "Add a category"
        }
        className={cn(
          "glass-field inline-flex items-center gap-1.5 rounded-full border px-2.5 py-0.5 text-[0.65rem] transition-colors",
          transaction.category
            ? "text-ink"
            : "border-dashed text-ink-muted hover:text-ink",
        )}
      >
        {transaction.category ? (
          <i
            className="size-2 rounded-full"
            style={{ backgroundColor: categoryColor(transaction.category) }}
          />
        ) : null}
        {transaction.category || "Add category"}
      </button>

      <AnimatePresence>
        {open ? (
          <motion.div
            initial={{ opacity: 0, y: -4, scale: 0.97 }}
            animate={{ opacity: 1, y: 0, scale: 1 }}
            exit={{ opacity: 0, y: -4, scale: 0.97 }}
            transition={{ duration: 0.16, ease: easeOutExpo }}
            className="glass-surface absolute right-0 z-30 mt-1.5 w-52 overflow-hidden rounded-2xl border p-1.5"
          >
            <ul className="max-h-56 overflow-y-auto">
              {categories.map((category) => (
                <li key={category.id}>
                  <button
                    type="button"
                    disabled={saving}
                    onClick={() => file(category.name)}
                    className="flex w-full items-center gap-2 rounded-xl px-2.5 py-1.5 text-left text-xs transition-colors hover:bg-white/20 disabled:opacity-50"
                  >
                    <i
                      className="size-2 shrink-0 rounded-full"
                      style={{ backgroundColor: categoryColor(category.name) }}
                    />
                    <span className="truncate">{category.name}</span>
                  </button>
                </li>
              ))}
            </ul>

            {merchant ? (
              <label className="mt-1 flex cursor-pointer items-start gap-2 border-t border-white/10 px-2.5 pt-2 pb-1 text-[0.7rem] text-ink-muted">
                <input
                  type="checkbox"
                  checked={always}
                  onChange={(event) => setAlways(event.target.checked)}
                  className="mt-0.5 accent-ring"
                />
                <span>Always file {merchant} this way?</span>
              </label>
            ) : null}
          </motion.div>
        ) : null}
      </AnimatePresence>
    </div>
  );
}
