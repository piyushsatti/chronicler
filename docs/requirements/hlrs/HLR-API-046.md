# HLR-API-046: One authority advances the game clock

**Kind:** constraint
**System:** [api](/docs/systems/api/README.md)

## Requirement

Exactly one authority may advance the game clock, and that authority is a property of the CODE PATH, not a count of how many callers happen to exist today.

## Conditions and scope

It holds today only because 2 functions call `regenerate_future`. Nothing enforces that a 3rd can't be added; the guarantee is accidental, not structural.

## Assessed by

Not yet decided.

## Basis

- Not yet decided: no need or other basis is recorded.
