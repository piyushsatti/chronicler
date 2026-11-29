# A member's cosmetics are recomputed on every read, and achievements are just one more rule type

**Map:** [systems.md](/docs/README.md)

## What it is

Catalog, ledger, settings, the `/me/personalize` page, and an admin panel to manage the catalog are one system, wired end to end. Second only to community and social in code volume.

## Interfaces

| Interface                                                                | Role                 |
| ------------------------------------------------------------------------ | -------------------- |
| [live-authority](/docs/systems/api/identity-lifecycle/live-authority.md) | Unlocks and settings |

## Implemented by

| App        | Local docs                                |
| ---------- | ----------------------------------------- |
| `apps/api` | [api system](/docs/systems/api/README.md) |
| `apps/web` | [web system](/docs/systems/web/README.md) |

## Requirements

R-ids for this system: [../requirements/by-system/personalization-and-unlocks.md](/docs/requirements/by-system/personalization-and-unlocks.md) (when present). Index: [../requirements/index.md](/docs/requirements/index.md).
