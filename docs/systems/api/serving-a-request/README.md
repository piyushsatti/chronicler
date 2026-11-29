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

- [HLR-API-042](/docs/requirements/hlrs/HLR-API-042.md): Each read task borrows its own connection.
- [HLR-API-043](/docs/requirements/hlrs/HLR-API-043.md): Each command owns one transaction.
- [HLR-API-044](/docs/requirements/hlrs/HLR-API-044.md): Expected failures are Go error values.
- [HLR-API-045](/docs/requirements/hlrs/HLR-API-045.md): Request cost bounds apply before execution.

## Pages

- [session-audience](/docs/systems/api/serving-a-request/session-audience.md): task-local database work, command transactions and the audience predicate.

## Requirement notes

The user-approved Go product cutover reconciles the earlier Python/session and union wording. Requirements remain unverified until the named provider tests exercise them.

No task holds database resources during remote I/O. Each loader preserves duplicate-key correspondence and argument/authority scope. Product commands do not implicitly share a transaction across mutation roots. Pool sizing and bounds require measured native acceptance evidence; the values are initial engineering limits.

The approved cutover reopens the historical rejection of cost/depth limits. Accepted values are depth 12, complexity 100000, 20 aliased roots, 256KiB request and 2MiB staged response; exact limits and failure ordering belong to the [transport interface](/docs/interfaces/web--api.md#transport). No requirement verdict becomes met merely because the contract is published.
