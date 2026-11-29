# HLR-API-036: Quest lifecycle is an explicit state machine

**Kind:** constraint
**System:** [api](/docs/systems/api/README.md)

## Requirement

The lifecycle is an explicit, named state machine, not an implicit one inferred from scattered checks: `open → full → played → closed`, with `cancelled` reachable only before play.

## Conditions and scope

`closed` and `cancelled` are terminal. Nobody has to read five service files to find the graph; it is one dict.

## Assessed by

Not yet decided.

## Basis

- Not yet decided: no need or other basis is recorded.
