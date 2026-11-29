# HLR-API-032: Reduced motion is an override, not a preference read once

**Kind:** constraint
**System:** [api](/docs/systems/api/README.md)

## Requirement

Reduced motion is an override, not a preference read once: the stored member value and the OS `prefers-reduced-motion` signal both suppress motion, and neither can re-enable it against the other.

## Conditions and scope

`Components-and-reuse.md` R12 collapses the expressive preset to `subtle-ambient` values under reduced motion; if the stored preference could override the OS signal the accessibility guarantee stops being a guarantee.

## Assessed by

Not yet decided.

## Basis

- Not yet decided: no need or other basis is recorded.
