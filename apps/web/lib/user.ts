import { cache } from "react";
import { cookies } from "next/headers";

import { apiUrl } from "@/lib/auth";
import { SESSION_COOKIE } from "@/lib/session";

export type User = {
  id: string;
  email: string;
  name: string;
};

export const getUser = cache(async function getUser(): Promise<User | null> {
  const token = (await cookies()).get(SESSION_COOKIE)?.value;
  if (!token) return null;

  try {
    const response = await fetch(apiUrl("/auth/me"), {
      headers: { Authorization: `Bearer ${token}` },
      cache: "no-store",
    });

    if (!response.ok) return null;

    const body = (await response.json()) as { data?: User };
    return body.data ?? null;
  } catch {
    return null;
  }
});
