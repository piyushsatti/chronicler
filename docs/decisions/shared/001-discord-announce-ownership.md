---
first-taken: 2026-07-15
last-updated: 2026-11-14
---

# 001: The API owns Discord announcing; the bot is a read-only sensor

## Context

The API already announced quests. Epic work assumed the bot would post and write refs back. That contradiction had to be resolved before announce work could ship. The boundary is described in [discord-sensor](/docs/interfaces/discord--api.md).

## Decision

> Backend owns all (no bot). Backend keeps announce and extends it to create the Discord scheduled event server-side and write its own `discord_event_id` + `event_url`. Bot stays read-only. Write-back mutations for Discord refs are rejected.

This is the user's ruling, preserved from epic #137 decision text.

"Read-only" means the bot never announces quests, never creates or edits scheduled events, and never authors campaign facts. It writes Discord messages only on the opt-in agent path (`AGENT_ENABLED`), where it replies to the member who asked. Each bot capability is a declared route ([shared/010](/docs/decisions/shared/010-machine-principals.md)); today the bot calls four: `POST /v1/ingest/discord-event`, `POST /v1/ingest/heartbeat`, `POST /v1/agent/questions` and `GET /v1/agent/questions/{id}`. Announce and scheduled-event ownership stay on the API.

## Reasoning

No reasons were recorded beyond the rejections below.

## Options turned down

- **Bot owns announce.** It requires bot write auth and splits announce ownership.
- **Bot adds the event and writes refs only.** It still gives the bot a write path.

## Consequences

- Announce and scheduled-event creation live only on the API. The Discord app is a sensor.
- `announceError` (or equivalent) carries per-leg failure without raising.
- Enforced by: [sensor.test.ts](/apps/discord/tests/unit/interface/sensor.test.ts) fails if the Discord app calls announce, scheduled-event, GraphQL, or database APIs.
- Reopen if: the bot is granted announce or scheduled-event write capability, or Discord becomes a source of authoritative campaign facts.
