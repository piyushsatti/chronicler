---
first-taken: 2026-08-01
last-updated: 2026-08-01
---

# 019: No erasure by row removal; anonymize in place

## Context

Member erasure was open. Campaign history must retain the fact of recorded actions while identifying values have a separately stated treatment. The historical blanket no-cascade rationale is superseded by the current mixed foreign-key actions; this ruling does not depend on that old schema observation. The boundary is described in [live-authority](/docs/systems/api/identity-lifecycle/live-authority.md).

## Decision

> R4 = documented no-erasure policy + anonymize-in-place on request, additive-reversible if overturned.

- Row removal is not the supported path.
- Supported operation shape: anonymize in place (identifying values cleared; rows and facts retained).
- Published framing is **product policy**, not a legal claim (the user's ruling, branch P).
- [shared/018](/docs/decisions/shared/018-deletion-is-named-per-entity.md) preserves ordinary deletion/retention policy separately.

## Reasoning

No reasons were recorded beyond the rejections below.

## Options turned down

- **Cascade delete / row removal.** It can destroy campaign facts; current cascades do not authorize erasure.
- **Crypto-shredding.** There is no per-member key; it would be a schema-wide rewrite.
- **Legal-compliance framing.** The user chose the weaker product-policy framing.

## Consequences

- Not built. It waits for the user's go-ahead before anyone builds it.
- There is no erase-by-delete path. Free-text and backup residuals remain stated limits.
- A current per-surface execution map and trigger authorization are still required before implementation. First execution is gated on the user's confirmation.
- Enforced by: not enforced; the operation is not implemented. Do not execute anonymization before the user's confirmation.
- Reopen if: a current per-surface map changes retained facts.
- Reopen if: anonymization runs before confirmation.
- Reopen if: a legal obligation forces compliance framing.
- Reopen if: free-text or backup residual policy changes.
