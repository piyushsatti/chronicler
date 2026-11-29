# Follow and request are gated by identity alone, and Identity and access does not know it

**Map:** [systems.md](/docs/README.md)

## What it is

Profiles, availability, directories, follows, and requests work end to end, wired into the

## Interfaces

| Interface                                                                | Role                              |
| ------------------------------------------------------------------------ | --------------------------------- |
| [live-authority](/docs/systems/api/identity-lifecycle/live-authority.md) | Social actions gated by authority |

## Implemented by

| App        | Local docs                                |
| ---------- | ----------------------------------------- |
| `apps/api` | [api system](/docs/systems/api/README.md) |
| `apps/web` | [web system](/docs/systems/web/README.md) |

## Requirements

R-ids for this system: [../requirements/by-system/community-and-social.md](/docs/requirements/by-system/community-and-social.md) (when present). Index: [../requirements/index.md](/docs/requirements/index.md).

## Pages

- [notifications](/docs/systems/api/community-and-social/notifications.md): addressed notifications: events, recipients, privacy, generation and inbox.
