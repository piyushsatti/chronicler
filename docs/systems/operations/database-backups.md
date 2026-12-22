# Production PostgreSQL backups

## Accepted policy

[operations/001](/docs/decisions/operations/001-backup-location-and-cadence.md) requires nightly and pre-deployment pull backups of the production PostgreSQL database. The the user's workstation is the durable backup store, outside the provider and VM failure domains. A compromised production host must not be able to reach or delete that store. The production database is DigitalOcean Managed PostgreSQL ([operations/003](/docs/decisions/operations/003-one-vm-behind-cloudflare-tunnel.md)).

This policy is separate from release execution. The workstation may pull backups and run isolated restore drills. Production deployment and rollback remain GitHub Actions operations under [operations/002](/docs/decisions/operations/002-github-actions-owns-releases.md).

## Current implementation

The production release workflow takes a pre-deployment restore point before `migrate`. [`scripts/backup-db`](/scripts/backup-db) with `-u` runs `pg_dump -Fc --schema=public` against `DATABASE_URL` inside a pinned PostgreSQL 17 client container and writes `chronicler-<UTC timestamp>.dump` under `~/backups/chronicler-production` on the production VM, mode 600. It removes the `pool_*` settings the API reads from the same URL, because libpq rejects them. It does not print the URL, and an empty dump fails the step. A newer client dumps older servers, so raise the pinned client image (`scripts/pg-client.sh`) when the hosted server's major version passes 17, and keep its minor version current: a client older than the server's CVE-2026-6460 fix copies an internal `pg_attver` column option into the dump, and other servers then refuse to load it. The dump covers only the `public` schema, which holds every Chronicler object; the provider's own schemas are excluded (user decision, 2026-10-31). Any further change of scope needs an owner decision. Restore into PostgreSQL 17: an older server rejects the dump's `SET transaction_timeout`.

This is one copy on the same VM that runs the application. It does not meet operations/001: the nightly pull below is what does, once it is installed. The provider's own backups have not been checked, and nothing here relies on them. No current dump, restore, or Actions evidence handoff was verified.

Do not treat a non-empty dump, old transcript, or scheduled job as proof of a usable backup. The workflow admits only the dump it just took; it does not yet check current off-machine provenance. Before it can satisfy R3 of the release contract, it must receive current backup provenance and restore-point evidence and stop if that evidence is missing or stale.

A local rehearsal with the `local-db` profile dumps with the same script without `-u`.

## Nightly pull

[`scripts/backup-nightly`](/scripts/backup-nightly) runs on a machine the user controls, off the VM and the provider. It pulls one dump, restores it into a throwaway PostgreSQL container, and only then removes dumps beyond the newest 14 (`KEEP`). A dump that does not restore fails the run and removes nothing.

Set it up once on a Linux machine with Docker and a clone of this repository at `~/Source/chronicler`:

1. Create a role that can read and not write, in the hosted database: `CREATE ROLE chronicler_backup LOGIN PASSWORD '<password>'; GRANT pg_read_all_data TO chronicler_backup;`
2. Put its URL in `~/.config/chronicler-backup/env`, mode 600, as `DATABASE_URL=postgresql://...`.
3. Copy the two units from [`deploy/backup/`](/deploy/backup/chronicler-backup.timer) to `~/.config/systemd/user/`, then `loginctl enable-linger "$USER"` and `systemctl --user enable --now chronicler-backup.timer`.
4. Run it once with `systemctl --user start chronicler-backup.service` and read the result with `journalctl --user -u chronicler-backup.service`.

A failed night shows in `systemctl --user --failed`; nothing sends an alert yet. Every pull sends the whole database once, so on a plan with a monthly transfer limit it uses about 30 times the database's size.

## Backup and restore evidence

Record the source database, capture time, schema or migration identity, and dump checksum without recording credentials. Publish a dump only after the command completes successfully. Restore it to an isolated compatible database with [`scripts/restore-db`](/scripts/restore-db), which reads the target from `TARGET_DATABASE_URL`, and check schema, representative data, constraints, authorization, and durable work state.

`restore-db` works in one transaction and compares every table's row count with the dump, so the target is either complete or unchanged. It refuses a target that already holds something unless it is told to replace it, and always refuses one marked live. It recreates the `public` schema, which also removes the access that Supabase gives its `anon` and `authenticated` roles to every new table. That matters after a restore: migration `0016_revoke_data_api_grants.sql` is already recorded as applied in the dump, so it does not run again. `scripts/database_scripts_test.py` checks all of this against real PostgreSQL containers, and CI runs it when a database script changes.

Keep the restore target separate from production. A live database restore requires a separately reviewed destructive recovery plan. If it is part of release rollback, Actions owns the operation and verification. Preserve PostgreSQL data during normal deployment and rollback.

The policy currently has one workstation copy planned. A second copy remains open. Do not claim a measured RPO or RTO. See [operations/001](/docs/decisions/operations/001-backup-location-and-cadence.md), the [release interface](/docs/systems/operations/release-authority.md), and the [deployment runbook](/docs/systems/operations/deploy-runbook.md).
