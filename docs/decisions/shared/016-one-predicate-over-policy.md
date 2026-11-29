---
first-taken: 2026-07-28
last-updated: 2026-07-28
---

# 016: One audience predicate over `policy` serves both body reads and listings

## Context

The body gate (`effective_body`) consults `policy`; the listing gate (`DocumentsRepo.scope_predicate`) does not. Its docstring claims parity but it branches on `visibility` only. `setDocumentVisibility` can set `policy` alone while `visibility` stays `public`, so titles leak in search/directories (FINDINGS 70). This depends on [shared/005](/docs/decisions/shared/005-scope-predicate-at-session.md), [shared/008](/docs/decisions/shared/008-denial-is-explicit.md), [shared/011](/docs/decisions/shared/011-one-closed-marker-set.md) and [shared/012](/docs/decisions/shared/012-renderers-never-know-viewer.md); the session attach shape follows [shared/015](/docs/decisions/shared/015-one-session-per-request.md). The boundary is described in [session-audience](/docs/systems/api/serving-a-request/session-audience.md).

## Decision

**A listing is an authorization surface.** Search, link picker, backlinks and directories ask the same question: may this viewer know this row exists?

**One specification, two interpreters:** declare the audience rule once over `policy`. Python evaluates it on a loaded row for body/read paths; SQL compiles it for listings. No consumer restates `and_`/`or_` over `Document.visibility`.

**Legacy `visibility` compiles into policy** via `compile_legacy_visibility`, not a parallel branch. Fail-closed: an unresolvable audience is absent from listings (the [shared/011](/docs/decisions/shared/011-one-closed-marker-set.md) lesson for rows).

**DOC-11:** render links to invisible documents; deny on click ([shared/008](/docs/decisions/shared/008-denial-is-explicit.md), [shared/012](/docs/decisions/shared/012-renderers-never-know-viewer.md)). The renderer must not drop links by viewer.

**Member search/listing:** the roster is public; the default status floor excludes banned/removed. Callers may narrow, not widen.

Search **coverage** (quests, characters, etc.) remains a product call; **access** for any type search reaches uses this predicate.

## Reasoning

Two implementations of one matrix drift; the convention already drifted once.

## Options turned down

- **Patch `scope_predicate` to also read `policy`.** Still two implementations of one matrix; the convention already drifted once.
- **Compile policy down to `visibility`.** Three enum values cannot express arbitrary principals; rounding toward `public` leaks.
- **Forbid policy-only writes at mutation.** Fixes one path; vestigial `visibility` remains wrong after #143.
- **Deny all policy-scoped rows in listings.** Fail-closed but breaks intentional sharing lists.
- **Per-viewer server index cache.** Its premise died with the connection-floor measurement ([shared/015](/docs/decisions/shared/015-one-session-per-request.md)).

## Consequences

- Every listing surface shares one clause factory. Policy migration makes documents safer in body view without widening enumeration.
- Enforced by: a single predicate module; listings and backlinks call it (including the joined source doc in `list_backlinks`).
- Reopen if: a second `Document.visibility` branch appears outside the one predicate.
- Reopen if: a surface lists rows without the predicate.
- Reopen if: a policy state appears that `compile_legacy_visibility` cannot express in reverse.
