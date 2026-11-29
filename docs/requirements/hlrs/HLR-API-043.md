# HLR-API-043: Each command owns one transaction

**Kind:** constraint
**System:** [api](/docs/systems/api/README.md)

## Requirement

Each new business command owns one unit-of-work transaction including its required cross-domain writes, history, inbox and durable work. Repositories never commit.

## Conditions and scope

No remote work happens while holding the transaction. Every write reaches an explicit transaction commit before the request finishes. Repositories flush; services own commit.

## Assessed by

Mounted mutation rollback/replay/concurrency tests; no remote work while holding the transaction.

## Basis

- Other basis: recorded as an invariant in the old ontology page, at ~/Artifacts/Repos/piyushsatti/chronicler/plans/from-repo/docs/semantics/ontology.md.
