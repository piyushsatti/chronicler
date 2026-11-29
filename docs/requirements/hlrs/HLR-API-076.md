# HLR-API-076: Authority is live at every request

**Kind:** constraint
**System:** [api](/docs/systems/api/README.md)

## Requirement

Authority is live (revoked role stops next request).

## Conditions and scope

The row states no further conditions.

## Assessed by

Not yet decided.

## Basis

- [shared/004](/docs/decisions/shared/004-live-authority-at-boundary.md): authority is resolved live at the boundary, so a revoked role stops on the next request.
