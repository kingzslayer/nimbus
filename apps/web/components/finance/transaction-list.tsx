"use client";

import { useCallback, useEffect, useState } from "react";
import {
  CaretLeftIcon,
  CaretRightIcon,
  MagnifyingGlassIcon,
} from "@phosphor-icons/react";

import { CategoryPicker } from "@/components/finance/category-picker";
import { ACCENT } from "@/lib/finance/palette";
import { Glass } from "@/components/surfaces/glass";
import { Button } from "@/components/ui/button";
import { toast } from "@/components/ui/toast";
import { fetchTransactions } from "@/lib/finance/client";
import { formatMinor } from "@/lib/finance/money";
import { dayLabel, type Range } from "@/lib/finance/range";
import type { Category, Pagination, Transaction } from "@/lib/finance/schema";
import { cn } from "@/lib/utils";

type Direction = "all" | "debit" | "credit";

const DIRECTIONS: { value: Direction; label: string }[] = [
  { value: "all", label: "All" },
  { value: "debit", label: "Out" },
  { value: "credit", label: "In" },
];

export function TransactionList({
  range,
  initial,
  initialPagination,
  categories,
}: {
  range: Range;
  initial: Transaction[];
  initialPagination: Pagination | null;
  categories: Category[];
}) {
  const [items, setItems] = useState(initial);
  const [pagination, setPagination] = useState(initialPagination);
  const [direction, setDirection] = useState<Direction>("all");
  const [needsReview, setNeedsReview] = useState(false);
  const [query, setQuery] = useState("");
  const [page, setPage] = useState(1);
  const [loading, setLoading] = useState(false);
  const [touched, setTouched] = useState(false);

  const load = useCallback(async () => {
    setLoading(true);

    try {
      const result = await fetchTransactions({
        from: range.from,
        to: range.to,
        direction: direction === "all" ? undefined : direction,
        needsReview: needsReview ? true : undefined,
        q: query.trim() || undefined,
        page,
      });
      setItems(result.items);
      setPagination(result.pagination);
    } catch (error) {
      toast.add({
        type: "error",
        title: "No luck — try again",
        description:
          error instanceof Error
            ? error.message
            : "Could not load your transactions.",
      });
    } finally {
      setLoading(false);
    }
  }, [range.from, range.to, direction, needsReview, query, page]);

  useEffect(() => {
    if (!touched) return;
    const timer = setTimeout(load, 250);
    return () => clearTimeout(timer);
  }, [touched, load]);

  function change(apply: () => void) {
    setTouched(true);
    setPage(1);
    apply();
  }

  const totalPages = pagination?.total_pages ?? 1;

  return (
    <Glass variant="card" className="h-full p-6 sm:p-7">
      <div className="flex flex-col gap-5">
        <div className="flex flex-wrap items-center justify-between gap-3">
          <h2 className="text-xs tracking-wide text-ink-muted uppercase">
            Every line
          </h2>

          <div className="flex flex-wrap items-center gap-2">
            <div className="flex h-9 items-center gap-2 rounded-full border border-white/50 bg-white/35 px-3.5 backdrop-blur-md transition-colors focus-within:border-ring focus-within:ring-3 focus-within:ring-ring/25 dark:border-white/[0.12] dark:bg-white/[0.06]">
              <MagnifyingGlassIcon className="size-4 shrink-0 text-ink-muted" />
              <input
                type="search"
                value={query}
                onChange={(event) => change(() => setQuery(event.target.value))}
                placeholder="Search"
                aria-label="Search transactions"
                className="h-full w-28 min-w-0 bg-transparent text-sm outline-none placeholder:text-muted-foreground sm:w-36"
              />
            </div>

            <div className="glass-field flex items-center gap-0.5 rounded-full border p-0.5">
              {DIRECTIONS.map((option) => (
                <button
                  key={option.value}
                  type="button"
                  onClick={() => change(() => setDirection(option.value))}
                  aria-pressed={direction === option.value}
                  className={cn(
                    "rounded-full px-3 py-1 text-xs transition-colors",
                    direction === option.value
                      ? "bg-white/25 text-ink"
                      : "text-ink-muted hover:text-ink",
                  )}
                >
                  {option.label}
                </button>
              ))}
            </div>

            <button
              type="button"
              onClick={() => change(() => setNeedsReview((value) => !value))}
              aria-pressed={needsReview}
              className={cn(
                "rounded-full px-3 py-1 text-xs transition-colors",
                needsReview
                  ? "bg-white/25 text-ink"
                  : "glass-field border text-ink-muted hover:text-ink",
              )}
            >
              Needs your eyes
            </button>
          </div>
        </div>

        {items.length === 0 ? (
          <p className="py-8 text-center text-sm text-ink-muted">
            Nothing matches those filters. Widen the range, or clear them.
          </p>
        ) : (
          <ul
            className={cn(
              "flex flex-col divide-y divide-white/10 transition-opacity",
              loading && "opacity-60",
            )}
          >
            {items.map((transaction) => (
              <li
                key={transaction.id}
                className="flex items-center gap-2.5 py-3"
              >
                <div className="flex min-w-0 flex-1 flex-col gap-0.5">
                  <span className="truncate text-sm">
                    {transaction.counterparty ||
                      transaction.counter_vpa ||
                      "Unnamed"}
                  </span>
                  <span className="tabular text-[0.7rem] text-ink-muted">
                    {dayLabel(transaction.occurred_at)} ·{" "}
                    {transaction.method.replace("_", " ")}
                    {transaction.account_hint
                      ? ` · ····${transaction.account_hint}`
                      : ""}
                  </span>
                </div>

                {transaction.dedupe_status === "confirmed" ? (
                  <span
                    className="shrink-0 rounded-full bg-white/12 px-2.5 py-1 text-xs"
                    style={{
                      borderColor:
                        "color-mix(in oklch, var(--sky-danger) 40%, transparent)",
                    }}
                  >
                    Seen twice
                  </span>
                ) : null}

                {transaction.needs_review ? (
                  <span className="shrink-0 rounded-full bg-white/[0.06] px-2.5 py-1 text-xs text-ink-muted">
                    Needs your eyes
                  </span>
                ) : null}

                <CategoryPicker
                  transaction={transaction}
                  categories={categories}
                  onFiled={(next) =>
                    setItems((current) =>
                      current.map((item) =>
                        item.id === next.id ? next : item,
                      ),
                    )
                  }
                />

                <span
                  className={cn(
                    "tabular shrink-0 text-sm",
                    transaction.direction === "credit"
                      ? "text-positive"
                      : "text-ink",
                    transaction.dedupe_status === "confirmed" &&
                      "line-through opacity-50",
                  )}
                >
                  {transaction.direction === "credit" ? "+" : "−"}
                  {formatMinor(transaction.amount_minor)}
                </span>
              </li>
            ))}
          </ul>
        )}

        {totalPages > 1 ? (
          <div className="flex items-center justify-between gap-4">
            <span className="tabular text-xs text-ink-muted">
              Page {pagination?.page ?? page} of {totalPages}
            </span>
            <div className="flex items-center gap-2">
              <Button
                size="icon-sm"
                variant="ghost"
                aria-label="Previous page"
                disabled={loading || (pagination?.page ?? page) <= 1}
                onClick={() => {
                  setTouched(true);
                  setPage((value) => Math.max(1, value - 1));
                }}
              >
                <CaretLeftIcon />
              </Button>
              <Button
                size="icon-sm"
                variant="ghost"
                aria-label="Next page"
                disabled={loading || (pagination?.page ?? page) >= totalPages}
                onClick={() => {
                  setTouched(true);
                  setPage((value) => value + 1);
                }}
              >
                <CaretRightIcon />
              </Button>
            </div>
          </div>
        ) : null}
      </div>
    </Glass>
  );
}
