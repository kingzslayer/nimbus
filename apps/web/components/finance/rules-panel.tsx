"use client";

import { useEffect, useState } from "react";
import {
  ArrowClockwiseIcon,
  SpinnerIcon,
  TrashIcon,
} from "@phosphor-icons/react";

import { Button } from "@/components/ui/button";
import { toast } from "@/components/ui/toast";
import {
  createCategory,
  deleteRule,
  fetchCategories,
  fetchRules,
  rerunRules,
} from "@/lib/finance/client";
import { formatCount } from "@/lib/finance/money";
import { categoryColor } from "@/lib/finance/palette";
import type { Category, Rule } from "@/lib/finance/schema";
import { cn } from "@/lib/utils";

export function RulesPanel() {
  const [rules, setRules] = useState<Rule[]>([]);
  const [categories, setCategories] = useState<Category[]>([]);
  const [loading, setLoading] = useState(true);
  const [busy, setBusy] = useState(false);
  const [name, setName] = useState("");

  useEffect(() => {
    let live = true;

    Promise.all([fetchRules(), fetchCategories()])
      .then(([nextRules, nextCategories]) => {
        if (!live) return;
        setRules(nextRules);
        setCategories(nextCategories);
      })
      .catch((error: unknown) => {
        if (!live) return;
        toast.add({
          type: "error",
          title: "Rules stayed shut",
          description:
            error instanceof Error
              ? error.message
              : "Could not read your filing rules.",
        });
      })
      .finally(() => {
        if (live) setLoading(false);
      });

    return () => {
      live = false;
    };
  }, []);

  async function rerun() {
    setBusy(true);

    try {
      const report = await rerunRules();
      toast.add({
        type: "success",
        title:
          report.updated > 0
            ? `${report.updated} refiled`
            : "Nothing needed moving",
        description: `${formatCount(report.scanned)} looked at, ${formatCount(report.skipped)} left where they were.`,
      });
      setRules(await fetchRules());
    } catch (error) {
      toast.add({
        type: "error",
        title: "Nothing was refiled",
        description:
          error instanceof Error ? error.message : "Could not run your rules.",
      });
    } finally {
      setBusy(false);
    }
  }

  async function add(event: React.FormEvent) {
    event.preventDefault();

    const trimmed = name.trim();
    if (!trimmed) {
      toast.add({
        type: "error",
        title: "Give it a name first",
        description: "A category needs something to call it.",
      });
      return;
    }

    setBusy(true);

    try {
      const created = await createCategory(trimmed);
      setCategories((current) => [...current, created]);
      setName("");
      toast.add({
        type: "success",
        title: `${created.name} is on the list`,
        description: "Use it from any row.",
      });
    } catch (error) {
      toast.add({
        type: "error",
        title: "That name did not take",
        description:
          error instanceof Error
            ? error.message
            : "Could not add that category.",
      });
    } finally {
      setBusy(false);
    }
  }

  async function drop(rule: Rule) {
    setBusy(true);

    try {
      await deleteRule(rule.id);
      setRules((current) => current.filter((item) => item.id !== rule.id));
      toast.add({
        type: "success",
        title: `${rule.pattern} files itself no more`,
        description: "Past rows keep their category.",
      });
    } catch (error) {
      toast.add({
        type: "error",
        title: "It is still there",
        description:
          error instanceof Error
            ? error.message
            : "Could not remove that rule.",
      });
    } finally {
      setBusy(false);
    }
  }

  return (
    <section className="flex flex-col gap-4">
      <div className="flex flex-wrap items-center justify-between gap-3">
        <div className="flex flex-col gap-0.5">
          <h3 className="text-sm font-medium">What files itself</h3>
          <p className="text-xs text-ink-muted">
            {loading
              ? "Reading your rules…"
              : `${rules.length} rules, ${categories.length} categories.`}
          </p>
        </div>
        <Button
          size="sm"
          variant="ghost"
          disabled={busy || loading}
          onClick={rerun}
        >
          {busy ? (
            <SpinnerIcon className="size-4 animate-spin" />
          ) : (
            <ArrowClockwiseIcon className="size-4" />
          )}
          Run them again
        </Button>
      </div>

      <form onSubmit={add} className="flex items-center gap-2">
        <input
          value={name}
          onChange={(event) => setName(event.target.value)}
          placeholder="A category of your own"
          aria-label="New category name"
          className="glass-field h-9 min-w-0 flex-1 rounded-full border px-3.5 text-sm outline-none"
        />
        <Button size="sm" variant="ghost" type="submit" disabled={busy}>
          Add
        </Button>
      </form>

      {loading ? null : rules.length === 0 ? (
        <p className="py-6 text-center text-sm text-ink-muted">
          Nothing files itself yet. Set a category on any row and keep it.
        </p>
      ) : (
        <ul className="flex max-h-72 flex-col divide-y divide-white/10 overflow-y-auto">
          {rules.map((rule) => (
            <li key={rule.id} className="flex items-center gap-2.5 py-2.5">
              <span className="flex min-w-0 flex-1 flex-col gap-0.5">
                <span className="truncate text-sm">{rule.pattern}</span>
                <span className="flex items-center gap-1.5 text-[0.7rem] text-ink-muted">
                  <i
                    className="size-1.5 rounded-full"
                    style={{ backgroundColor: categoryColor(rule.category) }}
                  />
                  {rule.category} ·{" "}
                  <span className="tabular">{formatCount(rule.matches)}</span>{" "}
                  matching
                </span>
              </span>

              <span
                className={cn(
                  "glass-field shrink-0 rounded-full border px-2 py-0.5 text-[0.65rem]",
                  rule.enabled ? "text-ink-muted" : "text-danger",
                )}
              >
                {rule.enabled ? `priority ${rule.priority}` : "off"}
              </span>

              <Button
                size="icon-sm"
                variant="ghost"
                aria-label={`Remove the ${rule.pattern} rule`}
                disabled={busy}
                onClick={() => drop(rule)}
              >
                <TrashIcon />
              </Button>
            </li>
          ))}
        </ul>
      )}
    </section>
  );
}
