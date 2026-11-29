# HLR-API-016: One engine decides a document's audience

**Kind:** constraint
**System:** [api](/docs/systems/api/README.md)

## Requirement

A document's audience is decided by exactly one engine (`resolve_audience`), interpreted twice: in Python over a loaded row for a body read, compiled to SQL over a query for listing, search, and backlinks.

## Conditions and scope

Both interpreters must answer the same rule, so a restricted document cannot show up as public everywhere except the one place someone actually opens it.

## Assessed by

Not yet decided.

## Basis

- [shared/016](/docs/decisions/shared/016-one-predicate-over-policy.md): the specification that makes both interpreters answer the same rule.
