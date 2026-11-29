# GitHub workflows

| Workflow                | Purpose                                                                                                          |
| ----------------------- | ---------------------------------------------------------------------------------------------------------------- |
| `api.yml`               | Go checks, schema and code drift checks, tests, and API/worker build                                             |
| `repo.yml`              | Repository tooling and documentation verification through `scripts/verify-repo`                                  |
| `agent.yml`             | Agent lint, type checks, and tests                                                                               |
| `web.yml`               | `web` and `discord` jobs: type checks, lint, unit and integration tests (no end-to-end suites)                   |
| `deploy-staging.yml`    | Staging release on a `staging-YYYY.MM.DD.N` tag: calls `deploy-release.yml` with the staging constants           |
| `deploy-production.yml` | Production release on a `YYYY.MM.DD[.N]` tag on `main`: calls `deploy-release.yml` with the production constants |
| `deploy-release.yml`    | Reusable release pipeline: tag admission, self-hosted Compose backend, then Vercel frontend                      |

CI runs on every pull request, but each workflow starts with a `changes` job (`dorny/paths-filter`) and its checks run only when the change touches that part (`web` and `discord` filter separately); a skipped job reports success, so the required checks never stay pending. Each required check is a gate job that needs the `changes` job and the jobs it guards, so a failed `changes` job fails the gate instead of skipping it. Pushes to `main` use `paths:` triggers. CI runs unit and integration tests only; contributors run the end-to-end suites locally before submitting (see `AGENTS.md`). `main` is the trunk: changes reach it only through a pull request with a squash merge, and the `go`, `web`, `agent`, and `tooling` jobs are required checks. Keep these job names unique across workflows so each required check maps to one job. Direct pushes to `main` are blocked with no bypass.

`deploy-staging.yml` starts from a `staging-YYYY.MM.DD.N` tag. It runs the backend on the owner's self-hosted runner (label `chronicler-staging`) with Docker Compose and publishes the frontend to the Vercel staging project. `deploy-production.yml` starts from a CalVer tag that points to a commit on `main`, runs the backend on the production VM's runner (label `chronicler-production`) against DigitalOcean Managed PostgreSQL behind a Cloudflare Tunnel, and publishes the frontend to the Vercel production project, all in one release. Both are thin callers of `deploy-release.yml` and set their own concurrency group, environment, runner, and constants; see the [deployment runbook](/docs/systems/operations/deploy-runbook.md) and [operations/003](/docs/decisions/operations/003-one-vm-behind-cloudflare-tunnel.md). Neither has been verified end to end.

Production deployment, promotion, and rollback follow [operations/002](/docs/decisions/operations/002-github-actions-owns-releases.md) and the [Actions release interface](/docs/systems/operations/release-authority.md).
