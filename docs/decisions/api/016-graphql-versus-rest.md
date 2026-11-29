---
first-taken: 2026-10-14
last-updated: 2026-10-14
---

# 016: Every product operation goes through GraphQL; protocol endpoints stay HTTP

## Context

The earlier rule (2026-10-09) split nested reads onto GraphQL and fixed reads and commands onto REST. The user-approved backend plan replaces that split with one authoritative product schema and accepts a breaking cutover. This ruling supersedes the earlier routing rule. Interface: [GraphQL transport](/docs/interfaces/web--api.md#transport).

## Decision

Every product query and business command uses `POST /v1/graphql`. Authentication, health, Discord observation ingest/heartbeat and the agent question protocol retain HTTP. Reads perform no hidden writes. Explicit commands own their unit of work, replay receipt and required history and notification effects.

## Reasoning

One authoritative product schema replaces two competing product contracts.

## Options turned down

- **Retain fixed reads and commands as product REST.** Preserves two competing product contracts.
- **REST wrappers over GraphQL commands.** Preserves an unapproved compatibility API.
- **Delete protocol HTTP endpoints.** Breaks authentication and machine protocols outside the product cutover.
- **The 2026-10-09 split (nested reads on GraphQL, fixed reads and commands on REST).** Replaced by the single schema.

## Consequences

- Field routing and retained HTTP contracts are published in `packages/contracts`. Existing frontend REST adapters, retired fields and changed scalar, nullability or pagination selections require a separate frontend migration. The backend work leaves `apps/web` untouched.
- Publication and scaffolds do not remove current routes or implement the new behavior; those actions await their implementation owners.
- Enforced by: `TestSchemaDiscovery` enforces complete deterministic SDL discovery. Product GraphQL runtime cutover remains **not enforced** until `TestGraphQLContract`, mounted product and mutation tests, and route-removal tests pass.
- Reopen if: a separately accepted protocol requires a new boundary, or measured operation behavior contradicts the single product schema.
