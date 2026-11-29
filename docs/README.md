# Documentation

Chronicler is the record-keeping platform for a West Marches D&D community. Members sign in with Discord, own characters, sign up for quests and write results down. The written record is the product. These docs describe the system as it is today; plans and history live outside the repo.

## How to read these docs

1. [Repository README](/README.md): setup, layout, license. Local setup is `scripts/setup`; `scripts/verify` runs the checks.
2. [Requirements](/docs/requirements/README.md): what must be true, in product words.
3. [Ontology](/docs/ontology/nouns-and-verbs.md): what the repo's words mean.
4. The system page that matches your work (table below). Each page lists what it owns, what it talks to and what it depends on; deeper pages are linked from it.
5. [Interfaces](/docs/interfaces/README.md): the rules both sides of a system boundary follow.
6. [Decisions](/docs/decisions/README.md): accepted rulings.
7. [AGENTS.md](/AGENTS.md) and [CONTRIBUTING.md](/CONTRIBUTING.md) before changing code or docs.

Docs live only under `docs/`; no `docs/` folder sits beside code. Only the decision folders `apps/api/docs/decisions` and `apps/web/docs/decisions` remain beside code, until they move. A topic has one page; link to it rather than copying it. Evidence is dated: older notes and release receipts describe earlier revisions, so never read one as proof of current provider settings or release behavior.

## Systems and their code

| System     | Code folders                                                       | Page                                                     |
| ---------- | ------------------------------------------------------------------ | -------------------------------------------------------- |
| api        | `apps/api` (the shared wire contract sits in `packages/contracts`) | [systems/api](/docs/systems/api/README.md)               |
| web        | `apps/web`                                                         | [systems/web](/docs/systems/web/README.md)               |
| discord    | `apps/discord`                                                     | [systems/discord](/docs/systems/discord/README.md)       |
| agent      | `apps/agent`                                                       | [systems/agent](/docs/systems/agent/README.md)           |
| operations | `deploy/` and the release path in `.github/workflows/`             | [systems/operations](/docs/systems/operations/README.md) |

Product areas (quests, characters, documents, maps, identity and the rest) are modules of api; each has a folder under [systems/api](/docs/systems/api/README.md).

## Shape of the product

- **Authoring is website-first.** Discord is a notification surface and activity sensor. Nothing the bot observes is authoritative.
- **One API, one web app, one bot, one scheduler, one database.** No service mesh; no queue broker by default.
- **Agent Q&A is HTTP-first.** Discord submits and polls the API; `apps/agent` claims and completes jobs. Archive + LiteLLM sit beside the API — still no RabbitMQ on this path.
- **Access control is the hardest product problem**, not the infrastructure.
- **Boundaries live in [interfaces](/docs/interfaces/README.md).**

## Dependency direction

```mermaid
flowchart LR
  web --> api
  discord --> api
  agent --> api
  operations -. builds and ships .-> web
  operations -. builds and ships .-> api
  operations -. builds and ships .-> discord
  operations -. builds and ships .-> agent
```

web, discord and agent depend on api and never on each other. web reads the shared GraphQL schema; discord posts observations and questions; agent claims and completes jobs. api depends on no other system in the repo; it sends its own Discord announcements and never goes through the bot. operations builds and releases every system, and no system depends on it.
