# HLR-API-050: Only time_v2 converts real and game time

**Kind:** constraint
**System:** [api](/docs/systems/api/README.md)

## Requirement

No consumer computes a real-to-game or game-to-real conversion itself. Every consumer asks `time_v2` (or its read-model wrapper) and renders what comes back.

## Conditions and scope

`calendar_v2`, `quests` and `home_v2` all delegate. This requirement is the one to actively protect, not to build.

## Assessed by

Not yet decided.

## Basis

- Not yet decided: no need or other basis is recorded.
