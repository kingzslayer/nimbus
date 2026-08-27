"use client";

import { useEffect, useRef, useState } from "react";
import { useRouter } from "next/navigation";
import { ArrowUUpLeftIcon, SpinnerIcon, WarningCircleIcon } from "@phosphor-icons/react";

import { Words } from "@/components/motion/words";
import { Button } from "@/components/ui/button";
import { toast } from "@/components/ui/toast";
import { createSession } from "@/lib/auth";

type Outcome = { heading: string; body: string; cancelled: boolean };

const CANCELLED: Outcome = {
  heading: "Changed your mind.",
  body: "No harm done. Try again whenever.",
  cancelled: true,
};

const FAILED: Outcome = {
  heading: "That didn't take.",
  body: "The sign-in came back empty. Start again and it should hold.",
  cancelled: false,
};

export function CallbackHandler() {
  const router = useRouter();
  const [outcome, setOutcome] = useState<Outcome | null>(null);
  const handled = useRef(false);

  useEffect(() => {
    if (handled.current) return;
    handled.current = true;

    const params = new URLSearchParams(window.location.hash.slice(1));
    const token = params.get("token");
    const error = params.get("error");
    window.history.replaceState(null, "", window.location.pathname);

    if (error === "access_denied") {
      setOutcome(CANCELLED);
      return;
    }

    if (error || !token) {
      setOutcome(FAILED);
      toast.add({ type: "error", title: "No luck — try again", description: "Google sign-in didn't complete." });
      return;
    }

    createSession(token)
      .then(() => {
        router.replace("/home");
      })
      .catch((cause: Error) => {
        setOutcome(FAILED);
        toast.add({ type: "error", title: "No luck — try again", description: cause.message });
      });
  }, [router]);

  if (outcome) {
    return (
      <div className="flex flex-col items-center gap-5 text-center">
        <span
          className={
            outcome.cancelled
              ? "flex size-12 items-center justify-center rounded-full bg-muted text-muted-foreground"
              : "flex size-12 items-center justify-center rounded-full bg-destructive/10 text-destructive"
          }
        >
          {outcome.cancelled ? <ArrowUUpLeftIcon className="size-6" /> : <WarningCircleIcon className="size-6" />}
        </span>
        <h1 className="text-2xl font-medium tracking-tight">
          <Words text={outcome.heading} />
        </h1>
        <p className="animate-rise text-sm text-muted-foreground" style={{ animationDelay: "140ms" }}>
          {outcome.body}
        </p>
        <Button
          className="animate-rise"
          style={{ animationDelay: "200ms" }}
          onClick={() => router.replace("/auth/signin")}
        >
          Back to sign in
        </Button>
      </div>
    );
  }

  return (
    <div className="flex flex-col items-center gap-5 text-center">
      <SpinnerIcon className="size-8 animate-spin text-muted-foreground" />
      <h1 className="text-2xl font-medium tracking-tight">
        <Words text="Putting it all back." />
      </h1>
      <p className="animate-rise text-sm text-muted-foreground" style={{ animationDelay: "140ms" }}>
        One moment while Nimbus picks up where you left off.
      </p>
    </div>
  );
}
