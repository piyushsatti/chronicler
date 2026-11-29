# HLR-API-039: Only the owning player writes character progression

**Kind:** constraint
**System:** [api](/docs/systems/api/README.md)

## Requirement

Only the owning player may write character progression or character logs, or initiate D&D Beyond sync.

## Conditions and scope

The 2026-09-16 amendment to shared/007 and shared/017 excludes platform owner, admin, verifier, DM and other staff from player-character mutation. Staff verification decisions remain separately ledgered; they do not grant these writes.

## Assessed by

Not yet decided.

## Basis

- [shared/007](/docs/decisions/shared/007-ownership-is-code.md): ownership is checked in code, and the 2026-09-16 amendment excludes platform owner, admin, verifier, DM and other staff from player-character mutation.
- [shared/017](/docs/decisions/shared/017-owner-and-admin-bypass.md): the owner and admin bypass is narrowed by the same amendment: staff are excluded from player-character mutation.
