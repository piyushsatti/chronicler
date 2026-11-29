# HLR-DISCORD-001: The bot's capability set is a short, named list

**Kind:** capability
**System:** [discord](/docs/systems/discord/README.md)

## Requirement

The bot's capability set is a short, explicit, named list, exactly what it may forward and nothing else, stated on this page, not inferred from reading `src/bot` end to end.

## Conditions and scope

Today's answer (three Gateway event kinds forwarded as activity, a heartbeat, and on the opt-in agent path question submit and read plus replies to the asker; four REST routes) is stated only in the two decisions below and the sensor interface; `Authorization.md`'s boundary table names the bot as a machine boundary but states no capability set, and defers that to here.

## Assessed by

Not yet decided.

## Basis

- [shared/001](/docs/decisions/shared/001-discord-announce-ownership.md): states part of the bot's current capability set.
- [shared/010](/docs/decisions/shared/010-machine-principals.md): states part of the bot's current capability set.
