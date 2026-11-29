---
first-taken: 2026-07-27
last-updated: 2026-07-27
---

# 011: Audience markers are one closed set of three, parsed the same in both runtimes

## Context

Backend and frontend parsers disagreed on marker recognition. **`> [!DM]` shipped public** while the editor showed a locked block: uppercase Obsidian-style callouts leak secrets. The boundary is described in [scoped-body](/docs/systems/api/documents-and-audience/scoped-body.md).

## Decision

**Closed marker set (three constructs, no more):** **`[!dm]`**, **`[!dm:@handle]`**, **`[!spoiler]`**. Anything else is an ordinary markdown callout, **visible**. No open-ended `[!audience …]` grammar.

**Case and whitespace fold to canonical** in both runtimes. Do not treat case variants as "unrecognized visible prose."

Marker handles use the closed charset **`[A-Za-z0-9_.-]+`**, independent of database handle constraints. Exact handle case is preserved. `markerHandlePattern` and `packages/contracts/fixtures/audience-markers.v1.json` implement the accepted seam.

**Malformed known markers** are denied (impossible policy). **Unknown callouts** (`[!note]`, etc.) are visible; **validation at save** refuses non-conforming markers before storage (retiring the frontend fail-safe that hid plain callouts).

**`[!spoiler]`** is client blur only, not access control.

The server reports `LIST_NESTED` for accepted markers on quote-shaped lines that are not blockquote starts, after optional indentation and an optional list prefix (the user's decision). This diagnostic never changes projection; editors warn that the marker does not protect the whole list item and require publish confirmation. Structural warnings have no token-only replacement. A quote run includes nonblank lazy lines until a new block or blank separator, including inside lists. Classify the whole run once with the existing precedence: malformed denies, otherwise the first handle outranks DM, and DM outranks spoiler. The three-token grammar is unchanged.

**ENG-3:** one shared definition plus **conformance fixtures** run in both test suites, not codegen between parsers.

## Reasoning

An unrecognized path defaults to **visible**, which means disclosure. Prose specs produced measured divergences, so fixtures enforce the rule instead.

## Options turned down

- **Treat case variants as unrecognized.** The unrecognized path defaults to visible, which is disclosure.
- **Generate one parser from the other.** Over-engineering for three constructs.
- **Prose spec both teams follow.** It produced measured divergences; fixtures enforce instead.
- **Runtime heuristic for author intent.** Validation at save replaces guessing.

## Consequences

- Existing bodies with uppercase DM callouts may be public until reclassified.
- Summary-only safe authoring expands to shell-level marker awareness ([web/001](/docs/decisions/web/001-one-editor-pluggable-body-field.md)).
- Enforced by: `TestSharedAudienceMarkerConformance`, `TestMemberMarkerPreservesExactAcceptedCharsetHandle` and the shared marker vectors cover the Go classifier. `TestScopedQuoteHidesLazyContinuation`, `TestScopedQuoteLazyMarkersUseExistingPrecedence`, `TestScopedQuoteLazyContinuationStopsAtNewBlock` and `TestAuditBodyWarnsForListNestedAudienceMarkers` cover the lexer and list diagnostics. Editor warning and publish-confirmation tests consume mocked server audits; full runtime conformance remains not independently verified.
- Reopen if: a written ADR supersedes this decision.
