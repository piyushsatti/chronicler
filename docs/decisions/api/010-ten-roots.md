---
first-taken: 2026-07-28
last-updated: 2026-07-28
---

# 010: Repositories collapse to ten aggregate roots

## Context

Forty-five repository classes map to roughly one table each. Same-transaction pairs and composite FKs in the DDL already define real consistency boundaries. The user rejected a shared `get_by_id` mixin on 2026-07-28; it would make 45 repos tolerable without asking why there are 45.

## Decision

**Collapse to 10 aggregate roots**, plus plain lookup tables and `idempotency_keys` infrastructure. Boundaries are transcribed from documented same-transaction writes and the DDL, not invented.

- **Map** absorbs hexes, edges, POIs, pointcrawl and map changes (9).
- **Member** absorbs profiles, availability, roles, settings, unlocks and verifications (7).
- **Document** absorbs revisions, readers, links, assets, asset_links and lieutenant assignments (6).
- **Character** absorbs the DDB mirror, downtime, progression ledger and logs (5).
- **Quest** absorbs regions, participants and hexes (4).
- **Region, Activity, Time, Social and QuestArc** are the smaller pairs.

**Reference data** (`unlockables`, `backstories`, `creation_catalog`, terrain rules) is lookups only, with no root.

**Enforcement:** an import-graph test fails the build when code outside a root's repository imports that root's inner ORM models. Docstring convention does not count.

**GQL-SQL-5:** `relationship()` only **inside** an aggregate; cross-aggregate edges are id columns only. The empty v2 relationship graph was deliberate boundary absence, not neglect.

Migrate **one root completely per change**, the same rule as [api/009](/docs/decisions/api/009-expected-failures-are-values.md). Map first.

## Reasoning

Conventions decay: there were 17 wordings of "flush never commit", and 7 repos were silent.

## Options turned down

- **Generic repository / shared `get_by_id` mixin.** Leaves any code reaching any table; same-transaction pairs stay "by hope".
- **45 repos with better docstrings.** The survey shows conventions decay; not enforceable.
- **Event sourcing aggregates.** State lives in rows, consistent with [api/007](/docs/decisions/api/007-ledgers-share-a-shape.md).
- **ORM relationships across aggregate edges.** A hole in the boundary that enables `quest.document.revisions` writes.

## Consequences

- Quest `filled_count` and participant rows commit behind one door. Resolvers stop importing inner repos directly.
- Enforced by: an import-graph pytest (or a future lint); aggregate migrations delete the absorbed repo modules.
- Reopen if: an aggregate is half-migrated across more than one merge.
- Reopen if: a same-transaction pair is found that crosses two roots without a modeled cross-root transaction.
- Reopen if: a root grows past about 15 public methods after migration (`QuestsRepo` at 28 is the warning).
