# A quest is a five-state machine with two owners, and its written record outlives both

**Map:** [systems.md](/docs/README.md)

## What it is

The lifecycle is an explicit, named state machine, not an implicit one inferred from

## Interfaces

| Interface                                          | Role                    |
| -------------------------------------------------- | ----------------------- |
| [discord-sensor](/docs/interfaces/discord--api.md) | Announce owned by API   |
| [graphql-schema](/docs/interfaces/web--api.md)     | Quest mutations/queries |

## Implemented by

| App            | Local docs                                        |
| -------------- | ------------------------------------------------- |
| `apps/api`     | [api system](/docs/systems/api/README.md)         |
| `apps/web`     | [web system](/docs/systems/web/README.md)         |
| `apps/discord` | [discord system](/docs/systems/discord/README.md) |

## Requirements

R-ids for this system: [../requirements/by-system/quests-and-play.md](/docs/requirements/by-system/quests-and-play.md) (when present). Index: [../requirements/index.md](/docs/requirements/index.md).
