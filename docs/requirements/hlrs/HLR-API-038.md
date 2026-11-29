# HLR-API-038: Written record identity is a document id

**Kind:** constraint
**System:** [api](/docs/systems/api/README.md)

## Requirement

The written record's identity is a nullable document id, never a slug or a `(quest, category, character)` tuple.

## Conditions and scope

This closes the latent bug in the old upsert-by-content-match approach outright.

## Assessed by

Not yet decided.

## Basis

- [api/001](/docs/decisions/api/001-multi-quest-summary-identity.md): the written record is identified by a nullable document id, never by a slug or a `(quest, category, character)` tuple.
