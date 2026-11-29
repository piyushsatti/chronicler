# HLR-API-037: Signup claims a slot by compare-and-swap

**Kind:** constraint
**System:** [api](/docs/systems/api/README.md)

## Requirement

Signup is a compare-and-swap on a row, not a read-then-write.

## Conditions and scope

A single conditional `UPDATE` claims a slot or fails; the fallback on failure is a waitlist, never a rejection, until the quest has actually been played, closed, or cancelled.

## Assessed by

Not yet decided.

## Basis

- Not yet decided: no need or other basis is recorded.
