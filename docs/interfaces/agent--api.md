# agent--api

The agent worker takes stored question jobs from the API and returns the answers, and its Archive reads the public record from the API.

## What passes

| Message or call                                         | Direction   | Carries                                                       | Meaning                                                                                       |
| ------------------------------------------------------- | ----------- | ------------------------------------------------------------- | --------------------------------------------------------------------------------------------- |
| Claim                                                   | agent → api | `{"lease_protocol":1}`                                        | Asks for work. The reply is the question, `question_deadline_at` and a six-field `lease`.     |
| Renew                                                   | agent → api | The lease                                                     | Keeps the job; the reply is the lease directly.                                               |
| Complete                                                | agent → api | The result plus `lease_token` (the body UUID equals the path) | Delivers the answer. A failed answer atomically sets the job to `dead`.                       |
| Retry                                                   | agent → api | The lease receipt                                             | Releases the job for another attempt. The worker relinquishes ownership after a 204 or a 409. |
| Anonymous GraphQL `effectiveBody`                       | agent → api | A document ID                                                 | The current anonymous body of one document, for Archive evidence.                             |
| Database view `archive_documents_v1` (migration `0015`) | api → agent | Document IDs readable by an anonymous viewer                  | The candidate list the Archive indexes.                                                       |

Questions enter through [discord--api](/docs/interfaces/discord--api.md); the API stores them in `background_jobs` (lifecycle authority) with a question and result projection in `agent_questions`.

## Rules both sides follow

- Worker calls use secret-gated REST only: the worker authenticates with `AGENT_WORKER_SECRET` in `X-Ingest-Secret` for claim, complete, renew and retry. No message broker is on this path. Enforced by: the OpenAPI agent question schemas in `packages/contracts/openapi.yaml` and the OpenAPI-to-mux test in `apps/api/test/contract`.
- Claim requires `{"lease_protocol":1}`; an empty legacy claim returns 422 before any work is taken. Enforced by: the agent handler tests in `apps/api/internal/agent` (protocol, bounds, receipt and replay behavior) and the worker HTTP tests in `apps/agent/tests/`.
- Completing an exact current terminal result again returns 204; a changed result, a superseded token or a released retry receipt returns 409. Terminal results are immutable. Enforced by: the same handler and worker tests.
- Leases last 30 seconds, renewal is every 10 seconds, and the whole-question deadline is an immutable 100 seconds, preserving the existing 120-second Discord wait. Queue time and retries consume the same budget; the agent's `attempt_deadline_at` equals `question_deadline_at`, and renewal preserves both. The worker subtracts request round-trip time from the server's remaining budget and reserves five seconds for bounded completion delivery. A separate Go worker sweep commits safe overdue failures; GET stays read-only. Enforced by: the agent handler tests and `apps/discord/tests/unit/interface/agent.test.ts` (`WAIT_MS` against the deadline).
- Request limits: submit, claim, renew and retry 16 KiB; completion 64 KiB. Response limits: claim 64 KiB; renewal 16 KiB. The OpenAPI file defines field bounds and normalization. There is no public cancellation route and no historical attempt ledger. Enforced by: the agent handler tests in `apps/api/internal/agent`.
- The Archive reads only document IDs from `archive_documents_v1`, which applies the SQL `document_readable` rule for an anonymous viewer, and it takes bodies from the anonymous GraphQL `effectiveBody`, so Go stays the only marker projector ([shared/025](/docs/decisions/shared/025-archive-reads-anonymous-projections.md)). Candidate eligibility is checked on every read. Bootstrap snapshots pin candidate identities and file integrity; they cannot authorize disclosure of frozen text. Enforced by: nothing yet.
- The worker holds no database credentials; it reaches data only through these routes and the anonymous GraphQL. Enforced by: nothing yet.

## Transport

HTTP to the API with `X-Ingest-Secret`. The API owns the sole lifecycle authority in `background_jobs` and serves submit, get and receipt-fenced claim, renew, retry and complete. The worker side is described in [http-transport](/docs/systems/agent/http-transport.md), the Archive in [archive](/docs/systems/agent/archive.md), and the local stack in [agent-archive-local](/docs/systems/operations/agent-archive-local.md). Decisions: [api/013](/docs/decisions/api/013-worker-and-migrations.md) (worker binary and agent boundary), [api/014](/docs/decisions/api/014-agent-worker-http-claim.md) (HTTP claim), [api/015](/docs/decisions/api/015-leased-work-with-fencing.md) (leases, fencing, migration and external-effect limits).

## Carries

No HLRs yet.
