# HLR-API-048: Advancing time is idempotent

**Kind:** constraint
**System:** [api](/docs/systems/api/README.md)

## Requirement

Advancing time is idempotent: replaying the same advancement twice produces the same result, with no partial state possible in between.

## Conditions and scope

Already true and tested for the fill job (`regenerate_future`'s upsert). This requirement generalizes it to every future writer of `game_time_map`, not just this one.

## Assessed by

Not yet decided.

## Basis

- Not yet decided: no need or other basis is recorded.
