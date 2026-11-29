---
first-taken: 2026-10-09
last-updated: 2026-10-09
---

# 012: The Go API mints an HS256 login JWT, and privileged commands recheck the database

## Context

The old API minted a JWT at Discord OAuth login with member id, roles, archon regions and lieutenant NPCs. Middleware alone cannot see live revocation, so privileged commands must recheck the database. The interface is `/auth/discord*`.

## Decision

The Go API owns `/auth/discord` and `/auth/discord/callback`. The login token is a signed JWT (HS256) with these claims:

- `member_id`: UUID of the member row.
- `roles`: role strings at mint time.
- `archon_regions`: region ids the member archons.
- `lt_npcs`: NPC document ids the member is lieutenant for.

A missing or invalid bearer token makes the caller **anonymous**. It does not return 401 on public reads. Privileged commands recheck roles and assignments in the database after claims are parsed.

## Reasoning

Claims cannot see revocation after mint, so live privilege is rechecked in the database.

## Options turned down

- **Cookie sessions.** Old clients already use a bearer JWT in the JSON body from OAuth.
- **Middleware-only auth.** Cannot see revocation after mint.

## Consequences

- `internal/login` mints tokens. `internal/platform/auth` parses them. Commands that need live privilege call a recheck helper.
- Enforced by: contract tests on `/auth/discord/callback` and unit tests that a forged token is treated as anonymous.
- Reopen if: the token shape changes, or a second auth provider is added.
