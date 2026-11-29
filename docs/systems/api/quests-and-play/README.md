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

- [HLR-API-036](/docs/requirements/hlrs/HLR-API-036.md): Quest lifecycle is an explicit state machine.
- [HLR-API-037](/docs/requirements/hlrs/HLR-API-037.md): Signup claims a slot by compare-and-swap.
- [HLR-API-038](/docs/requirements/hlrs/HLR-API-038.md): Written record identity is a document id.
- [HLR-API-039](/docs/requirements/hlrs/HLR-API-039.md): Only the owning player writes character progression.
- [HLR-API-040](/docs/requirements/hlrs/HLR-API-040.md): Announce is owned by the backend.
- [HLR-API-041](/docs/requirements/hlrs/HLR-API-041.md): Rewards reuse existing ledgers.

## Assumptions

| #   | Assumption                                                                                                                                                                        | If wrong                                                                                                                                                                                  |
| --- | --------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | ----------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| A1  | Every character write checks the breadth [shared/007](/docs/decisions/shared/007-ownership-is-code.md) declares, so an unnamed or mismatched check is the exception, not the rule | An unaudited write path could still grant a `dm`-role holder access to a character with no relationship, the same defect shape a prior survey found and closed on the reward path         |
| A2  | Nothing in the codebase can create an `Asset` row (FINDINGS 60), so the announce multimedia branch has never executed                                                             | If a writer exists that this page missed, an unaudienced image (FINDINGS 61: text is redacted, images are not) is already reaching a public Discord channel from inside a `[!dm]` callout |
| A3  | Every write to `filled_count` goes through `reserve_slot`/`release_slot`, never a direct `quest_participants` insert from elsewhere in the codebase                               | A future write path that bypasses those two methods silently desyncs the board's slot count from the true roster, and nothing today would notice or recompute it                          |
| A4  | Attendee counts per quest stay small (party-scale, not raid-scale), so one ledger append per attendee per reward inside `close_quest`'s single transaction is cheap               | A quest with hundreds of attendees turns quest close into a long-held transaction and a lock-contention risk; nothing in the code caps roster size at close                               |
| A5  | Trusted DM-to-DM quest assignment (#148 R1) is acceptable because the DM population is small and mutually known                                                                   | At a larger DM roster, a quest could be assigned to a DM who does not want it, with no notification and no decline path built                                                             |
