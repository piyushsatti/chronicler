# Requirements: operations

System: [operations](/docs/systems/operations/README.md)

## Requirements

| ID  | Requirement                                                                                                                                                                               | Current evidence boundary                                                                                                                                                                                                                                                                                       |
| --- | ----------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | --------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| R1  | Keep credentials within their owning secret and identity boundary. Scope production credentials to the admitted Actions job.                                                              | [Secrets guidance](/docs/systems/operations/secrets-overview.md) and R6 of the [Actions release contract](/docs/systems/operations/release-authority.md) define the target. Current enforcement is unverified.                                                                                                  |
| R2  | Keep nightly and pre-deployment pull backups of production PostgreSQL on the owner's workstation, outside the provider and the VM. Admit current restore-point evidence before migration. | [D10](/docs/decisions/D10-Backup-Location-And-Cadence.md) and the [backup guide](/docs/systems/operations/database-backups.md) state the policy. The pre-deployment dump on the VM is implemented but unverified; the workstation pull, workflow evidence handoff, and restore drill are not.                   |
| R3  | Alert on operator-facing failures, missed runs, backup failures, and terminal work outside the bot's failure domain.                                                                      | [D23](/docs/decisions/D23-One-Work-Table-Out-Of-Band-Alerts.md) defines the boundary. Current end-to-end delivery is unverified.                                                                                                                                                                                |
| R4  | Admit, execute, verify, and recover each production release through one Actions run with non-secret evidence.                                                                             | R1-R8 of the [Actions release contract](/docs/systems/operations/release-authority.md) define the target. `deploy-production` implements admission, backup, migration, activation, health check and API/bot rollback, unverified; frontend rollback, digest-bound artifacts and a receipt remain unimplemented. |

## Assumptions

| ID  | Assumption                                                                              | If false                                                                    |
| --- | --------------------------------------------------------------------------------------- | --------------------------------------------------------------------------- |
| A1  | The production droplet (1 vCPU, 2 GB) has enough measured capacity for the workload.    | Measure the host and workload before selecting production capacity.         |
| A2  | The workstation and backup medium are available for scheduled and pre-deployment pulls. | D10's single-copy data-loss risk remains. The second-copy strategy is open. |
| A3  | Public application configuration grants no unintended database authority.               | Review actual database grants and provider identities before release.       |
| A4  | Actions, protected jobs, credentials, and target connectivity are available.            | Stop production changes. Do not use a workstation release fallback.         |
| A5  | Host and provider access remain scoped to their declared identities.                    | Review privileges before admitting a mutating job.                          |
