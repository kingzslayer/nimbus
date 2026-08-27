import type { Metadata } from "next";
import { redirect } from "next/navigation";

import { SignOutButton } from "@/components/auth/sign-out-button";
import { Words } from "@/components/motion/words";
import { GlassCard } from "@/components/surfaces/glass-card";
import { getUser } from "@/lib/user";

export const metadata: Metadata = {
  title: "Home",
};

export default async function HomePage() {
  const user = await getUser();

  if (!user?.name) {
    redirect("/onboarding");
  }

  return (
    <main className="relative flex flex-1 items-center justify-center p-6">
      <GlassCard className="w-full max-w-xl animate-rise p-8 sm:p-10">
        <div className="flex flex-col gap-6">
          <div className="flex flex-col gap-2">
            <h1 className="text-3xl font-medium tracking-tight text-balance">
              <Words text={`${user?.name || "You"} — nothing slipped.`} />
            </h1>
            <p className="animate-rise text-sm text-muted-foreground" style={{ animationDelay: "140ms" }}>
              {user?.email} — and everything attached to it.
            </p>
          </div>
          <div className="animate-rise" style={{ animationDelay: "200ms" }}>
            <SignOutButton />
          </div>
        </div>
      </GlassCard>
    </main>
  );
}
