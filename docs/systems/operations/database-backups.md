# Production PostgreSQL backups

## Accepted policy

[operations/001](/docs/decisions/operations/001-backup-location-and-cadence.md) requires nightly and pre-deployment pull backups of the production PostgreSQL database. The the user's workstation is the durable backup store, outside the provider and VM failure domains. A compromised production host must not be able to reach or delete that store. The production database is DigitalOcean Managed PostgreSQL ([operations/003](/docs/decisions/operations/003-one-vm-behind-cloudflare-tunnel.md)).

This policy is separate from release execution. The workstation may pull backups and run isolated restore drills. Production deployment and rollback remain GitHub Actions operations under [operations/002](/docs/decisions/operations/002-github-actions-owns-releases.md).

## Current implementation

The production release workflow takes a pre-deployment restore point before `migrate`. [`scripts/backup-db`](/scripts/backup-db) with `-u` runs `pg_dump -Fc --schema=public` against `DATABASE_URL` inside a pinned PostgreSQL 17 client container and writes `chronicler-<UTC timestamp>.dump` under `~/backups/chronicler-production` on the production VM, mode 600. It removes the `pool_*` settings the API reads from the same URL, because libpq rejects them. It does not print the URL, and an empty dump fails the step. A newer client dumps older servers, so raise the pinned client image when the hosted server's major version passes 17. The dump covers only the `public` schema, which holds every Chronicler object; the provider's own schemas are excluded (user decision, 2026-10-31). Any further change of scope needs an owner decision. Restore drills should target PostgreSQL 17; there `pg_restore --no-owner` reports only the harmless `schema "public" already exists`, while an older server also rejects the dump's `SET transaction_timeout`.

This is one copy on the same VM that runs the application. It does not meet operations/001: no workstation pull, nightly cadence, second copy, or restore drill exists, and the off-machine copy is not yet decided by the user. The provider's own backups have not been checked, and nothing here relies on them. No current dump, restore, or Actions evidence handoff was verified.

Do not treat a non-empty dump, old transcript, or scheduled job as proof of a usable backup. The workflow admits only the dump it just took; it does not yet check current off-machine provenance. Before it can satisfy R3 of the release contract, it must receive current backup provenance and restore-point evidence and stop if that evidence is missing or stale.

Staging keeps a Compose-managed PostgreSQL. Its dump uses the same script without `-u` and writes `~/backups/chronicler-staging`.

## Backup and restore evidence

Record the source database, capture time, schema or migration identity, and dump checksum without recording credentials. Publish a dump only after the command completes successfully. Restore it to an isolated compatible database (restore with `pg_restore --no-owner` outside the provider, using PostgreSQL 17 client tools or newer: the dumps come from the pinned `pg_dump` 17, and older `pg_restore` rejects them) and check schema, representative data, constraints, authorization, and durable work state.

Keep the restore target separate from production. A live database restore requires a separately reviewed destructive recovery plan. If it is part of release rollback, Actions owns the operation and verification. Preserve PostgreSQL data during normal deployment and rollback.

The policy currently has one workstation copy planned. A second copy and restore-drill cadence remain open. Do not claim a measured RPO or RTO. See [operations/001](/docs/decisions/operations/001-backup-location-and-cadence.md), the [release interface](/docs/systems/operations/release-authority.md), and the [deployment runbook](/docs/systems/operations/deploy-runbook.md).
