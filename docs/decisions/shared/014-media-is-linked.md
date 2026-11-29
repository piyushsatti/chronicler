---
first-taken: 2026-07-28
last-updated: 2026-07-28
---

# 014: Media is linked, not hosted

## Context

Object storage was never built: no upload path, multipart off, no `Asset` writer. The user ruled that members paste links and the product hosts nothing. Quest announce reads `asset_links` for embed art but nothing populates it. The rule is stated in [media-linked](/docs/interfaces/web--api.md#rules-both-sides-follow).

## Decision

**Link-only media.** Store pasted URLs as text; never bytes. All four `OBJ` requirements die with hosting.

- **The backend never HTTP-fetches a member-supplied URL** (SSRF). The only acceptable outbound fetch shape is allowlisted egress like `ddb_v2` (host list, redirect cap, body cap).
- **Remote media loads in the viewer's browser**, never proxied on the server.
- **No previews, thumbnails, oEmbed, or server `HEAD` for pasted URLs**; each is a fetch under another name.
- **Media inherits no audience model.** DM-only document images are protected by URL obscurity only; docs must say so wherever DM-only content is described ([shared/011](/docs/decisions/shared/011-one-closed-marker-set.md)).
- **Embed vs plain link is decided client-side:** guess from the URL string, render `<img>`, and **`onerror` degrades to the visible link**, not a broken-image icon.
- **If anything ever writes `assets`, R4 is void.** Decide media audience before a writer ships (announce already attaches images without text redaction).

## Reasoning

Explicit tradeoff: hotlinking accepts link rot, content substitution on third-party hosts, and viewer IP disclosure to image hosts. The user priced this as cheaper than hosting with signed URLs.

## Options turned down

- **Object storage / content-addressed store.** Cut from scope by the user; no working upload surface.
- **Signed URLs / capability URLs.** They require hosting first; deferred until audience is needed.
- **Server-side embed detection (`HEAD`, oEmbed).** Violates the no-fetch rule; SSRF surface.
- **Proxy media through the API.** Reintroduces fetch and egress cost on a small box.
- **Per-viewer media audience without hosting.** Impossible; obscurity is the only layer today.

## Consequences

- `assets` / `asset_links` stay schema-only, read-only. The quest multimedia branch is dead until reopened under R5.
- Enforced by: absence of upload handlers; ingest/announce paths must not dereference member URLs.
- Reopen if: anything gains the ability to write an `Asset` row.
- Reopen if: a link preview, thumbnail, or embed-metadata feature is requested.
- Reopen if: a pasted host serves executable content to viewers' browsers.
