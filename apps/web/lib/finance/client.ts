import type { z } from "zod";

import {
  categorySchema,
  parsersSchema,
  paginationSchema,
  senderSchema,
  syncRunSchema,
  ruleSchema,
  rerunSchema,
  transactionSchema,
  type Category,
  type Rule,
  type Rerun,
  type Pagination,
  type Sender,
  type SyncRun,
  type Transaction,
} from "@/lib/finance/schema";

type Envelope = {
  success?: boolean;
  message?: string;
  data?: unknown;
  pagination?: unknown;
};

export type Page<T> = { items: T[]; pagination: Pagination | null };

export type TransactionQuery = {
  from?: string;
  to?: string;
  direction?: "debit" | "credit";
  method?: string;
  category?: string;
  q?: string;
  needsReview?: boolean;
  dedupeStatus?: "unique" | "open" | "confirmed" | "dismissed";
  includeDuplicates?: boolean;
  uncategorised?: boolean;
  page?: number;
  pageSize?: number;
};

async function envelope(
  path: string,
  init?: RequestInit,
  fallback = "Something went wrong.",
): Promise<Envelope> {
  let response: Response;

  try {
    response = await fetch(`/api/finance${path}`, {
      ...init,
      headers: init?.body
        ? { "Content-Type": "application/json", ...init?.headers }
        : init?.headers,
    });
  } catch {
    throw new Error(fallback);
  }

  if (response.status === 204) return {};

  const body = (await response.json().catch(() => null)) as Envelope | null;
  if (!response.ok) {
    throw new Error(body?.message || fallback);
  }
  return body ?? {};
}

async function one<T>(
  path: string,
  schema: z.ZodType<T>,
  init?: RequestInit,
  fallback?: string,
): Promise<T> {
  const body = await envelope(path, init, fallback);
  const parsed = schema.safeParse(body.data);
  if (!parsed.success) {
    throw new Error(fallback || "Something went wrong.");
  }
  return parsed.data;
}

async function many<T>(
  path: string,
  schema: z.ZodType<T>,
  fallback?: string,
): Promise<Page<T>> {
  const body = await envelope(path, undefined, fallback);
  const parsed = schema.array().safeParse(body.data ?? []);
  if (!parsed.success) {
    throw new Error(fallback || "Something went wrong.");
  }
  const pagination = paginationSchema.safeParse(body.pagination);
  return {
    items: parsed.data,
    pagination: pagination.success ? pagination.data : null,
  };
}

export async function connectUrl(): Promise<string> {
  const body = await envelope(
    "/gmail",
    undefined,
    "Could not start the Gmail connection.",
  );
  const data = body.data as { url?: string } | undefined;
  if (!data?.url) throw new Error("Could not start the Gmail connection.");
  return data.url;
}

export async function disconnect(): Promise<void> {
  await envelope(
    "/gmail",
    { method: "DELETE" },
    "Could not disconnect your mailbox.",
  );
}

export async function fetchParsers(): Promise<string[]> {
  const parsed = await one(
    "/parsers",
    parsersSchema,
    undefined,
    "Could not load the parsers.",
  );
  return parsed.keys;
}

export async function fetchSenders(): Promise<Sender[]> {
  const page = await many(
    "/senders",
    senderSchema,
    "Could not load your sender rules.",
  );
  return page.items;
}

export async function createSender(input: {
  address: string;
  label: string;
  parser_key: string;
}): Promise<Sender> {
  return one(
    "/senders",
    senderSchema,
    { method: "POST", body: JSON.stringify(input) },
    "Could not add that sender.",
  );
}

export async function deleteSender(id: string): Promise<void> {
  await envelope(
    `/senders/${id}`,
    { method: "DELETE" },
    "Could not remove that sender.",
  );
}

export async function startSync(input: {
  kind: "backfill" | "incremental" | "manual";
  from?: string;
  to?: string;
}): Promise<SyncRun> {
  return one(
    "/sync",
    syncRunSchema,
    { method: "POST", body: JSON.stringify(input) },
    "Could not start the sync.",
  );
}

export async function fetchRun(id: string): Promise<SyncRun> {
  return one(
    `/sync/runs/${id}`,
    syncRunSchema,
    undefined,
    "Could not read that sync run.",
  );
}

export async function fetchRuns(): Promise<SyncRun[]> {
  const page = await many(
    "/sync/runs",
    syncRunSchema,
    "Could not load your sync history.",
  );
  return page.items;
}

export async function replay(): Promise<number> {
  const body = await envelope(
    "/messages/replay",
    { method: "POST" },
    "Could not replay those messages.",
  );
  const data = body.data as { recovered?: number } | undefined;
  return data?.recovered ?? 0;
}

export async function fetchTransactions(
  query: TransactionQuery = {},
): Promise<Page<Transaction>> {
  const params = new URLSearchParams();
  if (query.from) params.set("from", query.from);
  if (query.to) params.set("to", query.to);
  if (query.direction) params.set("direction", query.direction);
  if (query.method) params.set("method", query.method);
  if (query.category) params.set("category", query.category);
  if (query.q) params.set("q", query.q);
  if (query.needsReview !== undefined)
    params.set("needs_review", String(query.needsReview));
  if (query.dedupeStatus) params.set("dedupe_status", query.dedupeStatus);
  if (query.includeDuplicates) params.set("include_duplicates", "true");
  if (query.uncategorised) params.set("uncategorised", "true");
  params.set("page", String(query.page ?? 1));
  params.set("page_size", String(query.pageSize ?? 20));

  return many(
    `/transactions?${params.toString()}`,
    transactionSchema,
    "Could not load your transactions.",
  );
}

export async function updateTransaction(
  id: string,
  input: {
    counterparty?: string;
    category?: string;
    amount_minor?: number;
    needs_review?: boolean;
  },
): Promise<Transaction> {
  return one(
    `/transactions/${id}`,
    transactionSchema,
    { method: "PATCH", body: JSON.stringify(input) },
    "Could not save that change.",
  );
}

export async function fetchCategories(): Promise<Category[]> {
  const page = await many(
    "/categories",
    categorySchema,
    "Could not load your categories.",
  );
  return page.items;
}

export async function createCategory(name: string): Promise<Category> {
  return one(
    "/categories",
    categorySchema,
    { method: "POST", body: JSON.stringify({ name }) },
    "Could not add that category.",
  );
}

export async function fetchRules(): Promise<Rule[]> {
  const page = await many("/rules", ruleSchema, "Could not load your rules.");
  return page.items;
}

export async function createRule(input: {
  pattern: string;
  category: string;
  backfill?: boolean;
}): Promise<Rule> {
  return one(
    "/rules",
    ruleSchema,
    { method: "POST", body: JSON.stringify(input) },
    "Could not save that rule.",
  );
}

export async function deleteRule(id: string): Promise<void> {
  await envelope(
    `/rules/${id}`,
    { method: "DELETE" },
    "Could not remove that rule.",
  );
}

export async function rerunRules(): Promise<Rerun> {
  return one(
    "/rules/rerun",
    rerunSchema,
    { method: "POST", body: "{}" },
    "Could not refile your transactions.",
  );
}

export async function markDuplicate(
  id: string,
  input: { duplicate: boolean; duplicate_of?: string },
): Promise<Transaction> {
  return one(
    `/transactions/${id}/duplicate`,
    transactionSchema,
    { method: "POST", body: JSON.stringify(input) },
    "Could not settle that duplicate.",
  );
}
