import type { z } from "zod";

import { paginationSchema, type Pagination } from "@/lib/finance/schema";
import { getUser } from "@/lib/user";

const TIMEOUT_MS = 20000;

export type FinanceResult<T> = { ok: true; data: T } | { ok: false; status: number };

export function financeUrl(path: string): string {
  const base = process.env.FINANCE_API_URL;
  if (!base) {
    throw new Error("FINANCE_API_URL is not set.");
  }
  return `${base.replace(/\/$/, "")}${path}`;
}

async function call(path: string): Promise<{ status: number; body: unknown } | null> {
  const user = await getUser();
  if (!user) return { status: 401, body: null };

  try {
    const response = await fetch(financeUrl(path), {
      headers: { "X-User-Id": user.id },
      cache: "no-store",
      signal: AbortSignal.timeout(TIMEOUT_MS),
    });
    const body = await response.json().catch(() => null);
    return { status: response.status, body };
  } catch {
    return null;
  }
}

export async function financeGet<T>(path: string, schema: z.ZodType<T>): Promise<FinanceResult<T>> {
  const result = await call(path);
  if (!result) return { ok: false, status: 502 };
  if (result.status >= 400) return { ok: false, status: result.status };

  const envelope = result.body as { data?: unknown } | null;
  const parsed = schema.safeParse(envelope?.data);
  if (!parsed.success) return { ok: false, status: 502 };

  return { ok: true, data: parsed.data };
}

export async function financeList<T>(
  path: string,
  schema: z.ZodType<T>,
): Promise<FinanceResult<{ items: T[]; pagination: Pagination | null }>> {
  const result = await call(path);
  if (!result) return { ok: false, status: 502 };
  if (result.status >= 400) return { ok: false, status: result.status };

  const envelope = result.body as { data?: unknown; pagination?: unknown } | null;
  const parsed = schema.array().safeParse(envelope?.data ?? []);
  if (!parsed.success) return { ok: false, status: 502 };

  const pagination = paginationSchema.safeParse(envelope?.pagination);

  return {
    ok: true,
    data: { items: parsed.data, pagination: pagination.success ? pagination.data : null },
  };
}
