# discord

The discord.js bot. It is an activity sensor: it watches the guild and forwards what it sees to the API as observations. Nothing the bot observes is authoritative. When enabled, an allowlisted mention path submits questions to the API and posts the answer back.

## Owns

- The gateway session: one discord.js client per bot token, mounting activity, heartbeat and mentions. Activity and mentions stay off unless their flags are set; the heartbeat posts unless `BOT_HEARTBEAT_ENABLED=false`.
- Normalising guild events (three event kinds, one ingest POST) and shard-state heartbeats ([activity](/docs/systems/discord/activity.md), [heartbeat](/docs/systems/discord/heartbeat.md)).
- The default-off mention replies, posted in Discord ([mentions](/docs/systems/discord/mentions.md)).
- It has no slash-command product surface, no database access and no GraphQL client.

## Carries

No HLRs yet.

## Talks to

- [discord--api](/docs/interfaces/discord--api.md): normalised observations and heartbeats posted to the API, and mention questions submitted and polled; quest announcements stay on the API.

## Depends on

- discord.js: the Discord gateway client.
- The API ingest routes, reached with the ingest secret ([discord--api](/docs/interfaces/discord--api.md)).

## Where it lives in the code

`apps/discord`, TypeScript. From the repo root: `bun run --filter discord test`; see `apps/discord/README.md` for the full command list.

## Diagrams

Not yet drawn.

## Pages

- [activity](/docs/systems/discord/activity.md): three guild events, one ingest POST.
- [heartbeat](/docs/systems/discord/heartbeat.md): shard state posted to the API.
- [mentions](/docs/systems/discord/mentions.md): default-off mention replies.
