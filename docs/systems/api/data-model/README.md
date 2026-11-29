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

R-ids for this system: [../requirements/by-system/data-model.md](/docs/requirements/by-system/data-model.md) (when present). Index: [../requirements/index.md](/docs/requirements/index.md).

## Pages

- [schema-v2](/docs/systems/api/data-model/schema-v2.md): v2 database schema reference.
- [database](/docs/systems/api/data-model/database.md): notes on the Postgres schema under `apps/api/db/`, with [design](/docs/systems/api/data-model/database-design.md), [patterns](/docs/systems/api/data-model/database-patterns.md) and [tables](/docs/systems/api/data-model/database-tables.md).
