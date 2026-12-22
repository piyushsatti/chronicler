# operations

How Chronicler is released, backed up and recovered. GitHub Actions is the single production release authority. `main` is the trunk: every change reaches it through a squash-merged pull request that passes the required CI checks, and direct pushes to `main` are blocked with no bypass.

These pages describe the approved deployment plan and distinguish it from the workflows and provider settings that exist today. No live DNS, provider setting, runner, tunnel, host or release was verified while updating them.

## Owns

- Release admission and execution: production deploys from a CalVer tag on `main` to one VM behind Cloudflare Tunnel, with Supabase PostgreSQL, and to Vercel ([operations/003](/docs/decisions/operations/003-one-vm-behind-cloudflare-tunnel.md), [operations/004](/docs/decisions/operations/004-production-database-is-supabase.md)). It calls one reusable workflow and has not been verified end to end. There is no staging environment. Its `images` job only publishes; it does not deploy or roll back ([release-authority](/docs/systems/operations/release-authority.md), [operations/002](/docs/decisions/operations/002-github-actions-owns-releases.md)).
- Backups and recovery: [operations/001](/docs/decisions/operations/001-backup-location-and-cadence.md) requires nightly and pre-deployment pull backups of the production PostgreSQL database to the user's workstation. The production workflow dumps the hosted database on the VM before migrations; `scripts/backup-nightly` pulls and test-restores the workstation copy once its timer is installed; the evidence handoff to Actions is not implemented ([database-backups](/docs/systems/operations/database-backups.md)).
- The Compose stacks, the production VM and its runner, and secret boundaries ([production-vm](/docs/systems/operations/production-vm.md), [secrets-overview](/docs/systems/operations/secrets-overview.md)).

## Carries

- [HLR-OPERATIONS-001](/docs/requirements/hlrs/HLR-OPERATIONS-001.md): Credentials stay within their owning boundary.
- [HLR-OPERATIONS-002](/docs/requirements/hlrs/HLR-OPERATIONS-002.md): Production database is pulled to the workstation.
- [HLR-OPERATIONS-003](/docs/requirements/hlrs/HLR-OPERATIONS-003.md): Operator-facing failures raise an alert.
- [HLR-OPERATIONS-004](/docs/requirements/hlrs/HLR-OPERATIONS-004.md): One Actions run admits and recovers a release.
- [HLR-OPERATIONS-005](/docs/requirements/hlrs/HLR-OPERATIONS-005.md): Deployment config does not prove running state.
- [HLR-OPERATIONS-006](/docs/requirements/hlrs/HLR-OPERATIONS-006.md): User-visible failures correlate to safe diagnostics.

## Talks to

None. Releases are driven from the repo's own workflows, and no other system calls operations; the rules for that are in [release-authority](/docs/systems/operations/release-authority.md).

## Depends on

- GitHub Actions, with a self-hosted runner on the production VM.
- Docker Compose: the local and production stacks.
- Cloudflare Tunnel: the only path to the API; the VM exposes no inbound ports.
- DigitalOcean: the production droplet.
- Supabase: the production PostgreSQL database.
- Vercel: frontend hosting and API rewrites ([vercel-frontend](/docs/systems/operations/vercel-frontend.md)).

## Where it lives in the code

`deploy/` (Compose files, runner hook scripts, `production.env.example`) and `.github/workflows/`. Local stack: `scripts/dev-stack`, described in [dev-stack](/docs/systems/operations/dev-stack.md).

## Assumptions

- A1: The production droplet (1 vCPU, 2 GB) has enough measured capacity for the workload. If false: Measure the host and workload before selecting production capacity.
- A2: The workstation and backup medium are available for scheduled and pre-deployment pulls. If false: operations/001's single-copy data-loss risk remains. The second-copy strategy is open.
- A3: Public application configuration grants no unintended database authority. If false: Review actual database grants and provider identities before release.
- A4: Actions, protected jobs, credentials, and target connectivity are available. If false: Stop production changes. Do not use a workstation release fallback.
- A5: Host and provider access remain scoped to their declared identities. If false: Review privileges before admitting a mutating job.

## Diagrams

The production deployment. The VM runs the API (with its background worker in the same process), the bot and `cloudflared` from `deploy/compose.production.yaml`; production uses hosted PostgreSQL (`local_database: false`), so the `local-db` profile stays off.

```mermaid
C4Container
  title Production deployment
  Person(member, "Member", "Browser")
  System_Ext(discordgw, "Discord", "Gateway and REST")
  System_Ext(actions, "GitHub Actions", "deploy-production.yml calls deploy-release.yml")
  System_Ext(ghcr, "GitHub Container Registry", "Release images")
  Container(vercel, "Web frontend", "Vercel", "Static build of apps/web; rewrites /v1, /auth/discord and /health to the API")
  System_Boundary(vm, "Production VM") {
    Container(runner, "Self-hosted runner", "GitHub Actions runner", "Label chronicler-production")
    Container(cloudflared, "chronicler-cloudflared", "cloudflare/cloudflared", "Tunnel profile")
    Container(api, "chronicler-api", "Go", "HTTP API on 8080, background worker in-process")
    Container(bot, "chronicler-discord-bot", "discord.js")
  }
  System_Ext(tunnel, "Cloudflare Tunnel", "Publishes the API host")
  ContainerDb(pg, "PostgreSQL", "Supabase", "Session pooler, port 5432, sslmode=require")
  Rel(member, vercel, "HTTPS")
  Rel(vercel, tunnel, "Rewrites API paths")
  Rel(tunnel, cloudflared, "Tunnel")
  Rel(cloudflared, api, "http://chronicler-api:8080")
  Rel(bot, discordgw, "Gateway")
  Rel(bot, api, "Observations, heartbeats, questions")
  Rel(api, pg, "SQL")
  Rel(actions, ghcr, "images job: build and push")
  Rel(runner, ghcr, "Pulls images by digest")
  Rel(actions, runner, "backend job")
  Rel(actions, vercel, "frontend job: vercel deploy --prebuilt")
```

One production release, as `deploy-release.yml` runs it after a CalVer tag push. A failure or cancellation after deploy starts rolls back to the image IDs recorded before the start.

```mermaid
sequenceDiagram
  actor User as The user
  participant GH as GitHub Actions
  participant Admit as admit job
  participant Images as images job (GitHub-hosted runner)
  participant GHCR as GitHub Container Registry
  participant Backend as backend job (self-hosted runner)
  participant DB as Supabase PostgreSQL
  participant Frontend as frontend job
  participant Vercel
  User->>GH: Push tag YYYY.MM.DD[.N]
  GH->>Admit: deploy-production.yml calls deploy-release.yml
  Admit->>Admit: Validate tag pattern
  Admit->>Admit: Require tagged commit on main
  GH->>Images: After admit, no environment
  Images->>GHCR: Build and push both images
  GH->>Backend: production environment
  Backend->>Backend: Write environment file
  Backend->>GHCR: Pull both images by digest
  Backend->>Backend: Record rollback target (current image IDs)
  Backend->>DB: Back up hosted database (scripts/backup-db)
  Backend->>DB: Migrate (chronicler-api migrate)
  Backend->>Backend: Start services (compose up --wait)
  Backend->>Backend: Check public health (GET /health)
  alt success
    Backend->>Backend: Remove old release images
    GH->>Frontend: production environment
    Frontend->>Frontend: Validate credentials, pull project settings
    Frontend->>Frontend: Build, verify API routing in build output
    Frontend->>Vercel: Deploy prebuilt
  else failure or cancelled after deploy started
    Backend->>Backend: Roll back to previous images
  end
```

Production uses `chronicler.smokebombstudios.com` and API `chronicler-prod-api.piyushsatti.com`. The production API, worker and bot are targeted for one VM, published through a `cloudflared` container, with Supabase PostgreSQL ([operations/003](/docs/decisions/operations/003-one-vm-behind-cloudflare-tunnel.md), [operations/004](/docs/decisions/operations/004-production-database-is-supabase.md)). The release workflow exists and has not been verified end to end.

## Pages

- [release-authority](/docs/systems/operations/release-authority.md): the rules for production releases through GitHub Actions and how far the workflows meet them.
- [deploy-runbook](/docs/systems/operations/deploy-runbook.md): branch flow, production releases, setup, gaps.
- [dev-stack](/docs/systems/operations/dev-stack.md): start the local Docker Compose stack and read its receipts.
- [fresh-db-bootstrap](/docs/systems/operations/fresh-db-bootstrap.md): start the local database and apply migrations and seed data.
- [production-vm](/docs/systems/operations/production-vm.md): production backend target, host requirements, setup gaps.
- [vm-disk-hygiene](/docs/systems/operations/vm-disk-hygiene.md): read-only disk diagnostics and maintenance boundaries.
- [database-backups](/docs/systems/operations/database-backups.md): operations/001 backup policy and the pre-deployment dump.
- [database-move](/docs/systems/operations/database-move.md): the temporary path that moves production to Supabase.
- [vercel-frontend](/docs/systems/operations/vercel-frontend.md): production frontend routing.
- [vercel-promotion](/docs/systems/operations/vercel-promotion.md): Actions-owned production frontend deployment and its gaps.
- [secrets-overview](/docs/systems/operations/secrets-overview.md): secret boundaries and the user's access configuration.
- [discord-repair](/docs/systems/operations/discord-repair.md): Discord projection repair.
- [agent-archive-local](/docs/systems/operations/agent-archive-local.md): optional local agent and archive stack.
