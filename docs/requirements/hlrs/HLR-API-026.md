# HLR-API-026: Every identity-lifecycle transition leaves a record

**Kind:** result
**System:** [api](/docs/systems/api/README.md)

## Requirement

Every identity-lifecycle transition (mint, refresh, logout, revoke, deactivate) leaves a record: who, when, why.

## Conditions and scope

Role mutations already carry this precedent (`role_changes`); session and account-status transitions should carry the same one.

## Assessed by

Not yet decided.

## Basis

- Not yet decided: no need or other basis is recorded.
