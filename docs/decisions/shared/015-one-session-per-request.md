---
first-taken: 2026-07-28
last-updated: 2026-07-30
---

# 015: Every resolver field, DataLoader batch and prefetch opens its own session; no lock

## Context

`with_resolver_session` opened an isolated session per call (~8 connections per hot page vs pool 15). The "~330 ms GraphQL floor" measured as TCP+TLS setup, not engine work; Postgres execution ~0.033 ms. The binding scarce resource is **pooled connections**, not milliseconds. This closes AUTH-7's deferred gateway trigger (pre-resolution cost was connection setup). The boundary is described in [session-audience](/docs/systems/api/serving-a-request/session-audience.md).

## Decision

Session-per-task, **no lock**. Every resolver field, DataLoader batch, and look-ahead prefetch opens its own session via `with_resolver_session`. The authoritative requirement is [serving-a-request R1](/docs/requirements/by-system/serving-a-request.md).

Size `pool_size` / `max_overflow` explicitly, and honor batching decisions (`GQL-SQL-3` etc.); the connection budget remains the ceiling. Supavisor transaction mode (6543) is deferred until pool waits or backend limits approach (API + scheduler + operator CLI spenders).

## Reasoning

A task-reentrant lock still deadlocked against real Strawberry DataLoaders. A hang is production-fatal and the lock is not reentrant.

## Options turned down

- **One database session per GraphQL request, with sibling resolvers serialized on an `asyncio.Lock`.** It deadlocked against real Strawberry DataLoaders, even with a task-reentrant lock.
- **Session per resolver (status quo).** Couples page complexity to connection count; ~2 concurrent detail views before pool exhaustion.
- **Query cost / depth limits alone.** They guard a resource that measurement shows is not scarce (ms-level query cost).
- **Gateway for AUTH-7 before measuring.** The floor was connection setup; a gateway pays it too.
- **Transaction-mode pooler without a trigger.** Move when waits appear.

## Consequences

- [shared/005](/docs/decisions/shared/005-scope-predicate-at-session.md) attaches to whichever session shape is live: one listener per session opened, not one per request. [api/010](/docs/decisions/api/010-ten-roots.md) eager loads stay inside aggregates on the session that holds the predicate.
- Enforced by: `with_resolver_session` / context wiring; explicit pool settings in `db/session.py`.
- Reopen if: pool waits appear in production.
- Reopen if: a resolver is measured holding DB work during slow non-DB work.
- Reopen if: the surface is opened to untrusted clients (revisit depth limits).
