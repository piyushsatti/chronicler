---
first-taken: 2026-10-31
last-updated: 2026-12-22
---

# 003: Production runs on one VM behind Cloudflare Tunnel with DigitalOcean Managed PostgreSQL

## Context

The documented production target was one DigitalOcean droplet running the whole stack behind Caddy, with its own PostgreSQL and open ports 80 and 443. The user chose a smaller footprint: one VM (2 vCPU, 2 GB) with no inbound ports and a hosted database. Interface: [actions-releases](/docs/systems/operations/release-authority.md).

## Decision

Patterns: **Gateway Offloading** (TLS and request filtering move to Cloudflare's edge), **Backing service as an attached resource** (the database is one URL), and the deployment pipeline with one control plane from [operations/002](/docs/decisions/operations/002-github-actions-owns-releases.md).

- **Production runs on one VM,** deployed only by GitHub Actions on a self-hosted runner. This supersedes the DigitalOcean droplet target.
- **Request path:** browser, `chronicler.smokebombstudios.com` (Vercel), Vercel rewrite, `chronicler-prod-api.piyushsatti.com`, Cloudflare Tunnel, a `cloudflared` container in the same Compose stack, `chronicler-api:8080`. The VM has no inbound ports; Cloudflare provides HTTPS.
- **Production database is DigitalOcean Managed PostgreSQL,** reached through one `DATABASE_URL` secret (TLS). Local rehearsals keep the Compose PostgreSQL. (On 2026-11-21 production moved to a DigitalOcean droplet and DigitalOcean Managed PostgreSQL; the tunnel and Vercel are unchanged.) **Superseded by [operations/004](/docs/decisions/operations/004-production-database-is-supabase.md):** the database is Supabase.
- **One Compose file, one release workflow.** `deploy/compose.production.yaml` is the release stack: PostgreSQL is the `local-db` profile (local rehearsal) and `cloudflared` is the `tunnel` profile (production). `deploy-release.yml` holds the release steps; `deploy-production.yml` supplies the trigger, tag rule, runner, environment and constants. There is no staging environment. This moves toward one surface.
- **Images are built off the VM** (2026-12-22): a GitHub-hosted job builds both, pushes them to GitHub Container Registry, and the VM pulls them by digest. The VM's memory then only has to run the stack.
- **Caddy is retired.** The public block on `/v1/ingest/*` becomes a Cloudflare WAF custom rule on the API hostname, configured outside the repository. Only the Discord bot calls ingest, over the container network, with the ingest secret.
- **Restore point:** before `migrate`, the workflow runs `pg_dump -Fc` of the hosted database's `public` schema (all Chronicler objects; the provider's own schemas excluded, the user's decision of 2026-10-31) in a pinned PostgreSQL 17 client container and writes it on the VM ([operations/001](/docs/decisions/operations/001-backup-location-and-cadence.md)). The off-machine copy that decision requires is **still an open decision for the user.**

## Reasoning

The user chose the VM, the tunnel and the hosted database as a smaller footprint. The droplet option opens ports 80 and 443 and adds database operations. One Compose file and one workflow keep a single release path.

## Options turned down

- **DigitalOcean droplet with Caddy and local DB.** The user chose the VM, the tunnel and the hosted database. Opens ports 80 and 443 and adds database operations.
- **Host-level tunnel for production.** Connector state outside the release; the container is pinned in the repository and ships with the stack.
- **Keep Caddy behind the tunnel.** A second proxy with nothing left to terminate; its only rule moves to the edge.

## Consequences

- The ingest block is no longer enforced in the repository: the Caddyfile and its text test are gone, and the WAF rule is a Cloudflare setting. The API still requires the ingest machine credential. A blocked request gets Cloudflare's block response (403 by default), not Caddy's 404.
- Production availability now depends on Cloudflare, the managed database and the VM. A release also needs GitHub Container Registry; a running stack does not.
- Environment, secret, runner and project names are planned and await the user's confirmation in the [runbook](/docs/systems/operations/deploy-runbook.md). Nothing has run: the tunnel, WAF rule, database cluster, runner and Vercel project are unverified.
- Enforced by: workflows `deploy-production` and `deploy-release` (jobs `admit`, `images`, `backend`, `frontend`), Compose profiles `local-db` and `tunnel`, `scripts/backup-db -u`, and the production runner's pre-job hook `deploy/runner/production-job-started.sh` (installed on the VM, outside the repository's control). The WAF rule and the Cloudflare tunnel route are **not enforced** by the repository.
- Reopen if: the VM cannot run the stack within measured limits.
- Reopen if: the WAF rule cannot be verified, or a public ingest request reaches the API.
- Reopen if: the user decides the off-machine backup copy, which amends [operations/001](/docs/decisions/operations/001-backup-location-and-cadence.md).
- Reopen if: managed database limits or availability stop meeting production needs.
