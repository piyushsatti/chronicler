---
first-taken: 2026-07-15
last-updated: 2026-07-15
---

# 005: Tags are fold-matched at write time, with no canon table

## Context

Freehand tags (including from phones) fragment the value set with casing and whitespace variants. Genre filtering needed a demonstrable acceptance path.

## Decision

**Fold-match at write time** against live distinct values: trim, collapse whitespace, casefold for matching only, and **reuse the first-authored casing** for display. De-dupe within the input. Storage stays the same `text[]`, with **no canon table, migration or backfill**.

**Ship now:** genre normalization plus a **genre filter** mirroring the existing quest `tag` filter. **Fast-follow:** terrain normalization after location canon landed.

The shared primitives are **`fold_key`** and **`normalize_tags`** in the tag normalization service.

A staff merge/dedup tool and a historical backfill are **deferred**. Revisit only if genre sprawl becomes real.

## Reasoning

No reasons were recorded.

## Options turned down

- **Canon table with migration and backfill.** Not rejected outright; explicitly deferred until sprawl warrants it.

## Consequences

- New writes converge on existing distinct tags without a curated vocabulary table. Terrain normalization remains a follow-on.
- Enforced by: `normalize_tags` and `fold_key`; the genre filter on quest list inputs.
