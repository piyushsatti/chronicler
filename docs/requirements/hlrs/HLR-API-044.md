# HLR-API-044: Expected failures are Go error values

**Kind:** constraint
**System:** [api](/docs/systems/api/README.md)

## Requirement

Expected failures use Go apierr values. GraphQL exposes the six accepted codes in errors.extensions.code; unexpected failures stay opaque INTERNAL.

## Conditions and scope

The row states no further conditions.

## Assessed by

Real transport/authority and mounted negative cases.

## Basis

- Not yet decided: no need or other basis is recorded.
