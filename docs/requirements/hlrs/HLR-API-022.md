# HLR-API-022: A session ends by expiry, logout or revocation, distinguishably

**Kind:** capability
**System:** [api](/docs/systems/api/README.md)

## Requirement

A session ends when exactly one of three things says so: expiry, logout, or revocation, whichever fires first, and each is distinguishable from the others.

## Conditions and scope

An expiry-only model is indistinguishable from "never logged in": both must resolve to anonymous, but the reason should still be knowable. Whether the UX differentiates the three is a product decision layered on top of this technical distinction; it only requires the distinction be knowable.

## Assessed by

Not yet decided.

## Basis

- Not yet decided: no need or other basis is recorded.
