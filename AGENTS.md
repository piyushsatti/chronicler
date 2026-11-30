# Agent instructions (Chronicler monorepo)

Campaign-management monorepo: Go GraphQL/REST API (`apps/api`), React web, discord.js bot, Python agent service, shared contracts. Commands and layout: [README.md](/README.md). Documentation routing: [docs/README.md](/docs/README.md). Ownership model: [CONTRIBUTING.md](/CONTRIBUTING.md#documentation-ownership-model).

## Design discipline

**Name the pattern before designing.** Use established names (CQRS, outbox, specification, anti-corruption layer, …). Record deviations from a named pattern explicitly. “No governing pattern” is allowed; inventing an unnamed bespoke approach is not.

**Converge on one surface** (the user's ruling, 2026-07-28). Every decision states whether it moves the system toward a single authoritative surface. Convergence needs no defence; divergence needs a written justification. One rule with two interpreters (e.g. specification in SQL and Python) is convergence; a consumer restating the rule in its own terms is not.

**Separate authored content from operational state** (the user's direction, 2026-10-16). Document owns authored prose and its content lifecycle. Domain records own operational metadata, state, and behavior. Compose surfaces by reference rather than duplicate authority. Documents are also database-backed. Names, short labels, contextual notes, and immutable evidence do not become Documents merely because they contain text; update frequency alone does not decide ownership. Ask the user about unclear meanings, audiences, Document identity, and approval coupling before implementing dependent changes.

## Architecture authority

The [GitHub wiki](https://github.com/piyushsatti/chronicler/wiki) is a reader's overview with architecture diagrams copied from the system pages; it is not authority. When a system page's diagrams change, update the matching wiki page in a separate wiki push. Product architecture and accepted decisions live **in this repository**:

- **Intent:** [docs/README.md](/docs/README.md), [docs/interfaces/](/docs/interfaces/README.md), [docs/decisions/](/docs/decisions/README.md), [docs/ontology/](/docs/ontology/nouns-and-verbs.md), [docs/requirements/](/docs/requirements/README.md).
- **As-implemented:** [docs/systems/](/docs/README.md#systems-and-their-code) (one folder per system), `packages/contracts/`.
- Working scratch outside the clone is not authority — publish durable conclusions into the owning path above.

## Earned footguns

- **Database sessions:** Go commands own one transaction via `uow.Runner.Do` (commit on nil, rollback otherwise). Repositories never commit. Expected failures are values ([api/009](/docs/decisions/api/009-expected-failures-are-values.md)). Backend rules: [docs/systems/api/backend-working-rules.md](/docs/systems/api/backend-working-rules.md).
- **Production releases:** deployments, promotions, and rollbacks run **only** through GitHub Actions. No manual SCP/rsync, SSH mutation, or workstation deploy scripts as a production release path. Repo scripts may be workflow primitives only. If Actions cannot run, stop. Canonical record: [operations/002](/docs/decisions/operations/002-github-actions-owns-releases.md). Interface: [actions-releases](/docs/systems/operations/release-authority.md).

## Secrets and operations

Do not ask the user to perform raw SSH or on-server file edits for routine operations. Development credentials may stay local; production secret handling: [secrets overview](/docs/systems/operations/secrets-overview.md).

## Pointer map

| Resource                                            | Holds                            | Consult when                      |
| --------------------------------------------------- | -------------------------------- | --------------------------------- |
| [README.md](/README.md)                             | Setup, verify, monorepo layout   | Running tooling or finding an app |
| [CONTRIBUTING.md](/CONTRIBUTING.md)                 | PR gate, doc ownership model     | Before pushing or changing docs   |
| [docs/README.md](/docs/README.md)                   | How to read the docs; systems    | First read; shaping the product   |
| [docs/interfaces/](/docs/interfaces/README.md)      | Boundaries both sides must honor | Changing a seam                   |
| [docs/ontology/](/docs/ontology/nouns-and-verbs.md) | What the repo's words mean       | Naming concepts                   |
| [docs/requirements/](/docs/requirements/README.md)  | Needs and HLRs                   | Stating what a system must do     |
| [docs/decisions/](/docs/decisions/README.md)        | Rulings, by folder               | Before reopening a choice         |
| [docs/templates/](/docs/templates/README.md)        | One template per page type       | Writing a new docs page           |

## Verify before claiming done

From the repository root, `scripts/verify` (or `bun run verify`) must pass for changes that touch covered apps. Say what you ran; do not claim verification you did not perform. Docs changes should also pass `python3 scripts/docs-lint.py`. CI runs unit and integration tests only; before submitting a pull request that touches `apps/web` or `apps/discord`, run the end-to-end suites locally: `VITE_API_MODE=mock bun run --filter web test:e2e` and `bun run --filter discord test:e2e`.
