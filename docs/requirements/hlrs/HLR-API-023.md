# HLR-API-023: Session expiry is a designed experience

**Kind:** result
**System:** [api](/docs/systems/api/README.md)

## Requirement

Expiry is a designed experience, not an error cascade. The member sees a clear "your session ended, sign in again" moment, at or before the actual expiry, not a silent slide into degraded/anonymous behavior on whatever page they happen to be on.

## Conditions and scope

An opportunistic, un-signalled expiry lets a stale tab keep sending a dead token that the server quietly treats as anonymous, with no user-visible cue. A single "session ended" message cannot be correct for expiry, logout, and revocation at once if the product wants different next actions for each (e.g., revocation might warrant "contact an admin," expiry just "sign in again"); this depends on the distinctions in the session-end requirement existing.

## Assessed by

Not yet decided.

## Basis

- Not yet decided: no need or other basis is recorded.
