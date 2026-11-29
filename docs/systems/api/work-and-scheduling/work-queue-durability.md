# Durable work and out-of-band alerts

The API owns durable retryable work in one Postgres work table and derives operator alerts from it. The bot's side of this (a transport buffer, not durability) is in [discord--api](/docs/interfaces/discord--api.md).

## Rules

The API owns durable retryable work in one Postgres work table. Operator alerts must not share a failure domain with the process they watch (for example Discord webhook from a different path than the bot process). The bot’s in-memory or local retry is a transport buffer, not durability.

Daily maintenance uses **idempotent scheduled admission**. `jobs.Store.EnqueueScheduled` inserts each UTC date key once and preserves every field of an existing job, regardless of state. Repeated hourly admission must not revive a terminal job. Admission errors are logged. The same hourly tick prunes heartbeat samples strictly older than seven days and finished `agent_question` jobs (with their `agent_questions` rows) whose `updated_at` is strictly older than thirty days, in a bounded batch; admission failure does not skip pruning. Other `background_jobs` rows are kept.

The API derives active alerts from job and heartbeat evidence. Failed `agent_question` jobs are excluded from both alert lists and counts. Maintenance and delivery failures remain eligible.

## Enforcement

| Mechanism                                 | Location                                                                                                         | Status           |
| ----------------------------------------- | ---------------------------------------------------------------------------------------------------------------- | ---------------- |
| Work table + worker contract tests        | API tests                                                                                                        | **not enforced** |
| Insert-once scheduled admission           | `TestDailyMaintenancePreservesAdmittedStateAndUTCDate`, `TestDailyMaintenanceAdmissionDoesNotReviveTerminalJobs` | **enforced**     |
| Seven-day heartbeat cutoff                | `TestHourlyMaintenancePrunesOldHeartbeats`                                                                       | **enforced**     |
| Thirty-day finished agent-question cutoff | `TestHourlyMaintenancePrunesFinishedAgentQuestions`                                                              | **enforced**     |
| Matching actionable alert list/count      | `TestActiveAlertsExcludeQuestionFailuresAndKeepActionableJobs`                                                   | **enforced**     |

## Where the code is

The work queue worker and alert emitter are described in [background-work](/docs/systems/api/work-and-scheduling/background-work.md).

## Bot

A failed activity POST is dropped. There is no bot-local spool: [activity](/docs/systems/discord/activity.md).

## Related decisions

- [shared/013](/docs/decisions/shared/013-one-work-table.md)
- [operations/001](/docs/decisions/operations/001-backup-location-and-cadence.md)
- [shared/018](/docs/decisions/shared/018-deletion-is-named-per-entity.md)
