import type { Metadata } from "next";
import { redirect } from "next/navigation";

import { NameForm } from "@/components/onboarding/name-form";
import { GlassCard } from "@/components/surfaces/glass-card";
import { getUser } from "@/lib/user";

export const metadata: Metadata = {
  title: "Say hello",
};

export default async function OnboardingPage() {
  const user = await getUser();

  if (user?.name) {
    redirect("/home");
  }

  return (
    <main className="relative flex flex-1 items-center justify-center p-6">
      <GlassCard className="animate-rise w-full max-w-md p-8 sm:p-10">
        <NameForm />
      </GlassCard>
    </main>
  );
}
