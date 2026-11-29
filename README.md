# Chronicler

_Campaign records for a West Marches Dungeons & Dragons community._

A West Marches game has many players, many game masters and no fixed table, so what happened last week is easy to lose. Chronicler keeps that record. Members sign in with Discord, keep their characters, sign up for quests and write down what happened. The website holds the record; Discord carries the notifications and the chatter.

## Highlights

- One Go API holds the record in PostgreSQL and decides who may see and change what, reading roles live on every request.
- A React web app is where everything gets written.
- A Discord bot watches the community server and reports activity. Nothing it sees counts as the record.
- An agent answers questions from the campaign's published documents, and cites them.
- Character snapshots are imported from D&D Beyond.
- Production releases run only through GitHub Actions, from a tag on `main`.

## Installation

You need [Bun](https://bun.sh) 1.3.14, [Go](https://go.dev) 1.26 or newer, [uv](https://docs.astral.sh/uv/) for the agent, and Docker for the local database.

```bash
scripts/setup
scripts/verify
```

`scripts/setup` installs the JavaScript workspaces and the Python tools once. `scripts/verify` runs lint, formatting, type checks, tests and the pre-commit hooks; `bun run verify` does the same.

Run the API against a local database:

```bash
docker compose -f deploy/compose.yaml up -d postgres
cd apps/api && go run ./cmd/api
```

## Documentation

- [docs/README.md](/docs/README.md): how the docs are laid out, and one page per system.
- The [wiki](https://github.com/piyushsatti/chronicler/wiki): an overview with architecture diagrams. The repository's docs win when the two disagree.

The repository is a monorepo:

| Path                 | What it is                                               |
| -------------------- | -------------------------------------------------------- |
| `apps/api`           | Go GraphQL and REST API, with the background worker      |
| `apps/web`           | React web app (`web`)                                    |
| `apps/discord`       | discord.js bot (`discord`)                               |
| `apps/agent`         | Python question-answering agent (`chronicler.agent`)     |
| `packages/contracts` | GraphQL schema, OpenAPI and field routing (`contracts`)  |
| `deploy/`            | Compose stacks and runner hooks for releases             |
| `scripts/`           | `setup`, `verify`, `dev-stack` and other tooling         |
| `docs/`              | Requirements, decisions, interfaces and the system pages |

## Features

### One GraphQL schema, checked for drift

The schema is written in `packages/contracts/graphql/*.graphql` and merged into `schema.graphql`, which the web app generates its types from. CI fails if the merged file is stale; `check-schema` also checks the schema conventions.

```console
$ bun run check-schema
wrote packages/contracts/schema.graphql from 18 validated SDL sources
check-schema-conventions OK — stringClosedSetFields=45 nonListResultPagedFields=38
```

See [contracts](/docs/systems/api/contracts/README.md).

### Docs that check themselves

Every repository link in the docs must reach a real page, and decisions and requirements must follow their templates.

```console
$ python3 scripts/docs-lint.py
docs-lint: ok
```

See [CONTRIBUTING.md](/CONTRIBUTING.md).

## Contributing

Read [CONTRIBUTING.md](/CONTRIBUTING.md) before opening a pull request. Bugs and feature requests go to [GitHub Issues](https://github.com/piyushsatti/chronicler/issues). Automated agents also read [AGENTS.md](/AGENTS.md).

## FAQ

### Why is Discord not the source of truth?

Authoring happens on the website so there is one place to correct a record. The bot only observes, and the API sends its own announcements to Discord.

### Does the bot or the agent touch the database?

No. The bot posts to the API's ingest routes. The agent claims questions over HTTP, and its Archive reads only a narrow view of public document ids.

### Where are the design decisions?

In [docs/decisions](/docs/decisions/README.md), one file per decision.

## Acknowledgements

Chronicler is built on [gqlgen](https://gqlgen.com), [pgx](https://github.com/jackc/pgx), [goose](https://github.com/pressly/goose), [sqlc](https://sqlc.dev), [React](https://react.dev), [Vite](https://vite.dev), [TanStack Query](https://tanstack.com/query), [discord.js](https://discord.js.org), [LanceDB](https://lancedb.com) and [LiteLLM](https://www.litellm.ai).

## License

Chronicler is volunteer-maintained free software: you can redistribute it and/or modify it under the terms of the [GNU General Public License version 2](/LICENSE). Copyright (C) 2026 PI.
