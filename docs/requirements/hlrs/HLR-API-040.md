# HLR-API-040: Announce is owned by the backend

**Kind:** constraint
**System:** [api](/docs/systems/api/README.md)

## Requirement

Announce is backend-owned, both legs, and the multimedia half has never run.

## Conditions and scope

Nothing settled whether the image branch should exist at all, because nothing in the codebase can create the `Asset` row it reads.

## Assessed by

Not yet decided.

## Basis

- [shared/001](/docs/decisions/shared/001-discord-announce-ownership.md): the backend settles who posts to Discord, for both legs of announce.
