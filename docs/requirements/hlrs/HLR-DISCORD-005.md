# HLR-DISCORD-005: Identity is minted in exactly one place

**Kind:** constraint
**System:** [discord](/docs/systems/discord/README.md)

## Requirement

Identity is minted in exactly one place, and every other consumer of a Discord id reads that mapping without creating it.

## Conditions and scope

Already true (`ensure_member` is the sole mint point); stated as a requirement so a future write path can't quietly become a second mint point.

## Assessed by

Not yet decided.

## Basis

- Not yet decided: no need or other basis is recorded.
