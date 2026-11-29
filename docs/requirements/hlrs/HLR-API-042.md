# HLR-API-042: Each read task borrows its own connection

**Kind:** constraint
**System:** [api](/docs/systems/api/README.md)

## Requirement

Each independent read/batch task borrows its own connection; no request-wide lock or session.

## Conditions and scope

The row states no further conditions.

## Assessed by

Real concurrent loader and pool-budget tests.

## Basis

- Not yet decided: no need or other basis is recorded.
