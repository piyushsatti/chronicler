# Interfaces

An interface page describes what passes between two systems and the rules both sides follow. A page is written only for a link that exists in the code today, and is named `<from>--<to>`: the side that starts the exchange comes first. Rules that live inside one system sit in that system's folder, not here.

| Page                                             | From    | To  | What it covers                                                                                                    |
| ------------------------------------------------ | ------- | --- | ----------------------------------------------------------------------------------------------------------------- |
| [web--api](/docs/interfaces/web--api.md)         | web     | api | The shared GraphQL schema, `POST /v1/graphql`, member identity, scoped bodies, notifications and link-only media. |
| [discord--api](/docs/interfaces/discord--api.md) | discord | api | Observations and heartbeats from the bot, and mention questions with their results.                               |
| [agent--api](/docs/interfaces/agent--api.md)     | agent   | api | Lease-fenced claim and complete of question jobs, and the Archive's reads of the public record.                   |
