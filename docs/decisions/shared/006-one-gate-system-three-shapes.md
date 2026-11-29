---
first-taken: 2026-07-27
last-updated: 2026-07-27
---

# 006: One gate system with three shapes; `KIND_GATES` stops existing

## Context

`KIND_GATES` acted as a second gate system beside role permissions. The user ruled on 2026-07-27: **no two gate systems.** The boundary is described in [live-authority](/docs/systems/api/identity-lifecycle/live-authority.md).

## Decision

**`KIND_GATES` stops existing as a second gate system.** The five create gates fold into **one system, three shapes**; only the first becomes data:

| Shape                     | Examples                              | Treatment                                                                             |
| ------------------------- | ------------------------------------- | ------------------------------------------------------------------------------------- |
| Role permission           | `rule` → admin or verifier            | `document.create.rule` in `role_permissions`                                          |
| "Any member" role check   | `codex_entry`, `summary`, `community` | `document.create.<kind>` on a base member role                                        |
| Structural refusal        | `quest_brief` → `False`               | **Delete the entry.** Service refuses the kind; real creation stays on the quest flow |
| Resource-scoped authority | Location create/edit                  | **Not this table**: routed to AUTH-6 (archon owns region), ReBAC-shaped               |

**`quest_brief` must not become a permission:** `False` means "this door is not the door," not "nobody holds the permission." Making it a grant would be one `INSERT` away from bypass on a live-editable matrix ([shared/007](/docs/decisions/shared/007-ownership-is-code.md), ROLE-1).

**Invariant gates stay code.** Assignment is data; not every gate is an assignment.

## Reasoning

The user's rule is no two gate systems. A seven-day production window in which any member could publish rules showed that lambda gates are easy to miss.

## Options turned down

- **Keep `KIND_GATES` parallel to `role_permissions`.** That is two gate systems, and the seven-day window above showed lambda gates are easy to miss.
- **Encode `quest_brief` as a permission granted to nobody.** The guarantee would become editable data, which violates structural refusal.
- **Force location archon checks into RBAC rows.** Region ownership is resource-scoped and belongs in AUTH-6.

## Consequences

- Create-kind permissions move into the vocabulary/assignment model.
- Location gates remain until AUTH-6 lands.
- Enforced by: migration of foldable gates to `document.create.*` permissions; removal of the direct `quest_brief` create path.
- Reopen if: a written ADR supersedes this decision.
