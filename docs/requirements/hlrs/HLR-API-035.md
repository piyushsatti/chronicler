# HLR-API-035: Every theme and mode cell passes the contrast floors

**Kind:** quality
**System:** [api](/docs/systems/api/README.md)

## Requirement

Every theme × mode cell is validated against the contrast floors (WCAG AA, plus the not-too-dark-ground rule C13) before it is selectable, and a cell that fails is not shippable.

## Conditions and scope

10 palettes shipping at launch is 10 independent chances to ship an unreadable surface; the as-is system has no validation on theme data at all (`upsertUnlockable` accepts raw JSON, assumption A1).

## Assessed by

Not yet decided.

## Basis

- Not yet decided: no need or other basis is recorded.
