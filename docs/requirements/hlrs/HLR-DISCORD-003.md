# HLR-DISCORD-003: Announce content uses the shared redaction specification

**Kind:** constraint
**System:** [discord](/docs/systems/discord/README.md)

## Requirement

Announce content obeys the same redaction specification as every other surface that renders a document body, with one specification, not a parallel implementation.

## Conditions and scope

`quest_announce_v2.py` already calls the same `redact_dm_blocks` function that documents-and-audience audits; this is that system's renderer-never-knows-the-viewer requirement applied to the announce surface, not a new rule invented here.

## Assessed by

Not yet decided.

## Basis

- Not yet decided: no need or other basis is recorded.
