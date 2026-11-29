# HLR-API-021: Codex kinds share one document lifecycle

**Kind:** constraint
**System:** [api](/docs/systems/api/README.md)

## Requirement

Artifact, Event, Lore, NPC, and Faction now share one Codex document lifecycle, editor, safe renderer, search substrate, and recovery path.

## Conditions and scope

Category gates the fields and domain invariants on that shared surface; it does not select a separate implementation.

## Assessed by

Not yet decided.

## Basis

- [api/011](/docs/decisions/api/011-one-codex-lifecycle.md): records the product ruling and the author/admin mutation boundary.
