---
first-taken: 2026-07-27
last-updated: 2026-07-27
---

# 009: The member row is the session record

## Context

[shared/004](/docs/decisions/shared/004-live-authority-at-boundary.md) assumed `members.status` could kill sessions; status was read but not written in app code. Tokens had no `jti`, no server logout, and no denylist: browser delete left JWTs valid up to expiry. The user wants per-device sign-out. The boundary is described in [live-authority](/docs/systems/api/identity-lifecycle/live-authority.md).

## Decision

**The member row is the session record.** Kill mechanisms use columns already loaded on every request ([shared/004](/docs/decisions/shared/004-live-authority-at-boundary.md)), so there are **zero extra queries.**

| Column                       | Effect                                                                       |
| ---------------------------- | ---------------------------------------------------------------------------- |
| `members.tokens_valid_after` | Invalidates every token issued before the timestamp (compare to `iat`)       |
| `members.revoked_jtis`       | Bounded set of `(jti, exp)`: **one device** sign-out                         |
| `members.status`             | Was intended for ban/deactivate; that product path was withdrawn by the user |

Banning is manual SQL; there is no in-app account-disable path. Tokens gain a server-issued **`jti`**. **Sign out (this device)** appends `jti` to `revoked_jtis`. **Sign out everywhere** bumps `tokens_valid_after`. This requires a **backend logout endpoint** (client-only delete today).

**IDENT-4:** the `session_events` ledger ([api/007](/docs/decisions/api/007-ledgers-share-a-shape.md)) records server actions (mint, revocation, status change), not token expiry.

**IDENT-5:** the dev token minter fails closed on a database-name allowlist (reusing the seed guard pattern), plus a ledger entry on permitted mints.

## Reasoning

The user stated that per-device sign-out is desired.

## Options turned down

- **Separate `sessions` table per token.** Extra write per login and lookup per request; grows without bound.
- **Redis / shared cache denylist.** There is no store, and the member row is already read.
- **Secret rotation or shorter expiry alone.** Break-glass or window-shrink, not per-device revocation.
- **Deactivation via `members.status` as a third kill mechanism.** Withdrawn by the user: no in-app account-disable path.

## Consequences

- Revocation becomes observable and enforceable at the boundary.
- The session event ledger grows per login.
- Enforced by: member-row fields compared on each authenticated request; logout mutations when implemented.
- Reopen if: a written ADR supersedes this decision.
