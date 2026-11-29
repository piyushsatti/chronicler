---
first-taken: 2026-07-15
last-updated: 2026-07-15
---

# 001: A quest summary's identity is a nullable `documentId`

## Context

The `questId → questIds` change dropped the field that anchored an upsert. Without a replacement identity, the product could not tell "same summary, new edit" from "new summary."

## Decision

A quest summary's identity is a nullable **`documentId`**, never a slug or a `(category, character)` pair.

`upsertQuestSummaryV2`: **`documentId` null creates**; **set updates** that document (title, body, `questIds`, links re-settable). There is **no new uniqueness constraint**: author-titled summaries are intentionally many-per-member.

## Reasoning

Identity is the document **primary key**, which is stable. A slug mutates on rename. A `(category, character)` pair blocks multi-game summaries.

## Options turned down

- **Create-only, drop upsert.** Not chosen; no rejection rationale was recorded beyond being unchosen.
- **Key on `(category, character)`.** Contradicts summaries that span several games.
- **Key on slug.** The slug mutates on rename.

## Consequences

- Upsert and read paths resolve summaries by document id only. Slug or frontmatter containment is not an identity key.
- Enforced by: the `upsertQuestSummaryV2` contract; the upsert path resolves via `DocumentsRepo.get_by_id` only.
