# HLR-DISCORD-002: Forwarded events are idempotent at the backend

**Kind:** quality
**System:** [discord](/docs/systems/discord/README.md)

## Requirement

Every event the bot forwards is idempotent against Discord's at-least-once redelivery, at the backend, not the bot.

## Conditions and scope

Already true for `message`/`voice` via the `uuid5` claim; `reaction`'s millisecond-timestamp id is a documented exception to this requirement, not an instance of it.

## Assessed by

Not yet decided.

## Basis

- Not yet decided: no need or other basis is recorded.
