# HLR-API-009: Follow and request are gated by identity alone

**Kind:** constraint
**System:** [api](/docs/systems/api/README.md)

## Requirement

A third access-control mode exists, and identity lifecycle does not survey it. `follow_person`, `unfollow_person`, and `create_request` check only that the caller is authenticated.

## Conditions and scope

There is no `ROLE_PERMS` capability for them and no `require_perm` call anywhere in the surface. The actor's own identity is the entire authority: self-service authorization, a legitimate third shape next to RBAC and ownership-plus-override, not a gap in either.

## Assessed by

Not yet decided.

## Basis

- Not yet decided: no need or other basis is recorded.
