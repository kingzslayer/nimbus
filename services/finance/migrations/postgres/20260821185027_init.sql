-- Create "mail_accounts" table
CREATE TABLE "mail_accounts" (
  "id" uuid NOT NULL DEFAULT gen_random_uuid(),
  "user_id" uuid NOT NULL,
  "provider" text NOT NULL DEFAULT 'gmail',
  "email" text NOT NULL,
  "access_token" text NOT NULL DEFAULT '',
  "refresh_token" text NOT NULL DEFAULT '',
  "token_expiry" timestamptz NULL,
  "history_id" bigint NOT NULL DEFAULT 0,
  "status" text NOT NULL DEFAULT 'connected',
  "last_synced_at" timestamptz NULL,
  "created_at" timestamptz NOT NULL,
  "updated_at" timestamptz NOT NULL,
  "deleted_at" timestamptz NULL,
  "created_by" uuid NULL,
  "updated_by" uuid NULL,
  PRIMARY KEY ("id"),
  CONSTRAINT "chk_mail_accounts_status" CHECK (status = ANY (ARRAY['connected'::text, 'expired'::text, 'disconnected'::text]))
);
-- Create index "idx_mail_accounts_deleted_at" to table: "mail_accounts"
CREATE INDEX "idx_mail_accounts_deleted_at" ON "mail_accounts" ("deleted_at");
-- Create index "ux_mail_accounts_user_provider" to table: "mail_accounts"
CREATE UNIQUE INDEX "ux_mail_accounts_user_provider" ON "mail_accounts" ("user_id", "provider");
-- Create "mail_messages" table
CREATE TABLE "mail_messages" (
  "id" uuid NOT NULL DEFAULT gen_random_uuid(),
  "user_id" uuid NOT NULL,
  "account_id" uuid NOT NULL,
  "gmail_message_id" text NOT NULL,
  "thread_id" text NOT NULL DEFAULT '',
  "from_address" text NOT NULL DEFAULT '',
  "subject" text NOT NULL DEFAULT '',
  "snippet" text NOT NULL DEFAULT '',
  "internal_date" timestamptz NOT NULL,
  "raw_body" text NOT NULL DEFAULT '',
  "parser_key" text NOT NULL DEFAULT '',
  "parse_status" text NOT NULL DEFAULT 'pending',
  "parse_error" text NOT NULL DEFAULT '',
  "parsed_at" timestamptz NULL,
  "created_at" timestamptz NOT NULL,
  "updated_at" timestamptz NOT NULL,
  "deleted_at" timestamptz NULL,
  "created_by" uuid NULL,
  "updated_by" uuid NULL,
  PRIMARY KEY ("id"),
  CONSTRAINT "chk_mail_messages_parse_status" CHECK (parse_status = ANY (ARRAY['pending'::text, 'parsed'::text, 'unmatched'::text, 'failed'::text, 'ignored'::text]))
);
-- Create index "idx_mail_messages_deleted_at" to table: "mail_messages"
CREATE INDEX "idx_mail_messages_deleted_at" ON "mail_messages" ("deleted_at");
-- Create index "idx_mail_messages_internal_date" to table: "mail_messages"
CREATE INDEX "idx_mail_messages_internal_date" ON "mail_messages" ("internal_date");
-- Create index "ix_mail_messages_user_status" to table: "mail_messages"
CREATE INDEX "ix_mail_messages_user_status" ON "mail_messages" ("user_id", "parse_status");
-- Create index "ux_mail_messages_account_gmail_id" to table: "mail_messages"
CREATE UNIQUE INDEX "ux_mail_messages_account_gmail_id" ON "mail_messages" ("account_id", "gmail_message_id");
-- Create "mail_senders" table
CREATE TABLE "mail_senders" (
  "id" uuid NOT NULL DEFAULT gen_random_uuid(),
  "user_id" uuid NOT NULL,
  "account_id" uuid NOT NULL,
  "address" text NOT NULL,
  "label" text NOT NULL DEFAULT '',
  "parser_key" text NOT NULL DEFAULT '',
  "enabled" boolean NOT NULL DEFAULT true,
  "created_at" timestamptz NOT NULL,
  "updated_at" timestamptz NOT NULL,
  "deleted_at" timestamptz NULL,
  "created_by" uuid NULL,
  "updated_by" uuid NULL,
  PRIMARY KEY ("id")
);
-- Create index "idx_mail_senders_account_id" to table: "mail_senders"
CREATE INDEX "idx_mail_senders_account_id" ON "mail_senders" ("account_id");
-- Create index "idx_mail_senders_deleted_at" to table: "mail_senders"
CREATE INDEX "idx_mail_senders_deleted_at" ON "mail_senders" ("deleted_at");
-- Create index "ux_mail_senders_user_address" to table: "mail_senders"
CREATE UNIQUE INDEX "ux_mail_senders_user_address" ON "mail_senders" ("user_id", "address") WHERE "deleted_at" IS NULL;
-- Create "sync_runs" table
CREATE TABLE "sync_runs" (
  "id" uuid NOT NULL DEFAULT gen_random_uuid(),
  "user_id" uuid NOT NULL,
  "account_id" uuid NOT NULL,
  "kind" text NOT NULL,
  "status" text NOT NULL DEFAULT 'queued',
  "queued_at" timestamptz NOT NULL,
  "started_at" timestamptz NULL,
  "finished_at" timestamptz NULL,
  "range_from" timestamptz NULL,
  "range_to" timestamptz NULL,
  "messages_seen" bigint NOT NULL DEFAULT 0,
  "messages_stored" bigint NOT NULL DEFAULT 0,
  "messages_failed" bigint NOT NULL DEFAULT 0,
  "transactions_created" bigint NOT NULL DEFAULT 0,
  "unmatched" bigint NOT NULL DEFAULT 0,
  "cursor" text NOT NULL DEFAULT '',
  "error" text NOT NULL DEFAULT '',
  "created_at" timestamptz NOT NULL,
  "updated_at" timestamptz NOT NULL,
  "deleted_at" timestamptz NULL,
  PRIMARY KEY ("id"),
  CONSTRAINT "chk_sync_runs_kind" CHECK (kind = ANY (ARRAY['backfill'::text, 'incremental'::text, 'manual'::text])),
  CONSTRAINT "chk_sync_runs_status" CHECK (status = ANY (ARRAY['queued'::text, 'running'::text, 'completed'::text, 'failed'::text]))
);
-- Create index "idx_sync_runs_account_id" to table: "sync_runs"
CREATE INDEX "idx_sync_runs_account_id" ON "sync_runs" ("account_id");
-- Create index "idx_sync_runs_deleted_at" to table: "sync_runs"
CREATE INDEX "idx_sync_runs_deleted_at" ON "sync_runs" ("deleted_at");
-- Create index "ix_sync_runs_status" to table: "sync_runs"
CREATE INDEX "ix_sync_runs_status" ON "sync_runs" ("status");
-- Create index "ix_sync_runs_user_queued" to table: "sync_runs"
CREATE INDEX "ix_sync_runs_user_queued" ON "sync_runs" ("user_id", "queued_at" DESC);
-- Create "transactions" table
CREATE TABLE "transactions" (
  "id" uuid NOT NULL DEFAULT gen_random_uuid(),
  "user_id" uuid NOT NULL,
  "message_id" uuid NOT NULL,
  "direction" text NOT NULL,
  "amount_minor" bigint NOT NULL,
  "currency" text NOT NULL DEFAULT 'INR',
  "occurred_at" timestamptz NOT NULL,
  "counterparty" text NOT NULL DEFAULT '',
  "counter_vpa" text NOT NULL DEFAULT '',
  "account_hint" text NOT NULL DEFAULT '',
  "method" text NOT NULL DEFAULT 'other',
  "reference_no" text NOT NULL DEFAULT '',
  "category" text NOT NULL DEFAULT '',
  "category_source" text NOT NULL DEFAULT 'none',
  "fingerprint" text NOT NULL DEFAULT '',
  "dedupe_status" text NOT NULL DEFAULT 'unique',
  "duplicate_of" uuid NULL,
  "needs_review" boolean NOT NULL DEFAULT false,
  "created_at" timestamptz NOT NULL,
  "updated_at" timestamptz NOT NULL,
  "deleted_at" timestamptz NULL,
  "created_by" uuid NULL,
  "updated_by" uuid NULL,
  PRIMARY KEY ("id"),
  CONSTRAINT "chk_transactions_category_source" CHECK (category_source = ANY (ARRAY['none'::text, 'auto'::text, 'manual'::text])),
  CONSTRAINT "chk_transactions_dedupe_status" CHECK (dedupe_status = ANY (ARRAY['unique'::text, 'open'::text, 'confirmed'::text, 'dismissed'::text])),
  CONSTRAINT "chk_transactions_direction" CHECK (direction = ANY (ARRAY['debit'::text, 'credit'::text])),
  CONSTRAINT "chk_transactions_method" CHECK (method = ANY (ARRAY['upi'::text, 'credit_card'::text, 'debit_card'::text, 'netbanking'::text, 'nach'::text, 'other'::text]))
);
-- Create index "idx_transactions_deleted_at" to table: "transactions"
CREATE INDEX "idx_transactions_deleted_at" ON "transactions" ("deleted_at");
-- Create index "idx_transactions_duplicate_of" to table: "transactions"
CREATE INDEX "idx_transactions_duplicate_of" ON "transactions" ("duplicate_of");
-- Create index "ix_transactions_user_fingerprint" to table: "transactions"
CREATE INDEX "ix_transactions_user_fingerprint" ON "transactions" ("user_id", "fingerprint");
-- Create index "idx_transactions_message_id" to table: "transactions"
CREATE UNIQUE INDEX "idx_transactions_message_id" ON "transactions" ("message_id");
-- Create index "idx_transactions_needs_review" to table: "transactions"
CREATE INDEX "idx_transactions_needs_review" ON "transactions" ("needs_review");
-- Create index "idx_transactions_reference_no" to table: "transactions"
CREATE INDEX "idx_transactions_reference_no" ON "transactions" ("reference_no");
-- Create index "ix_transactions_user_occurred" to table: "transactions"
CREATE INDEX "ix_transactions_user_occurred" ON "transactions" ("user_id", "occurred_at" DESC);
-- Create "categories" table
CREATE TABLE "categories" (
  "id" uuid NOT NULL DEFAULT gen_random_uuid(),
  "user_id" uuid NOT NULL,
  "name" text NOT NULL,
  "slot" bigint NOT NULL DEFAULT 0,
  "seeded" boolean NOT NULL DEFAULT false,
  "created_at" timestamptz NOT NULL,
  "updated_at" timestamptz NOT NULL,
  "deleted_at" timestamptz NULL,
  "created_by" uuid NULL,
  "updated_by" uuid NULL,
  PRIMARY KEY ("id")
);
-- Create index "idx_categories_deleted_at" to table: "categories"
CREATE INDEX "idx_categories_deleted_at" ON "categories" ("deleted_at");
-- Create index "ux_categories_user_name" to table: "categories"
CREATE UNIQUE INDEX "ux_categories_user_name" ON "categories" ("user_id", "name") WHERE "deleted_at" IS NULL;
-- Create "category_rules" table
CREATE TABLE "category_rules" (
  "id" uuid NOT NULL DEFAULT gen_random_uuid(),
  "user_id" uuid NOT NULL,
  "pattern" text NOT NULL,
  "category" text NOT NULL,
  "priority" bigint NOT NULL DEFAULT 100,
  "enabled" boolean NOT NULL DEFAULT true,
  "seeded" boolean NOT NULL DEFAULT false,
  "created_at" timestamptz NOT NULL,
  "updated_at" timestamptz NOT NULL,
  "deleted_at" timestamptz NULL,
  "created_by" uuid NULL,
  "updated_by" uuid NULL,
  PRIMARY KEY ("id")
);
-- Create index "idx_category_rules_deleted_at" to table: "category_rules"
CREATE INDEX "idx_category_rules_deleted_at" ON "category_rules" ("deleted_at");
-- Create index "ix_category_rules_user_priority" to table: "category_rules"
CREATE INDEX "ix_category_rules_user_priority" ON "category_rules" ("user_id", "priority");
-- Create index "ux_category_rules_user_pattern" to table: "category_rules"
CREATE UNIQUE INDEX "ux_category_rules_user_pattern" ON "category_rules" ("user_id", "pattern") WHERE "deleted_at" IS NULL;
