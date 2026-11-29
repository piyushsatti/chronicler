---
first-taken: 2026-07-27
last-updated: 2026-07-27
---

# 007: Keep a ledger table per domain and mandate one column shape through a mixin

## Context

`LEDGER-1` reads: "one append-only ledger convention for audit records, or a table per domain. `role_changes` is the cited precedent in three places, never as a mandate." It anticipates three domains each inventing their own audit table.

## Decision

**Keep a table per domain. Mandate one column shape, carried by a mixin.**

## Reasoning

Ten per-domain tables already exist and are load-bearing, each with real foreign keys and typed columns. They also carry per-domain read gating that already differs deliberately. Leaving things alone is what produced seven spellings: `role_changes` was already the cited precedent in three places and was copied by none of them. A precedent nobody follows is not a convention.

## Options turned down

- **One polymorphic `audit_events` table (entity_type, entity_id, JSON payload).** The textbook answer, and wrong here. Collapsing the ten tables means a large migration that trades typed, indexed, FK-enforced columns for a JSON blob, to fix a naming problem. It also loses the per-domain read gating.
- **Leave it alone and document `role_changes` as the precedent.** The status quo. A precedent nobody follows is not a convention.
- **Retrofit every existing table before the mixin is used.** Rejected as a gate, not as work. The old record points to a scope section that is not in the file.

## Consequences

- Enforced by: not enforced, unless the related interface names a schema check, test or CI job.
