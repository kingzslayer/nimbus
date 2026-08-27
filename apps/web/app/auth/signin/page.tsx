import type { Metadata } from "next";
import { redirect } from "next/navigation";

import { SignInForm } from "@/components/auth/signin-form";
import { GlassCard } from "@/components/surfaces/glass-card";
import { getUser } from "@/lib/user";

export const metadata: Metadata = {
  title: "Sign in",
};

export default async function SignInPage() {
  const user = await getUser();

  if (user) {
    redirect("/home");
  }

  return (
    <GlassCard className="w-full max-w-md animate-rise p-8 sm:p-10">
      <SignInForm />
    </GlassCard>
  );
}
