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

- [HLR-API-009](/docs/requirements/hlrs/HLR-API-009.md): Follow and request are gated by identity alone.
- [HLR-API-010](/docs/requirements/hlrs/HLR-API-010.md): Profile and availability edits are self-service on the caller's own row.
- [HLR-API-011](/docs/requirements/hlrs/HLR-API-011.md): Member metrics match the decided scope.

## Pages

- [notifications](/docs/systems/api/community-and-social/notifications.md): addressed notifications: events, recipients, privacy, generation and inbox.

## Assumptions

| #   | Assumption                                                                                                                                                                                            | If wrong                                                                                                                                                                                                         |
| --- | ----------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | ---------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| A1  | Leaving follow/request gated by identity alone stays acceptable because nothing scarce or abusable rides on either action today                                                                       | If a follow or a request ever gates something limited, such as seat priority, the third access-control mode stops being harmless and needs a rate limit or a real permission the pattern does not currently have |
| A2  | The DM inbox (the deferred read that would make request resolution possible) lands before anything depends on a request meaning something beyond "asked"                                              | Until it does, every created request is permanently pending from the platform's point of view; a requester has no way to learn a DM said yes or no anywhere but Discord or word of mouth                         |
| A3  | `community_stats`'s roughly dozen-query cost stays acceptable because it only runs on home and admin page loads, not per-entity or per-list-item                                                      | If it moves onto a hot or paginated path, the widest-reading read model in the system becomes the read model with the worst cost profile in the system                                                           |
| A4  | [api/004](/docs/decisions/api/004-member-metrics-scope.md)'s metrics scope, `attended` as `questsPlayed`, `summariesAuthored` new, `hexesDiscovered` dropped, stays the final word on member activity | Reviving `hexesDiscovered` needs a fresh derivation over `quest_hexes` intersected with `quest_participants`, not a ledger read, since the ledger it would have used is already gone                             |
