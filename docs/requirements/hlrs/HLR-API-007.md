# HLR-API-007: A failed D&D Beyond sync stays visible

**Kind:** result
**System:** [api](/docs/systems/api/README.md)

## Requirement

A failed D&D Beyond sync survives the immediate response and is visible later to the owner and the reviewing verifier.

## Conditions and scope

Preserve a safe failure reason and attempt time/provenance; persistence shape, retry policy and retention are unresolved. A failed fetch must not replace a valid mirror with partial/null data.

## Assessed by

Not yet decided.

## Basis

- Not yet decided: no need or other basis is recorded.
