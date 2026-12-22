# Versioned acceptance sources

**Status:** accepted design. Published schema/config and comment scaffolds do not implement these contracts. Runtime enforcement remains pending the owning implementation tasks and their tests.

## Unread inputs retired (2026-12-22)

The repository owner decided on 2026-12-22 that acceptance data no test opens does not stay in the repository. That decision replaces the earlier rule to keep every published source byte-exact in the working tree. 32 of the 34 published files were removed, about 20 MB. Git history keeps them. Commit `e579d53` on `main` carries all 34:

```bash
git show e579d53:apps/api/cmd/api/testdata/product/<file>
```

Two files remain in `apps/api/cmd/api/testdata/product/`, because a test opens each one:

| File                                    | Read by                                                   |
| --------------------------------------- | --------------------------------------------------------- |
| `physical-schema-inventory.json`        | `apps/api/cmd/seedqa/fixture_test.go`                     |
| `mounted-integration-repair-cases.json` | `apps/api/internal/platform/product/types_phase3_test.go` |

The removed case files described intended behavior. They do not prove it, because no current test runs them. The other pages in this folder still state that behavior, and Go tests are where a case becomes a check. A new data file belongs in this folder only together with the test that reads it.

## Migration inventory columns (2026-11-14)

A migration may add its own columns to the physical schema inventory in the same change; every other edit to the published fixtures stays with the root-controlled republish.

## Incremental executable-case amendment (2026-10-16)

Pattern: table-driven behavioral tests with shared explicit fixture data. This amendment supersedes immutable-JSON load/embed requirements below only for a behavior whose replacement has independently reviewed variant and reference closure. It changes representation, not acceptance scope or fixture isolation.

S03 may reuse explicit versioned fixture graphs and shared setup helpers. S04 and companion owners may express cases in ordinary Go tables with independently authored expected results. Share operation documents and actor/fixture setup once. Do not introduce a test DSL or derive expected results from the implementation under test. A case runs through the real mounted handler and accepted authority pipeline against its isolated PostgreSQL fixture. SQL/history/effect readback, no-write refusal, rollback, replay and concurrency obligations remain exact.

Migrate one bounded behavior at a time. Keep every existing criterion/case identity and meaningful variant, including all thirteen adjustPcxp.amount variants. Map each behavioral identity to a qualified test/subtest, explicit observations and an execution receipt. Before making that representation active, the author identifies old basename/selector references, updates every affected consumer and publication/hash check, and obtains independent variant/reference closure review. Reject missing, duplicate or unmapped required identities. No metadata-only check grants behavioral PASS.

Each migrated behavior has one active expectation source. The original expanded JSON is recoverable from git history, as the 2026-12-22 decision above records. The physical schema inventory and the explicit seed data remain versioned in the working tree. Never rewrite a historical hash to conceal a change.

ROOT-PUBLISH-FIXTURES retains exclusive control of versioned data publication. For migrated behavioral expectations, its reviewed source/destination/hash and basename-closure checks cover the active Go test and the two remaining files instead of demanding duplicate JSON expectations. S03/S04 retain their tasks, isolation, checks and full acceptance obligations. Old task-manifest/handoff load/embed references are subject to this bounded amendment, not permission to bypass publication. No entire-catalog conversion is required before domain implementation. CI/runtime tests never read ignored plans, temporary builders or unversioned expectation sources.

Affected representation and policy receipts require fresh independent review. This document records the intended replacement rules only; it proves no Go conversion, fixture publication, test execution or backend completion.

## Rules for the remaining files

CI and runtime tests never read ignored `.local/plans` files or planning Python builders. Do not embed megabytes of duplicated JSON literals in Go.

The column inventory is an acceptance expectation, not an alternate executable migration. The SQL migrations are the sole live schema authority.

Owning contract paths, source paths and names of retired files inside the remaining JSON are provenance strings. They never instruct a test or a reader to open the named file.

A correction to either file goes through review of the test that reads it. The migration inventory rule above is the one standing exception.
