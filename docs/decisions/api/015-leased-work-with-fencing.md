---
first-taken: 2026-10-10
last-updated: 2026-10-10
---

# 015: Agent questions use a leased work queue with a fencing token

## Context

[api/014](/docs/decisions/api/014-agent-worker-http-claim.md) gave the worker an HTTP claim path. This decision settles the lease and fencing protocol behind it. The user approved the public leased-worker seam and preserving the existing two-minute Discord journey. Interface: [agent-qa-http](/docs/interfaces/agent--api.md).

## Decision

Use the established **leased work queue with fencing token** pattern. `background_jobs` alone owns lifecycle, attempts, deadlines and monotonic receipt tokens. `agent_questions` holds request and result data and derives its public status from the backing job. No broker or duplicate question state machine is introduced.

A transaction locks the backing row, samples `clock_timestamp()` after that lock, checks the receipt and time bounds, then commits related state and result writes together through `uow.Runner.Do`. A claim increments the signed-64-bit token and the attempt count. Tokens cross HTTP as positive decimal strings. Expired claims may be reclaimed; stale workers cannot renew, retry or finish. The eighth exhausted claim becomes terminal. A generic stable-key re-enqueue resets attempts but preserves the token.

**Timing, agent questions:** lease 30 seconds, renewal 10 seconds. The deadline is immutable at 100 seconds from submission, including queue and retries. Stop model work 5 seconds before the deadline and bound delivery to the remaining budget. The caller is the existing Discord 120-second wait.

**Timing, Go delivery and maintenance jobs:** lease 120 seconds, renewal 40 seconds, deadline 10 minutes per attempt. Context cancellation plus receipt checks apply. The caller is the existing durable jobs.

These are accepted budgets, not measured production latency guarantees. Model and provider calls must use the remaining budget; renewal never extends the question deadline. A separate bounded Go worker sweep terminalizes overdue queued, running or retry questions with a safe `question.failed` result. Reads stay read-only. A full worker or database outage can still prevent a response within the caller budget.

**Wire contract:** [OpenAPI](/packages/contracts/openapi.yaml) is the wire authority. Claim requires `lease_protocol: 1`; empty legacy claims fail before taking work. Claim returns the request plus `question_deadline_at` and a lease. Renew returns the lease directly. Complete carries `lease_token` and a body `job_id` equal to the path. Retry carries the token and an enumerated reason; the API owns backoff. Submit and poll remain receipt-free.

**Acknowledgment:** the lean contract. An identical normalized terminal completion with the current token returns 204 without another write. Changed payloads and expired, superseded or released receipts return 409. Retrying an already released retry receipt returns 409; workers relinquish ownership after either 204 or 409. `question.failed` commits job `dead` and the failure result together.

**Operator cancellation:** the retained command uses the public job UUID without a worker receipt, including never-claimed queued work and released retries. It locks the row, samples the database clock and atomically projects question cancellation. Succeeded, dead, repair-required and cancelled rows stay immutable. This decision adds no public cancellation route.

**Migration:** the consolidated [initial schema](/apps/api/db/migrations/0001_init.sql) defines lease tokens, live timestamp checks, completion pairs, question deadlines and partial indexes. `agent_questions` has no lifecycle state column. This is a fresh-database baseline; the former incremental `0002_job_leases.sql` lock/preflight refusal and rollback guard are absent from the current migration set.

## Reasoning

No reasons were recorded beyond those in the options below.

## Options turned down

- **A broker or a duplicate question state machine.** Not introduced; `background_jobs` alone owns lifecycle.
- **A historical attempt ledger.** Not added; replay after a newer attempt is a conflict. Add one only if historical replay becomes an explicit requirement.
- **The former incremental `0002_job_leases.sql` migration.** Replaced by the consolidated initial schema.

## Consequences

- Existing Goose histories are unresolved (`SCHEMA-HISTORY-01`). Applying the current files does not rerun an already-applied version 1 or reconcile former versions 2 and 3. Do not convert or discard existing work or rewrite migration history. Existing-data reconciliation, production migration execution and enabling consumers each need their own reviewed operational approval. Initial-DDL execution must be verified on a separately admitted empty database; prior end-state fixtures do not prove it.
- Workers and API must adopt protocol 1 together. A stale binary receives 422 instead of taking unfenced work.
- Database fencing cannot undo a remote Discord or model effect; provider-side operations still need their own idempotency and reconciliation. Go workers cancel and await their active work; each lane processes a bounded batch so scheduling can advance, and question expiry uses an independent loop.
- Enforced by: pure state and HTTP tests cover stale receipts, reclaim, exact replay, bounds, cancellation ordering and deadlines. Disposable Postgres integration tests cover contention, post-lock clock sampling, terminal projection atomicity and rollback. Source and unit checks alone do not prove database execution, consumer timing, deployment or production effectiveness.
- Reopen if: historical replay becomes an explicit requirement.
