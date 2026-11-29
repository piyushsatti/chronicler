---
first-taken: 2026-07-27
last-updated: 2026-07-27
---

# 012: Redaction completes on the server before markdown reaches any renderer

## Context

R6 and `HANDOFF-EDITING.md` §2 disagreed on whether redaction keys off renderer identity or viewer identity. `ContentRenderer` has no viewer-role check; it is safe only because callers pass server-redacted `effectiveBody`. The boundary is described in [scoped-body](/docs/systems/api/documents-and-audience/scoped-body.md).

## Decision

**Redaction completes before markdown reaches any renderer.** The renderer takes text, never an identity, so missing checks are correct-by-design, not accidental.

- **`effective_body` on the server is the only enforcement point.** Client marker parsing is for authoring only, never access control.
- Exception: [shared/021](/docs/decisions/shared/021-hide-reads-markers-client-side.md).
- **`SummaryDetailPage` must not re-parse an already-redacted body** client-side; correct output from two accidents is not a design.
- **One classifier keyed on `(kind, category)`** in one module (`pipeline` / `_CATEGORY_SCHEMAS` dispatch). Delete frontend `isRulingDocument`; classification ships as a document field ([api/008](/docs/decisions/api/008-lowest-layer-not-utils.md) placement).
- **Slugs are server-allocated in Python only** (`documents_repo` canonical). Delete both TypeScript slug helpers; region route fallback is not a document slug.
- **The region codex-entry body view does not exist** (`RegionHubPage` LORE tab is hardcoded prose). Not a requirement gap until product asks.

`document_revisions` stay raw-body, author-or-admin gated at the resolver, deliberately.

## Reasoning

No reasons were recorded beyond the rejections below.

## Options turned down

- **Renderer checks viewer role.** A third redaction engine; it duplicates the server gate and invites drift.
- **Client-side enforcement of audience.** A fourth parser; [shared/011](/docs/decisions/shared/011-one-closed-marker-set.md) exists because two already diverged.
- **Frontend re-derives ruling/category.** A hand-mirror of the backend; the same failure mode as the deleted `ROLE-1` pattern.
- **Client-computed document slugs.** Three implementations already disagree on one input string.
- **Close the region body gap now.** Product work not requested; the record states the gap.

## Consequences

- Every renderer path assumes pre-redacted input. Authoring may show authors their own markers; preview uses server `effective_body` per [web/001](/docs/decisions/web/001-one-editor-pluggable-body-field.md).
- Enforced by: server redaction before GraphQL returns body fields; deletion of client classification helpers when wired.
- Reopen if: a renderer gains viewer identity or re-parses for enforcement.
- Reopen if: a second `(kind, category)` classifier appears outside the one module.
