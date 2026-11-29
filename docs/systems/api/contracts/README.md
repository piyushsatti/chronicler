# Contracts docs

High-signal notes for the shared wire contract under `packages/contracts/`. Truth for fields and routes remains in the split SDL, merged `schema.graphql`, `openapi.yaml`, and `field-routing.md`.

| Doc                                                                 | Covers                                                             |
| ------------------------------------------------------------------- | ------------------------------------------------------------------ |
| [design.md](/docs/systems/api/contracts/design.md)                  | Why this package; source-of-truth order; consumers; how to evolve  |
| [patterns.md](/docs/systems/api/contracts/patterns.md)              | GraphQL vs REST / DROP; naming; `/v1` versioning; `ID` on the wire |
| [product-cutover](/docs/systems/api/contracts/product-cutover.md)   | Breaking consumer changes: retired fields and types                |
| [graphql-contract](/docs/systems/api/contracts/graphql-contract.md) | SDL, auth registries, drift enforcement                            |

Related (do not duplicate here):

- [D40 — GraphQL versus REST](/apps/api/docs/decisions/D40-GraphQL-Versus-REST.md) — transport rule
- [field-routing.md](/packages/contracts/field-routing.md) — old field → GQL / REST / DROP map
- [graphql-schema interface](/docs/interfaces/web--api.md) — one SDL, enforced drift check

Part of the [api](/docs/systems/api/README.md) system. Parent entrypoint: [`../README.md`](/packages/contracts/README.md).
