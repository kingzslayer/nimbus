import { z } from "zod";

export const accountSchema = z.object({
  id: z.string(),
  email: z.string(),
  status: z.enum(["connected", "expired", "disconnected"]),
  last_synced_at: z.string().optional(),
});

export const senderSchema = z.object({
  id: z.string(),
  address: z.string(),
  label: z.string(),
  parser_key: z.string(),
  enabled: z.boolean(),
});

export const parsersSchema = z.object({
  keys: z.array(z.string()),
});

export const syncRunSchema = z.object({
  id: z.string(),
  kind: z.enum(["backfill", "incremental", "manual"]),
  status: z.enum(["queued", "running", "completed", "failed"]),
  queued_at: z.string(),
  started_at: z.string().optional(),
  finished_at: z.string().optional(),
  messages_seen: z.number(),
  messages_stored: z.number(),
  messages_failed: z.number(),
  transactions_created: z.number(),
  unmatched: z.number(),
  error: z.string().optional(),
});

export const transactionSchema = z.object({
  id: z.string(),
  direction: z.enum(["debit", "credit"]),
  amount_minor: z.number(),
  currency: z.string(),
  occurred_at: z.string(),
  counterparty: z.string(),
  counter_vpa: z.string().optional(),
  account_hint: z.string().optional(),
  method: z.enum(["upi", "credit_card", "debit_card", "netbanking", "other"]),
  reference_no: z.string().optional(),
  category: z.string().optional(),
  category_source: z.enum(["none", "auto", "manual"]),
  dedupe_status: z.enum(["unique", "open", "confirmed", "dismissed"]),
  duplicate_of: z.string().optional(),
  needs_review: z.boolean(),
});

export const messageSchema = z.object({
  id: z.string(),
  subject: z.string(),
  snippet: z.string(),
  from_address: z.string(),
  internal_date: z.string(),
  parse_status: z.string(),
  parse_error: z.string().optional(),
});

export const summarySchema = z.object({
  out_minor: z.number(),
  in_minor: z.number(),
  net_minor: z.number(),
  count: z.number(),
  prev_out_minor: z.number(),
  prev_in_minor: z.number(),
  out_delta_basis: z.number(),
  projected_out_minor: z.number(),
  days_elapsed: z.number(),
  days_total: z.number(),
});

export const categorySchema = z.object({
  id: z.string(),
  name: z.string(),
  slot: z.number(),
  seeded: z.boolean(),
});

export const ruleSchema = z.object({
  id: z.string(),
  pattern: z.string(),
  category: z.string(),
  priority: z.number(),
  enabled: z.boolean(),
  seeded: z.boolean(),
  matches: z.number(),
});

export const deltaSchema = z.object({
  label: z.string(),
  current_minor: z.number(),
  previous_minor: z.number(),
  delta_minor: z.number(),
  count: z.number(),
});

export const recurringSchema = z.object({
  label: z.string(),
  amount_minor: z.number(),
  count: z.number(),
  last_at: z.string(),
  next_at: z.string(),
  yearly_minor: z.number(),
  interval_days: z.number(),
});

export const outlierSchema = z.object({
  id: z.string(),
  label: z.string(),
  amount_minor: z.number(),
  typical_minor: z.number(),
  occurred_at: z.string(),
});

export const healthSchema = z.object({
  parsed: z.number(),
  unmatched: z.number(),
  failed: z.number(),
  pending: z.number(),
  total: z.number(),
  last_at: z.string().optional(),
  quiet_days: z.number(),
});

export const impactSchema = z.object({
  out_minor: z.number(),
  in_minor: z.number(),
  count: z.number(),
});

export const rerunSchema = z.object({
  scanned: z.number(),
  updated: z.number(),
  skipped: z.number(),
});

export const seriesPointSchema = z.object({
  bucket: z.string(),
  out_minor: z.number(),
  in_minor: z.number(),
  count: z.number(),
});

export const groupSchema = z.object({
  label: z.string(),
  total_minor: z.number(),
  count: z.number(),
});

export const paginationSchema = z.object({
  page: z.number(),
  page_size: z.number(),
  total: z.number(),
  total_pages: z.number(),
});

export type Account = z.infer<typeof accountSchema>;
export type Sender = z.infer<typeof senderSchema>;
export type SyncRun = z.infer<typeof syncRunSchema>;
export type Transaction = z.infer<typeof transactionSchema>;
export type UnmatchedMessage = z.infer<typeof messageSchema>;
export type Summary = z.infer<typeof summarySchema>;
export type SeriesPoint = z.infer<typeof seriesPointSchema>;
export type Group = z.infer<typeof groupSchema>;
export type Pagination = z.infer<typeof paginationSchema>;
export type Category = z.infer<typeof categorySchema>;
export type Rule = z.infer<typeof ruleSchema>;
export type Delta = z.infer<typeof deltaSchema>;
export type Recurring = z.infer<typeof recurringSchema>;
export type Outlier = z.infer<typeof outlierSchema>;
export type Health = z.infer<typeof healthSchema>;
export type Impact = z.infer<typeof impactSchema>;
export type Rerun = z.infer<typeof rerunSchema>;
export type Bucket = "day" | "week" | "month";
