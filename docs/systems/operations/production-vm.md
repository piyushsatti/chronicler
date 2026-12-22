# Production VM

## Target

Production's backend runs on one DigitalOcean droplet, `chronicler-prod` (SGP1, 1 vCPU, 2 GB) under [operations/003](/docs/decisions/operations/003-one-vm-behind-cloudflare-tunnel.md). GitHub Actions deploys it with [`compose.production.yaml`](/deploy/compose.production.yaml) on a self-hosted runner on that VM, under [operations/002](/docs/decisions/operations/002-github-actions-owns-releases.md). The stack is `chronicler-api` (HTTP API plus the background-job worker), `chronicler-discord-bot` and `chronicler-cloudflared`. There is no database container: the API reads `DATABASE_URL`, which the release sets to the Supabase session pooler ([operations/004](/docs/decisions/operations/004-production-database-is-supabase.md)).

Traffic reaches the API only through Cloudflare. `chronicler-cloudflared` dials out to Cloudflare, which terminates HTTPS and forwards `chronicler-prod-api.piyushsatti.com` to `http://chronicler-api:8080` over the Compose network. The VM exposes no inbound ports; the API's loopback publish (`127.0.0.1:8080`) is for on-host checks only.

## Host requirements (planned, unverified)

- Docker Engine with the Compose plugin. The runner user must be able to use Docker.
- A GitHub Actions runner registered with `--no-default-labels --labels chronicler-production`, so it carries only that label and no job that asks for `self-hosted` can reach it.
- The pre-job hook [`deploy/runner/production-job-started.sh`](/deploy/runner/production-job-started.sh), because labels route jobs without authorizing them. Copy it outside the runner directory, owned by root and not writable by the runner user, and set `ACTIONS_RUNNER_HOOK_JOB_STARTED=<absolute path>` in the runner's `.env`, then restart the runner ([pre-job scripts](https://docs.github.com/en/actions/how-tos/manage-runners/self-hosted-runners/run-scripts)). It fails every job except `deploy-production.yml` started by a CalVer tag push. It trusts the tag, so who can push tags remains the repository's write access.
- Outbound access to GitHub, GitHub Container Registry (`ghcr.io`, and `pkg-containers.githubusercontent.com` for the layers), Docker Hub (the `cloudflared` and PostgreSQL client images), the Supabase session pooler on port 5432, and Cloudflare on port 7844 over TCP and UDP ([tunnel firewall guide](https://developers.cloudflare.com/cloudflare-one/networks/connectors/cloudflare-tunnel/configure-tunnels/tunnel-with-firewall/)).
- Disk for the current and previous release images and for the pre-deployment dumps in `~/backups/chronicler-production`. Nothing prunes either; see [VM disk maintenance](/docs/systems/operations/vm-disk-hygiene.md).

Live VM identity, size, operating system, runner registration, tunnel, DNS, and installed services have not been verified. Establish them through the approved operational process before the first release, and do not infer them from old notes. The deploy workflow builds no images on the VM: a GitHub-hosted job builds them and the VM pulls them.

Production credentials reach only the protected Actions job that performs the change. `PLATFORM_OWNER_DISCORD_ID` is a GitHub secret. Keep its value out of repository files and logs. Do not deploy by copying files, transferring images, or running release commands over workstation SSH.

## Required deployment behavior

The release selects a CalVer tag that points to `main`, backs up the hosted database, migrates, starts the services, requires `https://chronicler-prod-api.piyushsatti.com/health` to return 204, and redeploys the previous API and bot images if a later step fails. It preserves the database through deploy and rollback. See the [deployment runbook](/docs/systems/operations/deploy-runbook.md) for steps and one-time setup by the user, and the [backup guide](/docs/systems/operations/database-backups.md) for the restore point.
