---
first-taken: 2026-07-27
last-updated: 2026-11-07
---

# 007: Ownership is code; override breadth is declared per operation

## Context

Read visibility and write ownership are separate axes. Treating resource authority as a documents-only mechanism hid inconsistent overrides on character writes. The boundary is described in [live-authority](/docs/systems/api/identity-lifecycle/live-authority.md).

## Decision

**Use relationship-based access control with ownership in code and explicitly declared override breadth.** The ownership relation is an invariant: document author, quest DM, character owner, or the archon assigned to the map's region. Declaring an override never changes that relation.

Operation declarations name the required permission and who may act without owning the resource. A declared role is specific; "any role holder" needs a written justification. Do not invent broader authority inside a service body. [shared/017](/docs/decisions/shared/017-owner-and-admin-bypass.md) governs platform-owner/admin bypass.

Player-character mutations are owner-only: guild and status, progression and logs, verification submission, retirement, downtime and D&D Beyond sync. Platform owner, admin, verifier and other staff have no mutation bypass for these. Separately authorized admin/verifier decisions may append an assessment and change approval/lifecycle state; they do not edit player-authored fields or initiate sync.

The one exception is the profile fields written by `updateCharacterProfile`, the same fields the character's owner edits on the character page. An admin (the `admin` role) or the platform owner ([shared/017](/docs/decisions/shared/017-owner-and-admin-bypass.md)) may also edit them. Verifiers and other DMs do not receive this grant.

Per-row read audience applies to the document family: documents, revisions and links. Quests and characters remain public records; this does not expose a quest brief, linked document or protected body. Document reads follow [scoped-body](/docs/systems/api/documents-and-audience/scoped-body.md). This ruling adds neither region ownership nor an NPC editing grant from lieutenant assignment.

## Reasoning

No reasons were recorded beyond the rejections below.

## Options turned down

- **Editable ownership policy.** It permits changing an invariant to impersonate the resource owner.
- **A policy service for a few ownership relations.** Disproportionate to this boundary.
- **Unnamed overrides at call sites.** Their breadth cannot be reviewed consistently.
- **Generalizing document audience rules to every public entity.** No accepted visibility policy supports it.
- **No admin or platform-owner bypass on character profile fields.** It was the ruling for all player-character mutations, and was reversed for profile fields only.
- **A general staff bypass on player-character writes.** The earlier general bypass language was superseded for player-character mutations.

## Consequences

- Ownership, capability, audience and application validity remain distinct. One declared authority surface replaces repeated call-site interpretations.
- Enforced by: the [live-authority interface](/docs/systems/api/identity-lifecycle/live-authority.md) records implemented checks and gaps. Character mutation parity and complete operation-declaration coverage are not enforced by the current read-only character API.
- Reopen if: an accepted decision changes ownership, the scoped document family, or the player-character exception.
- Reopen if: lieutenant assignment gains an editing authority rather than remaining an unresolved relation.
