# web

The React single-page app members use in the browser. It is a static Vite build hosted on Vercel. It sends API requests through same-origin Vercel rewrites and renders document bodies the server has already scoped to the reader.

## Owns

- Fetching, caching and rendering in the browser: the validation ladder from transport to adapter to hook to page, and the error taxonomy ([architecture](/docs/systems/web/architecture.md)).
- The design system and UI conventions ([design-system](/docs/systems/web/design-system.md), [ui-conventions](/docs/systems/web/ui-conventions.md)).
- Map authoring in the browser ([map-authoring](/docs/systems/web/map-authoring.md)).
- Frontend API routing: [`apps/web/vercel.json`](/apps/web/vercel.json) holds production routing to `chronicler-prod-api.piyushsatti.com` (a Cloudflare Tunnel hostname) and [`apps/web/vercel.staging.json`](/apps/web/vercel.staging.json) holds staging routing to `chronicler-api.piyushsatti.com`. Each release workflow selects its own file and fails if the build contains the other environment's origin; do not reuse production routing unchanged for staging. The release path itself is in [vercel-frontend](/docs/systems/operations/vercel-frontend.md).

## Carries

No HLRs yet.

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

## Diagrams

Structure not yet drawn. Sequence and state diagrams for map activation are in [map-authoring](/docs/systems/web/map-authoring.md).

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
