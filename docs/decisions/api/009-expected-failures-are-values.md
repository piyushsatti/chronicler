---
first-taken: 2026-07-28
last-updated: 2026-07-28
---

# 009: Expected domain failures are return values, not exceptions

## Context

`STRUCT-3` assumed duplicate exception classes with no shared base. A survey found **one root per module** and latent (not active) catch hazards, worst in `documents_v2` with four unrelated exception roots. The user chose the ideal over a shared-hierarchy cheap fix on 2026-07-28.

## Decision

**Expected domain failures are return values, not exceptions.** Services return `Document | NotFound | NotOwner | ...`; callers `match` with `assert_never` under pyright strict, so unhandled arms fail the type checker.

- **Unexpected failures stay exceptions:** bugs and infrastructure only. Ambiguous cases are **expected**.
- **Error dataclasses live in `domain/`** per [api/008](/docs/decisions/api/008-lowest-layer-not-utils.md).
- **GraphQL expresses the same idea:** expected failures are union payload arms and `__typename` is the code (resolves GQL-MUT-2). There is no parallel error enum. Auth identity failures stay top-level GraphQL errors per [shared/004](/docs/decisions/shared/004-live-authority-at-boundary.md); denials are explicit union arms per [shared/008](/docs/decisions/shared/008-denial-is-explicit.md).
- **The migration unit is a vertical, all-or-nothing.** Delete that vertical's exception root in the same change. `documents_v2` goes first.

## Reasoning

Ambiguous cases count as expected because a `match` arm is cheap to add and a missed catch is expensive. The guarantee comes from pyright, not from combinators or from humans catching the right symbol.

## Options turned down

- **Shared exception hierarchy / `ChroniclerError` base.** Still depends on humans catching the right symbol; invites `except ChroniclerError`.
- **`Result[T, E]` wrapper.** Extra unwrap at every call site; pyright already enforces exhaustiveness on bare unions.
- **Functional-effects / `returns` library.** The guarantee is pyright, not combinators.
- **Partial vertical conversion.** Two conventions inside one vertical is worse than not starting.
- **Per-mutation GraphQL error code enum.** Duplicates union `__typename`.

## Consequences

- Resolvers map service arms to schema arms; there is no `try`/`except` for expected domain failures.
- Enforced by: pyright strict on `services/`; Strawberry union payloads at the schema edge.
- Reopen if: a vertical is left half-converted across more than one merge.
- Reopen if: pyright strict is relaxed anywhere in `services/`.
- Reopen if: a caller catches an exception this decision says should be a value.
