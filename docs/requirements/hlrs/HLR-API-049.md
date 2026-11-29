# HLR-API-049: Clock changes keep prior value, actor and time

**Kind:** constraint
**System:** [api](/docs/systems/api/README.md)

## Requirement

Every change to the clock's trajectory (an anchor create or edit) is durably recorded with its prior value, who made it, and when: recoverable after the fact, not just inferable from the current row.

## Conditions and scope

`update_anchor` overwrites in place; the previous trajectory is unrecoverable once a new anchor is saved.

## Assessed by

Not yet decided.

## Basis

- Not yet decided: no need or other basis is recorded.
