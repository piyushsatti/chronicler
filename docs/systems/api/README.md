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

- [HLR-API-001](/docs/requirements/hlrs/HLR-API-001.md): A character has one owner, fixed at creation.
- [HLR-API-002](/docs/requirements/hlrs/HLR-API-002.md): Who may edit a character's profile fields.
- [HLR-API-003](/docs/requirements/hlrs/HLR-API-003.md): Everything but profile fields is owner-only.
- [HLR-API-004](/docs/requirements/hlrs/HLR-API-004.md): Trust gates only quest signup.
- [HLR-API-005](/docs/requirements/hlrs/HLR-API-005.md): Character is an aggregate root.
- [HLR-API-006](/docs/requirements/hlrs/HLR-API-006.md): A character needing approval has a resolvable D&D Beyond link.
- [HLR-API-007](/docs/requirements/hlrs/HLR-API-007.md): A failed D&D Beyond sync stays visible.
- [HLR-API-008](/docs/requirements/hlrs/HLR-API-008.md): D&D Beyond payload drift fails visibly.
- [HLR-API-009](/docs/requirements/hlrs/HLR-API-009.md): Follow and request are gated by identity alone.
- [HLR-API-010](/docs/requirements/hlrs/HLR-API-010.md): Profile and availability edits are self-service on the caller's own row.
- [HLR-API-011](/docs/requirements/hlrs/HLR-API-011.md): Member metrics match the decided scope.
- [HLR-API-012](/docs/requirements/hlrs/HLR-API-012.md): Ten aggregate roots, not forty-five repositories.
- [HLR-API-013](/docs/requirements/hlrs/HLR-API-013.md): Boundaries are copied from existing pairs and keys.
- [HLR-API-014](/docs/requirements/hlrs/HLR-API-014.md): A test enforces the aggregate boundaries.
- [HLR-API-015](/docs/requirements/hlrs/HLR-API-015.md): Across a boundary, hold an id and nothing else.
- [HLR-API-016](/docs/requirements/hlrs/HLR-API-016.md): One engine decides a document's audience.
- [HLR-API-017](/docs/requirements/hlrs/HLR-API-017.md): The marker grammar closes to three markers and denies the rest.
- [HLR-API-018](/docs/requirements/hlrs/HLR-API-018.md): The renderer never learns who is looking.
- [HLR-API-019](/docs/requirements/hlrs/HLR-API-019.md): No document body is cached per viewer.
- [HLR-API-020](/docs/requirements/hlrs/HLR-API-020.md): Media is linked, never uploaded.
- [HLR-API-021](/docs/requirements/hlrs/HLR-API-021.md): Codex kinds share one document lifecycle.
- [HLR-API-022](/docs/requirements/hlrs/HLR-API-022.md): A session ends by expiry, logout or revocation, distinguishably.
- [HLR-API-023](/docs/requirements/hlrs/HLR-API-023.md): Session expiry is a designed experience.
- [HLR-API-024](/docs/requirements/hlrs/HLR-API-024.md): A compromised token can be revoked before expiry.
- [HLR-API-025](/docs/requirements/hlrs/HLR-API-025.md): No in-app account-death transition.
- [HLR-API-026](/docs/requirements/hlrs/HLR-API-026.md): Every identity-lifecycle transition leaves a record.
- [HLR-API-027](/docs/requirements/hlrs/HLR-API-027.md): Provisioning a member and authorizing it are separate mechanisms.
- [HLR-API-028](/docs/requirements/hlrs/HLR-API-028.md): Personalization is four groups.
- [HLR-API-029](/docs/requirements/hlrs/HLR-API-029.md): Theme and mode are two independent stored fields.
- [HLR-API-030](/docs/requirements/hlrs/HLR-API-030.md): System mode is a stored value.
- [HLR-API-031](/docs/requirements/hlrs/HLR-API-031.md): Effect and accessibility settings persist and are readable before first paint.
- [HLR-API-032](/docs/requirements/hlrs/HLR-API-032.md): Reduced motion is an override, not a preference read once.
- [HLR-API-033](/docs/requirements/hlrs/HLR-API-033.md): The cosmetic purge is total, earned unlocks included.
- [HLR-API-034](/docs/requirements/hlrs/HLR-API-034.md): The unlock machinery survives for achievements and DM tiers.
- [HLR-API-035](/docs/requirements/hlrs/HLR-API-035.md): Every theme and mode cell passes the contrast floors.
- [HLR-API-036](/docs/requirements/hlrs/HLR-API-036.md): Quest lifecycle is an explicit state machine.
- [HLR-API-037](/docs/requirements/hlrs/HLR-API-037.md): Signup claims a slot by compare-and-swap.
- [HLR-API-038](/docs/requirements/hlrs/HLR-API-038.md): Written record identity is a document id.
- [HLR-API-039](/docs/requirements/hlrs/HLR-API-039.md): Only the owning player writes character progression.
- [HLR-API-040](/docs/requirements/hlrs/HLR-API-040.md): Announce is owned by the backend.
- [HLR-API-041](/docs/requirements/hlrs/HLR-API-041.md): Rewards reuse existing ledgers.
- [HLR-API-042](/docs/requirements/hlrs/HLR-API-042.md): Each read task borrows its own connection.
- [HLR-API-043](/docs/requirements/hlrs/HLR-API-043.md): Each command owns one transaction.
- [HLR-API-044](/docs/requirements/hlrs/HLR-API-044.md): Expected failures are Go error values.
- [HLR-API-045](/docs/requirements/hlrs/HLR-API-045.md): Request cost bounds apply before execution.
- [HLR-API-046](/docs/requirements/hlrs/HLR-API-046.md): One authority advances the game clock.
- [HLR-API-047](/docs/requirements/hlrs/HLR-API-047.md): Game time and wall time are never confusable.
- [HLR-API-048](/docs/requirements/hlrs/HLR-API-048.md): Advancing time is idempotent.
- [HLR-API-049](/docs/requirements/hlrs/HLR-API-049.md): Clock changes keep prior value, actor and time.
- [HLR-API-050](/docs/requirements/hlrs/HLR-API-050.md): Only time_v2 converts real and game time.
- [HLR-API-051](/docs/requirements/hlrs/HLR-API-051.md): One game calendar rendering surface.
- [HLR-API-052](/docs/requirements/hlrs/HLR-API-052.md): Every job's last outcome is observable.
- [HLR-API-053](/docs/requirements/hlrs/HLR-API-053.md): A job never runs against a schema it does not understand.
- [HLR-API-054](/docs/requirements/hlrs/HLR-API-054.md): Missed or failed work raises an alert.
- [HLR-API-055](/docs/requirements/hlrs/HLR-API-055.md): At most one instance of a job's logic runs.
- [HLR-API-056](/docs/requirements/hlrs/HLR-API-056.md): Regions group Maps and Maps own nodes and edges.
- [HLR-API-057](/docs/requirements/hlrs/HLR-API-057.md): Map entry links associate nodes with Documents.
- [HLR-API-058](/docs/requirements/hlrs/HLR-API-058.md): Location visibility follows the linked Document audience.
- [HLR-API-059](/docs/requirements/hlrs/HLR-API-059.md): Location edits use current command authority.
- [HLR-API-060](/docs/requirements/hlrs/HLR-API-060.md): Map owns operational data and Document owns prose.
- [HLR-API-061](/docs/requirements/hlrs/HLR-API-061.md): Map activation needs evidence and visual approval.
- [HLR-API-062](/docs/requirements/hlrs/HLR-API-062.md): Discord projection and job enqueue commit together.
- [HLR-API-063](/docs/requirements/hlrs/HLR-API-063.md): Automatic retry is bounded and ambiguous state stops.
- [HLR-API-064](/docs/requirements/hlrs/HLR-API-064.md): Scheduled catch-up reconciles latest state.
- [HLR-API-065](/docs/requirements/hlrs/HLR-API-065.md): The database does not attest its own outage.
- [HLR-API-066](/docs/requirements/hlrs/HLR-API-066.md): filled_count changes with participation.
- [HLR-API-067](/docs/requirements/hlrs/HLR-API-067.md): Retirement and signup share character-row locking.
- [HLR-API-068](/docs/requirements/hlrs/HLR-API-068.md): Quest schedule is one UTC instant.
- [HLR-API-069](/docs/requirements/hlrs/HLR-API-069.md): Document identity, status, audience and tombstone are separate.
- [HLR-API-070](/docs/requirements/hlrs/HLR-API-070.md): Codex categories share one lifecycle.
- [HLR-API-071](/docs/requirements/hlrs/HLR-API-071.md): Four separate access questions.
- [HLR-API-072](/docs/requirements/hlrs/HLR-API-072.md): Current rows hold state and ledgers hold history.
- [HLR-API-073](/docs/requirements/hlrs/HLR-API-073.md): Quest creation and authorization require a DM.
- [HLR-API-074](/docs/requirements/hlrs/HLR-API-074.md): Character approval feedback reaches the owner in app.
- [HLR-API-075](/docs/requirements/hlrs/HLR-API-075.md): One place answers every authorization question.
- [HLR-API-076](/docs/requirements/hlrs/HLR-API-076.md): Authority is live at every request.
- [HLR-API-077](/docs/requirements/hlrs/HLR-API-077.md): Every privileged decision leaves a record.
- [HLR-API-078](/docs/requirements/hlrs/HLR-API-078.md): Unknown means denied.
- [HLR-API-079](/docs/requirements/hlrs/HLR-API-079.md): Every data boundary has a named authority.
- [HLR-API-080](/docs/requirements/hlrs/HLR-API-080.md): Postgres connection budget is an environment variable.
- [HLR-API-081](/docs/requirements/hlrs/HLR-API-081.md): Connection budget is split across processes.
- [HLR-API-082](/docs/requirements/hlrs/HLR-API-082.md): Pool exhaustion is a fast identifiable rejection.
- [HLR-API-083](/docs/requirements/hlrs/HLR-API-083.md): A concrete concurrent-user target is stated.
- [HLR-API-084](/docs/requirements/hlrs/HLR-API-084.md): Capacity number comes from a real load test.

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

The API's containers and who calls it. The background worker runs in the same process as the HTTP server (`workerrun.RunWithPool` in `cmd/api`); `cmd/worker` can also run it alone.

```mermaid
C4Container
  title api
  System_Ext(web, "web", "Browser app")
  System_Ext(bot, "discord", "chronicler bot")
  System_Ext(agent, "agent", "Worker and Archive")
  System_Boundary(apisys, "api") {
    Container(http, "HTTP server", "Go, net/http, gqlgen", "POST /v1/graphql, /v1/* REST, /auth/discord, /health")
    Container(worker, "Background worker", "Go", "Durable jobs, including Discord delivery")
    ContainerDb(pg, "PostgreSQL", "PostgreSQL 16", "Product data, ledgers, work table")
  }
  System_Ext(discord, "Discord", "OAuth2 and REST API v10")
  Rel(web, http, "GraphQL and REST, Bearer JWT")
  Rel(bot, http, "Ingest events and heartbeats, agent questions")
  Rel(agent, http, "Claim and complete questions; anonymous GraphQL")
  Rel(http, pg, "SQL")
  Rel(worker, pg, "Claims work")
  Rel(http, discord, "OAuth2 token and user lookup")
  Rel(worker, discord, "Announcement sync")
```

One GraphQL product request from the web app (`internal/platform/graphql`). Reads borrow their own connection per task; a command runs in one transaction through `uow.Runner.Do`, which commits on success and rolls back otherwise.

```mermaid
sequenceDiagram
  participant Web as web
  participant Auth as auth.Middleware
  participant GQL as GraphQL handler (gqlgen)
  participant Live as liveAuthority
  participant Res as Resolver and command
  participant UoW as uow.Runner.Do
  participant DB as PostgreSQL
  Web->>Auth: POST /v1/graphql, Authorization: Bearer JWT
  Auth->>GQL: request with claims
  GQL->>GQL: Depth, complexity and alias limits
  GQL->>Live: Resolve the member's current authority
  Live->>DB: Read roles and status
  GQL->>Res: Execute the operation
  alt mutation
    Res->>UoW: Do(command)
    UoW->>DB: Writes, history and work in one transaction
    UoW-->>Res: commit, or rollback on error
  else query
    Res->>DB: Reads, one connection per task
  end
  Res-->>GQL: Result or expected error value
  GQL-->>Web: data, or errors with a code extension
```

Document status. `documents.status` is `draft` or `published`; trash is `deleted_at`, and restoring keeps the status the document had.

```mermaid
stateDiagram-v2
  [*] --> draft: create
  draft --> published: publishDocument
  published --> draft: unpublishDocument
  draft --> trash: deleteDocument
  published --> trash: deleteDocument
  trash --> draft: restoreDocument (was draft)
  trash --> published: restoreDocument (was published)
```

Quest status (`quests.status`). `open` and `full` follow the filled slot count; `played` and `cancelled` come from `transitionQuestStatus`; only a `played` quest can be closed, through `closeQuest`.

```mermaid
stateDiagram-v2
  [*] --> open: create
  open --> full: filled_count reaches slots_max
  full --> open: filled_count drops below slots_max
  open --> played: transitionQuestStatus
  full --> played: transitionQuestStatus
  open --> cancelled: transitionQuestStatus
  full --> cancelled: transitionQuestStatus
  played --> closed: closeQuest
  closed --> [*]
  cancelled --> [*]
```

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
