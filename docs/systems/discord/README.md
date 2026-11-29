# discord

The discord.js bot. It is an activity sensor: it watches the guild and forwards what it sees to the API as observations. Nothing the bot observes is authoritative. When enabled, an allowlisted mention path submits questions to the API and posts the answer back.

## Owns

- The gateway session: one discord.js client per bot token, mounting activity, heartbeat and mentions. Activity and mentions stay off unless their flags are set; the heartbeat posts unless `BOT_HEARTBEAT_ENABLED=false`.
- Normalising guild events (three event kinds, one ingest POST) and shard-state heartbeats ([activity](/docs/systems/discord/activity.md), [heartbeat](/docs/systems/discord/heartbeat.md)).
- The default-off mention replies, posted in Discord ([mentions](/docs/systems/discord/mentions.md)).
- It has no slash-command product surface, no database access and no GraphQL client.

## Carries

- [HLR-DISCORD-001](/docs/requirements/hlrs/HLR-DISCORD-001.md): The bot's capability set is a short, named list.
- [HLR-DISCORD-002](/docs/requirements/hlrs/HLR-DISCORD-002.md): Forwarded events are idempotent at the backend.
- [HLR-DISCORD-003](/docs/requirements/hlrs/HLR-DISCORD-003.md): Announce content uses the shared redaction specification.
- [HLR-DISCORD-004](/docs/requirements/hlrs/HLR-DISCORD-004.md): Bot downtime is visible as lost activity telemetry.
- [HLR-DISCORD-005](/docs/requirements/hlrs/HLR-DISCORD-005.md): Identity is minted in exactly one place.
- [HLR-DISCORD-006](/docs/requirements/hlrs/HLR-DISCORD-006.md): Liveness, readiness and delivery health are separate.

## Talks to

- [discord--api](/docs/interfaces/discord--api.md): normalised observations and heartbeats posted to the API, and mention questions submitted and polled; quest announcements stay on the API.

## Depends on

- discord.js: the Discord gateway client.
- The API ingest routes, reached with the ingest secret ([discord--api](/docs/interfaces/discord--api.md)).

## Where it lives in the code

`apps/discord`, TypeScript. From the repo root: `bun run --filter discord test`; see `apps/discord/README.md` for the full command list.

## Diagrams

The bot and what it talks to.

```mermaid
C4Container
  title discord
  System_Ext(gateway, "Discord", "Gateway and REST")
  System_Boundary(discordsys, "discord") {
    Container(bot, "chronicler-discord-bot", "discord.js, TypeScript", "apps/discord")
  }
  Container(api, "api", "Go")
  Rel(gateway, bot, "Gateway events (guilds, messages, reactions, voice states)")
  Rel(bot, gateway, "Replies to mention questions")
  Rel(bot, api, "POST /v1/ingest/discord-event, POST /v1/ingest/heartbeat (X-Ingest-Secret)")
  Rel(bot, api, "POST /v1/agent/questions, poll GET /v1/agent/questions/{id}")
```

## Pages

- [activity](/docs/systems/discord/activity.md): three guild events, one ingest POST.
- [heartbeat](/docs/systems/discord/heartbeat.md): shard state posted to the API.
- [mentions](/docs/systems/discord/mentions.md): default-off mention replies.
