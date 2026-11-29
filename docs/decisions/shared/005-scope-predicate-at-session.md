---
first-taken: 2026-07-27
last-updated: 2026-07-27
---

# 005: The visibility predicate is registered once per request on the Session

## Context

Step 4's visibility predicate has to reach every load of a scoped entity, including loads a batching layer issues. The boundary is described in [session-audience](/docs/systems/api/serving-a-request/session-audience.md).

## Decision

**Step 4's visibility predicate is registered once per request on the SQLAlchemy `Session`, not written into each query. Every load of a scoped entity inherits it, including loads a batching layer issues.**

## Reasoning

The failure mode named in `GQL-SQL-6` is a loader added later by someone who did not know the rule.

## Options turned down

- **`Authority` as a required argument on every batch function.** It covers DataLoader only. Look-ahead pre-fetches and ORM eager loads are not batch functions and stay uncovered. Solving one third of the problem with a convention that looks like it solved all of it is worse than solving none.
- **A lint rule requiring `visible_to` in every `select()`.** It cannot see an eager load: `selectinload` emits its SELECT inside SQLAlchemy, from a `relationship()` declaration that contains no predicate to lint.
- **A test asserting every loader is predicate-covered.** Kept as a supplement, rejected as the mechanism. It catches what exists at the time it is written.
- **Database-side RLS as the primary.** It would work, and is `AUTH-4`'s question, not this one. Deferred rather than dismissed.

## Consequences

- This ruling remains binding until a reopen trigger fires or a new ADR supersedes it.
- Enforced by: not enforced unless the related interface names a schema check, test, or CI job.
- Reopen if: a written ADR supersedes this decision.
