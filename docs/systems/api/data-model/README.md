# The data model has ten nouns, not forty-five, and each owns a door

**Map:** [systems.md](/docs/README.md)

## What it is

The target is ten aggregate roots, not forty-five table-scoped repositories.

## Interfaces

| Interface                                      | Role              |
| ---------------------------------------------- | ----------------- |
| [graphql-schema](/docs/interfaces/web--api.md) | Nouns on the wire |

## Implemented by

| App        | Local docs                                |
| ---------- | ----------------------------------------- |
| `apps/api` | [api system](/docs/systems/api/README.md) |

## Requirements

- [HLR-API-012](/docs/requirements/hlrs/HLR-API-012.md): Ten aggregate roots, not forty-five repositories.
- [HLR-API-013](/docs/requirements/hlrs/HLR-API-013.md): Boundaries are copied from existing pairs and keys.
- [HLR-API-014](/docs/requirements/hlrs/HLR-API-014.md): A test enforces the aggregate boundaries.
- [HLR-API-015](/docs/requirements/hlrs/HLR-API-015.md): Across a boundary, hold an id and nothing else.

## Pages

- [schema-v2](/docs/systems/api/data-model/schema-v2.md): v2 database schema reference.
- [database](/docs/systems/api/data-model/database.md): notes on the Postgres schema under `apps/api/db/`, with [design](/docs/systems/api/data-model/database-design.md), [patterns](/docs/systems/api/data-model/database-patterns.md) and [tables](/docs/systems/api/data-model/database-tables.md).

## Assumptions

| #   | Assumption                                                                                                                                                                                  | If wrong                                                                                                                                                                           |
| --- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | ---------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| A1  | The 12 documented same-transaction pairs and the composite foreign keys are a complete map of where consistency must hold                                                                   | A boundary is drawn in the wrong place, and the fix is to correct that boundary, not to abandon the pattern                                                                        |
| A2  | An import-graph test can distinguish "root's own repository" from "everything else" cleanly enough to enforce without constant exemptions                                                   | The boundary needs exemptions to ship, which [api/010](/docs/decisions/api/010-ten-roots.md) names as the signal that the boundary itself is misdrawn                              |
| A3  | No same-transaction pair crosses two roots in a way that cannot be modelled as an ordinary cross-root transaction (write root A, then write root B, both succeed or the caller compensates) | A genuine two-root invariant exists, and one of the ten roots is wrong, not just its implementation                                                                                |
| A4  | Reference tables (`unlockables`, `backstories`, `creation_catalog`, `terrain_movement_rules`) truly carry no invariant of their own                                                         | One of them gains a real consistency rule later (e.g. an unlock grant that must agree with a member's unlocked-items row) and needs promotion to an aggregate it currently isn't   |
| A5  | Migrating one aggregate root at a time, never partially, is achievable without two live conventions coexisting past a single merge                                                          | A root ships half-migrated across more than one merge, and the codebase runs two door-policies for the same tables at once, which is worse than the 45-repo status quo it replaces |
