---
first-taken: 2026-12-22
last-updated: 2026-12-22
---

# 004: The production database is Supabase PostgreSQL, and the VM shrinks to fit the containers

## Context

[operations/003](/docs/decisions/operations/003-one-vm-behind-cloudflare-tunnel.md) put production on a droplet with DigitalOcean Managed PostgreSQL. Chronicler's database and load are small, and the managed cluster was the larger part of the hosting bill. The user chose to run every container on one small droplet and the database on Supabase, both in Singapore.

This replaces only the database choice in operations/003. The VM, the tunnel, the image builds and the release path stay as decided there.

## Decision

- **The production database is a Supabase project in Singapore,** used as plain PostgreSQL. Chronicler uses none of Supabase's other services, and the Data API stays off.
- **The API connects through the session pooler** (port 5432, TLS). The worker holds an advisory lock for as long as its session, which the transaction pooler (6543) cannot keep. The direct connection is IPv6 only.
- **Backups are ours.** The free plan makes none, so the nightly pull of [operations/001](/docs/decisions/operations/001-backup-location-and-cadence.md) must be running before the switch.
- **The switch is a release** ([operations/002](/docs/decisions/operations/002-github-actions-owns-releases.md)), with `database_move: switch`: the writers stop, the database is copied and checked table by table, and a failed release returns to the old database. See [database-move](/docs/systems/operations/database-move.md).
- **The old database is not kept after the move.** The switch runs in a maintenance window. Once a last backup of the old database has been restored somewhere else and its totals match, the user deletes the old database the same day (the user, 2026-12-22). The backup is what remains.

## Reasoning

The user called leaving Supabase a mistake and set the target: lower cost, with everything in one region. The database fits the free plan's limits by a wide margin, as far as measured: an idle API and worker move about 0.3 GB a month against 5 GB. The live database's size was not measured here; each rehearsal prints it.

## Options turned down

- **Keep DigitalOcean Managed PostgreSQL.** It costs more than everything else together.
- **PostgreSQL in a container on the droplet.** Same price as Supabase's free plan, but a lost droplet takes the database with it, and it competes with the app for a small machine's memory.
- **SQLite.** The schema and queries are PostgreSQL's; a rewrite saves nothing that Supabase's free plan does not.

## Consequences

- Supabase's free plan pauses a project after a week without activity. The worker polls the database all day, so a running stack keeps it awake; a stack that is down for a week does not.
- Past 500 MB of data or 5 GB of transfer a month the plan stops being enough. The nightly pull sends the whole database each time, about 30 times its size a month.
- Supabase grants its `anon` and `authenticated` roles every new table in a fresh `public` schema. `scripts/restore-db` recreates the schema, which removes that; migration `0016` does the same for a database that was never restored.
- Enforced by: `deploy-release.yml` rejects port 6543 and a missing secret. Region, plan and Data API are Supabase settings and are **not enforced** by the repository.
- Reopen if: the database nears 400 MB, a month's transfer nears 4 GB, or the pooler drops the worker's lock in practice.
