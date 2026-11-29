# World and pointcrawl Maps

**Map:** [systems.md](/docs/README.md)

## What it is

A Region groups Maps. Each Map owns pointcrawl nodes, edges and typed entry links. A node references its location Document rather than owning its prose. Submaps and Quest expected or visited associations use the current pointcrawl model. C3 retired hex grids and POIs; N2 retired aggregate change histories; N5 replaced Quest hex associations. See the [accepted API behavior](/docs/systems/api/graphql-product/behavior.md) and [Map activation guidance](/docs/systems/web/map-authoring.md).

A node without a linked location Document remains public. When a location Document is linked, its audience controls admission. This accepted exception does not create a separate Map visibility store.

## Interfaces

| Interface                                                              | Role                                          |
| ---------------------------------------------------------------------- | --------------------------------------------- |
| [scoped-body](/docs/systems/api/documents-and-audience/scoped-body.md) | Location visibility through Document audience |

## Implemented by

| App        | Local docs                                |
| ---------- | ----------------------------------------- |
| `apps/api` | [api system](/docs/systems/api/README.md) |
| `apps/web` | [web system](/docs/systems/web/README.md) |

## Requirements

- [HLR-API-056](/docs/requirements/hlrs/HLR-API-056.md): Regions group Maps and Maps own nodes and edges.
- [HLR-API-057](/docs/requirements/hlrs/HLR-API-057.md): Map entry links associate nodes with Documents.
- [HLR-API-058](/docs/requirements/hlrs/HLR-API-058.md): Location visibility follows the linked Document audience.
- [HLR-API-059](/docs/requirements/hlrs/HLR-API-059.md): Location edits use current command authority.
- [HLR-API-060](/docs/requirements/hlrs/HLR-API-060.md): Map owns operational data and Document owns prose.
- [HLR-API-061](/docs/requirements/hlrs/HLR-API-061.md): Map activation needs evidence and visual approval.

## Requirement notes

The 2026-10-20 complete frontend plan authorizes pointcrawl browsing and editing. The [accepted API behavior](/docs/systems/api/graphql-product/behavior.md), including C3, N2 and N5, supersedes the historical hex and change-ledger assumptions below. Existing requirement identities are preserved; this update does not assert that implementation or verification is complete.

## Assumptions

| #   | Assumption                                                                              | Consequence if it changes                                                                |
| --- | --------------------------------------------------------------------------------------- | ---------------------------------------------------------------------------------------- |
| A1  | Place visibility uses the canonical Document audience engine.                           | A second Map visibility policy needs an explicit decision by the user.                   |
| A2  | Current command and Document authority remain the admission rules for location editing. | A capability change requires a reviewed policy decision and revocation tests.            |
| A3  | The historical hex-terrain consistency assumption is retired by C3.                     | Restoring hex or POI storage requires a new decision and is outside frontend completion. |
| A4  | Region and Map remain separate domain owners composed by reference.                     | A change to their transaction boundary needs architecture review.                        |
