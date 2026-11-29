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

- [HLR-API-052](/docs/requirements/hlrs/HLR-API-052.md): Every job's last outcome is observable.
- [HLR-API-053](/docs/requirements/hlrs/HLR-API-053.md): A job never runs against a schema it does not understand.
- [HLR-API-054](/docs/requirements/hlrs/HLR-API-054.md): Missed or failed work raises an alert.
- [HLR-API-055](/docs/requirements/hlrs/HLR-API-055.md): At most one instance of a job's logic runs.

## Pages

- [background-work](/docs/systems/api/work-and-scheduling/background-work.md): the durable background work plane.
- [worker-env](/docs/systems/api/work-and-scheduling/worker-env.md): worker Discord delivery, dry-run, coalesce and reconcile.
- [work-queue-durability](/docs/systems/api/work-and-scheduling/work-queue-durability.md): the one work table, scheduled admission, pruning and alerts.
- [discord-announcements](/docs/systems/api/work-and-scheduling/discord-announcements.md): quest announcements, scheduled events and terminal synchronization.
