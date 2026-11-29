# Live authority

How the API decides who a caller is and what that caller may do. What crosses to web (the JWT, `GET /v1/members/me`) is in [web--api](/docs/interfaces/web--api.md); this page holds the rules inside the API.

## Rules

The JWT asserts identity only. Roles, permissions, and status are read live from the `members` row (or equivalent authority object) once per request. Clients and tokens are never trusted as authorization sources.

Ownership is an invariant in code; operation declarations name any non-owner authority. [shared/007](/docs/decisions/shared/007-ownership-is-code.md) separates document read audience from write ownership. [shared/017](/docs/decisions/shared/017-owner-and-admin-bypass.md) separates existing surfaces, caller-dependent authorization and caller-independent state validity.

**Player-character exception (2026-09-16, profile carve-out 2026-11-07):** only the owning player may mutate the aggregate, including progression/logs, verification submission, downtime and D&D Beyond sync. Profile fields written by `updateCharacterProfile` may also be edited by an admin or the platform owner. Verifiers and other DMs have no mutation bypass. Admin/verifier assessment decisions remain separately authorized and ledgered; they may change approval/lifecycle state without editing other player-authored fields or syncing.

The per-row read-audience family is documents, revisions and links; public quests and characters do not make their linked documents readable. [scoped-body](/docs/systems/api/documents-and-audience/scoped-body.md) preserves the whole-document gate, per-viewer blocks on every readable document, and author/admin raw-body grants.

**Lifecycle admission:** [shared/018](/docs/decisions/shared/018-deletion-is-named-per-entity.md) supplies the per-entity deletion/retention matrix. [shared/019](/docs/decisions/shared/019-no-erasure-anonymize-in-place.md) keeps member anonymization provisional, unbuilt and user-confirmed before first execution. A cascade, retirement state or missing delete route is not a replacement for either policy.

## Enforcement

| Mechanism                          | Location                                                                                                                                                                | Status                                                                                                                                                        |
| ---------------------------------- | ----------------------------------------------------------------------------------------------------------------------------------------------------------------------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| Verified request Authority         | `apiHandler` → `auth.LiveMiddleware` on every route except `POST /v1/graphql` (identity middleware, then post-validation GraphQL authority) → Postgres member authority | Implemented; GraphQL authority failures are GraphQL errors; REST keeps problem+json; isolated native request tests cover role changes and fail-closed lookups |
| Account identity and role response | `GET /v1/members/me`                                                                                                                                                    | Exactly four fields; roles use that same verified Authority                                                                                                   |

### Remaining enforcement boundaries

- Document audience/admin bypass and protected override logging are implemented in `Specification.Allows`, `ScopeFromAuthority` and `projectBody`; `TestPrivilegedCallbacksAreGatedBeforeDelegation` and `TestAdminBlockOverrideAuditOmitsProtectedBytes` cover those boundaries.
- Character reads exist, but owner-only mutation, sync and staff assessment commands are absent from the current Go character API. Their authorization requirements are **not enforced as implemented operations**.
- Platform-owner fixed-account representation, complete declaration coverage across aggregates, and a common audit distinction for all privileged overrides are **not enforced** by the current provider. Existing quest admin branches are not proof of shared shared/017 conformance.
- The full lifecycle matrix is **not enforced**. Document reads filter tombstones; quest/character/region soft-delete columns and commands are absent. Current aggregate cascades can remove retained ledgers/revisions on physical deletion.

## How it is built

API builds the request Authority from live member data once per request. Missing or inactive members and lookup failures fail closed. Design notes and current login behavior belong under [docs/systems/api/identity-lifecycle/auth-flow.md](/docs/systems/api/identity-lifecycle/auth-flow.md). Current schema/lifecycle behavior and its historical boundary are recorded in [API schema guidance](/docs/systems/api/data-model/schema-v2.md#current-go-lifecycle-boundary).

Local native checks use an isolated synthetic Postgres database. They establish the exercised implementation boundary, not production deployment or external-provider effectiveness.

## Callers

Web and Discord send identity credentials. Web may cache a validated member response for presentation; the API never trusts client role bits or token role fields as authorization authority.

## Related decisions

- [shared/004](/docs/decisions/shared/004-live-authority-at-boundary.md)
- [shared/009](/docs/decisions/shared/009-member-row-is-the-session.md)
- [shared/010](/docs/decisions/shared/010-machine-principals.md)
- [shared/007](/docs/decisions/shared/007-ownership-is-code.md)
- [shared/017](/docs/decisions/shared/017-owner-and-admin-bypass.md)
- [shared/018](/docs/decisions/shared/018-deletion-is-named-per-entity.md)
- [shared/019](/docs/decisions/shared/019-no-erasure-anonymize-in-place.md)
- [shared/022](/docs/decisions/shared/022-guest-onboarding-and-promotion.md)
- [shared/023](/docs/decisions/shared/023-former-dms-keep-quests.md)

## Route cutover

The planned product cutover replaces GET /v1/members/me with Query.memberMe under the [web--api](/docs/interfaces/web--api.md) transport rules. Existing HTTP behavior above remains an as-built boundary until the scheduled route removal. Same-request authority/cache invalidation is specified in the [API contract](/docs/systems/api/contracts/graphql-contract.md), not inferred from old HTTP test success.
