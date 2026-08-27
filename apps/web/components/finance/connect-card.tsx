"use client";

import { useState } from "react";
import { ArrowRightIcon, SpinnerIcon } from "@phosphor-icons/react";

import { Words } from "@/components/motion/words";
import { GlassCard } from "@/components/surfaces/glass-card";
import { Button } from "@/components/ui/button";
import { toast } from "@/components/ui/toast";
import { connectUrl } from "@/lib/finance/client";
import type { Account } from "@/lib/finance/schema";

const FRESH = {
  headline: "Your money, already counted.",
  body: "Your bank emails every debit and every credit. Nimbus reads them, so the month adds up without you touching a thing.",
  action: "Connect Gmail",
};

const EXPIRED = {
  headline: "She lost the key.",
  body: "Google expires access every seven days while the app is unverified. One tap and she picks up where she left off.",
  action: "Reconnect Gmail",
};

export function ConnectCard({ account }: { account: Account | null }) {
  const [pending, setPending] = useState(false);
  const copy = account?.status === "expired" ? EXPIRED : FRESH;

  async function connect() {
    setPending(true);

    try {
      window.location.assign(await connectUrl());
    } catch (error) {
      setPending(false);
      toast.add({
        type: "error",
        title: "No luck — try again",
        description: error instanceof Error ? error.message : "Could not start the Gmail connection.",
      });
    }
  }

  return (
    <GlassCard className="animate-rise w-full max-w-xl p-8 sm:p-10">
      <div className="flex flex-col gap-6">
        <h1 className="text-3xl font-medium tracking-tight text-balance sm:text-4xl">
          <Words text={copy.headline} />
        </h1>

        <p className="animate-rise max-w-prose text-sm text-ink-muted" style={{ animationDelay: "140ms" }}>
          {copy.body}
        </p>

        <div className="animate-rise" style={{ animationDelay: "220ms" }}>
          <Button size="lg" className="group" onClick={connect} disabled={pending}>
            {pending ? <SpinnerIcon className="animate-spin" /> : null}
            {copy.action}
            {pending ? null : (
              <ArrowRightIcon
                data-icon="inline-end"
                className="transition-transform duration-200 group-hover/button:translate-x-0.5"
              />
            )}
          </Button>
        </div>

        {account?.email ? (
          <p className="animate-rise text-xs text-ink-muted" style={{ animationDelay: "280ms" }}>
            {account.email}
          </p>
        ) : null}
      </div>
    </GlassCard>
  );
}
