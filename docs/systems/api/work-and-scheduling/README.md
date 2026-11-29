# Two crons run nightly, unwatched; shared/013's queue and alert path exist only on paper

**Map:** [systems.md](/docs/README.md)

## What it is

What runs today runs alone. One `scheduler` container, `supercronic` reading a committed

## Interfaces

| Interface                                                                               | Role                    |
| --------------------------------------------------------------------------------------- | ----------------------- |
| [work-queue-durability](/docs/systems/api/work-and-scheduling/work-queue-durability.md) | Durable background work |

## Implemented by

| App        | Local docs                                |
| ---------- | ----------------------------------------- |
| `apps/api` | [api system](/docs/systems/api/README.md) |

## Requirements

R-ids for this system: [../requirements/by-system/work-and-scheduling.md](/docs/requirements/by-system/work-and-scheduling.md) (when present). Index: [../requirements/index.md](/docs/requirements/index.md).

## Pages

- [background-work](/docs/systems/api/work-and-scheduling/background-work.md): the durable background work plane.
- [worker-env](/docs/systems/api/work-and-scheduling/worker-env.md): worker Discord delivery, dry-run, coalesce and reconcile.
- [work-queue-durability](/docs/systems/api/work-and-scheduling/work-queue-durability.md): the one work table, scheduled admission, pruning and alerts.
- [discord-announcements](/docs/systems/api/work-and-scheduling/discord-announcements.md): quest announcements, scheduled events and terminal synchronization.
