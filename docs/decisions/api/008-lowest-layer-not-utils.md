---
first-taken: 2026-07-28
last-updated: 2026-07-28
---

# 008: No `utils` package; shared code moves to the lowest layer all consumers already depend on

## Context

STRUCT-1 asked for a shared utilities module. A survey showed the cited duplications belong in **different layers**, not one grab-bag.

## Decision

**No `utils` package.** A shared thing moves to the **lowest existing layer that all of its consumers already depend on.**

Examples from the survey: pure date helpers go to `domain/`; SQL `LIKE` escaping goes to `db/v2/`; scattered `_is_admin` copies are **deleted** through the ownership work ([shared/007](/docs/decisions/shared/007-ownership-is-code.md)), not centralized.

**STRUCT-2:** **no backend reuse gate now.** The duplications trace to structural causes already addressed by in-flight decisions (auth consolidation, ledger shape, placement rule). **Revisit** after PRs 1-4 if any function still has **three or more copies**. STRUCT-2 was reopened on 2026-07-28 for a frontend reuse gate; the backend ruling is unchanged.

## Reasoning

A grab-bag has no position in the dependency graph. A backend lint gate now would catch symptoms while the causes are being removed.

## Options turned down

- **Shared `utils` / grab-bag module.** No position in the dependency graph; hides unlike concerns; becomes a cycle magnet.
- **Backend duplication lint gate immediately.** Catches symptoms while causes are being removed; there is no AST lint infrastructure yet.
- **Pre-emptive shared auth helpers.** They would be deleted by PR 1 and the ownership ruling.

## Consequences

- New shared code lands in `domain/`, `db/v2/base.py` or existing layer modules, never in a new sibling `utils`.
- Enforced by: the import graph and layer conventions; consolidation is tracked when touching affected files.
- Reopen if: three-or-more-copy duplication survives PRs 1-4, then reconsider a gate.
