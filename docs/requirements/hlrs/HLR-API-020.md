# HLR-API-020: Media is linked, never uploaded

**Kind:** constraint
**System:** [api](/docs/systems/api/README.md)

## Requirement

Media is never uploaded. A pasted URL is stored as plain text; the viewer's own browser decides whether to render it as an image or a link, and falls back to a plain link if the image fails to load.

## Conditions and scope

Object storage itself was cut, and nothing protects a DM-only image beyond the obscurity of its URL.

## Assessed by

Not yet decided.

## Basis

- Not yet decided: no need or other basis is recorded.
