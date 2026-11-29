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

- [HLR-API-016](/docs/requirements/hlrs/HLR-API-016.md): One engine decides a document's audience.
- [HLR-API-017](/docs/requirements/hlrs/HLR-API-017.md): The marker grammar closes to three markers and denies the rest.
- [HLR-API-018](/docs/requirements/hlrs/HLR-API-018.md): The renderer never learns who is looking.
- [HLR-API-019](/docs/requirements/hlrs/HLR-API-019.md): No document body is cached per viewer.
- [HLR-API-020](/docs/requirements/hlrs/HLR-API-020.md): Media is linked, never uploaded.
- [HLR-API-021](/docs/requirements/hlrs/HLR-API-021.md): Codex kinds share one document lifecycle.

## Pages

- [content-boundary-review](/docs/systems/api/documents-and-audience/content-boundary-review.md): authored-content and operational-data ownership findings, source limits, and open design decisions.
- [scoped-body](/docs/systems/api/documents-and-audience/scoped-body.md): how a body is scoped for the viewer, the marker grammar and redaction shape.

## Assumptions

| #   | Assumption                                                                                                                                                                                                                    | If wrong                                                                                                                                                                                                                           |
| --- | ----------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | ---------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| A1  | The listing/search/backlinks retrofit onto the policy engine is genuinely in motion, not merely accepted in principle.                                                                                                        | Nothing currently enforces it, and a restricted document keeps leaking its title, frontmatter, and full policy principal list through search and listing indefinitely.                                                             |
| A2  | The closed marker set, the shared editor field, and the server-only classifier land as one coordinated change, since the marker fix is only usable once every editor surface can tell an author their marker failed to parse. | The marker set could close on the backend while an author on a non-summary document kind still gets no signal that their own markup silently locked, reproducing the same silent-failure shape from a different code path.         |
| A3  | A browser-side guess from the URL string (extension, known host pattern) correctly classifies most pasted media as images without the server ever dereferencing it.                                                           | Legitimate images render as plain links more often than intended, or the `onerror` fallback fires often enough that the feature reads as broken rather than gracefully degraded.                                                   |
| A4  | No code path gains the ability to write an `Asset` row before media audience is decided.                                                                                                                                      | The structural asymmetry already present in quest announce goes live immediately: it already redacts brief text but applies no check to attached images, and today that is harmless only because nothing can create the image row. |
