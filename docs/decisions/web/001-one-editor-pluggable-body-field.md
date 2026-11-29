---
first-taken: 2026-07-27
last-updated: 2026-07-27
---

# 001: One editor shell with a pluggable body field

## Context

DOC-6 assumed three competing editors. A survey found one shell: `AudienceBlockField` is a **body field** swapped by the summary adapter, and `HomeContentEditor` is unreachable (disabled trigger).

## Decision

**One editor shell. The body field is pluggable.** `LiveEditor` is the default; the marker-aware field is a **capability of the shell**, not a rival editor. This fixes [shared/011](/docs/decisions/shared/011-one-closed-marker-set.md) structurally by putting marker awareness on every body, not on summaries only.

**Delete `HomeContentEditor`** (unreachable).

- **EDIT-1:** "Save draft" must call **`update_document`**. Keep `localStorage` as a crash-recovery buffer only.
- **EDIT-2:** document-level undo is required (per-line textareas break native undo).
- **EDIT-3:** optimistic concurrency. The client sends the loaded **`updated_at`**; the server rejects if it moved. Reject pessimistic locks and merge/CRDT for this product.
- **EDIT-4:** the Preview tab gains an audience selector calling the server's **`effective_body`**, not a fourth client parser.

## Reasoning

There is already one shell; the variation is the body field only. Locks bring a lock lifetime and stale-lock story for rare co-editing, and a merge UI or CRDT is an order of magnitude more machinery than a conflict error. A client-side parser would be a fourth one: the marker ruling exists because three already diverged.

## Options turned down

- **Three independent editor widgets.** Already one shell; the variation is the body field only.
- **Pessimistic locking.** Lock lifetime and a stale-lock story for rare co-editing.
- **Merge UI / CRDT.** An order of magnitude more machinery than a conflict error.
- **Client-side preview redaction.** A fourth parser; [shared/011](/docs/decisions/shared/011-one-closed-marker-set.md) exists because three already diverged.

## Consequences

- Authoring surfaces share save, publish and the leave guard. Redaction becomes verifiable in preview.
- Enforced by: the editor shell adapters; the draft save is wired to the backend when implemented.
