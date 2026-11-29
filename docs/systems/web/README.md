# web

The React single-page app members use in the browser. It is a static Vite build hosted on Vercel. It sends API requests through same-origin Vercel rewrites and renders document bodies the server has already scoped to the reader.

## Owns

- Fetching, caching and rendering in the browser: the validation ladder from transport to adapter to hook to page, and the error taxonomy ([architecture](/docs/systems/web/architecture.md)).
- The design system and UI conventions ([design-system](/docs/systems/web/design-system.md), [ui-conventions](/docs/systems/web/ui-conventions.md)).
- Map authoring in the browser ([map-authoring](/docs/systems/web/map-authoring.md)).
- Frontend API routing: [`apps/web/vercel.json`](/apps/web/vercel.json) holds production routing to `chronicler-prod-api.piyushsatti.com` (a Cloudflare Tunnel hostname) and [`apps/web/vercel.staging.json`](/apps/web/vercel.staging.json) holds staging routing to `chronicler-api.piyushsatti.com`. Each release workflow selects its own file and fails if the build contains the other environment's origin; do not reuse production routing unchanged for staging. The release path itself is in [vercel-frontend](/docs/systems/operations/vercel-frontend.md).

## Carries

- [HLR-WEB-001](/docs/requirements/hlrs/HLR-WEB-001.md): The frontend is a static Vite/React app on Vercel.
- [HLR-WEB-002](/docs/requirements/hlrs/HLR-WEB-002.md): Connection setup and round trips are costed separately.
- [HLR-WEB-003](/docs/requirements/hlrs/HLR-WEB-003.md): Frontend reflects authority and never computes it.

## Talks to

- [web--api](/docs/interfaces/web--api.md): the shared schema, product reads and commands at `POST /v1/graphql`, JWT identity only, already-scoped bodies, notifications and link-only media.

## Depends on

- React, React Router and TanStack Query: rendering, routing and server-state caching.
- Zod: validates each selected wire shape in the adapters.
- Vite: build and dev server.
- MSW: mock API mode (`VITE_API_MODE=mock`).
- Vercel: hosting and the same-origin rewrites.

## Where it lives in the code

`apps/web`, TypeScript with Bun. From the repo root: `bun run --filter web dev`, `test`, `lint`, `build`. `VITE_API_MODE=mock` serves MSW in the browser. To use a real local API, start `scripts/dev-stack`, load fixtures with `./scripts/load-qa.sh` from `apps/api`, and leave the mode unset (Vite proxies `/v1` and `/auth` to `VITE_DEV_API_ORIGIN`, default `http://127.0.0.1:8080`). See `apps/web/README.md`.

## Assumptions

| #   | Assumption                                                                                                                                                                      | If wrong                                                                                                                                                                                                                                                                                                                                                                                       |
| --- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | ---------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| A1  | The deployed frontend and API path allows common page requests to complete without a long serial waterfall                                                                      | Unmeasured. Use a network trace of a real page load to assess request concurrency and latency (`GQL-CONN-2`)                                                                                                                                                                                                                                                                                   |
| A2  | A mutation author's hand-written `invalidateQueries` list is complete for every surface currently rendering the entity                                                          | It is not, confirmed live: `arc.quests[]`'s nested quest copies are never invalidated by `useSignupForQuest`, and the same bug shape reproduces anywhere an entity is denormalized into a sibling's cached response                                                                                                                                                                            |
| A3  | The browser's per-origin connection limit does not turn Home's roughly 11 parallel hook-mounts into a de-facto waterfall                                                        | Unmeasured; a network trace of a real Home load, not code reading, is the only way to confirm this (Loading and performance)                                                                                                                                                                                                                                                                   |
| A4  | A cached, already-redacted document body bounded only by `gcTime`/`staleTime` is an acceptable proxy for "this content is still owed to this viewer"                            | It is not guaranteed to be: nothing invalidates a scoped body on a mid-session authority change, so the cache TTL, not an access decision, currently bounds how long stale privileged content can render. Caching server-decided per-viewer content client-side, scoped only to session, rebuilds the shape [shared/003](/docs/decisions/shared/003-scoped-body-cache.md) rejected server-side |
| A5  | Errors staying uniformly generic (per the `#266` ruling) is the right default even for the one failure class the viewer could act on: their own permission changing mid-session | If Data and caching's R5 resolves the other way, actionable-but-still-safe error content becomes a requirement instead of a rejected option                                                                                                                                                                                                                                                    |

## Diagrams

The web app is static files served by Vercel. Vercel rewrites API paths to the production host through the Cloudflare Tunnel and sends every other path to `index.html` (`apps/web/vercel.json`).

```mermaid
C4Container
  title web
  Person(user, "Member", "Uses the browser")
  System_Boundary(websys, "web") {
    Container(spa, "Single-page app", "React, Vite", "Built to dist and run in the browser")
    Container(vercel, "Vercel", "Static hosting", "Serves dist; rewrites /v1, /auth/discord and /health")
  }
  System_Ext(api, "api", "Go GraphQL and REST server")
  System_Ext(discord, "Discord", "OAuth2 sign-in")
  Rel(user, vercel, "HTTPS")
  Rel(vercel, spa, "index.html and assets")
  Rel(spa, vercel, "POST /v1/graphql, /v1/* REST, /auth/discord")
  Rel(vercel, api, "Rewrite to the production host")
  Rel(user, discord, "Authorizes sign-in")
```

Sequence and state diagrams for map activation are in [map-authoring](/docs/systems/web/map-authoring.md).

## Pages

- [architecture](/docs/systems/web/architecture.md): boundaries, hooks, fixtures, accepted JWT defects.
- [design-system](/docs/systems/web/design-system.md): design system.
- [ui-conventions](/docs/systems/web/ui-conventions.md): UI conventions.
- [map-authoring](/docs/systems/web/map-authoring.md): map authoring and activation guidance.
- Parity with the earlier frontend:
  - [routes.manifest](/docs/systems/web/parity/routes.manifest.md) (and its `routes.manifest.ts` source beside it)
  - [wire-by-page](/docs/systems/web/parity/wire-by-page.md)
  - [wire-by-page-backend](/docs/systems/web/parity/wire-by-page-backend.md)
  - [admin-panel-map](/docs/systems/web/parity/admin-panel-map.md)
  - [design-mode-decision](/docs/systems/web/parity/design-mode-decision.md)
  - [e2e-port-list](/docs/systems/web/parity/e2e-port-list.md)
  - [web-route-fixes](/docs/systems/web/parity/apps/web-route-fixes.md)
  - [imposition declaration index](/docs/systems/web/parity/imposition/index.md)
- Web decisions are in `docs/decisions/web/`, listed in the [decisions index](/docs/decisions/README.md).
