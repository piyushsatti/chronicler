# Media storage boundary

Chronicler links to externally hosted media. The API does not own or store uploaded image bytes. This follows [shared/014](/docs/decisions/shared/014-media-is-linked.md) and the [media-linked interface](/docs/interfaces/web--api.md#rules-both-sides-follow).

The API's image URL fields refer to external links. Discord avatar hashes are resolved through Discord. The web upload controls documented in older designs do not provide a backend upload path.

There is no product object-storage provider, bucket layout, upload API, signed URL flow, or asset table in the current design. Do not use provider storage or VM storage for product media without a new accepted decision. The production PostgreSQL backup target is separate from media storage; see [operations/001](/docs/decisions/operations/001-backup-location-and-cadence.md).

For the accepted product boundary and exceptions, see [shared/014](/docs/decisions/shared/014-media-is-linked.md), the [media-linked interface](/docs/interfaces/web--api.md#rules-both-sides-follow), and [API docs](/docs/systems/api/README.md).
