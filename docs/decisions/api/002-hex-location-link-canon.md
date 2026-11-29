---
first-taken: 2026-07-15
last-updated: 2026-07-15
---

# 002: Hex-to-location links live only in `hex_entry_links`

## Context

Two mechanisms linked hexes to location documents: scalar `hexes.document_id` (an ungated bypass) and typed, published-gated `hex_entry_links` (already used for terrain).

## Decision

**Consolidate on `hex_entry_links`.** Add partial-unique constraints for `relation='location'`: **one hex per location link and one document per location link** (strict 1:1). **Close** the `updateHex(documentId:)` scalar-FK bypass. One mechanism serves all hex-to-document typed links.

## Reasoning

The typed table already carried the terrain relation and publish gating.

## Options turned down

- **Repurpose `hexes.document_id` as canon.** Not chosen; the typed table already carried the terrain relation and publish gating.

## Consequences

- Location links are created and queried only through the claim table. The scalar FK column is removed from the hex model.
- Enforced by: partial-unique indexes on `hex_entry_links` for `relation='location'`; the `updateHex` mutation without `documentId`.
