-- Quest loop queries. Wire identity is public_id (uuid). FKs and the
-- discord job payload use the bigint id.

-- name: ApplyQuestDiscordRevision :exec
UPDATE quests
SET discord_applied_revision = GREATEST(discord_applied_revision, sqlc.arg(desired))
WHERE public_id = sqlc.arg(public_id);

-- name: QuestDiscordRevisions :one
SELECT id, public_id, discord_desired_revision, discord_applied_revision, discord_message_id
FROM quests
WHERE public_id = sqlc.arg(public_id);

-- name: SetQuestDiscordMessageID :exec
UPDATE quests
SET discord_message_id = sqlc.arg(discord_message_id),
    discord_channel_id = sqlc.arg(discord_channel_id)
WHERE public_id = sqlc.arg(public_id);

-- name: MemberInternalID :one
SELECT id FROM members WHERE public_id = sqlc.arg(public_id);

-- name: QuestDiscordAnnounceSnapshot :one
-- Everything the announcement post needs. The brief is returned raw; the worker
-- projects it for an ordinary member before use.
SELECT q.id, q.public_id, q.short_code, q.status, q.deleted_at, q.scheduled_at, q.duration_hours, q.avg_party_level,
       q.discord_applied_revision,
       q.discord_message_id, q.discord_channel_id, q.discord_event_id, q.discord_thread_id,
       q.discord_voice_channel_id,
       dm.discord_id AS dm_discord_id,
       d.public_id AS document_public_id, d.kind AS document_kind, d.slug AS document_slug,
       d.title AS document_title, d.status AS document_status,
       d.visibility AS document_visibility, d.body AS document_body,
       d.policy AS document_policy, author.public_id AS document_author_public_id
FROM quests q
JOIN members dm ON dm.id = q.dm_id
JOIN documents d ON d.id = q.document_id
JOIN members author ON author.id = d.author_id
WHERE q.public_id = sqlc.arg(public_id);

-- name: SetQuestDiscordEvent :exec
-- Delivery bookkeeping must not move updated_at: the editor uses it as its
-- optimistic-lock token.
UPDATE quests
SET discord_event_id = sqlc.arg(discord_event_id), event_url = sqlc.arg(event_url)
WHERE public_id = sqlc.arg(public_id);

-- name: SetQuestDiscordThread :exec
UPDATE quests
SET discord_thread_id = sqlc.arg(discord_thread_id)
WHERE public_id = sqlc.arg(public_id);

-- name: DeliverySettingPayload :one
SELECT payload FROM site_settings WHERE key = sqlc.arg(setting_key)::text;

-- name: QuestPlayerListTarget :one
SELECT q.discord_thread_id, q.status, q.deleted_at
FROM quests q
WHERE q.public_id = sqlc.arg(public_id)::uuid;

