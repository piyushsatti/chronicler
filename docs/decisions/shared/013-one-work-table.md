---
first-taken: 2026-07-28
last-updated: 2026-07-28
---

# 013: The API owns durability in one work table; operator alerts go out of band

## Context

Failed ingests, DDB sync, and similar work needed one owned durability path, and alerts must not die with the process they watch. The boundary is described in [work-queue-durability](/docs/systems/api/work-and-scheduling/work-queue-durability.md).

## Decision

- The API owns durability in one Postgres work table (kinds for dead-letter ingest, DDB sync, and later retryable work).
- The bot keeps in-memory/local retry as a **transport buffer** only.
- Events missed while offline are recovered via a high-water mark on stored activity, not a second queue.
- Operator alerts use an out-of-band Discord webhook (not the bot process). This was the user's ruling.

## Reasoning

The bot container has no durable volume, so bot-side durability is impossible. Alerts must not die with the process they watch.

## Options turned down

- **Durable replay on the bot.** The older intent; the bot container has no durable volume.
- **No dead-letter store in the backend.** The earlier fold, overruled by the user's ruling.
- **Bot-local durable SQLite.** Destroyed on redeploy; a second backup story.
- **Message broker.** An extra ops surface; Postgres is already present and backed up.

## Consequences

- One durability mechanism; the alert path survives bot death.
- A simultaneous bot and API outage may lose in-flight activity counters (accepted).
- Design detail: [background work](/docs/systems/api/work-and-scheduling/background-work.md). Bot forwarding: [activity](/docs/systems/discord/activity.md).
- Enforced by: not enforced. Work table and worker contract tests are not named in CI.
- Reopen if: more than one API replica runs without revisiting locking.
- Reopen if: event volume makes Postgres queue contention measurable.
- Reopen if: the bot gains a second durable consumer.
- Reopen if: Discord ships activity over HTTP webhooks, removing the bot's reason to exist.
