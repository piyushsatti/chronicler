---
first-taken: 2026-07-15
last-updated: 2026-07-15
---

# 003: There is no per-viewer body cache; scoped blocks are spliced per request

## Context

`body_public` was one cached column per document. After [shared/002](/docs/decisions/shared/002-audience-policy-model.md), different viewers need different effective bodies for the same document. The boundary is described in [scoped-body](/docs/systems/api/documents-and-audience/scoped-body.md).

## Decision

**No per-viewer cache.** `body_public` survives only as the **public-audience projection**; member- and role-scoped blocks are **spliced per request**. Block audience is **declared in markup** (source of truth), not materialized as separate per-block grant rows. Documents with `policy IS NULL` may still fall back through legacy visibility until compiled into policy.

## Reasoning

Per-request assembly was the starred simpler option.

## Options turned down

- **Restructure the cache around scoped bodies.** Not chosen; per-request assembly was simpler.
- **Per-viewer cached blob.** One stored column cannot represent two redacted views of one document.

## Consequences

- Every policy-bearing read re-parses and re-assembles body content for the viewer. There is no memoization layer on the read path.
- Enforced by: per-request assembly in document read services; no cache keys on scoped body paths.
- Reopen if: a written ADR supersedes this decision.
