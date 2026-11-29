---
first-taken: 2026-07-27
last-updated: 2026-11-14
---

# 010: Machine principals are a closed set of declared routes; the application tier enforces

## Context

AUTH-3 asked what the Discord bot may do. AUTH-4 asked whether Postgres RLS separates principals. AUTH-7 asked where `resolve_authority` runs relative to a gateway. The boundary is described in [discord-ingest](/docs/interfaces/discord--api.md).

## Decision

**AUTH-3, closed capability set:** the bot has a closed set of declared routes: `POST /v1/ingest/discord-event`, `POST /v1/ingest/heartbeat`, `POST /v1/agent/questions` and `GET /v1/agent/questions/{id}`. All four use the shared `X-Ingest-Secret` check. **No GraphQL, no database credential, no domain logic in the bot.** New bot capability means a **new declared route**, never widening an existing one. The bot is **not** a member principal ([shared/004](/docs/decisions/shared/004-live-authority-at-boundary.md)). It writes Discord messages only on the opt-in agent reply path.

**Secrets (issue #134):** the bot keeps `INGEST_SECRET` for ingest, heartbeat, question submit and read; the agent worker uses `AGENT_WORKER_SECRET` for claim, complete, renew and retry. Both still send `X-Ingest-Secret`. One Discord application per environment is due before `AGENT_ENABLED` is turned on in production.

**AUTH-4, RLS unchanged, no policies:** RLS is default-deny with **zero policies**; the app uses a superuser-equivalent DB role, so RLS does not separate API, bot, CLIs, or scheduler. **The application tier remains the enforcement point** ([shared/005](/docs/decisions/shared/005-scope-predicate-at-session.md)). Do not build per-principal Postgres roles to answer AUTH-4.

**AUTH-7, in-process now:** `resolve_authority` runs at GraphQL `get_context`. A gateway is deferred until pre-resolution cost is understood (the connection-setup floor was corrected in [shared/015](/docs/decisions/shared/015-one-session-per-request.md)). The in-process choice does not foreclose a later gateway move.

Accepted limitation: the shared secret can post activity for any Discord id; this is mitigated by append-only counters and a single-bot fleet.

## Reasoning

No reasons were recorded beyond the rejections below.

## Options turned down

- **A single bot route (`POST /ingest/v2/discord-event`).** That route no longer exists; the bot gained capabilities, each as a new declared route.
- **Postgres RLS policies as primary authorization.** It requires per-principal DB roles that are not present, and the app already bypasses FORCEd RLS.
- **Bot as member through Identify.** The bot has no member row; this conflates machine and human authority.
- **Gateway before measuring the GraphQL floor.** The floor was TCP/TLS setup; a premature gateway adds a forgeable trust boundary.
- **Operator secret header as bot gate.** Dead wiring; not adopted for AUTH-3.
- **Signed per-request tokens.** More machinery than two machine callers need.

## Consequences

- Ingest stays a single-purpose machine endpoint. Human and machine writers remain distinguished at the HTTP/GraphQL boundary.
- Enforced by: the `ingest_auth` constant-time secret check; single ingest router surface.
- Reopen if: `AGENT_ENABLED` is to be turned on in production; the per-environment Discord application above is then due.
- Reopen if: meaningful pre-resolution GraphQL cost is measured; revisit gateway placement.
