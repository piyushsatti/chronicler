---
first-taken: 2026-10-10
last-updated: 2026-10-10
---

# 014: The agent worker claims jobs over HTTP

## Context

[api/013](/docs/decisions/api/013-worker-and-migrations.md) gave the API the agent question table and left answering to `apps/agent`. Discord already submits and polls over HTTP. The legacy RabbitMQ job bus is not part of the monorepo. The worker needs a durable pull path that does not reintroduce a broker. Interface: [agent-qa-http](/docs/interfaces/agent--api.md).

## Decision

`apps/api` exposes an ingest-secret **claim** route that atomically leases the oldest queued agent question and returns a `question.requested` payload. The worker finishes with `POST /v1/agent/questions/{id}/complete` for both `question.completed` and `question.failed`. Submit must create the backing job row and the question in one transaction.

## Reasoning

No reasons were recorded beyond the rejected options below.

## Options turned down

- **Restore RabbitMQ between Discord and agent.** Conflicts with "no queue broker by default"; Discord already HTTP-polls.
- **API embeds the model.** Violates the agent boundary in [api/013](/docs/decisions/api/013-worker-and-migrations.md).
- **Worker polls Postgres with a shared DB URL.** Couples Python to the API schema and credentials.

## Consequences

- [api/015](/docs/decisions/api/015-leased-work-with-fencing.md) specifies protocol 1 claim/renew/retry/complete, monotonic receipt fencing and fixed question deadlines. `background_jobs` owns terminal state; question reads derive `answered` / `failed`. `AGENT_INLINE_COMPLETE` remains a local stub only.
- Enforced by: OpenAPI/mux tests and agent HTTP lifecycle tests cover the seam. Disposable Postgres lease integration tests cover persistence and concurrency when executed.
- Reopen if: a second transport is required for production, or agent answering moves into the API process.
