# HLR-API-030: System mode is a stored value

**Kind:** constraint
**System:** [api](/docs/systems/api/README.md)

## Requirement

`system` mode is a stored value, not the absence of a value. A member who has never chosen resolves through `system`, and a member who explicitly picks `system` is indistinguishable from them by design.

## Conditions and scope

A null-means-system encoding cannot represent "I chose to follow the OS" versus "I have not chosen", and the tri-state toggle has to render one of three positions on first load with no round trip.

## Assessed by

Not yet decided.

## Basis

- Not yet decided: no need or other basis is recorded.
