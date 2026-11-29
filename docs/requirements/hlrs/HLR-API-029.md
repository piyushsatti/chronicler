# HLR-API-029: Theme and mode are two independent stored fields

**Kind:** constraint
**System:** [api](/docs/systems/api/README.md)

## Requirement

Theme and mode are two independent stored fields, never one fused id: theme is one of 5 (Parchment default, Midnight, Ember, Dracula, Vegan), mode is tri-state (light / dark / system, default system). The rendered palette is the matrix cell, computed, never stored.

## Conditions and scope

`member_settings` already stores "equipped mode/theme/font (string ids)" as separate columns and the live mechanism is separate `<html>` data-attributes, so the matrix is the native shape; fusing them would make 10 palettes into 10 opaque ids and lose the system option entirely.

## Assessed by

Not yet decided.

## Basis

- Not yet decided: no need or other basis is recorded.
