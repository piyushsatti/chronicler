# HLR-OPERATIONS-002: Production database is pulled to the workstation

**Kind:** constraint
**System:** [operations](/docs/systems/operations/README.md)

## Requirement

Keep nightly and pre-deployment pull backups of production PostgreSQL on the user's workstation, outside the provider and the VM. Admit current restore-point evidence before migration.

## Conditions and scope

The backups are pulls to the workstation, outside the provider and the VM. The [backup guide](/docs/systems/operations/database-backups.md) states the policy.

## Assessed by

Not yet decided.

## Basis

- [operations/001](/docs/decisions/operations/001-backup-location-and-cadence.md): backups are nightly and pre-deployment pulls kept off the provider and the VM.
