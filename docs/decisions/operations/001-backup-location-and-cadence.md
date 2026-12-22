---
first-taken: 2026-07-27
last-updated: 2026-12-22
---

# 001: The user's workstation is the durable backup store, with nightly and pre-deployment dumps

## Context

Production lost provider-side backups and CI backup minutes. A durable, operator-controlled pull backup was needed before launch traffic. Interface: [actions-releases](/docs/systems/operations/release-authority.md).

## Decision

The **user's workstation** is the durable backup store for the production PostgreSQL database. Dumps run **nightly** and **before every deployment**. The database has since moved from the DigitalOcean droplet to Supabase PostgreSQL (see [operations/003](/docs/decisions/operations/003-one-vm-behind-cloudflare-tunnel.md)) and then, on 2026-11-21, to DigitalOcean Managed PostgreSQL, and returns to Supabase under [operations/004](/docs/decisions/operations/004-production-database-is-supabase.md). The store and cadence are unchanged.

- **Where backups durably live:** the user's workstation, pulling the production PostgreSQL database, off the database host and off the VM. An always-on machine at the user's home counts, and is preferred over a laptop that sleeps.
- **Primary mechanism:** the workstation pull is primary. A GitHub Actions backup is a redundant second copy when minutes return, not load-bearing.

**Patterns (minimal):** pull-based backup (the workstation initiates, so a compromised server cannot reach the backup target); a pre-change checkpoint dump before `migrate` on deploy.

**Historical mechanism:** the old pull helper (`supabase_backup.sh`) and the Mac wrapper implemented the pull policy. Those helpers are absent from the rebuild; their old configuration and transcripts do not establish a currently running backup. The accepted store and cadence remain binding. **Current mechanism (2026-12-22):** [`scripts/backup-nightly`](/scripts/backup-nightly) pulls a dump with a read-only role, restores it into a throwaway container as proof, and keeps the newest 14; a systemd user timer in `deploy/backup/` runs it every night. Admission of its evidence into Actions remains work; see [backup guidance](/docs/systems/operations/database-backups.md).

**Explicit limits:** one copy, one site, so not 3-2-1. That is sufficient pre-launch; a second copy before real users stays open. Accepted risks: a sleeping laptop (mitigate with `launchd` wake scheduling), a plaintext dump on a portable machine (FileVault, no cloud sync), and single-copy loss.

## Reasoning

A pull backup keeps the backup target out of reach of a compromised server. A billing gap made GitHub Actions non-load-bearing, and a workstation pull needs no billing.

## Options turned down

- **Push backup from server to workstation.** A compromised server could reach and destroy the backups.
- **Rely on GitHub Actions as primary.** The billing gap made it non-load-bearing; a workstation pull needs no billing.

## Consequences

- Deploy admission requires a current restore point before migrations. When the required backups run and restore successfully, nightly cadence and pre-deployment checkpoints bound the intended recovery window; current operation and a measured RPO remain unverified.
- Enforced by: `scripts/backup-nightly` and its timer, once installed on the backup machine; the repository cannot tell whether they run. The named legacy helpers are absent. The Actions release contract requires current restore-point evidence; its backup-evidence handoff is not implemented. A workstation pull backup does not authorize workstation deployment ([operations/002](/docs/decisions/operations/002-github-actions-owns-releases.md)).
- Reopen if: a second copy strategy is required before launch (LIFE-5 reduced scope).
- The restore drill (LIFE-7) runs every night, because it is part of the backup.
