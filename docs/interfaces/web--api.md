# web--api

The web app is how members read and change everything the API holds, so every product read and command passes through this link.

## What passes

| Message or call                                                                                   | Direction                | Carries                                                                                                                              | Meaning                                                            |
| ------------------------------------------------------------------------------------------------- | ------------------------ | ------------------------------------------------------------------------------------------------------------------------------------ | ------------------------------------------------------------------ |
| `POST /v1/graphql`                                                                                | web → api                | One JSON operation (a query or a mutation) and the member's JWT                                                                      | Every product read and business command.                           |
| Shared GraphQL schema (`packages/contracts/graphql`, aggregate `schema.graphql`, generated types) | api → web, at build time | The one product SDL                                                                                                                  | The contract web selects its fields from.                          |
| `Query.memberMe` and `GET /v1/members/me`                                                         | web → api                | Exactly four fields: the member's identity and roles                                                                                 | Who the signed-in member is and what roles the API currently sees. |
| Document bodies in GraphQL responses                                                              | api → web                | A body already scoped for the viewer, with `> [!redacted]` placeholders for hidden spans and server-built diagnostics for the editor | What the member may read.                                          |
| `Query.myNotifications`                                                                           | web → api                | Cursor-paged inbox rows of closed facts and subject IDs                                                                              | The member's addressed notifications.                              |
| `GET /v1/me/notifications/unread-count`                                                           | web → api                | Response `{count}` (a nonnegative integer)                                                                                           | The bell badge.                                                    |
| `Mutation.markNotificationsRead(ids, meta)`                                                       | web → api                | At most 100 IDs before deduplication                                                                                                 | Marks the member's own unread rows read.                           |
| Sign-in and health routes                                                                         | web → api                | Declared in `packages/contracts/openapi.yaml`                                                                                        | These keep plain HTTP; they are not GraphQL.                       |

## Rules both sides follow

Schema

- There is one product GraphQL SDL source under `packages/contracts/graphql`, discovered recursively in sorted order. Clients use the aggregate `schema.graphql` and the generated types after root regeneration, and no client forks the schema. Enforced by: `bun run check-schema` (aggregate drift), `scripts/merge-graphql-schema` and `TestSchemaDiscovery` (discovery and validation).
- A new closed set of values (status, kind, role, visibility and the like) is a GraphQL `enum`, not `String`. A new paged list returns `{ items: [T!]!, total: Int! }` named `<Thing>ListResult`, takes `limit` and `offset`, and documents its maximum page size. Cursor paging stays only where it exists (notifications). Existing fields keep their types; converting one is a breaking wire change. Enforced by: `scripts/check-schema-conventions.mjs`, run by `check-schema`, which ratchets today's counts so they can only fall.
- Generated and executable field and argument parity holds between the schema and the handlers. Enforced by: nothing yet (`TestGraphQLContract` and the mounted product tests are not enforced until the implementation lands).

Transport

- All product reads and business commands use `POST /v1/graphql` with one selected JSON operation. Sign-in, health, Discord observation routes and agent question routes keep the HTTP routes declared in `packages/contracts/openapi.yaml`. No product REST compatibility wrapper remains after the planned breaking cutover. Enforced by: nothing yet (`W03`/`LEGHTTP` and `S03`/`S04` integration tests, not enforced until cutover).
- GraphQL errors carry the `apierr` vocabulary in `errors.extensions.code`. Expected admission failures are values; unexpected failures are an opaque `INTERNAL`. Reads never reconcile or acknowledge rows. Enforced by: nothing yet (the GraphQL handler, codecs and mounted integration tests are not enforced until implementation).
- Existing frontend REST adapters and selections that no longer fit are outside the backend migration; the breaking changes are listed in [product-cutover](/docs/systems/api/contracts/product-cutover.md).

Identity and authority

- The JWT asserts identity only. The API reads roles, permissions and status live from the member row once per request; web may cache a validated member response for presentation, and neither a client nor a token is ever an authorization source. Enforced by: the request-authority tests in `apps/api/cmd/api` (`authority_integration_test.go`), which cover role changes and fail-closed lookups. The API-side detail is in [live-authority](/docs/systems/api/identity-lifecycle/live-authority.md).

Scoped bodies

- A renderer never learns who the viewer is. The body arrives already scoped, and web keeps no per-viewer body cache that would need re-scoping in the browser. Enforced by: nothing yet for web's runtime isolation; the editor's badges, lookalike fix, publish check and "View as" preview read only server output, covered by `apps/web/tests/features/editor/bodyAudit.test.tsx`, `bodyAuditGuard.test.tsx` and `previewViewAs.test.tsx` with the server mocked. The API side is in [scoped-body](/docs/systems/api/documents-and-audience/scoped-body.md).
- The server generates the redaction shape and the editor warnings (such as `LIST_NESTED`); web draws the shape as bars and never receives the hidden text. Enforced by: `TestAuditBodyWarnsForListNestedAudienceMarkers`, `TestSharedAudienceMarkerConformance` and the web test `requires confirmation for list-nested marker warnings`.

Notifications

- Web has one notifications feature owner: hooks call the Zod edge adapters and props-driven UI consumes their results; chrome calls hooks, never adapters. The account preview and the infinite inbox use distinct query keys under one invalidation prefix. Web clears its client caches when the viewer or token changes. Enforced by: the notification adapter, bell and login-panel tests.
- Mark-read touches only the current member's rows. Web sends sets larger than 100 as serial batches of at most 100, keeps unresolved IDs, and drops pending work when the viewer changes. A new-key retry preserves existing read timestamps, and an internal error can leave the commit outcome uncertain, so web never infers a rollback from one. Enforced by: the native, contract and web batching tests; a full native inbox and browser journey is unverified.
- The unread count is for the current active member only, returns exactly `{count}`, fails as an internal error when a dependency or invariant fails, and never suppresses, acknowledges or marks read. Enforced by: `TestNotificationsUnreadCountCanonicalRoutingOpenAPIAndMount` and `notifications_unread_integration_test.go`.
- Inbox generation, recipient rules, privacy and failure behavior are the API's: see [notifications](/docs/systems/api/community-and-social/notifications.md). Producers, protected display, pagination, delivery and preferences are not fully enforced.

Media

- Chronicler links to media and does not host campaign assets. Document and map references are URLs ([shared/014](/docs/decisions/shared/014-media-is-linked.md)): the API and schema have no first-party hosting, and web authoring treats media as external links. Enforced by: nothing yet (no lint against hosting or upload paths).

## Transport

HTTPS, same origin. The browser calls the Vercel-hosted app, which rewrites `/v1` and `/auth` to the API hostname (see [web](/docs/systems/web/README.md)); locally Vite proxies them to `VITE_DEV_API_ORIGIN`. A signed-in request carries the member's JWT. GraphQL is `POST /v1/graphql`; the retained routes are plain HTTP as declared in [OpenAPI](/packages/contracts/openapi.yaml). Decisions: [api/016](/docs/decisions/api/016-graphql-versus-rest.md) (one product API), [api/009](/docs/decisions/api/009-expected-failures-are-values.md) (expected failures are values), [shared/012](/docs/decisions/shared/012-renderers-never-know-viewer.md) (scope before rendering). API implementation guidance: [graphql-contract](/docs/systems/api/contracts/graphql-contract.md), [transport-contract](/docs/systems/api/graphql-product/transport-contract.md), [authority-request-contract](/docs/systems/api/graphql-product/authority-request-contract.md), [command-fingerprint-contract](/docs/systems/api/graphql-product/command-fingerprint-contract.md) and [performance](/docs/systems/api/graphql-product/performance.md). The planned product cutover replaces `GET /v1/members/me` with `Query.memberMe`; until the route is removed it stays as built.

## Carries

No HLRs yet.
