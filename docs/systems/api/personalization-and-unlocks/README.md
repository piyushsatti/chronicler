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

- [HLR-API-028](/docs/requirements/hlrs/HLR-API-028.md): Personalization is four groups.
- [HLR-API-029](/docs/requirements/hlrs/HLR-API-029.md): Theme and mode are two independent stored fields.
- [HLR-API-030](/docs/requirements/hlrs/HLR-API-030.md): System mode is a stored value.
- [HLR-API-031](/docs/requirements/hlrs/HLR-API-031.md): Effect and accessibility settings persist and are readable before first paint.
- [HLR-API-032](/docs/requirements/hlrs/HLR-API-032.md): Reduced motion is an override, not a preference read once.
- [HLR-API-033](/docs/requirements/hlrs/HLR-API-033.md): The cosmetic purge is total, earned unlocks included.
- [HLR-API-034](/docs/requirements/hlrs/HLR-API-034.md): The unlock machinery survives for achievements and DM tiers.
- [HLR-API-035](/docs/requirements/hlrs/HLR-API-035.md): Every theme and mode cell passes the contrast floors.
