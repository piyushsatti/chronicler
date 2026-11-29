# A document's audience is decided twice, by two engines that disagree

**Map:** [systems.md](/docs/README.md)

## What it is

A document's audience is decided by exactly one engine (`resolve_audience`), interpreted twice: in Python over a loaded row for a body read, compiled to SQL over a query for listing, search, and backlinks. [shared/016](/docs/decisions/shared/016-one-predicate-over-policy.md) is the specification that makes both interpreters answer the same rule, so a restricted document cannot show up as public everywhere except t

## Interfaces

| Interface                                                                   | Role                      |
| --------------------------------------------------------------------------- | ------------------------- |
| [scoped-body](/docs/systems/api/documents-and-audience/scoped-body.md)      | Audience-scoped documents |
| [session-audience](/docs/systems/api/serving-a-request/session-audience.md) | Visibility at the session |

## Implemented by

| App        | Local docs                                |
| ---------- | ----------------------------------------- |
| `apps/api` | [api system](/docs/systems/api/README.md) |
| `apps/web` | [web system](/docs/systems/web/README.md) |

## Requirements

R-ids for this system: [../requirements/by-system/documents-and-audience.md](/docs/requirements/by-system/documents-and-audience.md) (when present). Index: [../requirements/index.md](/docs/requirements/index.md).

## Pages

- [content-boundary-review](/docs/systems/api/documents-and-audience/content-boundary-review.md): authored-content and operational-data ownership findings, source limits, and open design decisions.
- [scoped-body](/docs/systems/api/documents-and-audience/scoped-body.md): how a body is scoped for the viewer, the marker grammar and redaction shape.
