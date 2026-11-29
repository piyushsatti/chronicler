# Ownership is one relation in code, and two live writes bypass it anyway

**Map:** [systems.md](/docs/README.md)

## What it is

A character has exactly one owner, `characters.owner_id`, set once at creation and checked in code on every write. It is never an editable table row. [shared/007](/docs/decisions/shared/007-ownership-is-code.md)

## Interfaces

| Interface                                                                | Role                       |
| ------------------------------------------------------------------------ | -------------------------- |
| [live-authority](/docs/systems/api/identity-lifecycle/live-authority.md) | Ownership and bypass rules |

## Implemented by

| App        | Local docs                                |
| ---------- | ----------------------------------------- |
| `apps/api` | [api system](/docs/systems/api/README.md) |
| `apps/web` | [web system](/docs/systems/web/README.md) |

## Requirements

- [HLR-API-001](/docs/requirements/hlrs/HLR-API-001.md): A character has one owner, fixed at creation.
- [HLR-API-002](/docs/requirements/hlrs/HLR-API-002.md): Who may edit a character's profile fields.
- [HLR-API-003](/docs/requirements/hlrs/HLR-API-003.md): Everything but profile fields is owner-only.
- [HLR-API-004](/docs/requirements/hlrs/HLR-API-004.md): Trust gates only quest signup.
- [HLR-API-005](/docs/requirements/hlrs/HLR-API-005.md): Character is an aggregate root.
- [HLR-API-006](/docs/requirements/hlrs/HLR-API-006.md): A character needing approval has a resolvable D&D Beyond link.
- [HLR-API-007](/docs/requirements/hlrs/HLR-API-007.md): A failed D&D Beyond sync stays visible.
- [HLR-API-008](/docs/requirements/hlrs/HLR-API-008.md): D&D Beyond payload drift fails visibly.

## Requirement notes

The September 16 owner-only amendment remains authoritative for every mutation except profile fields. The November 7 amendment lets an admin or the platform owner edit those fields on the character page. Owners still initiate sync and every other character change. Staff inspect and record decisions, with no sync or non-profile edit in the review queue. [Addressed notifications](/docs/systems/api/community-and-social/notifications.md) governs owner feedback from a decision.

Current source has `AdminReviewPage`, `CharacterVerifyTab` and `useCharacterVerifyTab`, including approve/change-request controls and an expected submission timestamp. Their REST queue/decision paths exist in field routing and feature-local MSW, but the Go character read slice does not mount those commands or a DDB sync/parser. `character_ddb_mirrors` stores payload/sync time, not persistent failure state. The consolidated schema has no character DDB URL field; the GraphQL/web views still expose one. R6–R8 and native decision behavior therefore remain unfinished; this documentation does not select a new public contract or persistence design.

Remaining user choices: gate at submission or approval; define successful resolution and maximum evidence age; decide legacy linkless admission/backfill; choose failure persistence/retention and retry behavior; authorize fixture capture and choose manual/scheduled/CI drift checks. The verifier UI's former "no frontend page" verdict is superseded by actual current source, while end-to-end functionality remains unverified.

## Assumptions

| #   | Assumption                                                                                                                                                                                           | If wrong                                                                                                                                                                         |
| --- | ---------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | -------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| A1  | Every character write that checks ownership uses one of [shared/007](/docs/decisions/shared/007-ownership-is-code.md)'s declared breadths, so an unnamed check is the exception rather than the rule | The two live defects here are not isolated; other character writes carry the same silent over-permission, undetected until the next survey                                       |
| A2  | A four-value `character_status` enum with no `rejected` state is acceptable, so a rejection is recoverable only by reading the `verifications` ledger                                                | A rejected character is indistinguishable from a never-reviewed one to anything reading `characters.status` alone, and a submitter has no status to check beyond "still pending" |
| A3  | A recovered DDB integration retains an explicit, revalidated SSRF-safe host/redirect policy.                                                                                                         | The historical `ALLOWED_HOSTS` design is not evidence of a Go integration or current DDB host validity.                                                                          |
| A4  | The historical "any DM may sync/adjust XP" findings describe the surveyed legacy implementation.                                                                                                     | They do not authorize staff mutation and are not a current Go runtime verdict; R2/R3 and the September 16 amendment supersede that breadth.                                      |
