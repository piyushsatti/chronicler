---
first-taken: 2026-07-27
last-updated: 2026-07-27
---

# 004: Authority is read live from the member row on every request; roles leave the token

## Context

Both options were considered in their smallest form: no policy engine, no session store, no denylist, no version column. The boundary is described in [live-authority](/docs/systems/api/identity-lifecycle/live-authority.md).

## Decision

**Authority is live, read from the member row on every request at the boundary. No cache, no TTL. Roles leave the token.**

## Reasoning

The user ruled that revocation must be immediate: a demoted, banned, or role-changed member loses privileged access on the very next request, with no lag window. Any TTL, however short, is a lag window. What remains is per-request sharing (the context-object approach), which does not carry authority across requests and so introduces no lag.

## Options turned down

- **Token-only authority (status quo).** It contradicts R2, which is already written. `revocation_v2.py` exists to close a named security-review finding; with `jwt_expiry_hours = 24`, a banned or demoted member keeps `role.grant`, `verification.decide`, `region.edit`, `map.link_entry` and `bounty.create` for a day.
- **Naive live read.** Correct but wasteful: the frontend does not batch, so a quest page's ~17 operations become ~17 full member-row reads for someone whose roles have not changed in months.
- **Claims versioning (`members.authority_version`).** Proposed and withdrawn the same day. `SELECT authority_version FROM members WHERE id=?` costs exactly what `SELECT roles, status FROM members WHERE id=?` costs: same row, same index, same round trip. The column buys nothing it does not already have, while adding a migration and a transactional coupling ("bump in the same transaction, or you leave a window"). The user rejected it, for a sharper reason than the one originally given.
- **Read-through cache with TTL.** It was first adopted to turn 17 authority reads per page into 1, across requests. It lost to the user's rule that revocation be immediate.

## Consequences

- This ruling remains binding until a reopen trigger fires or a new ADR supersedes it.
- Enforced by: not enforced unless the related interface names a schema check, test, or CI job.
- Reopen if: a written ADR supersedes this decision.
