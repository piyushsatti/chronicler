# HLR-API-024: A compromised token can be revoked before expiry

**Kind:** capability
**System:** [api](/docs/systems/api/README.md)

## Requirement

A specific, compromised token can be killed before its natural expiry, without waiting out the full TTL and without requiring a role change to trigger a recheck.

## Conditions and scope

A bearer token with no revocation path stays valid for its full TTL even once known-compromised. This asks whether a specific token can be killed regardless of whether authority resolution is live; it does not decide whether role authority is live on every request. A system could adopt this without live role authority (a denylist checked at Identify, claims otherwise unchanged) or adopt live role authority without this (a demoted token is harmless, but a token for a still-privileged member stays valid). Both are legitimate answers; the live-authority fork belongs to the authorization requirement, not here.

## Assessed by

Not yet decided.

## Basis

- Not yet decided: no need or other basis is recorded.
