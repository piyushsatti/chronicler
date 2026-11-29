# The game clock is a table the cron fills, never math run live

**Map:** [systems.md](/docs/README.md)

## What it is

One clock, table not formula. An admin-set `time_anchors` calibration point feeds a

## Interfaces

| Interface | Role                       |
| --------- | -------------------------- |
| —         | No dedicated interface yet |

## Implemented by

| App        | Local docs                                |
| ---------- | ----------------------------------------- |
| `apps/api` | [api system](/docs/systems/api/README.md) |
| `apps/web` | [web system](/docs/systems/web/README.md) |

## Requirements

- [HLR-API-046](/docs/requirements/hlrs/HLR-API-046.md): One authority advances the game clock.
- [HLR-API-047](/docs/requirements/hlrs/HLR-API-047.md): Game time and wall time are never confusable.
- [HLR-API-048](/docs/requirements/hlrs/HLR-API-048.md): Advancing time is idempotent.
- [HLR-API-049](/docs/requirements/hlrs/HLR-API-049.md): Clock changes keep prior value, actor and time.
- [HLR-API-050](/docs/requirements/hlrs/HLR-API-050.md): Only time_v2 converts real and game time.
- [HLR-API-051](/docs/requirements/hlrs/HLR-API-051.md): One game calendar rendering surface.
