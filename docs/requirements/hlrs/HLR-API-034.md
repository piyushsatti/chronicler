# HLR-API-034: The unlock machinery survives for achievements and DM tiers

**Kind:** constraint
**System:** [api](/docs/systems/api/README.md)

## Requirement

The catalog/ledger/reconcile machinery survives the purge and is retained for achievements and DM tiers, which are not cosmetics. Personalization stops being a consumer of the ledger.

## Conditions and scope

Achievements and DM tiers are already `unlockRule` types in the same catalog, admin-grant-only; deleting the machinery with the cosmetics would take a live non-cosmetic system with it.

## Assessed by

Not yet decided.

## Basis

- Not yet decided: no need or other basis is recorded.
