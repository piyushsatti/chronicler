---
first-taken: 2026-07-17
last-updated: 2026-07-17
---

# 006: An empty DM table resolves to null, and a member owns at most one `dm_table`

## Context

Issue #144 needed answers for an empty DM table on a quest and for whether a member may own more than one `dm_table` document.

## Decision

**Empty state:** a quest whose DM has no table document resolves **`dmTable: null`**. The frontend shows a create CTA. The backend **never synthesizes a placeholder.**

**Uniqueness:** one `community` / `dm_table` document per member, enforced by the partial-unique index **`uq_documents_dm_table_per_member`** on `(created_by)` where `kind='community' AND category='dm_table' AND deleted_at IS NULL`. Soft-deleting frees the slot.

**Both** a service pre-check (`DuplicateDmTableError`) **and** the DB index are required. An `IntegrityError` from the index re-raises as the same error.

The category vocabulary starts as `{dm_table}`, with room to add values such as `player_intro` without a schema migration beyond constants.

## Reasoning

A placeholder would make `dmTable` never-null, push emptiness detection to the frontend by content inspection, and create rows nobody authored.

## Options turned down

- **Placeholder document.** Would make `dmTable` never-null, push emptiness detection to the frontend by content inspection, and create rows nobody authored.
- **Multiple tables per DM.** Drops the index and forces "which table does this quest use?", a product surface nobody requested. The index is the only thing to drop if wanted later.

## Consequences

- Quest GraphQL exposes null versus a real table distinctly. Duplicate create attempts fail at the service layer and at the database.
- Enforced by: the partial-unique index `uq_documents_dm_table_per_member`; `DuplicateDmTableError`; tests at the service and repository layers.
