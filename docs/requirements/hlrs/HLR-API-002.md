# HLR-API-002: Who may edit a character's profile fields

**Kind:** constraint
**System:** [api](/docs/systems/api/README.md)

## Requirement

The owning player, an admin, or the platform owner may edit a character's profile fields (`updateCharacterProfile`). No other principal may mutate a player character.

## Conditions and scope

Admins and the platform owner do not edit guild, status, progression, logs, verification submission, downtime, or D&D Beyond sync. Verifiers and other DMs have no profile grant.

## Assessed by

Not yet decided.

## Basis

- [shared/007](/docs/decisions/shared/007-ownership-is-code.md): the profile grant narrows the owner-only rule (November 7 amendment).
- [shared/017](/docs/decisions/shared/017-owner-and-admin-bypass.md): the 2026-09-16 exception to the owner-and-admin bypass is narrowed to profile fields.
