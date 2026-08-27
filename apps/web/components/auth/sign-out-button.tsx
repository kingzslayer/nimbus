"use client";

import { useState } from "react";
import { useRouter } from "next/navigation";
import { SignOutIcon, SpinnerIcon } from "@phosphor-icons/react";

import { Button } from "@/components/ui/button";
import { toast } from "@/components/ui/toast";
import { signOut } from "@/lib/auth";

export function SignOutButton() {
  const router = useRouter();
  const [pending, setPending] = useState(false);

  async function onSignOut() {
    setPending(true);
    try {
      await signOut();
      router.replace("/auth/signin");
    } catch (error) {
      setPending(false);
      toast.add({ type: "error", title: "No luck — try again", description: (error as Error).message });
    }
  }

  return (
    <Button variant="outline" onClick={onSignOut} disabled={pending}>
      {pending ? (
        <SpinnerIcon data-icon="inline-start" className="animate-spin" />
      ) : (
        <SignOutIcon data-icon="inline-start" />
      )}
      {pending ? "Signing out" : "Sign out"}
    </Button>
  );
}
