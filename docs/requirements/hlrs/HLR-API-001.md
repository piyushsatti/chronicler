# HLR-API-001: A character has one owner, fixed at creation

**Kind:** constraint
**System:** [api](/docs/systems/api/README.md)

## Requirement

A character has exactly one owner, `characters.owner_id`, set once at creation and checked in code on every write.

## Conditions and scope

It is never an editable table row.

## Assessed by

Not yet decided.

## Basis

- [shared/007](/docs/decisions/shared/007-ownership-is-code.md): ownership is a code check, never an editable table row.
