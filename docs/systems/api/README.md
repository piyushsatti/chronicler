# api

The Go backend that holds the written record. It serves the GraphQL product API and the machine REST routes, decides who may read and change what, and runs the background work that happens without a person asking. Product areas such as quests, characters and documents are modules of this system.

## Owns

- The PostgreSQL record: members, documents, quests, characters, maps, notifications and the rest of the [data model](/docs/systems/api/data-model/README.md).
- Authority and audience decisions: the JWT carries identity only; authority is read live from the member row ([live-authority](/docs/systems/api/identity-lifecycle/live-authority.md), [session-audience](/docs/systems/api/serving-a-request/session-audience.md), [scoped-body](/docs/systems/api/documents-and-audience/scoped-body.md)).
- The shared GraphQL SDL and its drift check ([contracts](/docs/systems/api/contracts/README.md)).
- Durable background work in one work table, plus the nightly scheduled jobs ([work-and-scheduling](/docs/systems/api/work-and-scheduling/README.md)).
- Quest announcements and other outbound Discord delivery; the bot only observes ([discord-announcements](/docs/systems/api/work-and-scheduling/discord-announcements.md)).
- The stored Agent Q&A question jobs that the agent system claims and completes.
- Link-only media policy: media is linked, not hosted ([web--api](/docs/interfaces/web--api.md)).

## Carries

No HLRs yet.

## Talks to

- [web--api](/docs/interfaces/web--api.md): the shared GraphQL schema, `POST /v1/graphql`, member identity, scoped bodies and notifications for the web app.
- [discord--api](/docs/interfaces/discord--api.md): observations and heartbeats from the bot, and mention questions with their results.
- [agent--api](/docs/interfaces/agent--api.md): lease-fenced claim and complete of question jobs, and the Archive's reads of the public record.

## Depends on

- PostgreSQL: the only datastore ([session-audience](/docs/systems/api/serving-a-request/session-audience.md)); `pgx` is the driver, `goose` runs migrations, `sqlc` generates queries.
- gqlgen: generates the GraphQL server from the SDL.
- Discord OAuth: member sign-in ([auth-flow](/docs/systems/api/identity-lifecycle/auth-flow.md)).
- Discord REST: outbound announcements and delivery ([worker-env](/docs/systems/api/work-and-scheduling/worker-env.md)).

## Where it lives in the code

`apps/api` (Go; the SDL and OpenAPI files are in `packages/contracts`). Run from the repo root: `docker compose -f deploy/compose.yaml up -d postgres`, then `cd apps/api && go test ./... && go run ./cmd/api`. Database migrations and schema notes are under `apps/api/db`.

## Diagrams

Not yet drawn.

## Modules

| Module                                                                                 | What it covers                                                                                                                                                                             |
| -------------------------------------------------------------------------------------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------ |
| [identity-lifecycle](/docs/systems/api/identity-lifecycle/README.md)                   | Who a member is, from sign-in to departure; includes [auth-flow](/docs/systems/api/identity-lifecycle/auth-flow.md)                                                                        |
| [documents-and-audience](/docs/systems/api/documents-and-audience/README.md)           | Authored documents and who may read them; includes [content-boundary-review](/docs/systems/api/documents-and-audience/content-boundary-review.md)                                          |
| [quests-and-play](/docs/systems/api/quests-and-play/README.md)                         | The quest lifecycle and its written record                                                                                                                                                 |
| [characters](/docs/systems/api/characters/README.md)                                   | Character ownership and who may change a sheet                                                                                                                                             |
| [world-and-map](/docs/systems/api/world-and-map/README.md)                             | Regions, pointcrawl maps and location visibility                                                                                                                                           |
| [time-and-the-calendar](/docs/systems/api/time-and-the-calendar/README.md)             | The in-world clock                                                                                                                                                                         |
| [community-and-social](/docs/systems/api/community-and-social/README.md)               | Profiles, follows and requests                                                                                                                                                             |
| [personalization-and-unlocks](/docs/systems/api/personalization-and-unlocks/README.md) | Cosmetics, settings and earned unlocks                                                                                                                                                     |
| [work-and-scheduling](/docs/systems/api/work-and-scheduling/README.md)                 | Nightly crons and durable work; includes [background-work](/docs/systems/api/work-and-scheduling/background-work.md) and [worker-env](/docs/systems/api/work-and-scheduling/worker-env.md) |
| [data-model](/docs/systems/api/data-model/README.md)                                   | The aggregate roots; includes [schema-v2](/docs/systems/api/data-model/schema-v2.md)                                                                                                       |
| [serving-a-request](/docs/systems/api/serving-a-request/README.md)                     | One database session per request                                                                                                                                                           |
| [contracts](/docs/systems/api/contracts/README.md)                                     | The shared wire contract in `packages/contracts`                                                                                                                                           |
| [graphql-product](/docs/systems/api/graphql-product/README.md)                         | Accepted product API design and its contracts                                                                                                                                              |

## Other pages

- [backend-stack](/docs/systems/api/backend-stack.md): languages, runtime and dependencies.
- [backend-working-rules](/docs/systems/api/backend-working-rules.md): layering and the session commit footgun.
- [capacity](/docs/systems/api/capacity.md): capacity levers and attribution.
- [object-storage](/docs/systems/api/object-storage.md): object storage and multimedia.
- API decisions are in `docs/decisions/api/`, listed in the [decisions index](/docs/decisions/README.md).
