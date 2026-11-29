# Serving a request: session per task, no lock

**Map:** [systems.md](/docs/README.md)

## What it is

The scarce resource is a pooled connection, not a millisecond. Postgres executes the query

## Interfaces

| Interface                                                                   | Role                      |
| --------------------------------------------------------------------------- | ------------------------- |
| [live-authority](/docs/systems/api/identity-lifecycle/live-authority.md)    | Authority at the boundary |
| [session-audience](/docs/systems/api/serving-a-request/session-audience.md) | One session per request   |
| [graphql-schema](/docs/interfaces/web--api.md)                              | Request surface           |

## Implemented by

| App        | Local docs                                |
| ---------- | ----------------------------------------- |
| `apps/api` | [api system](/docs/systems/api/README.md) |

## Requirements

R-ids for this system: [../requirements/by-system/serving-a-request.md](/docs/requirements/by-system/serving-a-request.md) (when present). Index: [../requirements/index.md](/docs/requirements/index.md).

## Pages

- [session-audience](/docs/systems/api/serving-a-request/session-audience.md): task-local database work, command transactions and the audience predicate.
