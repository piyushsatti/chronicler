---
first-taken: 2026-07-15
last-updated: 2026-07-25
---

# 002: Every visibility unit has a signed-principal audience, resolved by one engine

## Context

Visibility must govern whole documents and individual blocks (for example DM-only paragraphs inside an otherwise public summary). The boundary is described in [scoped-body](/docs/systems/api/documents-and-audience/scoped-body.md).

## Decision

**A visibility unit (document or block) has an audience: a set of signed principals.** One engine resolves access at both levels. The document is the outer gate; **blocks may only narrow inward, never re-grant.**

Policy principals: `role:R`, `!role:R`, `member:X`, `!member:X`. **Resolution:** explicit member deny → deny; explicit member allow → allow; else role match with deny winning ties; **default deny.** Author always sees own work. **Admin and platform owner** bypass read/write predicates per [shared/017](/docs/decisions/shared/017-owner-and-admin-bypass.md), with privileged actions auditable.

Legacy `documents.visibility` **folds into** this model (one engine). **`[!spoiler]`** is presentation (client blur in public body), not server-side secrecy. **`[!dm]`** and member-scoped markers are server-stripped.

Author-facing markup is exactly three markers: `[!dm]`, `[!spoiler]`, `[!dm:@handle]`, mapping to policy as specified. There is no general `[!audience …]` grammar in v1. Malformed attempts at known markers fail closed (impossible policy). Unrecognized marker handling fails closed, aligned with the frontend.

## Reasoning

There is no role hierarchy to build "superior sees subordinate" visibility on. Roles are flat capabilities.

## Options turned down

- **Role hierarchy.** There is no honest ordering. An implicit "superior sees all" over-shares (for example an archon reading DM secrets) and fights flat-capability checks.
- **Named reusable audience groups.** Deferred (YAGNI); a possible additive layer later.
- **Full `[!audience …]` grammar with NOT-principals in markup.** Deferred; a smaller parser reduces adversarial surface.

## Consequences

- Body reads assemble per viewer without a per-viewer cached blob ([shared/003](/docs/decisions/shared/003-scoped-body-cache.md)).
- Listing surfaces must eventually share the same policy semantics ([shared/016](/docs/decisions/shared/016-one-predicate-over-policy.md)).
- Audited 2026-07-25: implemented.
- Enforced by: `resolve_audience` and the marker pipeline in `services/documents_v2/`; adversarial coverage in `tests/backend/v2/test_audience.py`.
- Reopen if: a written ADR supersedes this decision.
