"use client";

import { useEffect, useRef, useState } from "react";
import {
  ArrowClockwiseIcon,
  ArrowRightIcon,
  SpinnerIcon,
  TrashIcon,
  XIcon,
} from "@phosphor-icons/react";

import { RulesPanel } from "@/components/finance/rules-panel";
import { Button } from "@/components/ui/button";
import {
  Dialog,
  DialogClose,
  DialogDescription,
  DialogPopup,
  DialogTitle,
  DialogTrigger,
} from "@/components/ui/dialog";
import { toast } from "@/components/ui/toast";
import {
  createSender,
  deleteSender,
  disconnect,
  fetchRun,
  fetchRuns,
  replay,
  startSync,
} from "@/lib/finance/client";
import { relativeTime } from "@/lib/finance/range";
import type { Account, Sender, SyncRun } from "@/lib/finance/schema";
import { cn } from "@/lib/utils";

const SHEET =
  "top-0 right-0 bottom-0 left-auto h-full w-[calc(100vw-2rem)] max-w-lg translate-x-0 translate-y-0 overflow-y-auto rounded-l-[2rem] rounded-r-none p-6 sm:p-8 data-starting-style:translate-x-full data-starting-style:scale-100 data-ending-style:translate-x-full data-ending-style:scale-100";

function isLive(run: SyncRun | null): boolean {
  return run?.status === "queued" || run?.status === "running";
}

export function MailboxDrawer({
  account,
  senders: initialSenders,
  parsers,
  unmatched,
}: {
  account: Account;
  senders: Sender[];
  parsers: string[];
  unmatched: number;
}) {
  const [senders, setSenders] = useState(initialSenders);
  const [run, setRun] = useState<SyncRun | null>(null);
  const [address, setAddress] = useState("");
  const [parserKey, setParserKey] = useState(parsers[0] ?? "");
  const [busy, setBusy] = useState<string | null>(null);
  const timer = useRef<ReturnType<typeof setTimeout> | null>(null);

  useEffect(() => {
    fetchRuns()
      .then((runs) => setRun(runs[0] ?? null))
      .catch(() => setRun(null));
  }, []);

  useEffect(() => {
    if (!isLive(run)) return;

    timer.current = setTimeout(async () => {
      try {
        setRun(await fetchRun(run!.id));
      } catch {
        setRun(null);
      }
    }, 2000);

    return () => {
      if (timer.current) clearTimeout(timer.current);
    };
  }, [run]);

  function fail(error: unknown, fallback: string) {
    toast.add({
      type: "error",
      title: "No luck — try again",
      description: error instanceof Error ? error.message : fallback,
    });
  }

  async function act(key: string, task: () => Promise<void>, fallback: string) {
    setBusy(key);
    try {
      await task();
    } catch (error) {
      fail(error, fallback);
    } finally {
      setBusy(null);
    }
  }

  return (
    <Dialog>
      <DialogTrigger
        render={
          <Button variant="ghost" size="sm">
            Under the hood
          </Button>
        }
      />

      <DialogPopup className={SHEET}>
        <div className="flex items-start justify-between gap-4">
          <div>
            <DialogTitle>Under the hood</DialogTitle>
            <DialogDescription>
              Which senders she watches, when she last looked, and what
              didn&apos;t fit.
            </DialogDescription>
          </div>
          <DialogClose
            render={
              <Button variant="ghost" size="icon-sm" aria-label="Close" />
            }
          >
            <XIcon />
          </DialogClose>
        </div>

        <section className="mt-8 flex flex-col gap-3">
          <h3 className="text-xs tracking-wide text-ink-muted uppercase">
            Last look
          </h3>

          {isLive(run) ? (
            <p className="text-sm">
              Looking…{" "}
              <span className="tabular">{run?.messages_seen ?? 0}</span> mails
              in,{" "}
              <span className="tabular">{run?.transactions_created ?? 0}</span>{" "}
              new lines
            </p>
          ) : run?.status === "failed" ? (
            <p className="text-sm text-danger">That run stopped early.</p>
          ) : (
            <p className="text-sm">
              {account.last_synced_at
                ? `She last looked ${relativeTime(account.last_synced_at)}`
                : "She hasn't looked yet."}
            </p>
          )}

          <div className="flex flex-wrap gap-2">
            <Button
              size="sm"
              disabled={busy !== null || isLive(run)}
              onClick={() =>
                act(
                  "sync",
                  async () => setRun(await startSync({ kind: "incremental" })),
                  "Could not start the sync.",
                )
              }
            >
              {busy === "sync" || isLive(run) ? (
                <SpinnerIcon className="animate-spin" />
              ) : (
                <ArrowClockwiseIcon />
              )}
              {run?.status === "failed" ? "Run it again" : "Check now"}
            </Button>

            <Button
              size="sm"
              variant="ghost"
              className="glass-field border-[color:var(--glass-border)] hover:bg-[color:var(--glass-field-bg-focus)]"
              disabled={busy !== null || isLive(run)}
              onClick={() =>
                act(
                  "backfill",
                  async () => setRun(await startSync({ kind: "backfill" })),
                  "Could not start the backfill.",
                )
              }
            >
              Backfill 90 days
            </Button>
          </div>
        </section>

        <section className="mt-8 flex flex-col gap-3">
          <div>
            <h3 className="text-xs tracking-wide text-ink-muted uppercase">
              Who she reads
            </h3>
            <p className="mt-1 text-sm text-ink-muted">
              Only these addresses. Anything else in your inbox stays private.
            </p>
          </div>

          {senders.length === 0 ? (
            <p className="text-sm text-ink-muted">
              No senders yet. Add the address your bank alerts come from.
            </p>
          ) : (
            <ul className="flex flex-col divide-y divide-white/10">
              {senders.map((sender) => (
                <li
                  key={sender.id}
                  className="flex items-center justify-between gap-3 py-2.5"
                >
                  <div className="flex min-w-0 flex-col">
                    <span className="truncate text-sm">{sender.address}</span>
                    <span className="text-[0.7rem] text-ink-muted">
                      {sender.label || sender.parser_key}
                    </span>
                  </div>
                  <Button
                    variant="ghost"
                    size="icon-sm"
                    aria-label={`Remove ${sender.address}`}
                    disabled={busy !== null}
                    onClick={() =>
                      act(
                        sender.id,
                        async () => {
                          await deleteSender(sender.id);
                          setSenders((current) =>
                            current.filter((item) => item.id !== sender.id),
                          );
                        },
                        "Could not remove that sender.",
                      )
                    }
                  >
                    <TrashIcon />
                  </Button>
                </li>
              ))}
            </ul>
          )}

          <form
            className="flex flex-col gap-2"
            onSubmit={(event) => {
              event.preventDefault();
              if (!address.trim()) return;

              void act(
                "add",
                async () => {
                  const created = await createSender({
                    address: address.trim(),
                    label: "",
                    parser_key: parserKey,
                  });
                  setSenders((current) => [...current, created]);
                  setAddress("");
                },
                "Could not add that sender.",
              );
            }}
          >
            <div className="group flex h-14 w-full items-center gap-3 rounded-full border border-white/50 bg-white/35 pr-1.5 pl-5 backdrop-blur-md transition-colors focus-within:border-ring focus-within:ring-3 focus-within:ring-ring/25 dark:border-white/[0.12] dark:bg-white/[0.06]">
              <input
                type="email"
                inputMode="email"
                autoComplete="off"
                value={address}
                onChange={(event) => setAddress(event.target.value)}
                placeholder="alerts@yourbank.com"
                aria-label="Sender address"
                disabled={busy !== null}
                className="h-full min-w-0 flex-1 bg-transparent text-base outline-none placeholder:text-muted-foreground disabled:cursor-not-allowed disabled:opacity-50"
              />
              <Button
                type="submit"
                size="icon-lg"
                aria-label="Add sender"
                disabled={busy !== null || !address.trim()}
                className="group/send size-11 shrink-0 rounded-full"
              >
                {busy === "add" ? (
                  <SpinnerIcon className="animate-spin" />
                ) : (
                  <ArrowRightIcon className="transition-transform duration-200 group-hover/send:translate-x-0.5" />
                )}
              </Button>
            </div>

            {parsers.length > 1 ? (
              <div className="flex flex-wrap gap-1.5">
                {parsers.map((key) => (
                  <button
                    key={key}
                    type="button"
                    onClick={() => setParserKey(key)}
                    aria-pressed={parserKey === key}
                    className={cn(
                      "rounded-full px-3 py-1 text-xs transition-colors",
                      parserKey === key
                        ? "bg-white/25 text-ink"
                        : "glass-field border text-ink-muted hover:text-ink",
                    )}
                  >
                    {key}
                  </button>
                ))}
              </div>
            ) : null}
          </form>
        </section>

        {unmatched > 0 ? (
          <section className="mt-8 flex flex-col gap-3">
            <h3 className="text-xl font-medium tracking-tight">
              <span className="tabular">{unmatched}</span> need your eyes.
            </h3>
            <p className="text-sm text-ink-muted">
              She kept the mail. Once a rule fits, replay turns them into
              transactions.
            </p>
            <div>
              <Button
                size="sm"
                disabled={busy !== null}
                onClick={() =>
                  act(
                    "replay",
                    async () => {
                      const recovered = await replay();
                      toast.add({
                        type: "success",
                        title: recovered > 0 ? "Recovered" : "Nothing fit yet",
                        description:
                          recovered > 0
                            ? `${recovered} became transactions.`
                            : "No rule matched those messages.",
                      });
                    },
                    "Could not replay those messages.",
                  )
                }
              >
                {busy === "replay" ? (
                  <SpinnerIcon className="animate-spin" />
                ) : null}
                Replay
              </Button>
            </div>
          </section>
        ) : null}

        <div className="mt-8 border-t border-white/10 pt-6">
          <RulesPanel />
        </div>

        <section className="mt-10 border-t border-white/10 pt-6">
          <h3 className="text-sm font-medium">Disconnect Gmail?</h3>
          <p className="mt-1 text-sm text-ink-muted">
            Everything already counted stays put. Nothing new comes in.
          </p>
          <Button
            variant="ghost"
            size="sm"
            className="mt-3 bg-danger/10 text-danger hover:bg-danger/20"
            disabled={busy !== null}
            onClick={() =>
              act(
                "disconnect",
                async () => {
                  await disconnect();
                  window.location.reload();
                },
                "Could not disconnect your mailbox.",
              )
            }
          >
            {busy === "disconnect" ? (
              <SpinnerIcon className="animate-spin" />
            ) : null}
            Disconnect
          </Button>
        </section>
      </DialogPopup>
    </Dialog>
  );
}
