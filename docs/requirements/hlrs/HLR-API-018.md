# HLR-API-018: The renderer never learns who is looking

**Kind:** constraint
**System:** [api](/docs/systems/api/README.md)

## Requirement

The renderer that turns markdown into DOM never learns who is looking: server-side redaction is the only place a document gets narrowed.

## Conditions and scope

A renderer with an identity check is safe only by accident; a second classifier downstream can only re-decide a question the server already answered.

## Assessed by

Not yet decided.

## Basis

- Not yet decided: no need or other basis is recorded.
