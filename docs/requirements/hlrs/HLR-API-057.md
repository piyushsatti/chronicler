# HLR-API-057: Map entry links associate nodes with Documents

**Kind:** constraint
**System:** [api](/docs/systems/api/README.md)

## Requirement

Typed Map entry links are the retained mechanism for node-to-Document associations. Unlinking does not delete the Document.

## Conditions and scope

Current pointcrawl commands and C3; historical hex link names in api/002 are retired.

## Assessed by

Not yet decided.

## Basis

- [api/002](/docs/decisions/api/002-hex-location-link-canon.md): the hex link names it records are retired in favor of typed Map entry links.
