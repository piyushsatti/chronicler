# HLR-API-010: Profile and availability edits are self-service on the caller's own row

**Kind:** constraint
**System:** [api](/docs/systems/api/README.md)

## Requirement

Profile and availability edits are a different, narrower kind of self-service.

## Conditions and scope

They are still `require_perm`-gated by a held capability (`dm_profile.edit`, `availability.set`); what makes them self-service is that the target is always the caller, never a supplied id, so no permission check can be pointed at someone else's row.

## Assessed by

Not yet decided.

## Basis

- Not yet decided: no need or other basis is recorded.
