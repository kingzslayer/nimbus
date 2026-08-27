"use client";

import { useEffect, useRef } from "react";

import { toast } from "@/components/ui/toast";

export function CallbackNotice({ connected, error }: { connected?: string; error?: string }) {
  const fired = useRef(false);

  useEffect(() => {
    if (fired.current) return;
    fired.current = true;

    if (connected) {
      toast.add({
        type: "success",
        title: "Mailbox connected",
        description: "She'll start reading on the next look.",
      });
      return;
    }

    if (error) {
      toast.add({
        type: "error",
        title: "No luck — try again",
        description: "Google didn't finish connecting your mailbox.",
      });
    }
  }, [connected, error]);

  return null;
}
