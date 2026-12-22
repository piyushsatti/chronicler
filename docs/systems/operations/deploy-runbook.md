# Deployment runbook

## Release path

`main` is the trunk. Every change reaches `main` through a pull request with a squash merge; merge commits and rebase merges are disabled. Pull requests into `main` must pass the `go`, `web`, `agent`, and `tooling` checks. Nobody pushes directly to `main`, and the ruleset has no bypass. Long-lived feature work uses a branch named `integration`, which also squash-merges into `main`. Merged branches are deleted automatically.

A production release starts from a CalVer tag in `YYYY.MM.DD` or `YYYY.MM.DD.N` form. The tag must point to a commit on `main`. [`deploy-production.yml`](/.github/workflows/deploy-production.yml) runs the backend on one VM with [`compose.production.yaml`](/deploy/compose.production.yaml): the API and bot use Supabase PostgreSQL through its session pooler, and a `cloudflared` container in the same stack publishes the API at `chronicler-prod-api.piyushsatti.com`. It then deploys the frontend to Vercel at `chronicler.smokebombstudios.com`, which rewrites API paths to that origin. The target is recorded in [operations/003](/docs/decisions/operations/003-one-vm-behind-cloudflare-tunnel.md) and [operations/004](/docs/decisions/operations/004-production-database-is-supabase.md).

Production deploy, promotion, and rollback use one admitted Actions run under [operations/002](/docs/decisions/operations/002-github-actions-owns-releases.md) and the [release interface](/docs/systems/operations/release-authority.md). If a required gate or Actions run is unavailable, production change stops.

## Current implementation

[`deploy-production.yml`](/.github/workflows/deploy-production.yml) is a thin caller of [`deploy-release.yml`](/.github/workflows/deploy-release.yml), a reusable workflow (`workflow_call`) that holds the steps. The caller supplies its trigger, tag rule, runner labels, GitHub environment, concurrency group, constants, and which optional Compose pieces run. The caller passes `secrets: inherit`: a job that calls a reusable workflow cannot set `environment`, so the called jobs name it, and environment secrets reach them only through the caller's inherited secrets. A secret that is not passed resolves to an empty string without an error, so the workflow's missing-value check is the gate. The caller's `env` is not propagated, and a concurrency group shared by caller and called workflow would cancel the run, so concurrency is set only in the caller. See GitHub's [reuse workflows](https://docs.github.com/en/actions/how-tos/reuse-automations/reuse-workflows) and [reusing workflow configurations](https://docs.github.com/en/actions/reference/workflows-and-actions/reusing-workflow-configurations) references.

[`deploy/compose.production.yaml`](/deploy/compose.production.yaml) is the release stack. `chronicler-api` (the Go API with the background-job worker in the same process) and `chronicler-discord-bot` always run. Two optional pieces are Compose profiles, selected by `COMPOSE_PROFILES`, which the workflow sets: `local-db` adds `chronicler-postgres` (PostgreSQL 16 with a named volume, for a local rehearsal), and `tunnel` adds `chronicler-cloudflared` (the pinned Cloudflare connector; production). The API uses `DATABASE_URL` when it is set and otherwise builds the local URL from `POSTGRES_*`. Variables are listed in [`deploy/production.env.example`](/deploy/production.env.example). The API listens on `127.0.0.1:${API_PORT:-8080}`; images come from `API_IMAGE` and `DISCORD_IMAGE` (the release sets both), or are built from the repository with `--build` when those are unset.

Compose interpolates every service, including those in inactive profiles, so a `:?` check cannot guard a variable only one mode needs. Compose keeps `:?` for what both modes need (`JWT_SECRET`, `INGEST_SECRET`, `AGENT_WORKER_SECRET`, the bot values). The workflow checks each mode's own values before it deploys anything.

Migrations are not a container and never run at API boot. The API binary embeds the goose migrations and applies them on request with `docker compose -f deploy/compose.production.yaml run --rm chronicler-api migrate` (`migrate status` lists them). `migrate` strips the `pool_*` settings that the API's pgxpool reads from the same `DATABASE_URL`. [`scripts/backup-db`](/scripts/backup-db) writes a `pg_dump -Fc` file, from the running Postgres container, or with `-u` from the hosted database named by `DATABASE_URL`.

## Production release

Migration `0016_revoke_data_api_grants.sql` still exists and still runs; it revokes the `anon` and `authenticated` grants (and the migrating role's default privileges) that Supabase creates, and does nothing where those roles do not exist.

Cut a production release by tagging a commit that is on `main` and pushing the tag:

```bash
git tag 2026.10.31 <sha>   # or 2026.10.31.1 for a second release that day
git push origin 2026.10.31
```

[`deploy-production.yml`](/.github/workflows/deploy-production.yml) serializes runs in the `production` concurrency group (GitHub keeps only the newest pending run; older queued runs are cancelled, while a running deployment is never cancelled) and runs four jobs:

1. `admit` (GitHub-hosted, no environment, no secrets) rejects a tag that does not match `YYYY.MM.DD` or `YYYY.MM.DD.N`, then fetches full history and fails unless the tagged commit is reachable from `origin/main`. It runs before any job names the `production` environment, so a protected-environment reviewer is never asked to approve a tag that cannot deploy.
2. `images` (GitHub-hosted, no environment, no production secrets) builds the API and bot images, pushes them to GitHub Container Registry as `ghcr.io/piyushsatti/chronicler/api` and `/discord` under the release tag, and passes their digests on. It uses the run's own `GITHUB_TOKEN`, so there is no registry secret to set up.
3. `backend` runs on the self-hosted runner labelled `chronicler-production`, in the GitHub environment `production` and Compose project `chronicler-production`. It writes the Compose env file to `~/.config/chronicler-production/production.env` (mode 600, outside the workspace, rewritten every run), pulls the two images by digest and gives them the local release tag, and records the currently running image IDs as the rollback target. The registry login lives in a temporary Docker config that the step deletes. It takes the restore point with `scripts/backup-db -u` before `migrate`: `pg_dump -Fc --schema=public` of `DATABASE_URL` in a pinned PostgreSQL 17 client container, with the `pool_*` settings removed, into `~/backups/chronicler-production`. The URL is never printed. There is no first-deploy skip, because dumping an empty database is valid and a missing restore point must stop the release. It then runs `chronicler-api migrate`, starts `chronicler-api`, `chronicler-discord-bot` and `chronicler-cloudflared` with `up -d --wait` (profile `tunnel`, no `local-db`), and requires `https://chronicler-prod-api.piyushsatti.com/health` to return 204, retrying. After a healthy start it prints the VM's memory, swap, disk, per-container memory and latest dump sizes. If anything fails after the services start, it redeploys the previous API and bot images and the job still fails. Rollback does not restore the database; migrations are forward-only, so restore from the backup by hand only after review. The workflow never runs `down -v` or removes volumes. Missing secrets fail the job before deployment; the Discord bot is never started with defaults.
4. `frontend` runs after `backend` on a GitHub-hosted runner. It pulls the Vercel project settings, runs `vercel build --prod` and `vercel deploy --prebuilt --prod` with [`apps/web/vercel.json`](/apps/web/vercel.json) and the Vercel production project, and fails if the build output lacks `chronicler-prod-api.piyushsatti.com`. The Vercel CLI version is pinned in the workflow. Vercel references: [`--local-config`](https://vercel.com/docs/cli/global-options#local-config), [`vercel build`](https://vercel.com/docs/cli/build), [`vercel deploy --prebuilt`](https://vercel.com/docs/cli/deploy#prebuilt), and the [GitHub Actions guide](https://vercel.com/guides/how-can-i-use-github-actions-with-vercel).

Gaps against the [release contract](/docs/systems/operations/release-authority.md): image digests are in the run summary, not in a retained receipt, and the frontend build has no recorded digest (R1). If `frontend` fails after a healthy `backend`, the new API runs behind the previous frontend, and no frontend rollback target is recorded (R4, R7). No structured receipt is retained (R8). The restore point is a file on the VM, not the off-machine copy operations/001 requires (R3).

Environment `production` secrets: `JWT_SECRET`, `INGEST_SECRET`, `AGENT_WORKER_SECRET`, `DISCORD_CLIENT_ID`, `DISCORD_CLIENT_SECRET`, `DISCORD_BOT_TOKEN` (API worker REST token), `BOT_DISCORD_TOKEN` (gateway bot token), `GUILD_ID`, `VERCEL_TOKEN`, `VERCEL_ORG_ID`, `VERCEL_PROJECT_ID`, and `DISCORD_ANNOUNCE_CHANNEL_ID` (secret or variable), plus:

- `SUPABASE_DATABASE_URL`: Supabase's session pooler URI, `postgresql://postgres.<project>:<password>@<pooler host>:5432/postgres?sslmode=require`. The release passes it to the stack as `DATABASE_URL`. Percent-encode reserved characters in the password. An optional `&pool_max_conns=N` caps the API's pool; without it pgxpool uses the greater of 4 and the CPU count, which is 4 on the 1 vCPU droplet. `migrate` and `scripts/backup-db` strip it because libpq rejects it. The workflow rejects a value that is not a `postgres://` or `postgresql://` URL, one containing a single quote or newline, and one on port 6543, Supabase's transaction pooler: the worker's advisory lock lasts as long as its session, so it needs a direct connection or the session pooler.
- `DATABASE_URL`: the previous database's URI, kept until the move is closed; see [Moving the production database to Supabase](/docs/systems/operations/database-move.md).
- `CLOUDFLARE_TUNNEL_TOKEN`: the token of the remotely managed tunnel, passed to the connector as `TUNNEL_TOKEN`.

Optional variables `SNIFFER_ENABLED` and `BOT_HEARTBEAT_ENABLED` accept only empty, `true`, or `false`; unset keeps today's defaults (sniffer off, heartbeat on). The workflow pins both in the job environment and writes each to the env file only when set.

Admins paste the announce channel ID, the quest role ID and the voice channel list under Admin, Delivery, Discord settings; `DISCORD_ANNOUNCE_CHANNEL_ID` is read only while that announce channel setting is empty. The API worker also reads `GUILD_ID` (event and message links) and `DISCORD_BOT_TOKEN`, which stay deploy secrets.

`PLATFORM_OWNER_DISCORD_ID` is an optional secret: the API refuses to start when the configured owner has no member record, and members are created only by signing in. On a new database, deploy without it, sign in once as the owner, then add the secret and tag again.

The domains, CORS origin (`https://chronicler.smokebombstudios.com`), redirect URI (`https://chronicler.smokebombstudios.com/auth/callback`) and port are constants in the caller. Secret values never appear in the repository, logs or artifacts.

Planned names, pending the user's confirmation: GitHub environment `production`; secrets `SUPABASE_DATABASE_URL` and `CLOUDFLARE_TUNNEL_TOKEN`; runner label `chronicler-production`; Compose project `chronicler-production`; Compose profiles `local-db` and `tunnel`. Renaming any of them means changing the caller and this page together.

One-time setup the user performs, none of it verified:

- Prepare the VM and install the runner as described in [Production VM](/docs/systems/operations/production-vm.md).
- Create the Supabase project in Singapore with the Data API off, and copy its session pooler URI into the `SUPABASE_DATABASE_URL` secret.
- In Cloudflare, create a remotely managed tunnel, store its token as `CLOUDFLARE_TUNNEL_TOKEN`, and add the public hostname `chronicler-prod-api.piyushsatti.com` with service `http://chronicler-api:8080` ([create a remote tunnel](https://developers.cloudflare.com/cloudflare-one/networks/connectors/cloudflare-tunnel/get-started/create-remote-tunnel/)).
- In the same zone, add the WAF custom rule that replaces Caddy's ingest block ([create a custom rule](https://developers.cloudflare.com/waf/custom-rules/create-dashboard/)): expression `(http.host eq "chronicler-prod-api.piyushsatti.com" and starts_with(http.request.uri.path, "/v1/ingest/"))`, action Block. Keep [URL normalization](https://developers.cloudflare.com/rules/normalization/) on so encoded paths match. The bot reaches ingest over the container network, so the rule affects only public traffic. After the first release, confirm a public `POST` without the secret to an ingest path is blocked by Cloudflare (403) rather than answered by the API (401, since it still requires the machine credential).
- Create the Vercel production project with Root Directory `apps/web` (include source files outside the root directory), attach `chronicler.smokebombstudios.com`, and disable its Git auto-deploy.
- Register `https://chronicler.smokebombstudios.com/auth/callback` as a redirect URI on the Discord application.
- Create the `production` environment and its secrets. Restricting its deployment tags to the CalVer pattern and requiring a reviewer are recommended protections; whether they are set is unverified.

## Release safeguards

Before a production release, the workflow validates the tag and its ancestry on `main`, serializes deployment, and takes a restore point before any migration. It does not yet admit a current off-machine restore point, verify the frontend revision, or retain a receipt; those remain required by the release contract. A rollback selects the recorded previous API and bot images and preserves PostgreSQL data.

`PLATFORM_OWNER_DISCORD_ID` comes from a GitHub secret in an Actions job or from the host environment. Never add the identifier or secret values to repository files, logs, or artifacts.

## Related guides

[Production VM](/docs/systems/operations/production-vm.md), [database backups](/docs/systems/operations/database-backups.md), [Vercel routing](/docs/systems/operations/vercel-frontend.md), [Vercel promotion](/docs/systems/operations/vercel-promotion.md), and [secrets](/docs/systems/operations/secrets-overview.md) describe their respective boundaries.
