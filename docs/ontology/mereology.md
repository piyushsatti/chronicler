# Mereology

Part–whole and composition: what is a piece of what, without collapsing identities. Background-work chain is the densest example; a participation is part of a quest, a revision of a document, and a hex or node of a map.

## Campaign record (informal)

```text
Community
  └── Member ──owns──► Character
  └── Quest ──has──► Participation ──references──► Character
  └── Document ──optional──► Revision
  └── Map ──contains──► hex / node / edge ──may link──► Document
```

Place/location is expressed through codex and spatial links; it is not the same whole as a hex or map.

## Background work (obligations)

The queue is transport, not the product’s entity model.

```text
authoritative mutation
  → desired revision / due slot
  → logical background job
  → PGMQ message
  → receipt-fenced job run
  → side effect
  → applied revision / completed slot
```

Machine principals remain distinct wholes: API producer, worker, sensor bot, watchdog—shared image or host does not merge authority.

## Discord projection legs

One quest → at most one stable logical job key; message, thread, and scheduled event are **independent legs** with their own remote IDs. Desired revision (what should exist) and applied revision (last known handled) are parts of one projection story, not the same fact as remote provider state.

## Sensor ingest

Gateway dispatch → spool row → HTTP attempt → idempotency claim → activity record. Spool `dead` (sensor path) ≠ PGMQ dead letter (worker path).

Terms are defined in [nouns and verbs](/docs/ontology/nouns-and-verbs.md#nouns); look-alike pairs are in [not to be confused](/docs/ontology/nouns-and-verbs.md#not-to-be-confused). Cardinality in the database supports many of the wholes above; this page states meaning, not implementation completeness.

See also the [background work reference](/docs/systems/api/work-and-scheduling/work-queue-durability.md) and [work and scheduling](/docs/systems/api/work-and-scheduling/README.md).
