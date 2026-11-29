# High-level requirements

One file in this folder is one high-level requirement (HLR): a capability, result, quality or constraint that one system must meet, with its conditions, how it is assessed and the basis it rests on. Each file is named `HLR-<SYSTEM>-NNN`; numbers count separately per system and are never reused. Basis "not yet decided" means no need, decision or other obligation is recorded for it yet. Template: [hlr.md](/docs/templates/hlr.md).

| ID                                                                  | System     | Basis                  | Title                                                                         |
| ------------------------------------------------------------------- | ---------- | ---------------------- | ----------------------------------------------------------------------------- |
| [HLR-API-001](/docs/requirements/hlrs/HLR-API-001.md)               | api        | shared/007             | A character has one owner, fixed at creation                                  |
| [HLR-API-002](/docs/requirements/hlrs/HLR-API-002.md)               | api        | shared/007, shared/017 | Who may edit a character's profile fields                                     |
| [HLR-API-003](/docs/requirements/hlrs/HLR-API-003.md)               | api        | shared/007             | Everything but profile fields is owner-only                                   |
| [HLR-API-004](/docs/requirements/hlrs/HLR-API-004.md)               | api        | not yet decided        | Trust gates only quest signup                                                 |
| [HLR-API-005](/docs/requirements/hlrs/HLR-API-005.md)               | api        | api/010                | Character is an aggregate root                                                |
| [HLR-API-006](/docs/requirements/hlrs/HLR-API-006.md)               | api        | not yet decided        | A character needing approval has a resolvable D&D Beyond link                 |
| [HLR-API-007](/docs/requirements/hlrs/HLR-API-007.md)               | api        | not yet decided        | A failed D&D Beyond sync stays visible                                        |
| [HLR-API-008](/docs/requirements/hlrs/HLR-API-008.md)               | api        | not yet decided        | D&D Beyond payload drift fails visibly                                        |
| [HLR-API-009](/docs/requirements/hlrs/HLR-API-009.md)               | api        | not yet decided        | Follow and request are gated by identity alone                                |
| [HLR-API-010](/docs/requirements/hlrs/HLR-API-010.md)               | api        | not yet decided        | Profile and availability edits are self-service on the caller's own row       |
| [HLR-API-011](/docs/requirements/hlrs/HLR-API-011.md)               | api        | api/004                | Member metrics match the decided scope                                        |
| [HLR-API-012](/docs/requirements/hlrs/HLR-API-012.md)               | api        | api/010                | Ten aggregate roots, not forty-five repositories                              |
| [HLR-API-013](/docs/requirements/hlrs/HLR-API-013.md)               | api        | not yet decided        | Boundaries are copied from existing pairs and keys                            |
| [HLR-API-014](/docs/requirements/hlrs/HLR-API-014.md)               | api        | not yet decided        | A test enforces the aggregate boundaries                                      |
| [HLR-API-015](/docs/requirements/hlrs/HLR-API-015.md)               | api        | not yet decided        | Across a boundary, hold an id and nothing else                                |
| [HLR-API-016](/docs/requirements/hlrs/HLR-API-016.md)               | api        | shared/016             | One engine decides a document's audience                                      |
| [HLR-API-017](/docs/requirements/hlrs/HLR-API-017.md)               | api        | not yet decided        | The marker grammar closes to three markers and denies the rest                |
| [HLR-API-018](/docs/requirements/hlrs/HLR-API-018.md)               | api        | not yet decided        | The renderer never learns who is looking                                      |
| [HLR-API-019](/docs/requirements/hlrs/HLR-API-019.md)               | api        | not yet decided        | No document body is cached per viewer                                         |
| [HLR-API-020](/docs/requirements/hlrs/HLR-API-020.md)               | api        | not yet decided        | Media is linked, never uploaded                                               |
| [HLR-API-021](/docs/requirements/hlrs/HLR-API-021.md)               | api        | api/011                | Codex kinds share one document lifecycle                                      |
| [HLR-API-022](/docs/requirements/hlrs/HLR-API-022.md)               | api        | not yet decided        | A session ends by expiry, logout or revocation, distinguishably               |
| [HLR-API-023](/docs/requirements/hlrs/HLR-API-023.md)               | api        | not yet decided        | Session expiry is a designed experience                                       |
| [HLR-API-024](/docs/requirements/hlrs/HLR-API-024.md)               | api        | not yet decided        | A compromised token can be revoked before expiry                              |
| [HLR-API-025](/docs/requirements/hlrs/HLR-API-025.md)               | api        | not yet decided        | No in-app account-death transition                                            |
| [HLR-API-026](/docs/requirements/hlrs/HLR-API-026.md)               | api        | not yet decided        | Every identity-lifecycle transition leaves a record                           |
| [HLR-API-027](/docs/requirements/hlrs/HLR-API-027.md)               | api        | not yet decided        | Provisioning a member and authorizing it are separate mechanisms              |
| [HLR-API-028](/docs/requirements/hlrs/HLR-API-028.md)               | api        | not yet decided        | Personalization is four groups                                                |
| [HLR-API-029](/docs/requirements/hlrs/HLR-API-029.md)               | api        | not yet decided        | Theme and mode are two independent stored fields                              |
| [HLR-API-030](/docs/requirements/hlrs/HLR-API-030.md)               | api        | not yet decided        | System mode is a stored value                                                 |
| [HLR-API-031](/docs/requirements/hlrs/HLR-API-031.md)               | api        | not yet decided        | Effect and accessibility settings persist and are readable before first paint |
| [HLR-API-032](/docs/requirements/hlrs/HLR-API-032.md)               | api        | not yet decided        | Reduced motion is an override, not a preference read once                     |
| [HLR-API-033](/docs/requirements/hlrs/HLR-API-033.md)               | api        | not yet decided        | The cosmetic purge is total, earned unlocks included                          |
| [HLR-API-034](/docs/requirements/hlrs/HLR-API-034.md)               | api        | not yet decided        | The unlock machinery survives for achievements and DM tiers                   |
| [HLR-API-035](/docs/requirements/hlrs/HLR-API-035.md)               | api        | not yet decided        | Every theme and mode cell passes the contrast floors                          |
| [HLR-API-036](/docs/requirements/hlrs/HLR-API-036.md)               | api        | not yet decided        | Quest lifecycle is an explicit state machine                                  |
| [HLR-API-037](/docs/requirements/hlrs/HLR-API-037.md)               | api        | not yet decided        | Signup claims a slot by compare-and-swap                                      |
| [HLR-API-038](/docs/requirements/hlrs/HLR-API-038.md)               | api        | api/001                | Written record identity is a document id                                      |
| [HLR-API-039](/docs/requirements/hlrs/HLR-API-039.md)               | api        | shared/007, shared/017 | Only the owning player writes character progression                           |
| [HLR-API-040](/docs/requirements/hlrs/HLR-API-040.md)               | api        | shared/001             | Announce is owned by the backend                                              |
| [HLR-API-041](/docs/requirements/hlrs/HLR-API-041.md)               | api        | not yet decided        | Rewards reuse existing ledgers                                                |
| [HLR-API-042](/docs/requirements/hlrs/HLR-API-042.md)               | api        | not yet decided        | Each read task borrows its own connection                                     |
| [HLR-API-043](/docs/requirements/hlrs/HLR-API-043.md)               | api        | old invariant          | Each command owns one transaction                                             |
| [HLR-API-044](/docs/requirements/hlrs/HLR-API-044.md)               | api        | not yet decided        | Expected failures are Go error values                                         |
| [HLR-API-045](/docs/requirements/hlrs/HLR-API-045.md)               | api        | not yet decided        | Request cost bounds apply before execution                                    |
| [HLR-API-046](/docs/requirements/hlrs/HLR-API-046.md)               | api        | not yet decided        | One authority advances the game clock                                         |
| [HLR-API-047](/docs/requirements/hlrs/HLR-API-047.md)               | api        | not yet decided        | Game time and wall time are never confusable                                  |
| [HLR-API-048](/docs/requirements/hlrs/HLR-API-048.md)               | api        | not yet decided        | Advancing time is idempotent                                                  |
| [HLR-API-049](/docs/requirements/hlrs/HLR-API-049.md)               | api        | not yet decided        | Clock changes keep prior value, actor and time                                |
| [HLR-API-050](/docs/requirements/hlrs/HLR-API-050.md)               | api        | not yet decided        | Only time_v2 converts real and game time                                      |
| [HLR-API-051](/docs/requirements/hlrs/HLR-API-051.md)               | api        | not yet decided        | One game calendar rendering surface                                           |
| [HLR-API-052](/docs/requirements/hlrs/HLR-API-052.md)               | api        | not yet decided        | Every job's last outcome is observable                                        |
| [HLR-API-053](/docs/requirements/hlrs/HLR-API-053.md)               | api        | not yet decided        | A job never runs against a schema it does not understand                      |
| [HLR-API-054](/docs/requirements/hlrs/HLR-API-054.md)               | api        | shared/013             | Missed or failed work raises an alert                                         |
| [HLR-API-055](/docs/requirements/hlrs/HLR-API-055.md)               | api        | not yet decided        | At most one instance of a job's logic runs                                    |
| [HLR-API-056](/docs/requirements/hlrs/HLR-API-056.md)               | api        | not yet decided        | Regions group Maps and Maps own nodes and edges                               |
| [HLR-API-057](/docs/requirements/hlrs/HLR-API-057.md)               | api        | api/002                | Map entry links associate nodes with Documents                                |
| [HLR-API-058](/docs/requirements/hlrs/HLR-API-058.md)               | api        | api/003                | Location visibility follows the linked Document audience                      |
| [HLR-API-059](/docs/requirements/hlrs/HLR-API-059.md)               | api        | not yet decided        | Location edits use current command authority                                  |
| [HLR-API-060](/docs/requirements/hlrs/HLR-API-060.md)               | api        | not yet decided        | Map owns operational data and Document owns prose                             |
| [HLR-API-061](/docs/requirements/hlrs/HLR-API-061.md)               | api        | not yet decided        | Map activation needs evidence and visual approval                             |
| [HLR-API-062](/docs/requirements/hlrs/HLR-API-062.md)               | api        | old invariant          | Discord projection and job enqueue commit together                            |
| [HLR-API-063](/docs/requirements/hlrs/HLR-API-063.md)               | api        | old invariant          | Automatic retry is bounded and ambiguous state stops                          |
| [HLR-API-064](/docs/requirements/hlrs/HLR-API-064.md)               | api        | old invariant          | Scheduled catch-up reconciles latest state                                    |
| [HLR-API-065](/docs/requirements/hlrs/HLR-API-065.md)               | api        | old invariant          | The database does not attest its own outage                                   |
| [HLR-API-066](/docs/requirements/hlrs/HLR-API-066.md)               | api        | old invariant          | filled_count changes with participation                                       |
| [HLR-API-067](/docs/requirements/hlrs/HLR-API-067.md)               | api        | old invariant          | Retirement and signup share character-row locking                             |
| [HLR-API-068](/docs/requirements/hlrs/HLR-API-068.md)               | api        | old invariant          | Quest schedule is one UTC instant                                             |
| [HLR-API-069](/docs/requirements/hlrs/HLR-API-069.md)               | api        | old invariant          | Document identity, status, audience and tombstone are separate                |
| [HLR-API-070](/docs/requirements/hlrs/HLR-API-070.md)               | api        | old invariant          | Codex categories share one lifecycle                                          |
| [HLR-API-071](/docs/requirements/hlrs/HLR-API-071.md)               | api        | old invariant          | Four separate access questions                                                |
| [HLR-API-072](/docs/requirements/hlrs/HLR-API-072.md)               | api        | old invariant          | Current rows hold state and ledgers hold history                              |
| [HLR-API-073](/docs/requirements/hlrs/HLR-API-073.md)               | api        | not yet decided        | Quest creation and authorization require a DM                                 |
| [HLR-API-074](/docs/requirements/hlrs/HLR-API-074.md)               | api        | not yet decided        | Character approval feedback reaches the owner in app                          |
| [HLR-API-075](/docs/requirements/hlrs/HLR-API-075.md)               | api        | not yet decided        | One place answers every authorization question                                |
| [HLR-API-076](/docs/requirements/hlrs/HLR-API-076.md)               | api        | shared/004             | Authority is live at every request                                            |
| [HLR-API-077](/docs/requirements/hlrs/HLR-API-077.md)               | api        | not yet decided        | Every privileged decision leaves a record                                     |
| [HLR-API-078](/docs/requirements/hlrs/HLR-API-078.md)               | api        | not yet decided        | Unknown means denied                                                          |
| [HLR-API-079](/docs/requirements/hlrs/HLR-API-079.md)               | api        | not yet decided        | Every data boundary has a named authority                                     |
| [HLR-API-080](/docs/requirements/hlrs/HLR-API-080.md)               | api        | not yet decided        | Postgres connection budget is an environment variable                         |
| [HLR-API-081](/docs/requirements/hlrs/HLR-API-081.md)               | api        | not yet decided        | Connection budget is split across processes                                   |
| [HLR-API-082](/docs/requirements/hlrs/HLR-API-082.md)               | api        | not yet decided        | Pool exhaustion is a fast identifiable rejection                              |
| [HLR-API-083](/docs/requirements/hlrs/HLR-API-083.md)               | api        | not yet decided        | A concrete concurrent-user target is stated                                   |
| [HLR-API-084](/docs/requirements/hlrs/HLR-API-084.md)               | api        | not yet decided        | Capacity number comes from a real load test                                   |
| [HLR-WEB-001](/docs/requirements/hlrs/HLR-WEB-001.md)               | web        | not yet decided        | The frontend is a static Vite/React app on Vercel                             |
| [HLR-WEB-002](/docs/requirements/hlrs/HLR-WEB-002.md)               | web        | not yet decided        | Connection setup and round trips are costed separately                        |
| [HLR-WEB-003](/docs/requirements/hlrs/HLR-WEB-003.md)               | web        | not yet decided        | Frontend reflects authority and never computes it                             |
| [HLR-DISCORD-001](/docs/requirements/hlrs/HLR-DISCORD-001.md)       | discord    | shared/001, shared/010 | The bot's capability set is a short, named list                               |
| [HLR-DISCORD-002](/docs/requirements/hlrs/HLR-DISCORD-002.md)       | discord    | not yet decided        | Forwarded events are idempotent at the backend                                |
| [HLR-DISCORD-003](/docs/requirements/hlrs/HLR-DISCORD-003.md)       | discord    | not yet decided        | Announce content uses the shared redaction specification                      |
| [HLR-DISCORD-004](/docs/requirements/hlrs/HLR-DISCORD-004.md)       | discord    | not yet decided        | Bot downtime is visible as lost activity telemetry                            |
| [HLR-DISCORD-005](/docs/requirements/hlrs/HLR-DISCORD-005.md)       | discord    | not yet decided        | Identity is minted in exactly one place                                       |
| [HLR-DISCORD-006](/docs/requirements/hlrs/HLR-DISCORD-006.md)       | discord    | old invariant          | Liveness, readiness and delivery health are separate                          |
| [HLR-OPERATIONS-001](/docs/requirements/hlrs/HLR-OPERATIONS-001.md) | operations | not yet decided        | Credentials stay within their owning boundary                                 |
| [HLR-OPERATIONS-002](/docs/requirements/hlrs/HLR-OPERATIONS-002.md) | operations | operations/001         | Production database is pulled to the workstation                              |
| [HLR-OPERATIONS-003](/docs/requirements/hlrs/HLR-OPERATIONS-003.md) | operations | shared/013             | Operator-facing failures raise an alert                                       |
| [HLR-OPERATIONS-004](/docs/requirements/hlrs/HLR-OPERATIONS-004.md) | operations | not yet decided        | One Actions run admits and recovers a release                                 |
| [HLR-OPERATIONS-005](/docs/requirements/hlrs/HLR-OPERATIONS-005.md) | operations | old invariant          | Deployment config does not prove running state                                |
| [HLR-OPERATIONS-006](/docs/requirements/hlrs/HLR-OPERATIONS-006.md) | operations | not yet decided        | User-visible failures correlate to safe diagnostics                           |
