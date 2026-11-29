# HLR-API-031: Effect and accessibility settings persist and are readable before first paint

**Kind:** quality
**System:** [api](/docs/systems/api/README.md)

## Requirement

The effect toggle and the accessibility set (colorblind palette, reduced motion, density) persist per member on the same settings row, and each is readable before first paint.

## Conditions and scope

Effects and motion are visible from the first frame (`Components-and-reuse.md` R9/R12); a preference fetched after mount produces a visible flash of the un-preferred state, the same class of defect as the blank `Suspense` fallback in `Loading-and-performance.md` R4.

## Assessed by

Not yet decided.

## Basis

- Not yet decided: no need or other basis is recorded.
