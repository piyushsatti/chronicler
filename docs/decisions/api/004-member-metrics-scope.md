---
first-taken: 2026-07-15
last-updated: 2026-07-15
---

# 004: Member metrics are read-model only, with one new count

## Context

`quest_rewards_v2` already grants `quests_played` milestones at quest close. Issue #150 risked duplicating that work with a parallel "participated" metric.

## Decision

**Read-model only.** Reuse the existing **`quests_played`** driver for **`attended`**. Add exactly one new count, **`summariesAuthored`** (published summaries by author, excluding soft-deleted). Expose both on `memberActivityStats`.

**`questsParticipated` is not a separate metric.** It is folded into attended.

**`hexesDiscovered` is dropped** now that [api/003](/docs/decisions/api/003-location-gate-and-fog-cleanup.md) removed the ledger. It is derivable later from quest hexes intersected with participants if wanted.

**No new grant hooks** in this slice. Cosmetic unlock wiring and summary milestones are fast-follow. Acceptance is stable, derivable counts.

## Reasoning

Folding participation into attended avoids gameable, costless-signup padding. The scope shrinks #150 to one new count and one repo method.

## Options turned down

- **Two new metrics plus grant hooks.** Not chosen; the scope shrinks #150 to one new count and one repo method.

## Consequences

- Member activity stats align with live milestone logic. Hex discovery is not a first-class metric.
- Enforced by: the shared `count_played_for_member` for milestones and GraphQL; the `summariesAuthored` query filters published and not deleted.
