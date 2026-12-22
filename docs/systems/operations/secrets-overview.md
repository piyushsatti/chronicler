# Secrets and owner access

Secret values do not belong in the repository, documentation, build output, or release receipts.

Local development uses ignored environment files or a local secret manager. The production release workflow supplies credentials to the GitHub Actions job that needs them, from the secrets of the GitHub environment `production`. Each run writes an env file outside the workspace (mode 600) for Compose on the runner host. Frontend build variables are public and must not contain private keys.

With `CHRONICLER_ENV=production`, the API requires `JWT_SECRET`, `INGEST_SECRET` and `AGENT_WORKER_SECRET` to be at least 32 characters each. Startup errors name variables without printing values. Development behavior is unchanged. Before deploying this requirement, check existing secret lengths without printing them; a short value requires owner-authorized rotation before deployment.

`PLATFORM_OWNER_DISCORD_ID` is supplied as a GitHub secret for Actions or through the host environment. Never commit it or print its value. Discord application credentials remain in the Discord application settings and the owning runtime secret store.

The release Compose file forwards the owner setting to the API container. The local development Compose file does not; setting the host variable alone is insufficient there.

Production adds two credentials beyond the shared set ([operations/003](/docs/decisions/operations/003-one-vm-behind-cloudflare-tunnel.md)). `DATABASE_URL` is the Managed PostgreSQL connection URI and embeds the database password; it reaches the API container, the migration step, and the pre-deployment dump, which passes it to the client container through the environment and never prints it. `CLOUDFLARE_TUNNEL_TOKEN` is the token of the remotely managed tunnel and reaches only the `cloudflared` container. `SUPABASE_DATABASE_URL`, present while the database [moves](/docs/systems/operations/database-move.md), is the same kind of URI and is handled the same way. Treat all of them as production credentials and rotate them in their providers if they leak. GitHub masks only the whole secret value in logs, so do not print parts of them. The deployment runbook lists the planned names, which await owner confirmation.

The production release path uses GitHub Actions under [operations/002](/docs/decisions/operations/002-github-actions-owns-releases.md). Do not copy production environment files to the VM or use workstation file transfer as a release path. See the [release runbook](/docs/systems/operations/deploy-runbook.md) and [operations system](/docs/systems/operations/README.md).
