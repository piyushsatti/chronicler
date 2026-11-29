# Database docs

High-signal notes for the Postgres schema under `apps/api/db/`. Truth for columns and constraints remains in `migrations/0001_init.sql`.

| Doc                                                              | Covers                                                                                     |
| ---------------------------------------------------------------- | ------------------------------------------------------------------------------------------ |
| [design.md](/docs/systems/api/data-model/database-design.md)     | Why: dual-key, greenfield goose, TEXT+CHECK, axial hex (no PostGIS), API never sees bigint |
| [patterns.md](/docs/systems/api/data-model/database-patterns.md) | Locked naming / table patterns; when `public_id` applies                                   |
| [tables.md](/docs/systems/api/data-model/database-tables.md)     | Inventory by domain section — purpose + pattern tag                                        |

Related decisions (do not duplicate here):

- [api/010 — Ten roots not forty-five repos](/docs/decisions/api/010-ten-roots.md) — aggregate boundaries in Go
- [api/007 — Ledgers share a shape, not a table](/docs/decisions/api/007-ledgers-share-a-shape.md) — per-domain ledger/history tables
- [api/013 — Worker and migrations](/docs/decisions/api/013-worker-and-migrations.md) — goose as the migrations tool

Parent entrypoint: [`../README.md`](/apps/api/db/README.md).
