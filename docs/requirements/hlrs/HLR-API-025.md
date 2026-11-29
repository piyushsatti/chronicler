# HLR-API-025: No in-app account-death transition

**Kind:** constraint
**System:** [api](/docs/systems/api/README.md)

## Requirement

No requirement for an in-app account-death transition exists. `MemberStatus.BANNED`/`INACTIVE` stay declared and unwritten by application code; that is accepted design, not a defect awaiting a fix.

## Conditions and scope

Withdrawn, the user's ruling 2026-07-30. Banning, when it happens, is a manual SQL update against production, outside the app entirely. There is no account-disable path in the app and none is wanted; adding one would be building a mechanism for a state the product does not need to reach through code.

## Assessed by

Not yet decided.

## Basis

- Not yet decided: no need or other basis is recorded.
