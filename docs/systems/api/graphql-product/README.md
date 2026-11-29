# Product GraphQL design

Pattern: modular monolith, CQRS, unit of work, specification, transactional outbox and request-scoped DataLoader. These accepted contracts define the planned Go backend. Split SDL and configuration are published; new source placeholders contain package declarations and comments only. Runtime migration and behavior remain unimplemented until their owning tests pass. Existing useful code stays in place until its scheduled replacement.

The [GraphQL interface](/docs/interfaces/web--api.md) owns the shared schema boundary. The [transport interface](/docs/interfaces/web--api.md#transport) owns the request envelope and retained protocol split. [Contract publication](/docs/systems/api/contracts/graphql-contract.md) distinguishes source discovery from generated/executable/runtime acceptance.

## Exact declarations

- [go-seams.json](/apps/api/testdata/graphql-product/go-seams.json) is the single exact Go declaration/provider/caller inventory. [interfaces.json](/apps/api/testdata/graphql-product/interfaces.json) specifies all root service methods. These are declarations for implementation, not generated Go.
- [Behavior](/docs/systems/api/graphql-product/behavior.md), [interfaces](/docs/systems/api/graphql-product/interfaces.md), [transport](/docs/systems/api/graphql-product/transport-contract.md) and [performance](/docs/systems/api/graphql-product/performance.md) define authority, failures, transaction effects, batching and bounded execution.
- [Migrations](/docs/systems/api/graphql-product/migrations.md), [Document storage](/docs/systems/api/graphql-product/document-storage-contract.md), [settings storage](/docs/systems/api/graphql-product/settings-storage-contract.md) and [unlock storage](/docs/systems/api/graphql-product/unlock-catalog-storage-contract.md) define physical changes. Actual migrations remain the executable schema authority.
- [Generation order](/docs/systems/api/graphql-product/generation-order-contract.md) and [fixture publication](/docs/systems/api/graphql-product/fixture-publication-contract.md) define source prerequisites and the versioned acceptance source boundary. The native disposable migration tests run before downstream repositories rely on the schema.

## Acceptance sources

Reviewed concrete inputs live in apps/api/cmd/api/testdata/product with their original basenames. P04/S03/S04 load those versioned sources, never ignored planning files or Python builders. The physical inventory and storage map are acceptance expectations. They do not replace actual migration DDL. Full readbacks, capture declarations, replay chains and exact positive/negative/rollback cases are embedded in the owning JSON files. A necessary fixture change reopens dependent review.

Temporary per-file task status, command receipts, handoffs and acceptance execution records remain in the local implementation run. They are not another product-rule authority or runtime dependency. No frontend migration, production deployment or T230 design-gap resolution is included.

## Other pages

Every contract page in this folder that the sections above do not name.

- [authority-request-contract](/docs/systems/api/graphql-product/authority-request-contract.md)
- [command-fingerprint-contract](/docs/systems/api/graphql-product/command-fingerprint-contract.md)
- [ddb-parser-contract](/docs/systems/api/graphql-product/ddb-parser-contract.md)
- [decisions](/docs/systems/api/graphql-product/decisions.md)
- [dev-stack-contract](/docs/systems/api/graphql-product/dev-stack-contract.md)
- [display-state-contract](/docs/systems/api/graphql-product/display-state-contract.md)
- [dm-profile-review-contract](/docs/systems/api/graphql-product/dm-profile-review-contract.md)
- [dm-table-contract](/docs/systems/api/graphql-product/dm-table-contract.md)
- [notification-cursor-contract](/docs/systems/api/graphql-product/notification-cursor-contract.md)
- [notification-producer-contract](/docs/systems/api/graphql-product/notification-producer-contract.md)
- [override-audit-contract](/docs/systems/api/graphql-product/override-audit-contract.md)
- [participation-locking](/docs/systems/api/graphql-product/participation-locking.md)
- [rewards-and-policy](/docs/systems/api/graphql-product/rewards-and-policy.md)
- [spatial-admission-contract](/docs/systems/api/graphql-product/spatial-admission-contract.md)
- [tag-normalization-contract](/docs/systems/api/graphql-product/tag-normalization-contract.md)
- [time-contract](/docs/systems/api/graphql-product/time-contract.md)
- [work-contract](/docs/systems/api/graphql-product/work-contract.md)
