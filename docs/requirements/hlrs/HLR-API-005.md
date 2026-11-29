# HLR-API-005: Character is an aggregate root

**Kind:** constraint
**System:** [api](/docs/systems/api/README.md)

## Requirement

Character is one of ten aggregate roots. Its progression ledger, D&D Beyond mirror, downtime projects, and session logs commit inside the same boundary; nothing outside it touches those tables directly.

## Conditions and scope

No conditions are recorded.

## Assessed by

Not yet decided.

## Basis

- [api/010](/docs/decisions/api/010-ten-roots.md): the data model has ten aggregate roots, Character among them.
