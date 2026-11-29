# HLR-API-012: Ten aggregate roots, not forty-five repositories

**Kind:** constraint
**System:** [api](/docs/systems/api/README.md)

## Requirement

The target is ten aggregate roots, not forty-five table-scoped repositories.

## Conditions and scope

The table-per-repository shape collapses into 10 roots, plus a handful of plain reference tables that get no boundary at all.

## Assessed by

Not yet decided.

## Basis

- [api/010](/docs/decisions/api/010-ten-roots.md): collapses the table-per-repository shape into 10 roots.
