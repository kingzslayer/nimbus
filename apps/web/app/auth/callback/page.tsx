import type { Metadata } from "next";

import { CallbackHandler } from "@/components/auth/callback-handler";
import { GlassCard } from "@/components/surfaces/glass-card";

export const metadata: Metadata = {
  title: "Signing you in",
};

export default function CallbackPage() {
  return (
    <GlassCard className="w-full max-w-md animate-rise p-10">
      <CallbackHandler />
    </GlassCard>
  );
}
