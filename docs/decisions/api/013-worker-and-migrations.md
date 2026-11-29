---
first-taken: 2026-10-09
last-updated: 2026-10-09
---

# 013: A separate worker binary owns Discord delivery and jobs, and goose runs the migrations

## Context

Discord delivery and scheduled jobs (reconcile, game-time fill, idempotency purge) ran outside the Python API process. The Go port needs one owner for the worker and one migrations tool. Postgres starts fresh; there is no production Alembic history to carry. The interfaces are `apps/api/cmd/worker` and `apps/api/db/migrations`.

## Decision

- **`apps/api/cmd/worker`** owns Discord delivery (desired-revision pattern) and the scheduled jobs. It is a separate binary from `cmd/api`, in the same module.
- **The migrations tool is [goose](https://github.com/pressly/goose).** SQL files live in `apps/api/db/migrations`, one file per aggregate root where practical.
- **Agent questions:** `internal/agent` in the API owns the job table and HTTP routes (`POST`/`GET /v1/agent/questions`). `apps/agent` is the worker that answers them; the API does not embed the model.

## Reasoning

Goose is SQL-first and matches the "migrations are the schema" rule with less ceremony. A worker inside the API process would block HTTP under Discord rate limits, and the old design already separated them.

## Options turned down

- **Atlas.** Goose is SQL-first and matches the "migrations are the schema" rule with less ceremony.
- **Worker inside the API process.** Blocks HTTP under Discord rate limits; the old design already separated them.
- **API embeds the agent model.** Violates the `apps/agent` boundary.

## Consequences

- Compose runs `api` and `worker`. Staging and production run both. Agent routes enqueue work for `apps/agent` over HTTP claim/complete ([api/014](/docs/decisions/api/014-agent-worker-http-claim.md)); there is no RabbitMQ.
- Enforced by: Compose and CI must start both binaries; migrations apply in CI before tests.
- Reopen if: a second job store is introduced, or agent answering moves into the API process.
