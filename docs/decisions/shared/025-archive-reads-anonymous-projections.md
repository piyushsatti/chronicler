---
first-taken: 2026-10-29
last-updated: 2026-10-29
---

# 025: The Archive reads candidate IDs from a view and bodies from the current anonymous projection

## Context

The live Archive service needs database candidate IDs and current anonymous document bodies. `ProjectionReader` queries only `document_id`, while `AnonymousGraphqlSource` reads `effectiveBody` from the anonymous API. The boundary is described in [agent-qa-http](/docs/interfaces/agent--api.md).

## Decision

Use a **CQRS read model** for candidate IDs and the existing **Specification** for readability. `public.archive_documents_v1` exposes one UUID column, `document_id`, for non-deleted documents admitted by `document_readable` with an anonymous viewer. The view contains no body or marker logic.

At runtime, `ArchiveSource` revalidates candidates through the current anonymous GraphQL API. `is_eligible_public_document` admits only projections with a supported route and a non-empty public body.

This converges on one projection authority. The Go Document projector supplies `effectiveBody`, as required by [shared/012](/docs/decisions/shared/012-renderers-never-know-viewer.md). The database view identifies candidates without copying body projection rules.

## Reasoning

One projection authority avoids restating body rules: the Go projector owns `effectiveBody`, and the view only identifies candidates.

## Options turned down

- **Store or project bodies in the view.** It duplicates the Go projector or introduces a second body cache.
- **Read raw bodies from PostgreSQL.** It bypasses anonymous `effectiveBody` redaction.
- **Trust frozen snapshot bodies at runtime.** They can retain withdrawn content or an older public body.

## Consequences

- The live Archive service requires API migration `0015_archive_documents_view.sql` and an operator-managed identity with access to the view. `ArchiveSource` needs anonymous API access for each indexed body. A readable candidate can still be omitted because its route is unsupported or its projected body is empty.
- Enforced by: `TestArchiveDocumentsViewMigrationAnonymousEligibility` covers view eligibility and up, down, up. `ProjectionReader.all_document_ids` and `ProjectionReader.eligible_document_ids` select only IDs. `test_bootstrap_withdrawal_is_not_readable_or_indexable` and `test_bootstrap_reads_current_projection_after_public_body_changes` cover current anonymous body revalidation.
- Reopen if: the anonymous API cannot provide current projections for candidate IDs.
- Reopen if: Archive gains a body source that bypasses the Go Document projector.
