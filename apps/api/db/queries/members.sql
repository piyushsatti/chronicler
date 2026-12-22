-- name: GetMemberByID :one
SELECT public_id AS id, discord_id, handle, display_name, avatar_url, roles, status
FROM members
WHERE public_id = $1;
-- name: GetMemberAuthority :one
SELECT m.public_id AS id, m.roles, m.status, m.handle,
       COALESCE(dp.status, '')::text AS dm_status
FROM members m
LEFT JOIN dm_profiles dp ON dp.member_id = m.id
WHERE m.public_id = $1;
-- name: GetMemberByDiscordID :one
SELECT public_id AS id, discord_id, handle, display_name, avatar_url, roles, status
FROM members
WHERE discord_id = $1;
-- name: UpsertMemberFromDiscord :one
INSERT INTO members (discord_id, handle, display_name, avatar_url, roles)
VALUES ($1, $2, $3, $4, $5)
ON CONFLICT (discord_id) DO UPDATE
SET discord_id = members.discord_id
RETURNING public_id AS id, discord_id, handle, display_name, avatar_url, roles, status;
-- name: CountMembers :one
SELECT count(*)::bigint FROM members;
