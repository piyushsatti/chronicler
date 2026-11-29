# Discord announcements

The API owns every write to Discord: quest announcements, scheduled events and their repair. The bot only observes; the rules for that are in [discord--api](/docs/interfaces/discord--api.md).

## Rules

The API owns Discord announcement and scheduled-event creation, and authoritative records are authored on the website.

Quest cancellation and deletion use **transactional outbox** and **desired-state reconciliation** in the API. Deletion commits its desired revision, tombstone, and delivery job together. The worker sets existing announcements' Game Information status row to `Cancelled` or `Deleted`, creates no missing objects for these quests, and terminates existing events even after their start or removal of a voice channel. Scheduled events become canceled, active events become completed, and terminal events remain unchanged. Unknown or missing remote state requires repair without automatic replacement.

Announcements use the member-projected brief and preserve the complete Game Information block within the message limit. Every future quest that is neither cancelled nor deleted uses a VOICE scheduled event when a voice channel is configured, or an EXTERNAL event at its Chronicler URL otherwise. The API reconciles type, channel, and location changes on the stored event. Ordinary updates leave past-start events alone. [shared/024](/docs/decisions/shared/024-quest-discord-terminal-sync.md) records the field requirements and the [repair runbook](/docs/systems/operations/discord-repair.md#announcement-format) shows the message layout.

Message creation sends a stable quest-derived nonce with `enforce_nonce: true`. Discord's deduplication covers only the past few minutes, not durable exactly-once delivery ([Create Message](https://docs.discord.com/developers/resources/message#create-message)). Returned IDs use bounded five-second persistence after work cancellation; this does not authorize further remote work. The API and its GraphQL product commands remain the single authority. [Implementation](/docs/systems/api/work-and-scheduling/background-work.md), [repair runbook](/docs/systems/operations/discord-repair.md).

## Enforcement

| Mechanism                                   | Location                                                                                                                                                                                                                                                                                                                                      | Status       |
| ------------------------------------------- | --------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | ------------ |
| Terminal Discord synchronization and repair | `TestCancelledQuestUpdatesAnnouncementAndTerminatesExistingEvent`, `TestCancelledOrDeletedQuestDoesNotCreateMissingDiscordObjects`, `TestUnknownRemoteEventStatusRequiresRepairWithoutReplacement`, `TestDiscordEventStateFailureParksJobForRepair`, `TestMessageEditFailureStillCancelsEvent`, `TestLostEventCreateResponseIsAdoptedOnRetry` | **enforced** |
| Atomic deletion outbox                      | `TestDeleteQuestEnqueuesTerminalDiscordRevisionAtomically`                                                                                                                                                                                                                                                                                    | **enforced** |
| Stable nonce and bounded ID persistence     | `TestCreateMessageSendsStableEnforcedNonceAcrossRetry`, `TestRemoteIDsPersistAfterWorkContextCancellation`                                                                                                                                                                                                                                    | **enforced** |
| Quest announcement format and mention scope | `TestQuestAnnouncementGameInformationLayout`, `TestQuestAnnouncementStatusesAndPendingEvent`, `TestQuestAnnouncementUsesStoredAPLAndRestrictsMentions`, `TestQuestAnnouncementUnbrokenBriefKeepsEllipsisAndGameInformation`                                                                                                                   | **enforced** |
| EXTERNAL event creation and type changes    | `TestExternalQuestEventCreationAndVoiceTransitions`, `TestExternalQuestEventLocationIsAtMost100Characters`                                                                                                                                                                                                                                    | **enforced** |

## Where the code is

API announce paths and Discord webhook and outbound calls; see [background-work](/docs/systems/api/work-and-scheduling/background-work.md).

## Related decisions

- [shared/001](/docs/decisions/shared/001-discord-announce-ownership.md)
- [shared/024](/docs/decisions/shared/024-quest-discord-terminal-sync.md)
