# Vercel frontend routing

The frontend is a static Vite and React application hosted on Vercel. The production site is `chronicler.smokebombstudios.com`; its API origin is `chronicler-prod-api.piyushsatti.com`, a Cloudflare Tunnel hostname ([operations/003](/docs/decisions/operations/003-one-vm-behind-cloudflare-tunnel.md)).

[`apps/web/vercel.json`](/apps/web/vercel.json) contains the production API rewrites, the SPA fallback, and the install and build commands for the monorepo. The release workflow selects it with `--local-config`.

The frontend job in [`deploy-release.yml`](/.github/workflows/deploy-release.yml), called by [`deploy-production.yml`](/.github/workflows/deploy-production.yml), builds from the tagged revision and fails if the build output lacks the production API origin. Provider project settings, DNS, certificates, and deployed revisions have not been verified.

Keep frontend build variables public. Do not put API secrets in Vercel's client build. See [Vercel promotion](/docs/systems/operations/vercel-promotion.md) and the [deployment runbook](/docs/systems/operations/deploy-runbook.md).
