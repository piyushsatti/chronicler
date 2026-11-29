# HLR-API-033: The cosmetic purge is total, earned unlocks included

**Kind:** result
**System:** [api](/docs/systems/api/README.md)

## Requirement

The purge is total and includes earned unlocks: every pixel-era theme, the Pixel/Retro font category, and all five flair slots leave the catalog, the ledger, and the settings row. No cosmetic survives because someone earned it.

## Conditions and scope

Grants are recomputed on every read against the current rule set, so a retired catalog row is not merely unused, it keeps being re-evaluated; leaving purged cosmetics in `unlockables` means `reconcile_unlocks` continues granting them.

## Assessed by

Not yet decided.

## Basis

- Not yet decided: no need or other basis is recorded.
