# Nimbus

**The day is done. Nimbus isn't.**

A personal agent that keeps the things you never remember to write down — what you spent, how you moved, where your hours went — and hands them back before you think to ask.

Today it does money. It reads your bank's alert mail, turns every debit and credit into a transaction, files it against a rule, and shows you the month while it is still happening.

## How it works

```
gmail alert mail  →  deterministic parsers  →  transactions  →  the money surface
```

No model in the parse path and no broker in the pipeline. `mail_messages.parse_status` and `sync_runs.cursor` are the queue. Mail that matches no rule keeps its body and waits, and a replay picks it up the moment you add the rule that reads it.

## The pieces

- **auth** — Go, `:8000` — email OTP, Google sign-in, sessions
- **finance** — Go, `:8100` — Gmail sync, parsing, transactions, analytics
- **finance worker** — Go — claims queued sync runs and polls on a schedule
- **web** — Next 16, `:3000` — the surfaces

Shared Go packages live in `pkg/`. Postgres and Redis back everything.

## Running it

You will need Go 1.25, Node with pnpm, Postgres, Redis, and [atlas](https://atlasgo.io).

```sh
cp .env.example .env
cp apps/web/.env.example apps/web/.env.local
make install
make db-create
make db-migrate
```

Then four processes, one per terminal:

```sh
make auth
make finance
make worker
make web
```

Fill in the Google OAuth client and the Resend key in `.env` before you sign in. Signing in and connecting Gmail are two separate consents — the mailbox scope is never bolted onto the login.

`make` on its own lists everything.

## Schema

Each service keeps exactly one migration file, edited in place rather than stacked. The GORM models in `internal/model/db/` are the source atlas diffs against, so the two have to agree. After editing a migration, run `make db-hash`.

## Checks

```sh
make check
```

Builds both Go services and the web app, vets, runs the tests, and typechecks the front end.
