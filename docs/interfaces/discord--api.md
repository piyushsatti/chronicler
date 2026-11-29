# discord--api

The bot watches the guild and tells the API what it saw, and it asks the API questions on behalf of members; the bot never decides anything.

## What passes

| Message or call                 | Direction     | Carries                                              | Meaning                                                                                            |
| ------------------------------- | ------------- | ---------------------------------------------------- | -------------------------------------------------------------------------------------------------- |
| `POST /v1/ingest/discord-event` | discord → api | A normalized `DiscordEvent` with a stable `event_id` | One observation: a public-channel message, reaction or voice change. An observation is not a fact. |
| `POST /v1/ingest/heartbeat`     | discord → api | A `Heartbeat` of shard state                         | The bot is alive and in this state.                                                                |
| Agent question submit           | discord → api | A question, up to 16 KiB                             | Asks for a grounded answer. The API stores the job.                                                |
| Agent question read             | discord → api | A question ID                                        | Polls for the result until the deadline.                                                           |

The question jobs are claimed and answered through [agent--api](/docs/interfaces/agent--api.md). Quest announcements, scheduled events and every other write to Discord come from the API itself and do not cross this link ([discord-announcements](/docs/systems/api/work-and-scheduling/discord-announcements.md)).

## Rules both sides follow

- The bot forwards normalized observations; idempotency and durability for accepted work belong to the API. The bot keeps only an in-memory transport buffer across short outages (it resends with an unchanged `event_id`), and a failed activity POST that cannot be resent is dropped; there is no bot-local spool ([activity](/docs/systems/discord/activity.md)). Enforced by: the bot transport buffer in [forward.ts](/apps/discord/src/activity/forward.ts) and `ON CONFLICT (event_id) DO NOTHING` in [ingest.sql](/apps/api/db/queries/ingest.sql).
- Activity and heartbeat bodies match `DiscordEvent` and `Heartbeat` in the OpenAPI contract, and the API rejects invalid bodies. Enforced by: [ingest.test.ts](/apps/discord/tests/unit/interface/ingest.test.ts) against [openapi.yaml](/packages/contracts/openapi.yaml), and [ingest.go](/apps/api/internal/ingest/ingest.go).
- The bot is a sensor with a declared set of API routes. It has no announce, scheduled-event, GraphQL or database client, never authors campaign facts, and writes Discord messages only on the opt-in agent reply path. Enforced by: [sensor.test.ts](/apps/discord/tests/unit/interface/sensor.test.ts).
- Gateway activity is authorized at the observation boundary. Messages, raw reactions, voice transitions and readiness reconciliation need a cached `@everyone` `ViewChannel` permission. Unknown channels or permissions and private threads are excluded, with no new setting and no Discord fetch. Bot-authored activity and Discord system messages are excluded. A move from public to private closes only the public voice interval; private to public starts a new one. Channel updates and `@everyone` role updates reconcile cached voice states at once, and tracked intervals are discarded when the channel becomes private or its permissions become unknown. Enforced by: [mount.test.ts](/apps/discord/tests/unit/activity/mount.test.ts) and [normalize.test.ts](/apps/discord/tests/unit/activity/normalize.test.ts).
- Questions and results travel only through the secret-gated REST routes: the bot sends `INGEST_SECRET` in `X-Ingest-Secret`, honors the request limits and the 100-second whole-question deadline within the 120-second wait, subtracts round-trip time from the server's remaining budget, and makes no use of a message broker. Enforced by: `apps/discord/tests/unit/interface/agent.test.ts` (limits, `WAIT_MS` against the deadline), `apps/discord/tests/unit/agent/` (HTTP submit and parse), and the OpenAPI-to-mux test in `apps/api/test/contract`.
- Production startup requires `INGEST_SECRET` and `JWT_SECRET` of at least 32 characters each, and ingest requires its machine credential at the API boundary. Enforced by: `TestValidateProductionRequiresStrongMachineSecrets` in [config tests](/apps/api/internal/platform/config/validate_test.go).
- Public traffic cannot reach `/v1/ingest/*` in production: a Cloudflare WAF custom rule on the API hostname blocks that path, and the bot never uses the public path. Agent, GraphQL, authentication and health paths are not blocked ([D51](/docs/decisions/D51-Production-On-One-VM-Behind-Cloudflare-Tunnel.md)). Enforced by: nothing yet (the rule is set up per the [runbook](/docs/systems/operations/deploy-runbook.md) and is unverified).

## Transport

HTTP from the bot to the API over the internal network. Ingest and question routes require a machine secret in `X-Ingest-Secret`. Request limits: submit 16 KiB. The OpenAPI file ([openapi.yaml](/packages/contracts/openapi.yaml)) defines every field. Normalization and the forward path: [activity](/docs/systems/discord/activity.md); heartbeat: [heartbeat](/docs/systems/discord/heartbeat.md); mention flow, POST then poll: [mentions](/docs/systems/discord/mentions.md). Ingest acceptance and the `work_queue` and dead-letter handling are in [work-queue-durability](/docs/systems/api/work-and-scheduling/work-queue-durability.md). Decisions: [D1](/docs/decisions/D1-Discord-Announce-Ownership.md), [D19](/docs/decisions/D19-Machine-Principals.md), [D23](/docs/decisions/D23-One-Work-Table-Out-Of-Band-Alerts.md).

## Carries

No HLRs yet.
