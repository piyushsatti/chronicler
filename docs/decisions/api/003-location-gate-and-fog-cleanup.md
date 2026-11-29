---
first-taken: 2026-07-15
last-updated: 2026-07-15
---

# 003: The map manages no layer state; fog is the location entry's audience

## Context

The map needed a ruling on layer state, fog and discovery, and on who may mutate location entries once linked into a region.

## Decision

**No map-layer state management.** The map is document linking and viewing only.

**Fog and discovery:** map fog is the location entry's **audience** ([shared/002](/docs/decisions/shared/002-audience-policy-model.md)), resolved per viewer. "Reveal" is an archon editing the audience, not a special map action.

**Delete** the discovery machinery: `hex_discoveries`, `hexes.discovered_at`, the flip/discover reveal paths and dependent reads. There is no discovery ledger and there are no fog flags.

**Locked the same day:** the archon (the region archon once linked; admin override) owns **all** location-entry mutations: create, edit, link, set-audience.

**Ripple (#150):** the "hexes discovered" metric loses its ledger source. [api/004](/docs/decisions/api/004-member-metrics-scope.md) resolves it by dropping `hexesDiscovered`.

## Reasoning

No reasons were recorded.

## Options turned down

- **Quest-visiting-hex auto-reveal.** Rejected explicitly.
- **Keep `hex_discoveries` as a credit ledger.** Rejected explicitly.
- **Fog-as-progression product.** Deferred as a possible later feature; out of scope now.

## Consequences

- Spatial and stats code no longer read discovery timestamps. Location visibility follows audience policy only.
- Enforced by: a destructive migration removing the discovery tables and columns; archon gates on the create and link paths. Published edit and set-audience were flagged for alignment with the archon-owns-mutations rule.
